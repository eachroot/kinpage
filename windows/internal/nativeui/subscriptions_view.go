package nativeui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/feeds"
	"windows/internal/lucide"
	"windows/internal/store"
)

type subItemEntry struct {
	subURL    string
	subTitle  string
	item      feeds.Item
	effective string
}

func subscriptionTitle(s store.Subscription) string {
	if strings.TrimSpace(s.CustomTitle) != "" {
		return s.CustomTitle
	}
	if strings.TrimSpace(s.Feed.Title) != "" {
		return s.Feed.Title
	}
	return s.URL
}

func feedItemKey(item feeds.Item) string {
	if item.Key != "" {
		return item.Key
	}
	if item.ID != "" {
		return item.ID
	}
	if item.Link != "" {
		return item.Link
	}
	return item.Title
}

func subscriptionExcerptSource(item feeds.Item) string {
	if strings.TrimSpace(item.Content) != "" {
		return item.Content
	}
	return item.Description
}

func (a *App) subscriptionExcerpt(item feeds.Item) string {
	source := subscriptionExcerptSource(item)
	if summary, ok := a.subExcerpts[source]; ok {
		return summary
	}
	summary := excerptText(htmlToReadableMarkdown(source), 80)
	if a.subExcerpts == nil {
		a.subExcerpts = make(map[string]string)
	}
	a.subExcerpts[source] = summary
	return summary
}

func (a *App) totalTodayCount() int {
	return a.subscriptionStats().byDay[localDateKey(time.Now())]
}

func (a *App) totalUnreadCount() int {
	return a.subscriptionStats().unread
}

func (a *App) totalStarredCount() int {
	return a.subscriptionStats().starred
}

func (a *App) openSubscriptionView(mode viewMode, subURL string) {
	a.openSubscriptionItem(mode, subURL, "")
}

func (a *App) openSubscriptionItem(mode viewMode, subURL, itemKey string) {
	a.mode = mode
	a.editing = false
	a.activeDraftID, a.activeArticleID = "", ""
	a.selectedSubURL = subURL
	a.selectedSubItemSubURL = ""
	a.selectedSubItemKey = ""
	a.subSearchQuery = ""
	a.listSearchOpen = false
	a.listFilter = listFilterAll
	a.starTypeFilter = -1
	a.subScroll = ui.NewScrollState()
	a.clearStatus()
	if itemKey != "" {
		a.selectSubItem(subURL, itemKey)
		return
	}
	items := a.visibleSubscriptionItems()
	if len(items) > 0 {
		a.selectSubItem(items[0].subURL, items[0].effective)
	}
}

func (a *App) visibleSubscriptionItems() []subItemEntry {
	return a.visibleSubscriptionList().items
}

func (a *App) visibleSubscriptionList() *subscriptionList {
	key := subscriptionListKey{mode: a.mode, filter: a.listFilter, starType: a.starTypeFilter, address: a.selectedSubURL, query: a.subSearchQuery}
	if a.mode == viewToday {
		key.day = localDateKey(time.Now())
	}
	if a.subList != nil && a.subList.key == key {
		return a.subList
	}
	query := strings.ToLower(strings.TrimSpace(key.query))
	dates := a.subscriptionStats().dates
	result := &subscriptionList{key: key}
	seen := make(map[subscriptionRowKey]int)
	for _, s := range a.subscriptions {
		if a.mode == viewSubscription && s.URL != a.selectedSubURL {
			continue
		}
		stitle := subscriptionTitle(s)
		for _, item := range s.Feed.Items {
			if a.mode == viewToday {
				date := dates[item.Published]
				if date.IsZero() || localDateKey(date) != key.day {
					continue
				}
			}
			if a.mode == viewUnread && item.Read {
				continue
			}
			if a.mode == viewStarred {
				if !item.Starred {
					continue
				}
				if a.starTypeFilter >= 0 && item.StarType != a.starTypeFilter {
					continue
				}
			}
			if a.listFilter == listFilterUnread && item.Read {
				continue
			}
			if a.listFilter == listFilterStarred {
				if !item.Starred {
					continue
				}
				if a.starTypeFilter >= 0 && item.StarType != a.starTypeFilter {
					continue
				}
			}
			if query != "" {
				hay := strings.ToLower(item.Title + " " + stitle)
				if !strings.Contains(hay, query) {
					continue
				}
			}
			if !item.Read {
				result.unread++
			}
			itemKey := feedItemKey(item)
			result.items = append(result.items, subItemEntry{
				subURL:    s.URL,
				subTitle:  stitle,
				item:      item,
				effective: itemKey,
			})
			rowKey := subscriptionRowKey{address: s.URL, item: itemKey}
			repeat := seen[rowKey]
			seen[rowKey] = repeat + 1
			rowKey.repeat = repeat
			result.rowKeys = append(result.rowKeys, rowKey)
		}
	}
	a.subList = result
	return result
}

