package store

import (
	"errors"
	"slices"
	"strings"
)

// DraftFilePreparation copies a file using the same source records that
// selected it. The records are read-only and the store lock is held.
// The callback must not re-enter the store.
type DraftFilePreparation func(site Site, original Article, draft Draft, name string) error

// A move keeps the original identity. Trashing instead keeps the user's
// edits independent of the original, including after permanent deletion.
func prepareArticleDrafts(next *data, site Site, original, moved Article, stage DraftFilePreparation) error {
	next.Drafts = slices.Clone(next.Drafts)
	for i, d := range next.Drafts {
		if d.SiteID != original.SiteID || d.ArticleID != original.ID {
			continue
		}
		source := d
		files := d.Attachments
		if moved.ID != "" {
			d.SiteID = moved.SiteID
			// Preserve an existing conflict rather than silently making a stale
			// draft eligible to overwrite a newer version.
			if d.BaseModified != nil && d.BaseModified.Equal(original.Modified) {
				modified := moved.Modified
				d.BaseModified = &modified
			}
			d.Slug = uniqueSlugForSite(next.Articles, moved.SiteID, moved.ID, d.Slug)
			queueDraftCleanup(next, source, files)
		} else {
			d.ArticleID, d.BaseModified = "", nil
			files = nil
			for _, name := range original.Attachments {
				if slices.Contains(d.RemovedAttachments, name) || slices.ContainsFunc(d.Attachments, func(other string) bool { return strings.EqualFold(name, other) }) {
					continue
				}
				files = append(files, name)
			}
			d.Attachments = append(slices.Clone(d.Attachments), files...)
			d.RemovedAttachments = nil
		}
		for _, name := range files {
			if stage == nil {
				return errors.New("请先为关联草稿保留附件")
			}
			for _, entry := range next.DraftCleanup {
				if entry.SiteID == d.SiteID && entry.DraftID == d.ID && strings.EqualFold(entry.Name, name) {
					return errors.New("原草稿附件等待清理，请稍后重试")
				}
			}
			if err := stage(site, original, source, name); err != nil {
				return err
			}
		}
		next.Drafts[i] = d
	}
	return nil
}
