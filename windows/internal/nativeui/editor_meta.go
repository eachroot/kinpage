package nativeui

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"windows/internal/mediainfo"
	"windows/internal/store"
	"windows/internal/tagname"
)

func (a *App) editingMetadata() bool {
	focused := false
	for _, field := range []*string{&a.editorSlug, &a.newTagInput} {
		input := a.textFields[field]
		if input == nil || input.control == nil || input.Peek() != *field {
			return false
		}
		if input.control.Focused() {
			focused = true
		}
	}
	return focused
}

func (a *App) viewEditorMetadata(slug *textField) {
	pal := a.pal
	ui.Column().Style(s.Padding(12, 14, 12, 14), s.Gap(12), s.Background(pal.canvas), s.NoShrink(true), s.AlignSelf(s.Stretch)).Children(func() {
		// Custom Slug section.
		ui.Column().Style(s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text(a.t("editor.slugHeading")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(600), s.TextColor(pal.muted))
			slug.input().
				Placeholder(a.t("editor.slugPlaceholder")).Key("editor-slug-input").
				Label(a.t("editor.slugHeading")).
				Style(s.AlignSelf(s.Stretch))

			ui.Show(func() bool {
				value := strings.ToLower(strings.TrimSpace(slug.Get()))
				return value != "" && !store.ValidArticleSlug(value)
			}, func() {
				ui.Text(a.t("editor.slugInvalid")).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.danger))
			})
		})
		hairlineH(pal)
		// Tags section.
		ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text(a.t("editor.tagsHeading")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(600), s.TextColor(pal.muted))
			keys := sortedTagKeys(a.editorTags)
			if len(keys) > 0 {
				ui.Row().Style(s.Gap(6), s.Wrap(true), s.AlignSelf(s.Stretch)).Children(func() {
					for _, k := range keys {
						label := a.editorTags[k]
						b := ui.ButtonBase().Key("rm-tag-"+k).Label(label+" ×").
							Style(s.Padding(3, 8, 3, 8), s.Radius(6), s.Background(pal.subtle), s.BorderWidth(0.5), s.BorderColor(pal.line), s.Cursor(s.CursorPointer)).Style(rowHoverTransition)
						b.Style(s.Hover(s.Background(pal.hover)))
						b.Children(func() {
							ui.Text(label+" ×").Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.ink), s.NoWrap(true))
						})
						b.OnClick(a.action(func() {
							delete(a.editorTags, k)
							a.editorTagsDirty = true
						}))
					}
				})
			}
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.AlignSelf(s.Stretch)).Children(func() {
				a.bindText(&a.newTagInput).input().Placeholder(a.t("editor.addTagPlaceholder")).OnSubmit(a.action(func() {
					a.addEditorTag()
				})).Key("add-tag-input").Label(a.t("editor.addTagLabel")).Style(s.Grow(1))
				macSecondaryButton("add-tag-btn", a.t("editor.addTagBtn"), pal).OnClick(a.action(func() {
					a.addEditorTag()
				}))
			})
		})
		hairlineH(pal)
		// Attachments & HeroImage section.
		ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Text(a.t("editor.attachmentsHeading")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(600), s.TextColor(pal.muted))
				macSecondaryButton("add-attachment-btn", a.t("editor.addAttachmentBtn"), pal).OnClick(a.action(func() {
					a.addDraftAttachment()
				}))
			})
			if len(a.editorAttachments) == 0 {
				ui.Text(a.t("editor.noAttachments")).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.muted))
			}
			for _, name := range a.editorAttachments {
				isHero := a.editorHeroImage == name
				ui.Row().Key("att-row-"+name).Style(s.Gap(6), s.Align(s.Center), s.Padding(6, 8, 6, 8), s.Background(pal.subtle), s.BorderWidth(0.5), s.BorderColor(pal.line), s.Radius(6), s.AlignSelf(s.Stretch)).Children(func() {
					if isHero {
						ui.Icon(iconStarSolid).Style(s.Width(12), s.Height(12), s.TextColor(pal.yellow), s.NoShrink(true))
					}
					ui.Text(name).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.ink), s.MaxLines(1), s.Ellipsis("…"), s.Grow(1))
					macSecondaryButton("att-insert-"+name, a.t("editor.insertBtn"), pal).OnClick(a.action(func() {
						a.insertAttachmentMarkdown(name)
					}))
					if isImageFilename(name) {
						heroLabel := a.t("editor.setHeroBtn")
						if isHero {
							heroLabel = a.t("editor.unsetHeroBtn")
						}
						macSecondaryButton("att-hero-"+name, heroLabel, pal).OnClick(a.action(func() {
							nextHero := name
							if isHero {
								nextHero = ""
							}
							a.setDraftHeroImage(nextHero)
						}))
					}
					if a.pluginEnabledByID(videoCompressionPluginID) && isVideoFilename(name) {
						btn := ui.ButtonBase().Key("att-compress-"+name).Label(a.t("editor.compressVideo")).
							Style(s.Height(26), s.Padding(0, 8, 0, 8), s.Radius(6), s.Background(pal.canvas), s.BorderWidth(0.5), s.BorderColor(pal.controlLine), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
						btn.Style(s.Hover(s.Background(pal.hover)))
						btn.Children(func() {
							ui.Text(a.t("editor.compressBtn")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.ink), s.NoWrap(true))
						})
						btn.Menu(func(m *ui.Menu) {
							presets := []struct{ id, label string }{
								{mediainfo.VideoPresetH2641080p, "H.264 1080p"},
								{mediainfo.VideoPresetH264720p, "H.264 720p"},
								{mediainfo.VideoPresetHEVC1080p, "HEVC 1080p"},
								{mediainfo.VideoPresetHEVC720p, "HEVC 720p"},
							}
							for _, p := range presets {
								m.Item(p.label).OnClick(a.action(func() {
									a.compressDraftVideo(name, p.id, p.label)
								}))
							}
						})
					}
					macSecondaryButton("att-rm-"+name, "×", pal).OnClick(a.action(func() {
						a.removeDraftAttachment(name)
					}))
				})
			}
		})
	})
}