func (a *App) currentSubItem() (*subItemEntry, bool) {
	for _, s := range a.subscriptions {
		if s.URL != a.selectedSubItemSubURL {
			continue
		}
		for _, item := range s.Feed.Items {
			k := feedItemKey(item)
			if k == a.selectedSubItemKey {
				e := subItemEntry{subURL: s.URL, subTitle: subscriptionTitle(s), item: item, effective: k}
				return &e, true
			}
		}
	}
	return nil, false
}

func (a *App) currentSubscription() *store.Subscription {
	for i := range a.subscriptions {
		if a.subscriptions[i].URL == a.selectedSubURL {
			return &a.subscriptions[i]
		}
	}
	return nil
}

func (a *App) selectSubItem(subURL, itemKey string) {
	a.selectedSubItemSubURL = subURL
	a.selectedSubItemKey = itemKey
	a.subReaderScroll.ScrollTo(0, 0)
	if cur, ok := a.currentSubItem(); ok && !cur.item.Read && a.backend != nil {
		_ = a.setSubscriptionRead(subURL, itemKey, true)
	}
}

func (a *App) viewSubscriptionWorkspace() {
	if a.postsCollapsed {
		a.viewSubscriptionReader()
		return
	}
	a.postsSize = bindValue(&a.postsPanelWidth, a.scheduleLayoutPrefsSave)
	ui.Split(a.postsSize,
		func() { a.viewSubscriptionItemsList() },
		func() { a.viewSubscriptionReader() },
	).Reset(276).Key("sub-split").Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch))
}

