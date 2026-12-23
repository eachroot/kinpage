package attachments

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"windows/internal/mediainfo"
	"windows/internal/store"
)

// CompressDraftVideo transcodes a draft's attached video using ffmpeg into a
// temporary file and atomically replaces the original attachment on success.
func CompressDraftVideo(root string, library *store.Store, siteID, draftID, name, preset string) (store.Draft, error) {
	return CompressDraftVideoContext(context.Background(), root, library, siteID, draftID, name, preset, nil)
}

func CompressDraftVideoContext(parent context.Context, root string, library *store.Store, siteID, draftID, name, preset string, commitLock sync.Locker) (store.Draft, error) {
	if !validName(name) || attachmentKind(name) != "video" {
		return store.Draft{}, errors.New("只能压缩视频附件")
	}
	site, draft, article, err := library.DraftSnapshot(siteID, draftID)
	if err != nil {
		return store.Draft{}, err
	}
	inherited := !slices.Contains(draft.Attachments, name)
	var input *os.File
	if inherited {
		if slices.Contains(draft.RemovedAttachments, name) {
			return store.Draft{}, errors.New("视频附件已移除")
		}
		input, err = OpenRegistered(root, site, article, name)
	} else {
		input, err = OpenDraftAttachment(root, draft, name)
	}
	if err != nil {
		return store.Draft{}, err
	}
	srcPath := input.Name()
	original, err := input.Stat()
	if err := errors.Join(err, input.Close()); err != nil {
		return store.Draft{}, err
	}
	dir, err := managedDir(root, "draft-attachments", siteID, draftID, true)
	if err != nil {
		return store.Draft{}, err
	}
	tmp, err := os.CreateTemp(dir, "compressed-*.mp4")
	if err != nil {
		return store.Draft{}, err
	}
	tmpPath := tmp.Name()
	defer func() {
		if tmpPath != "" {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Close(); err != nil {
		return store.Draft{}, err
	}

	ctx, cancel := context.WithTimeout(parent, 15*time.Minute)
	defer cancel()
	if err := mediainfo.CompressVideo(ctx, srcPath, tmpPath, preset); err != nil {
		return store.Draft{}, err
	}
	if commitLock != nil {
		commitLock.Lock()
		defer commitLock.Unlock()
	}
	if err := ctx.Err(); err != nil {
		return store.Draft{}, err
	}
	current, err := os.Lstat(srcPath)
	if err != nil || !os.SameFile(original, current) || original.Size() != current.Size() || !original.ModTime().Equal(current.ModTime()) {
		return store.Draft{}, errors.New("视频附件已更改，请重新压缩")
	}
	if inherited {
		// An inherited file is still in use by the published article. Keep
		// the output private and switch both references at publication.
		replacement := filepath.Base(tmpPath)
		if err := library.BeginDraftAttachment(siteID, draftID, replacement); err != nil {
			return store.Draft{}, err
		}
		draft, err = library.ReplaceInheritedVideo(siteID, draftID, name, replacement)
		if err != nil {
			CleanupDraftFiles(root, library)
			return store.Draft{}, err
		}
		tmpPath = ""
		return draft, nil
	}
	_, draft, _, err = library.DraftSnapshot(siteID, draftID)
	if err != nil || !slices.Contains(draft.Attachments, name) {
		return store.Draft{}, errors.New("视频附件已移除")
	}
	if err := os.Rename(tmpPath, srcPath); err != nil {
		return store.Draft{}, err
	}
	tmpPath = ""
	return draft, nil
}
