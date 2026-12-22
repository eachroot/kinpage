package nativeui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

// The split handles keep their mounting and pointer capture as the
// content rail follows their changing widths.
func (a *App) detailColumnWidth(maxW float32) func() float32 {
	size := ui.Current().Size()
	pad := float32(72)
	if a.readerOutlineOpen && a.mode == viewSite && !a.editing {
		pad = readerOutlineWidth + 80
	}
	return func() float32 {
		width := size.Get().Width
		if width <= 0 {
			return maxW
		}
		available := width - pad
		if !a.sidebarCollapsed && a.sidebarSize != nil {
			sidebar := a.sidebarSize.Get()
			if sidebar < 220 {
				sidebar = 228
			}
			available -= sidebar
		}
		if !a.postsCollapsed && a.postsSize != nil {
			posts := a.postsSize.Get()
			if posts < 240 {
				posts = 280
			}
			available -= posts
		}
		return max(360, min(maxW, available))
	}
}

func (a *App) viewDetailPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.canvas)).Children(func() {
		var fields *editorFields
		if a.editing {
			fields = &editorFields{title: a.bindText(&a.editorTitle), slug: a.bindText(&a.editorSlug)}
		}
		a.livePane(func() { a.viewDetailToolbar(fields) })
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.AlignSelf(s.Stretch)).Children(func() {
			if a.editing {
				a.viewEditor(fields)
			} else {
				a.viewArticleReader()
			}
		})
	})
}

type readerDocument struct {
	content  string
	headings []readerHeading
	sections []readerSection
	todos    []store.TodoItem
}

func (a *App) parsedReaderDocument(content string) *readerDocument {
	if a.readerDocument == nil || a.readerDocument.content != content {
		headings, sections := extractMarkdownOutline(content)
		a.readerDocument = &readerDocument{content: content, headings: headings, sections: sections, todos: store.ParseMarkdownTodos(content)}
	}
	return a.readerDocument
}

func (a *App) viewArticleReader() {
	c := ui.Current()
	pal := a.pal
	art := a.currentArticle()
	if art == nil {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			emptyState(emptyStateProps{
				Icon:        lucide.BookOpen(),
				Title:       a.t("reader.emptyTitle"),
				Description: a.t("reader.emptyDesc"),
				Action: func() {
					if site := a.currentSite(); site != nil {
						macPrimaryButton("empty-compose", a.t("reader.writeNewPost"), pal).OnClick(a.action(func() {
							a.startNewDraft(site.ID)
						}))
					}
				},
			})
		})
		return
	}
	doc := a.parsedReaderDocument(art.Content)
	headings, sections := doc.headings, doc.sections
	a.readerHeadingAnchors = make([]ui.Element, len(headings))
	colW := a.detailColumnWidth(740)
	articleAlign := s.Center
	padRight := float32(36)
	if a.readerOutlineOpen {
		articleAlign = s.Start
		padRight = readerOutlineWidth + 44
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas)).Children(func() {
		ui.ScrollView().TrackScroll(a.readerScroll).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas)).Children(func() {
			a.readerContent = ui.Column().Style(s.AlignSelf(s.Stretch), s.Align(articleAlign), s.Padding(28, padRight, 28, 36))
			a.readerContent.Children(func() {
				articleCol := ui.Column().Key("reader-article-column").Style(s.Width(colW), s.Gap(12))
				if !ui.Untrack(c.Preferences).ReduceMotion {
					articleCol.Style(readerArticleTransition)
				}
				articleCol.Children(func() {
					ui.Text(a.fallbackTitle(art.Title)).Style(s.Font(macPlanetFont), s.FontSize(28), s.FontWeight(600), s.LetterSpacing(-0.015), s.TextColor(pal.ink))
					var meta []string
					if site := a.currentSite(); site != nil {
						meta = append(meta, a.fallbackTitle(site.Name))
					}
					if !art.Modified.IsZero() {
						meta = append(meta, a.formatReaderDate(art.Modified))
					}
					if art.Pinned != nil {
						meta = append(meta, a.t("reader.pinnedBadge"))
					}
					if art.Slug != "" {
						meta = append(meta, "/"+art.Slug)
					}
					if len(art.Tags) > 0 {
						meta = append(meta, a.tf("reader.tagCount", len(art.Tags)))
					}
					if len(meta) > 0 {
						ui.Text(strings.Join(meta, "   ·   ")).Style(s.Font(macPlanetFont), s.FontSize(12.5), s.TextColor(pal.muted))
					}
					hairlineH(pal)
					if todos := doc.todos; len(todos) > 0 {
						doneCount := 0
						for _, td := range todos {
							if td.Checked {
								doneCount++
							}
						}
						macInsetCard(pal, func() {
							ui.Text(a.tf("reader.todosHeading", doneCount, len(todos))).
								Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(600), s.TextColor(pal.muted))
							for _, td := range todos {
								item := td
								checked := item.Checked
								ui.Checkbox(bindValue(&checked, a.action(func() {
									if a.backend != nil {
										if updated, err := a.backend.ToggleArticleTodo(art.SiteID, art.ID, item.LineIndex); err != nil {
											a.setError(a.tf("status.todoToggleErr", err.Error()))
										} else {
											for i := range a.articles {
												if a.articles[i].ID == updated.ID && a.articles[i].SiteID == updated.SiteID {
													a.articles[i] = updated
													break
												}
											}
											a.reloadDashboard()
										}
									}
								})), item.Text).Key(fmt.Sprintf("todo-%s-%d", art.ID, item.LineIndex))
							}
						})
					}
					key := fmt.Sprintf("article-markdown-%s-%s-%d", art.SiteID, art.ID, art.Modified.UnixNano())
					loadImage := a.markdownAttachmentLoader(art.SiteID, art.ID, "")
					if len(headings) == 0 {
						a.viewMarkdownWithFlowcharts(key, art.Content, loadImage, pal)
					} else {
						ui.Column().Style(s.AlignSelf(s.Stretch), s.Gap(0)).Children(func() {
							for i, sec := range sections {
								if sec.HeadingIndex >= 0 {
									hIdx := sec.HeadingIndex
									a.readerHeadingAnchors[hIdx] = ui.Box().Key(fmt.Sprintf("reader-heading-anchor-%s-%d", art.ID, hIdx)).Style(s.Width(1), s.Height(0), s.Margin(0, 0, -headingLeading(headings[hIdx].Level), 0))
								}
								a.viewMarkdownWithFlowcharts(fmt.Sprintf("%s-sec-%d", key, i), sec.Content, loadImage, pal)
							}
						})
					}
				})
			})
		})
		// Top-right 3-button cluster vertically aligned with the 28px article title.
		ui.Box().Style(s.Position(s.Absolute), s.Top(29), s.Right(20), s.ZIndex(12)).Children(func() {
			a.viewReaderSideButtons(pal)
		})
		// Floating outline card fixed below the 3-button cluster.
		if a.readerOutlineOpen {
			outlineWrap := ui.Box().Key("reader-outline-float").Style(s.Position(s.Absolute), s.Top(70), s.Right(20), s.ZIndex(11))
			if !ui.Untrack(c.Preferences).ReduceMotion {
				outlineWrap.Style(readerOutlineCardTransition)
			}
			outlineWrap.Children(func() {
				a.viewReaderOutlinePanel(art, headings, pal)
			})
		}
	})
}