func (a *App) viewSubscriptionItemsList() {
	pal := a.pal
	heading := a.t("list.subDefaultHeading")
	var refreshError string
	switch a.mode {
	case viewToday:
		heading = a.t("nav.today")
	case viewUnread:
		heading = a.t("nav.unread")
	case viewStarred:
		heading = a.t("nav.starred")
	case viewSubscription:
		if sub := a.currentSubscription(); sub != nil {
			heading = subscriptionTitle(*sub)
			refreshError = sub.LastError
		}
	}
	query := a.bindText(&a.subSearchQuery)
	results := ui.NewMemo(func() *subscriptionList { query.Get(); return a.visibleSubscriptionList() })
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(240), style.Background(pal.canvas)).Children(func() {
		// Full-height Column 2 integrated 44px header (macOS navigationTitle + navigationSubtitle + filter menu).
		ui.DynamicOn(results.Get, func(list *subscriptionList) {
			items, unreadCount := list.items, list.unread
			subtitle := a.tf("list.articleCount", len(items))
			if unreadCount > 0 {
				subtitle = a.tf("list.unreadTotalCount", unreadCount, len(items))
			}
			if a.listFilter != listFilterAll {
				subtitle += a.t("filter.suffix")
			}
			a.viewListPaneHeader(heading, subtitle, true)
		})
		if refreshError != "" {
			ui.Text(a.tf("status.refreshSubErr", refreshError)).
				Style(style.Padding(6, 12, 6, 12), style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
		if a.listSearchOpen {
			ui.Row().Style(style.Padding(8, 10, 4, 10), style.Gap(4), style.Align(style.Center), style.NoShrink(true), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					searchBar(query, a.t("list.searchSubPlaceholder"))
				})
				toolbarIconBtn("sub-filter-close", lucide.X(), a.t("list.closeFilter")).OnClick(a.action(func() {
					a.listSearchOpen = false
					a.subSearchQuery = ""
				}))
			})
		}
		ui.DynamicOn(results.Get, func(list *subscriptionList) {
			items := list.items
			if len(items) == 0 {
				ui.Box().Style(style.Padding(38, 8, 38, 8), style.AlignSelf(style.Stretch)).Children(func() {
					emptyState(emptyStateProps{
						Icon:        lucide.Inbox(),
						Title:       a.t("list.emptySubTitle"),
						Description: a.t("list.emptySubDesc"),
					})
				})
				return
			}
			ui.List(list.rowKeys, func(k subscriptionRowKey) subscriptionRowKey { return k }, func(_ subscriptionRowKey, rowInfo ui.ListRow) {
				i := rowInfo.Index()
				entry := items[i]
				var top, bottom float32
				if i == 0 {
					top = 6
				}
				if i == len(items)-1 {
					bottom = 6
				}
				ui.Column().Style(style.Padding(top, 8, bottom, 8), style.Gap(0), style.AlignSelf(style.Stretch)).Children(func() {
					subURL, key := entry.subURL, entry.effective
					title := a.fallbackTitle(entry.item.Title)
					selected := a.selectedSubItemSubURL == subURL && a.selectedSubItemKey == key
					sourceLabel := ""
					if a.mode != viewSubscription {
						sourceLabel = entry.subTitle
					}
					row := articleRow(articleRowProps{
						key:         "subitem-" + subURL + "-" + key,
						ariaLabel:   title,
						title:       title,
						summary:     a.subscriptionExcerpt(entry.item),
						dateText:    a.formatFeedDate(entry.item.Published),
						sourceLabel: sourceLabel,
						selected:    selected,
						starred:     entry.item.Starred,
						starType:    entry.item.StarType,
						unread:      !entry.item.Read,
						locale:      a.Locale(),
					}, pal).ContextMenu(a.subItemContextMenu(entry))
					row.OnClick(a.action(func() {
						a.selectSubItem(subURL, key)
					}))
					if !selected {
						ui.Box().Style(style.Padding(0, 12, 0, 24), style.AlignSelf(style.Stretch)).Children(func() { hairlineH(pal) })
					}
				})
			}).TrackScroll(a.subScroll).Style(style.Grow(1), style.MinHeight(0))
		})
	})
}

func (a *App) viewSubscriptionReader() {
	pal := a.pal
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pal.canvas)).Children(func() {
		a.viewDetailToolbar(nil)
		cur, ok := a.currentSubItem()
		if !ok {
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch), style.Background(pal.canvas), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				emptyState(emptyStateProps{
					Icon:        lucide.BookOpen(),
					Title:       a.t("reader.subEmptyTitle"),
					Description: a.t("reader.subEmptyDesc"),
				})
			})
			return
		}
		baseURL := a.subscriptionBaseURL(*cur)
		// Optional embedded WebView original webpage mode (matching macOS Planet).
		if a.subShowWebView && a.newWebView != nil && strings.TrimSpace(cur.item.Link) != "" {
			if a.subWebView == nil {
				if wv, err := a.newWebView(); err == nil && wv != nil {
					a.subWebView = wv
				} else {
					a.subShowWebView = false
				}
			}
			if a.subWebView != nil {
				targetURL := strings.TrimSpace(cur.item.Link)
				if a.subWebViewURL != targetURL {
					a.subWebViewURL = targetURL
					_ = a.subWebView.LoadURL(targetURL)
				}
				ui.Box().Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch), style.Background(pal.canvas)).Children(func() {
					if a.subWebView.Native() != nil {
						ui.WebView(a.subWebView.Native()).Style(style.Width(style.Fill), style.Height(style.Fill))
					} else {
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							ui.Text(a.tf("reader.webPreviewPrefix", targetURL)).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.muted))
						})
					}
				})
				return
			}
		}
		mdBody := a.subscriptionReaderContent(*cur, baseURL)
		colW := a.detailColumnWidth(740)
		ui.ScrollView().TrackScroll(a.subReaderScroll).Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch), style.Background(pal.canvas)).Children(func() {
			ui.Column().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Padding(28, 36, 28, 36)).Children(func() {
				ui.Column().Style(style.Width(colW), style.Gap(12)).Children(func() {
					ui.Text(a.fallbackTitle(cur.item.Title)).Style(style.Font(macPlanetFont), style.FontSize(28), style.FontWeight(600), style.LetterSpacing(-0.015), style.TextColor(pal.ink))
					meta := cur.subTitle
					if cur.item.Published != "" {
						meta += "   ·   " + cur.item.Published
					}
					ui.Text(meta).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.TextColor(pal.muted))
					if cur.item.Link != "" {
						ui.Text(cur.item.Link).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.muted))
					}
					hairlineH(pal)
					if strings.TrimSpace(mdBody) == "" {
						emptyState(emptyStateProps{
							Icon:  lucide.FileText(),
							Title: a.t("reader.subNoContent"),
						})
					} else {
						a.viewMarkdownWithFlowcharts("sub-md-"+cur.subURL+"\x00"+cur.effective, mdBody, a.markdownImageLoader(baseURL, nil), pal)
					}
				})
			})
		})
	})
}

