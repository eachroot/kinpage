package nativeui

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
)

type editorFields struct{ title, slug *textField }

// The editor already follows text and size signals. A background update
// only needs to replace it when the document or its layout changed.
type editorLayout struct {
	site, article, draft       string
	attachments, hero          string
	pane                       int
	sidebarHidden, postsHidden bool
	locale                     Locale
}

func (a *App) editorLayout() editorLayout {
	if a.loadingInitial || !a.editing || a.mode != viewSite || a.currentSite() == nil || a.anyModalOpen() {
		return editorLayout{}
	}
	return editorLayout{
		site: a.selectedSiteID, article: a.activeArticleID, draft: a.activeDraftID,
		attachments: strings.Join(a.editorAttachments, "\x00"), hero: a.editorHeroImage,
		pane: a.editorPaneMode, sidebarHidden: a.sidebarCollapsed, postsHidden: a.postsCollapsed, locale: a.Locale(),
	}
}

func (a *App) canKeepEditor(state, prev windowState) bool {
	if state.action != prev.action || state.preferences != prev.preferences || state.locale != prev.locale || state.bar != prev.bar {
		return false
	}
	// The popup button updates its signal in place. A programmatic
	// open or close, however, still needs to reach the mounted view.
	_, mounted := a.textFields[&a.newTagInput]
	if a.editorMetaOpen != mounted || a.inputsChanged() {
		return false
	}
	// Defer a theme change only while editing a native popup field.
	return state.dark == prev.dark || mounted && a.editingMetadata()
}

func (a *App) livePane(view func()) {
	if a.editing && a.mode == viewSite {
		ui.DynamicOn(a.editorRefresh.Get, func(_ uint64) { view() })
		return
	}
	view()
}