func (a *App) addEditorTag() {
	label := strings.TrimSpace(a.newTagInput)
	if label == "" {
		return
	}
	key := makeTagKey(label)
	if !tagname.Valid(key, label) {
		a.setError(a.t("status.invalidTagErr"))
		return
	}
	if a.editorTags == nil {
		a.editorTags = map[string]string{}
	}
	a.editorTags[key] = label
	a.editorTagsDirty = true
	a.newTagInput = ""
	a.clearStatus()
}

func (a *App) ensureAttachmentDraft() bool {
	return a.editing && a.backend != nil && a.selectedSiteID != "" && (a.activeDraftID != "" || a.saveCurrentDraft())
}

func (a *App) originalAttachments() []string {
	if a.activeArticleID != "" {
		for _, article := range a.articles {
			if article.ID == a.activeArticleID && article.SiteID == a.selectedSiteID {
				return article.Attachments
			}
		}
	}
	return nil
}

// A draft owns only the new files. Inherited files stay with the article
// until publication commits the draft's removal list.
func (a *App) setEditorAttachments(draft store.Draft) {
	a.editorAttachments = nil
	for _, name := range a.originalAttachments() {
		if !slices.Contains(draft.RemovedAttachments, name) {
			a.editorAttachments = append(a.editorAttachments, name)
		}
	}
	a.editorAttachments = append(a.editorAttachments, draft.Attachments...)
	a.editorHeroImage = draft.HeroImage
}

func (a *App) addDraftAttachment() {
	if !a.ensureAttachmentDraft() {
		return
	}
	draft, err := a.backend.AddDraftAttachment(context.Background(), a.selectedSiteID, a.activeDraftID)
	if draft.ID != "" {
		a.setEditorAttachments(draft)
		a.Reload()
	}
	if err != nil {
		a.setError(a.tf("status.addAttErr", err.Error()))
	} else if draft.ID != "" {
		a.setStatus(a.t("status.attUpdated"))
	}
}

