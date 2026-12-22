package nativeui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

func (a *App) viewSidebar() {
	pal := a.pal
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(220), style.Background(pal.sidebar)).Children(func() {
		// Full-height Column 1 integrated 44px top bar (macOS PlanetSidebarView.toolbar).
		a.viewSidebarHeader()
		ui.ScrollView().TrackScroll(a.sidebarScroll).Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Padding(4, 10, 4, 10), style.Gap(2)).Children(func() {
				// 0. Pinned top-level primary entry: Writing Desk (写作台).
				navIconColor := func(selected bool) style.Color {
					if selected {
						return pal.ink
					}
					return pal.secondary
				}
				sidebarNavRow("nav-overview", a.t("nav.overview"), a.mode == viewOverview, 0, func() {
					smartFeedIcon(lucide.LayoutGrid(), navIconColor(a.mode == viewOverview))
				}, pal).OnClick(a.action(func() {
					a.guardUnsaved(func() {
						a.mode = viewOverview
						a.editing = false
						a.clearStatus()
						a.Reload()
					})
				}))
				ui.Box().Style(style.Height(6))
				ui.Box().Style(style.Padding(0, 6, 0, 6), style.AlignSelf(style.Stretch)).Children(func() { hairlineH(pal) })
				ui.Box().Style(style.Height(6))
				// 1. Smart Feeds (阅读) — unified Lucide outline icons matching the nav rail and toolbars.
				ui.Text(a.t("nav.reading")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.muted), style.Padding(3, 8, 3, 8))
				sidebarNavRow("nav-today", a.t("nav.today"), a.mode == viewToday, a.totalTodayCount(), func() {
					smartFeedIcon(lucide.Sun(), navIconColor(a.mode == viewToday))
				}, pal).OnClick(a.action(func() {
					a.guardUnsaved(func() { a.openSubscriptionView(viewToday, "") })
				}))
				sidebarNavRow("nav-unread", a.t("nav.unread"), a.mode == viewUnread, a.totalUnreadCount(), func() {
					smartFeedIcon(lucide.CircleDot(), navIconColor(a.mode == viewUnread))
				}, pal).OnClick(a.action(func() {
					a.guardUnsaved(func() { a.openSubscriptionView(viewUnread, "") })
				}))
				sidebarNavRow("nav-starred", a.t("nav.starred"), a.mode == viewStarred, a.totalStarredCount(), func() {
					smartFeedIcon(lucide.Star(), navIconColor(a.mode == viewStarred))
				}, pal).OnClick(a.action(func() {
					a.guardUnsaved(func() { a.openSubscriptionView(viewStarred, "") })
				}))
				// 2. My Planets (我的站点) with contextual '+' to create a site.
				ui.Box().Style(style.Height(12))
				ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Padding(3, 4, 3, 8)).Children(func() {
					ui.Text(a.t("nav.mySites")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.muted))
					addSiteBtn := ui.ButtonBase().Key("sidebar-new-site").Label(a.t("nav.newSiteEllipsis")).
						Style(style.Width(20), style.Height(20), style.Radius(5), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
						Tooltip(a.t("dashboard.newSiteTooltip")).Style(rowHoverTransition)
					addSiteBtn.Style(interactiveBackground(pal), style.TextColor(pal.muted), style.Hover(style.TextColor(pal.ink)), style.Pressed(style.TextColor(pal.ink)), style.FocusVisible(style.TextColor(pal.ink)))
					addSiteBtn.Children(func() {
						ui.Icon(lucide.Plus()).Style(style.Width(12.5), style.Height(12.5))
					})
					addSiteBtn.OnClick(a.action(func() {
						a.newSiteName = ""
						a.newSiteAbout = ""
						a.createSiteError = ""
						a.createSiteOpen = true
					}))
				})
				var activeSites, archivedSites []struct {
					idx  int
					site store.Site
				}
				for i, site := range a.orderedSites() {
					if site.Archived {
						archivedSites = append(archivedSites, struct {
							idx  int
							site store.Site
						}{i, site})
					} else {
						activeSites = append(activeSites, struct {
							idx  int
							site store.Site
						}{i, site})
					}
				}
				if len(activeSites) == 0 {
					ui.Text(a.t("nav.noSites")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted), style.Padding(4, 8, 4, 8))
				}
				for _, entry := range activeSites {
					idx, s := entry.idx, entry.site
					siteID, siteName := s.ID, a.fallbackTitle(s.Name)
					selected := a.mode == viewSite && a.selectedSiteID == siteID
					pubActive, pubQueued, _ := a.sitePublishStatus(siteID)
					statusLabel := ""
					if pubActive {
						statusLabel = a.t("publish.badge.publishing")
					} else if pubQueued {
						statusLabel = a.t("publish.badge.queued")
					}
					row := sidebarNavRowWithStatusElem("site-"+siteID, siteName, selected, 0, statusLabel, pubActive, func() {
						a.siteAvatar(s, idx, 24)
					}, pal).ContextMenu(a.sidebarSiteContextMenu(s))
					row.OnClick(a.action(func() {
						a.guardUnsaved(func() { a.selectSite(siteID) })
					}))
				}
				if len(archivedSites) > 0 {
					ui.Box().Style(style.Height(6))
					toggle := ui.ButtonBase().Key("toggle-archived-sites").Label(a.t("nav.archivedSites")).
						Style(style.AlignSelf(style.Stretch), style.Padding(4, 8, 4, 8), style.Radius(6), style.Cursor(style.CursorPointer))
					toggle.Style(style.Hover(style.Background(pal.hover)))
					toggle.Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(5)).Children(func() {
							chev := lucide.ChevronRight()
							if a.archivedExpanded {
								chev = lucide.ChevronDown()
							}
							ui.Icon(chev).Style(style.Width(12), style.Height(12), style.TextColor(pal.muted))
							ui.Text(a.tf("nav.archivedCount", len(archivedSites))).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.muted))
						})
					})
					toggle.OnClick(a.action(func() {
						a.archivedExpanded = !a.archivedExpanded
					}))
					if a.archivedExpanded {
						for _, entry := range archivedSites {
							idx, s := entry.idx, entry.site
							siteID, siteName := s.ID, a.fallbackTitle(s.Name)
							selected := a.mode == viewSite && a.selectedSiteID == siteID
							pubActive, pubQueued, _ := a.sitePublishStatus(siteID)
							statusLabel := ""
							if pubActive {
								statusLabel = a.t("publish.badge.publishing")
							} else if pubQueued {
								statusLabel = a.t("publish.badge.queued")
							}
							row := sidebarNavRowWithStatusElem("site-"+siteID, siteName, selected, 0, statusLabel, pubActive, func() {
								a.siteAvatar(s, idx, 24)
							}, pal).ContextMenu(a.sidebarSiteContextMenu(s))
							row.OnClick(a.action(func() {
								a.guardUnsaved(func() { a.selectSite(siteID) })
							}))
						}
					}
				}
				// 3. Following Planets (关注) with contextual '+' to follow a site.
				ui.Box().Style(style.Height(12))
				ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Padding(3, 4, 3, 8)).Children(func() {
					ui.Text(a.t("nav.following")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.muted))
					followBtn := ui.ButtonBase().Key("sidebar-follow-site").Label(a.t("nav.followSiteEllipsis")).
						Style(style.Width(20), style.Height(20), style.Radius(5), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
						Tooltip(a.t("dialog.follow.title")).Style(rowHoverTransition)
					followBtn.Style(interactiveBackground(pal), style.TextColor(pal.muted), style.Hover(style.TextColor(pal.ink)), style.Pressed(style.TextColor(pal.ink)), style.FocusVisible(style.TextColor(pal.ink)))
					followBtn.Children(func() {
						ui.Icon(lucide.Plus()).Style(style.Width(12.5), style.Height(12.5))
					})
					followBtn.OnClick(a.action(func() {
						a.followAddress = ""
						a.followErr = ""
						a.followModalOpen = true
					}))
				})
				if len(a.subscriptions) == 0 {
					ui.Text(a.t("nav.noFollowing")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted), style.Padding(4, 8, 4, 8))
				}
				for _, sub := range a.orderedSubscriptions() {
					s := sub
					subURL, title := s.URL, subscriptionTitle(s)
					unread := a.subscriptionStats().unreadByURL[subURL]
					selected := a.mode == viewSubscription && a.selectedSubURL == subURL
					row := sidebarNavRowElem("sub-"+subURL, title, selected, unread, func() {
						a.subAvatar(s, 24, pal)
					}, pal).ContextMenu(a.sidebarSubContextMenu(s))
					row.OnClick(a.action(func() {
						a.guardUnsaved(func() { a.openSubscriptionView(viewSubscription, subURL) })
					}))
				}
			})
		})
	})
}