func (a *App) viewFollowModal() {
	pal := a.pal
	pending := a.subscriptionTaskIs(followTask)
	primary := a.t("dialog.follow.primary")
	if pending {
		primary = ""
	}
	a.macSheet(&a.followModalOpen, macSheetProps{
		Title:        a.t("dialog.follow.title"),
		Width:        440,
		PrimaryText:  primary,
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(a.t("dialog.follow.hint")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		a.bindText(&a.followAddress).initialInput().Placeholder(a.t("dialog.follow.placeholder")).OnSubmit(a.action(func() {
			a.submitFollow()
		})).Key("follow-addr").Label(a.t("dialog.follow.label")).Style(style.AlignSelf(style.Stretch)).Disabled(pending)
		if pending {
			ui.Text(a.t("dialog.subFetching")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		} else if a.followErr != "" {
			ui.Text(a.followErr).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		a.submitFollow()
	})
	if pending && !a.followModalOpen {
		a.cancelSubscriptionTask()
	}
}

func (a *App) submitFollow() {
	if !a.followModalOpen || a.subscriptionTaskIs(followTask) {
		return
	}
	addr := strings.TrimSpace(a.followAddress)
	if addr == "" {
		a.followErr = a.t("dialog.follow.addrRequired")
		return
	}
	backend := a.backend
	if a.startSubscriptionTask(followTask, func(ctx context.Context) func() {
		update, err := backend.FollowContext(ctx, addr)
		return func() {
			if err != nil {
				a.followErr = err.Error()
				return
			}
			a.followModalOpen = false
			a.reloadSubscriptions()
			sub := update.Subscription
			a.openSubscriptionView(viewSubscription, sub.URL)
			a.setStatus(a.tf("status.followed", subscriptionTitle(sub)))
			a.loadSubscriptionIcon(update.FinishIcon)
		}
	}) {
		a.followErr = ""
	} else {
		a.followErr = a.t("status.subscriptionBusy")
	}
}

func (a *App) viewEditSubscriptionModal() {
	pal := a.pal
	pending := a.subscriptionTaskIs(editSubscriptionTask)
	primary := a.t("dialog.editSub.primary")
	if pending {
		primary = ""
	}
	a.macSheet(&a.editSubOpen, macSheetProps{
		Form:         []string{primary, a.editSubErr},
		Title:        a.t("dialog.editSub.title"),
		Width:        460,
		PrimaryText:  primary,
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("dialog.editSub.addrField"), "", pal, func() {
				a.bindText(&a.editSubNewURL).input().Key("edit-sub-url").Label(a.t("dialog.editSub.addrField")).Style(style.AlignSelf(style.Stretch)).Disabled(pending)
			})
			macField(a.t("dialog.editSub.customTitleField"), "", pal, func() {
				a.bindText(&a.editSubTitle).input().Placeholder(a.t("dialog.editSub.customTitlePlaceholder")).Key("edit-sub-title").Label(a.t("dialog.editSub.customTitleField")).Style(style.AlignSelf(style.Stretch)).Disabled(pending)
			})
		})
		if pending {
			ui.Text(a.t("dialog.subFetching")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		} else if a.editSubErr != "" {
			ui.Text(a.editSubErr).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		a.submitSubscriptionEdit()
	})
	if pending && !a.editSubOpen {
		a.cancelSubscriptionTask()
	}
}

func (a *App) submitSubscriptionEdit() {
	if !a.editSubOpen || a.subscriptionTaskIs(editSubscriptionTask) {
		return
	}
	oldURL, newURL, title := a.editSubOldURL, strings.TrimSpace(a.editSubNewURL), strings.TrimSpace(a.editSubTitle)
	backend := a.backend
	if a.startSubscriptionTask(editSubscriptionTask, func(ctx context.Context) func() {
		update, err := backend.UpdateSubscriptionContext(ctx, oldURL, newURL, title)
		return func() {
			if err != nil {
				a.editSubErr = err.Error()
				return
			}
			a.editSubOpen = false
			a.reloadSubscriptions()
			sub := update.Subscription
			if sub.URL != oldURL && a.mode == viewSubscription && a.selectedSubURL == oldURL {
				a.openSubscriptionView(viewSubscription, sub.URL)
			}
			a.setStatus(a.tf("status.subUpdated", subscriptionTitle(sub)))
			a.loadSubscriptionIcon(update.FinishIcon)
		}
	}) {
		a.editSubErr = ""
	} else {
		a.editSubErr = a.t("status.subscriptionBusy")
	}
}

func (a *App) viewUnfollowDialog() {
	a.macConfirmSheet(&a.unfollowOpen,
		a.t("dialog.unfollow.title"),
		a.tf("dialog.unfollow.message", a.fallbackTitle(a.unfollowTitle)),
		a.t("common.cancel"), a.t("dialog.unfollow.confirm"), true, a.pal, func() {
			if a.backend != nil && a.unfollowURL != "" {
				a.unfollowSubscription(a.unfollowURL)
			}
			a.unfollowURL = ""
			a.unfollowTitle = ""
		})
	if !a.unfollowOpen {
		a.unfollowURL = ""
		a.unfollowTitle = ""
	}
}

func (a *App) openGlobalSearch() {
	a.searchModalOpen = true
	a.searchErr = ""
}

func (a *App) runGlobalSearch() {
	q := strings.TrimSpace(a.searchQuery)
	if q == "" {
		a.searchResults = nil
		a.searchErr = ""
		return
	}
	res, err := a.backend.SearchArticles(q)
	if err != nil {
		a.searchErr = err.Error()
		a.searchResults = nil
		return
	}
	a.searchErr = ""
	a.searchResults = res
}

func (a *App) viewGlobalSearchModal() {
	pal := a.pal
	a.macSheet(&a.searchModalOpen, macSheetProps{
		Title:        a.t("dialog.search.title"),
		Width:        560,
		CancelText:   a.t("common.close"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
			a.bindText(&a.searchQuery).initialInput().Placeholder(a.t("dialog.search.placeholder")).OnSubmit(a.action(func() {
				a.runGlobalSearch()
			})).Key("global-search-input").Label(a.t("dialog.search.label")).Style(style.Grow(1))
			macPrimaryButtonSmall("global-search-go", a.t("common.search"), pal).OnClick(a.action(func() {
				a.runGlobalSearch()
			}))
		})
		if a.searchErr != "" {
			ui.Text(a.searchErr).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
		a.scrollView(scrollKey{panel: "search"}).Style(style.Height(300), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(4)).Children(func() {
				if len(a.searchResults) == 0 {
					ui.Text(a.t("dialog.search.hint")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				}
				for i, r := range a.searchResults {
					res := r
					label := fmt.Sprintf("%s  ·  %s", a.fallbackTitle(res.Title), a.fallbackTitle(res.SourceName))
					interactiveRow(fmt.Sprintf("search-res-%d", i), label, pal.subtle, pal.hover, pal.active).
						Style(style.Radius(6), style.Padding(8, 10, 8, 10)).
						Children(func() {
							ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
								ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.ink), style.MaxLines(1), style.Ellipsis("…"))
								if strings.TrimSpace(res.Snippet) != "" {
									ui.Text(res.Snippet).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.muted), style.MaxLines(2), style.Ellipsis("…"))
								}
							})
						}).OnClick(a.action(func() {
						a.searchModalOpen = false
						a.jumpToSearchResult(res)
					}))
				}
			})
		})
	})
}