func (a *App) viewEditor(fields *editorFields) {
	pal := a.pal
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas)).Children(func() {
		// Single 760px rail matching mac-planet.css:837-886 & writing-editor.png
		// (save state, 保存草稿, 发布, 删除 live in the unified top titlebar).
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Background(pal.canvas)).Children(func() {
			maxW := float32(740)
			if a.editorPaneMode == editorPaneSplit {
				maxW = 1440
			}
			colW := a.detailColumnWidth(maxW)
			ratio := bindValue(&a.editorSplitRatio)
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(colW), s.Padding(24, 0, 24, 0), s.Gap(12)).Children(func() {
				// 26px SemiBold truly borderless paper title input aligned flush with editor body (+8px).
				ui.Box().Style(s.AlignSelf(s.Stretch), s.Padding(0, 8, 0, 8)).Children(func() {
					fields.title.attach(ui.TextInputBase(fields.title.Signal)).
						Placeholder(a.t("editor.titlePlaceholder")).Key("editor-title").
						Label(a.t("editor.titleLabel")).
						Style(s.Font(macPlanetFont), s.FontSize(26), s.FontWeight(600), s.TextColor(pal.ink), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Padding(0), s.AlignSelf(s.Stretch)).FocusRing(false).FocusBind(a.editorFocus, "title")
				})
				// Metadata floating popover trigger + crisp Segmented switch aligned flush with editor body.
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.AlignSelf(s.Stretch), s.Padding(0, 8, 0, 8), s.Gap(8), s.NoShrink(true)).Children(func() {
					open := bindValue(&a.editorMetaOpen, func() {
						// Escape and outside clicks dismiss the layer without a button action.
						if !a.editorMetaOpen {
							ui.Current().Post(a.Refresh)
						}
					})
					metaSummary := func() string {
						text := a.tf("editor.metaSummary", len(a.editorTags), len(a.editorAttachments))
						if slug := strings.ToLower(strings.TrimSpace(fields.slug.Get())); slug != "" {
							text += " · /" + slug
						}
						return text
					}
					metaAnchor := ui.ButtonBase().Key("editor-meta-toggle").Label(a.t("editor.metaLabel")).
						Style(s.Background(pal.subtle), s.When(open, s.Background(pal.selection)), s.BorderWidth(0.5), s.BorderColor(pal.line), s.Radius(6), s.Padding(5, 10, 5, 10), s.MinWidth(0), s.Cursor(s.CursorPointer)).Style(rowHoverTransition)
					metaAnchor.Style(s.When(func() bool { return !open.Get() }, s.Hover(s.Background(pal.hover))))
					metaAnchor.Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text(metaSummary).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.secondary), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
							ui.Icon(iconChevronDown).Style(s.Width(12), s.Height(12), s.TextColor(pal.muted), s.NoShrink(true))
						})
					})
					metadataPopover(metaAnchor, open, func() {
						ui.Column().Style(s.Width(360)).Children(func() {
							a.viewEditorMetadata(fields.slug)
						})
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {

						a.macSegmented("editor-mode", &a.editorPaneMode, []string{a.t("editor.modeWrite"), a.t("editor.modeSplit"), a.t("editor.modePreview")}, pal, func() { a.editorInspiration.phase.Set(inspirationClosed) })
						canInspire := func() bool {
							w := colW()
							if a.editorPaneMode == editorPaneSplit {
								w *= ratio.Get() / 100
							}
							return a.editorPaneMode != editorPaneView && w >= inspirationMinWidth
						}
						ui.Watch(canInspire, func(show, _ bool) {
							if !show {
								a.editorInspiration.phase.Set(inspirationClosed)
							}
						})
						ui.Show(canInspire, func() {
							ui.Dynamic(func() {
								a.viewInspirationToggle(colW() < 500)
							})
						})
					})
				})
				dropZone := ui.Column().Key("editor-dropzone").Style(s.Grow(1), s.MinHeight(0), s.AlignSelf(s.Stretch))
				dragOver := ui.NewSignal(false)
				dropZone.OnFileDrop(func(files []string) { a.handleEditorDroppedFiles(files); a.Refresh() }).OnFileDragOver(dragOver.Set)
				dropZone.Style(s.When(dragOver, s.Radius(10), s.Background(pal.accent.Alpha(0.06)), s.BorderWidth(1.5), s.BorderColor(pal.accent), s.Padding(6), s.Gap(6)))
				dropZone.Children(func() {
					ui.Show(dragOver, func() {
						ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Center), s.Padding(6, 0, 6, 0), s.Radius(6), s.Background(pal.accent.Alpha(0.12)), s.NoShrink(true)).Children(func() {
							ui.Text(a.t("editor.dropHint")).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.accent))
						})
					})
					ui.Box().Style(s.Grow(1), s.MinHeight(0), s.AlignSelf(s.Stretch)).Children(func() {
						switch a.editorPaneMode {
						case editorPaneWrite:
							a.viewEditorBody()
						case editorPaneView:
							a.viewEditorPreview()
						default:
							ui.SplitPercent(ratio,
								func() { a.viewEditorBody() },
								func() { a.viewEditorPreview() },
							).Reset(50).Key("editor-split").Style(s.Width(s.Fill), s.Height(s.Fill))
						}
					})
				})
			})
		})
		// Minimal footer aligned on the 760px rail matching writing-editor.png.
		hairlineH(pal)

		ui.Row().Style(s.MinHeight(36), s.Padding(0, 32, 0, 32), s.Gap(16), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(pal.canvas), s.NoShrink(true), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text(a.t("editor.footerLocalOnly")).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.muted))
			ui.Text(func() string {
				pos := a.editorState.CursorPos()
				a.editorState.Version()
				return a.tf("editor.footerCursor", pos.Line+1, pos.Col+1, utf8.RuneCountInString(a.editorBuffer.String()))
			}).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.muted))
		})
	})
}

// Keep the scroll container and ordinary Markdown mounted across edits.
// Only rich documents need a new arrangement of diagrams and video cards.
func (a *App) viewEditorPreview() {
	pal := a.pal
	key := "editor-markdown-" + a.selectedSiteID + "/" + a.activeArticleID + "/" + a.activeDraftID + "/" + strings.Join(a.editorAttachments, "/")
	loadImage := a.markdownAttachmentLoader(a.selectedSiteID, a.activeArticleID, a.activeDraftID)
	document := ui.NewMemo(func() *viewMarkdownDocument {
		a.editorState.Version()
		doc := a.parsedViewMarkdown(key, a.editorBuffer.String())
		return &doc
	})
	ui.ScrollView().TrackScroll(a.previewScroll).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas)).Children(func() {
		ui.Column().Style(s.Padding(8), s.Gap(14), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Show(func() bool { return strings.TrimSpace(document.Get().source) == "" }, func() {
				emptyState(emptyStateProps{Icon: lucide.Eye(), Title: a.t("editor.previewEmptyTitle"), Description: a.t("editor.previewEmptyDesc")})
			}, func() {
				ui.Show(func() bool { return document.Get().segments != nil }, func() {
					ui.DynamicOn(document.Get, func(doc *viewMarkdownDocument) { a.viewMarkdownWithFlowcharts(key, doc.source, loadImage, pal) })
				}, func() { renderMarkdown(a, key, func() string { return document.Get().plain }, loadImage) })
			})
		})
	})
}
