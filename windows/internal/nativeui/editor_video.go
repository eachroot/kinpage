package nativeui

import (
	"context"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"windows/internal/lucide"
	"windows/internal/store"
)

const videoCompressionPluginID = "kinpage.video-compression"

func (a *App) registerVideoCompressionPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: videoCompressionPluginID, title: "editor.compressVideo", description: "plugins.videoCompressionDesc",
		icon: lucide.Video, enabledByDefault: true, stop: func() {
			if a.videoCompression != nil {
				a.cancelVideoCompression()
				a.clearStatus()
			}
		},
	})
}

type videoCompressionTask struct {
	siteID, draftID string
	name, label     string
	cancel          context.CancelFunc
	done            chan error
}

func (a *App) compressDraftVideo(name, preset, label string) {
	if !a.pluginEnabledByID(videoCompressionPluginID) || a.videoCompression != nil || !a.ensureAttachmentDraft() {
		return
	}
	ctx, cancel := context.WithCancel(a.taskContext())
	invalidate := a.invalidateWindow
	backend, siteID, draftID := a.backend, a.selectedSiteID, a.activeDraftID
	task := &videoCompressionTask{
		siteID: siteID, draftID: draftID, name: name, label: label,
		cancel: cancel, done: make(chan error, 1),
	}
	a.videoCompression = task
	a.setInfoStatus(a.tf("status.compressWorking", name))
	go func() {
		var err error
		if cancellable, ok := backend.(interface {
			CompressDraftVideoContext(context.Context, string, string, string, string) (store.Draft, error)
		}); ok {
			_, err = cancellable.CompressDraftVideoContext(ctx, siteID, draftID, name, preset)
		} else {
			_, err = backend.CompressDraftVideo(siteID, draftID, name, preset)
		}
		task.done <- err
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
}

func (a *App) cancelVideoCompression() {
	if task := a.videoCompression; task != nil {
		task.cancel()
		a.videoCompression = nil
	}
}

func (a *App) cancelDraftVideoCompression(siteID, draftID, name string) {
	task := a.videoCompression
	if task != nil && task.siteID == siteID && task.draftID == draftID &&
		(name == "" || strings.EqualFold(task.name, name)) {
		a.cancelVideoCompression()
	}
}

func (a *App) finishVideoCompression() {
	task := a.videoCompression
	if task == nil {
		return
	}
	select {
	case err := <-task.done:
		a.cancelVideoCompression()
		if err != nil {
			a.setError(a.tf("status.compressErr", err.Error()))
		} else {
			if task.siteID == a.selectedSiteID {
				a.reloadDrafts(task.siteID)
				for _, d := range a.drafts {
					if d.ID == task.draftID && d.ID == a.activeDraftID && a.editing {
						a.applyCompressedVideo(d, task.name)
						break
					}
				}
			}
			a.setStatus(a.tf("status.compressDone", task.name, task.label))
		}
	default:
	}
}

func (a *App) applyCompressedVideo(d store.Draft, original string) {
	a.setEditorAttachments(d)
	if !slices.Contains(d.RemovedAttachments, original) {
		return
	}
	i := slices.IndexFunc(d.Attachments, isVideoFilename)
	if i < 0 {
		return
	}
	// Apply only the changed destinations, retaining any typing while
	// ffmpeg was running and the editor's selection and undo history.
	var edits []editor.Edit
	for _, r := range store.AttachmentLinkRanges(a.editorBuffer.String(), original) {
		edits = append(edits, editor.Edit{Start: r.Start, End: r.Stop, Text: d.Attachments[i]})
	}
	if len(edits) != 0 {
		a.editorBuffer.Edit(edits...)
		if a.editorBuffer.String() == d.Content {
			a.editorBuffer.MarkSaved()
		}
	}
}