func (a *App) openRelatedArticles(siteID, articleID, subURL, itemKey, title string) {
	a.relatedTitle = title
	a.relatedErr = ""
	a.relatedResults = nil
	a.relatedModalOpen = true
	if a.backend == nil {
		return
	}
	res, err := a.backend.RelatedArticles(siteID, articleID, subURL, itemKey)
	if err != nil {
		a.relatedErr = err.Error()
		return
	}
	a.relatedResults = res
}

func (a *App) viewRelatedArticlesModal() {
	pal := a.pal
	a.macSheet(&a.relatedModalOpen, macSheetProps{
		Title:        a.t("dialog.related.title"),
		Width:        500,
		CancelText:   a.t("common.close"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if a.relatedTitle != "" {
			ui.Text(a.tf("dialog.related.prompt", a.relatedTitle)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		}
		if a.relatedErr != "" {
			ui.Text(a.relatedErr).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
		a.scrollView(scrollKey{panel: "related"}).Style(style.Height(260), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(4)).Children(func() {
				if len(a.relatedResults) == 0 && a.relatedErr == "" {
					ui.Text(a.t("dialog.related.empty")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				}
				for i, r := range a.relatedResults {
					res := r
					label := fmt.Sprintf("%s  ·  %s", a.fallbackTitle(res.Title), a.fallbackTitle(res.SourceName))
					interactiveRow(fmt.Sprintf("related-res-%d", i), label, pal.subtle, pal.hover, pal.active).
						Style(style.Radius(6), style.Padding(8, 10, 8, 10)).
						Children(func() {
							ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.ink), style.MaxLines(1), style.Ellipsis("…"))
						}).OnClick(a.action(func() {
						a.relatedModalOpen = false
						a.jumpToSearchResult(res)
					}))
				}
			})
		})
	})
}