func (a *App) removeDraftAttachment(name string) {
	if !a.ensureAttachmentDraft() {
		return
	}
	var draft store.Draft
	var err error
	if slices.Contains(a.originalAttachments(), name) {
		draft, err = a.backend.SetDraftExistingAttachmentRemoved(a.selectedSiteID, a.activeDraftID, name, true)
	} else {
		draft, err = a.backend.RemoveDraftAttachment(a.selectedSiteID, a.activeDraftID, name)
	}
	if err != nil {
		a.setError(a.tf("status.removeAttErr", err.Error()))
		return
	}
	a.cancelDraftVideoCompression(a.selectedSiteID, a.activeDraftID, name)
	a.setEditorAttachments(draft)
	a.Reload()
	a.setStatus(a.tf("status.attRemoved", name))
}

func (a *App) setDraftHeroImage(name string) {
	if !a.ensureAttachmentDraft() {
		return
	}
	draft, err := a.backend.SetDraftHeroImage(a.selectedSiteID, a.activeDraftID, name)
	if err != nil {
		a.setError(a.tf("status.setHeroErr", err.Error()))
		return
	}
	a.setEditorAttachments(draft)
	a.Reload()
	if name == "" {
		a.setStatus(a.t("status.heroUnset"))
	} else {
		a.setStatus(a.tf("status.heroSet", name))
	}
}

func (a *App) insertAttachmentMarkdown(name string) {
	a.insertAttachmentMarkdownList([]string{name})
	a.setStatus(a.tf("status.attInserted", name))
}

func (a *App) insertAttachmentMarkdownList(names []string) {
	if len(names) == 0 {
		return
	}
	parts := make([]string, 0, len(names))
	for _, name := range names {
		dest := name
		if strings.ContainsAny(name, " \t()") {
			dest = "<" + name + ">"
		}
		if isImageFilename(name) {
			parts = append(parts, "!["+name+"]("+dest+")")
		} else {
			parts = append(parts, "["+name+"]("+dest+")")
		}
	}
	snippet := strings.Join(parts, "\n\n")
	pos := a.editorState.CursorPos()
	off := a.editorBuffer.Offset(pos)
	existing := a.editorBuffer.String()
	if off > 0 && off <= len(existing) && existing[off-1] != '\n' {
		snippet = "\n\n" + snippet
	}
	a.editorBuffer.Edit(editor.Edit{Start: off, End: off, Text: snippet})
}

func (a *App) handleEditorDroppedFiles(paths []string) {
	if len(paths) == 0 || !a.ensureAttachmentDraft() {
		return
	}
	draft, added, err := a.backend.AddDraftAttachmentsFromPaths(a.selectedSiteID, a.activeDraftID, paths)
	if len(added) > 0 {
		a.setEditorAttachments(draft)
		a.insertAttachmentMarkdownList(added)
		a.Reload()
	}
	if err != nil {
		a.setError(a.tf("status.addAttErr", err.Error()))
	} else if len(added) > 0 {
		a.setStatus(a.tf("status.attDropped", len(added)))
	}
}

func (a *App) marshalEditorTags() (string, error) {
	tags := a.editorTags
	if tags == nil {
		tags = map[string]string{}
	}
	b, err := json.Marshal(tags)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func sortedTagKeys(tags map[string]string) []string {
	keys := make([]string, 0, len(tags))
	for k := range tags {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func cloneTagsMap(src map[string]string) map[string]string {
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func makeTagKey(label string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(label)) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_' {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func isImageFilename(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".svg":
		return true
	default:
		return false
	}
}

func isVideoFilename(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov", ".m4v", ".webm", ".mkv":
		return true
	default:
		return false
	}
}
