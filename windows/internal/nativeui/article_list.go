package nativeui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

func (a *App) viewSiteWorkspace() {
	if a.postsCollapsed {
		a.viewDetailPane()
		return
	}
	a.postsSize = bindValue(&a.postsPanelWidth, a.scheduleLayoutPrefsSave)
	ui.Split(a.postsSize,
		func() { a.livePane(a.viewPostsPanel) },
		func() { a.viewDetailPane() },
	).Reset(276).Key("site-split").Style(s.Grow(1), s.MinHeight(0), s.AlignSelf(s.Stretch))
}

func (a *App) matchesSiteFilter(art store.Article) bool {
	switch a.listFilter {
	case listFilterPages:
		return art.ArticleType == 1
	case listFilterNav:
		return art.IsIncludedInNavigation
	case listFilterPinned:
		return art.Pinned != nil
	case listFilterStarred:
		if !art.Starred {
			return false
		}
		if a.starTypeFilter >= 0 {
			return art.StarType == a.starTypeFilter
		}
		return true
	default:
		return true
	}
}

func (a *App) viewPostsPanel() {
	pal := a.pal
	site := a.currentSite()
	if site == nil {
		return
	}
	siteID := site.ID
	filter := a.bindText(&a.postSearchQuery)
	type matches struct {
		drafts   []store.Draft
		articles []store.Article
	}
	results := ui.NewMemo(func() *matches {
		query := strings.ToLower(strings.TrimSpace(filter.Get()))
		var filteredDrafts []store.Draft
		if a.listFilter == listFilterAll {
			for _, d := range a.drafts {
				title := a.fallbackTitle(d.Title)
				if query != "" && !strings.Contains(strings.ToLower(title), query) {
					continue
				}
				filteredDrafts = append(filteredDrafts, d)
			}
		}
		var filteredArticles []store.Article
		for _, art := range a.articles {
			if !a.matchesSiteFilter(art) {
				continue
			}
			title := a.fallbackTitle(art.Title)
			if query != "" && !strings.Contains(strings.ToLower(title), query) {
				continue
			}
			filteredArticles = append(filteredArticles, art)
		}
		return &matches{filteredDrafts, filteredArticles}
	})
	type articleWithState struct {
		art   store.Article
		state articlePublishState
	}
	renderArticleItem := func(entry articleWithState) {
		item := entry.art
		artID := item.ID
		title := a.fallbackTitle(item.Title)
		selected := !a.editing && a.selectedReadID == artID
		navWeight := 0
		if item.IsIncludedInNavigation {
			navWeight = item.NavigationWeight
			if navWeight <= 0 {
				navWeight = 1
			}
		}
		row := articleRow(articleRowProps{
			key:         "article-" + artID,
			ariaLabel:   title,
			title:       title,
			summary:     excerptText(item.Content, 80),
			dateText:    a.formatRelativeDate(item.Modified),
			selected:    selected,
			starred:     item.Starred,
			starType:    item.StarType,
			pinned:      item.Pinned != nil,
			isPage:      item.ArticleType == 1,
			navWeight:   navWeight,
			attachments: len(item.Attachments),
			statusBadge: entry.state.label,
			statusTone:  entry.state.tone,
			locale:      a.Locale(),
		}, pal).ContextMenu(a.articleContextMenu(item))
		row.OnClick(a.action(func() {
			a.guardUnsaved(func() { a.openArticleForRead(siteID, artID) })
		}))
		if !selected {
			ui.Box().Style(s.Padding(0, 12, 0, 24), s.AlignSelf(s.Stretch)).Children(func() { hairlineH(pal) })
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(240), s.Background(pal.canvas)).Children(func() {
		// Full-height Column 2 integrated 44px header (macOS navigationTitle + navigationSubtitle + filter menu).
		ui.DynamicOn(results.Get, func(rows *matches) {
			subtitle := a.tf("list.articleCount", len(rows.drafts)+len(rows.articles))
			if a.listFilter != listFilterAll {
				subtitle += a.t("filter.suffix")
			}
			a.viewListPaneHeader(a.fallbackTitle(site.Name), subtitle, false)
		})
		// Inline list filter bar: hidden by default, toggled via Ctrl+F or filter menu.
		if a.listSearchOpen {
			ui.Row().Style(s.Padding(8, 10, 4, 10), s.Gap(4), s.Align(s.Center), s.NoShrink(true), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					searchInput(filter, a.t("list.searchSitePlaceholder"), filter.first)
				})
				toolbarIconBtn("posts-filter-close", lucide.X(), a.t("list.closeFilter")).OnClick(a.action(func() {
					a.listSearchOpen = false
					a.postSearchQuery = ""
				}))
			})
		}
		ui.DynamicOn(results.Get, func(rows *matches) {
			filteredDrafts, filteredArticles := rows.drafts, rows.articles
			totalVisible := len(filteredDrafts) + len(filteredArticles)
			var pendingArticles, publishedArticles []articleWithState
			for _, art := range filteredArticles {
				st := a.articlePublishStateFor(*site, art)
				if st.published {
					publishedArticles = append(publishedArticles, articleWithState{art: art, state: st})
				} else {
					pendingArticles = append(pendingArticles, articleWithState{art: art, state: st})
				}
			}
			ui.ScrollView().TrackScroll(a.postsListScroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Padding(6, 8, 6, 8), s.Gap(0)).Children(func() {
					if len(filteredDrafts) > 0 {
						ui.Text(a.tf("list.draftsHeading", len(filteredDrafts))).
							Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(600), s.TextColor(pal.muted), s.Padding(2, 10, 4, 24))
						for _, d := range filteredDrafts {
							draft := d
							title := a.fallbackTitle(draft.Title)
							selected := a.editing && a.activeDraftID == draft.ID
							row := articleRow(articleRowProps{
								key:         "draft-" + draft.ID,
								ariaLabel:   "✎ " + title,
								title:       title,
								summary:     excerptText(draft.Content, 80),
								dateText:    a.formatRelativeDate(draft.Modified),
								selected:    selected,
								isDraft:     true,
								attachments: len(draft.Attachments),
								locale:      a.Locale(),
							}, pal).ContextMenu(a.draftContextMenu(draft))
							row.OnClick(a.action(func() {
								a.guardUnsaved(func() { a.openDraft(draft) })
							}))
							if !selected {
								ui.Box().Style(s.Padding(0, 12, 0, 24), s.AlignSelf(s.Stretch)).Children(func() { hairlineH(pal) })
							}
						}
					}
					if len(pendingArticles) > 0 {
						topPad := float32(2)
						if len(filteredDrafts) > 0 {
							topPad = 10
						}
						ui.Text(a.tf("list.pendingHeading", len(pendingArticles))).
							Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(600), s.TextColor(pal.muted), s.Padding(topPad, 10, 4, 24))
						for _, entry := range pendingArticles {
							renderArticleItem(entry)
						}
					}
					if len(publishedArticles) > 0 && (len(filteredDrafts) > 0 || len(pendingArticles) > 0) {
						ui.Text(a.t("list.publishedHeading")).
							Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(600), s.TextColor(pal.muted), s.Padding(10, 10, 4, 24))
					}
					if totalVisible == 0 {
						ui.Box().Style(s.Padding(32, 0, 32, 0), s.AlignSelf(s.Stretch)).Children(func() {
							emptyState(emptyStateProps{
								Icon:        lucide.FileText(),
								Title:       a.t("list.emptyPostsTitle"),
								Description: a.t("list.emptyPostsDesc"),
							})
						})
					}
					for _, entry := range publishedArticles {
						renderArticleItem(entry)
					}
				})
			})
		})
	})
}