func (a *App) jumpToSearchResult(res store.SearchResult) {
	if res.SiteID != "" && res.ArticleID != "" {
		a.guardUnsaved(func() { a.openArticleForRead(res.SiteID, res.ArticleID) })
		return
	}
	if res.SubscriptionURL != "" && res.ItemKey != "" {
		a.guardUnsaved(func() {
			a.openSubscriptionItem(viewSubscription, res.SubscriptionURL, res.ItemKey)
		})
	}
}

// subscriptionBaseURL computes the best HTTP(S) base URL for resolving relative
// image/link references in a subscription item, supporting both normal web feeds
// and Planet/IPFS/ENS subscriptions (via local Kubo gateway or public gateway).
func (a *App) subscriptionBaseURL(cur subItemEntry) string {
	if cid := strings.TrimSpace(cur.item.ContentCID); cid != "" {
		gw := a.publicGatewayBaseURL()
		if a.ipfsModal.status.Running && strings.TrimSpace(a.ipfsModal.status.Gateway) != "" {
			gw = strings.TrimRight(strings.TrimSpace(a.ipfsModal.status.Gateway), "/")
		}
		parts := []string{gw, "ipfs", cid}
		if p := strings.Trim(strings.TrimSpace(cur.item.ContentPath), "/"); p != "" {
			parts = append(parts, p)
		}
		if id := strings.Trim(strings.TrimSpace(cur.item.ArticleID), "/"); id != "" {
			parts = append(parts, id)
		}
		return strings.Join(parts, "/") + "/"
	}
	if link := strings.TrimSpace(cur.item.Link); strings.HasPrefix(strings.ToLower(link), "http://") || strings.HasPrefix(strings.ToLower(link), "https://") {
		return link
	}
	if sub := strings.TrimSpace(cur.subURL); strings.HasPrefix(strings.ToLower(sub), "http://") || strings.HasPrefix(strings.ToLower(sub), "https://") {
		return sub
	}
	return strings.TrimSpace(cur.item.Link)
}
