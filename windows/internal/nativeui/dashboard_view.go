package nativeui

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/feeds"
	"windows/internal/lucide"
	"windows/internal/store"
)

const (
	activityModeDaily     = 0
	activityModeWeekly    = 1
	activityModeMonthly   = 2
	dashboardFilterDrafts = "__drafts__"
)

var featuredPlanetAddresses = []string{
	"planetable.eth",
	"vitalik.eth",
}

func (a *App) followFeaturedPlanets() {
	backend := a.backend
	if a.startSubscriptionTask(followFeaturedTask, func(ctx context.Context) func() {
		followed := 0
		var lastErr error
		var icons []feeds.IconLoader
		for _, addr := range featuredPlanetAddresses {
			if ctx.Err() != nil {
				break
			}
			if update, err := backend.FollowContext(ctx, addr); err != nil {
				lastErr = err
			} else {
				followed++
				icons = append(icons, update.FinishIcon)
			}
		}
		return func() {
			a.reloadSubscriptions()
			for _, load := range icons {
				a.loadSubscriptionIcon(load)
			}
			if followed > 0 {
				a.setStatus(a.tf("status.followedFeatured", followed))
			} else if lastErr != nil {
				a.setError(a.tf("status.followFeaturedErr", lastErr.Error()))
			}
		}
	}) {
		a.setInfoStatus(a.t("status.followingFeatured"))
	}
}

func (a *App) handleDashboardCompose() {
	switch len(a.sites) {
	case 0:
		a.createSiteOpen = true
	case 1:
		a.startNewDraft(a.sites[0].ID)
	default:
		a.composePickerOpen = true
	}
}

// Track the splitter while dragging, without remounting the rest of the window.
func (a *App) dashboardInnerWidth() func() float32 {
	winW := ui.Current().Size().Peek().Width
	return func() float32 {
		if winW <= 0 {
			return 1000
		}
		var sideW float32
		if !a.sidebarCollapsed {
			sideW = a.sidebarWidth
			if a.sidebarSize != nil {
				sideW = a.sidebarSize.Get()
			}
			if sideW < 220 {
				sideW = 228
			}
		}
		// Account for the navigation rail and 36px horizontal padding on each side.
		return max(420, min(1120, winW-navRailWidth-sideW-72))
	}
}

func dashboardCardColumns(containerW float32) int {
	if containerW < 680 {
		return 2
	}
	return 3
}

func formatMastheadDate(t time.Time) string {
	weekdays := [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
	return fmt.Sprintf("%d月%d日 · %s", int(t.Month()), t.Day(), weekdays[t.Weekday()])
}

func formatWordCount(n int) string {
	if n <= 0 {
		return "暂无正文"
	}
	if n >= 1000 {
		return fmt.Sprintf("%d,%03d 字", n/1000, n%1000)
	}
	return fmt.Sprintf("%d 字", n)
}

func letterpressSurfaceColors(pal macPalette) (hoverBg, hoverBorder, topHighlight style.Color) {
	if pal.dark {
		return style.Hex("#282a30"), style.RGBA(255, 255, 255, 0.13), style.RGBA(255, 255, 255, 0.065)
	}
	return style.Hex("#fafbfd"), style.RGBA(15, 23, 42, 0.13), style.RGBA(255, 255, 255, 0.94)
}

// viewDashboardToolbar renders a single unified top toolbar seamless with
// pal.prefsCanvas, preserving window drag + caption button insets while hosting
// Search, Quick Post, and the sole primary "写文章" CTA.
func (a *App) viewDashboardToolbar() {
	pal := a.pal
	h := a.topBarHeight()
	rightPad := a.topBarRightPad()
	leftPad := float32(16)
	if a.sidebarCollapsed {
		leftPad = a.topBarLeftPad()
	}
	ui.Column().Style(style.AlignSelf(style.Stretch), style.Background(pal.prefsCanvas)).Children(func() {
		ui.Row().Style(style.Height(h), style.Padding(0, rightPad, 0, leftPad), style.Align(style.Center), style.Justify(style.SpaceBetween), style.AlignSelf(style.Stretch)).DragWindow().Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true)).Children(func() {
				if a.sidebarCollapsed {
					toolbarIconBtn("tb-expand-sidebar", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).OnClick(a.action(func() {
						a.sidebarCollapsed = false
					}))
				}
			})
			ui.Row().Style(style.Grow(1), style.MinWidth(12), style.Height(h), style.Align(style.Center), style.Justify(style.Center), style.Padding(0, 8, 0, 8)).DragWindow().Children(func() {
				a.viewPublishStatusPill()
			})
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.NoShrink(true)).Children(func() {
				a.viewPublishHistoryButton("dash-tb-publish-tasks")
				toolbarIconBtn("dash-tb-search", lucide.Search(), a.t("toolbar.searchPosts")).OnClick(a.action(func() {
					a.openGlobalSearch()
				}))
				if len(a.sites) > 0 {
					macSecondaryButton("dash-hero-quick", a.t("toolbar.quickPost"), pal).OnClick(a.action(func() {
						a.openQuickPost()
					}))
				}
				composeLabel := a.t("toolbar.writePost")
				btn := ui.ButtonBase().Key("dash-hero-compose").Label(composeLabel).
					Style(style.Height(28), style.Padding(0, 14, 0, 14), style.Radius(6), style.Background(pal.prefsInk), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer))
				btn.Style(style.Hover(style.Background(pal.prefsInk.Alpha(0.86))))
				btn.Children(func() {
					ui.Text(composeLabel).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(500), style.TextColor(pal.prefsCanvas), style.NoWrap(true))
				})
				btn.OnClick(a.action(func() {
					a.handleDashboardCompose()
				}))
			})
		})
		ui.Box().Style(style.Height(0.5), style.AlignSelf(style.Stretch), style.Background(pal.prefsCardBorder))
	})
}

func (a *App) viewDashboard() {
	pal := a.pal
	width := a.dashboardInnerWidth()
	ui.ScrollView().TrackScroll(a.dashboardScroll).Style(style.Grow(1), style.MinHeight(0), style.Background(pal.prefsCanvas)).Children(func() {
		ui.Column().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Padding(28, 36, 28, 36)).Children(func() {
			ui.DynamicOn(width, func(containerW float32) {
				ui.Column().Style(style.Width(containerW), style.Gap(24)).Children(func() {
					if a.dashboard.SiteCount == 0 {
						ui.Column().Key("dash-onboarding-card").Style(style.AlignSelf(style.Stretch), style.Padding(40), style.Radius(12), style.Background(pal.prefsCard), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: pal.prefsCardShadow})).Style(onboardingIntroTransition).Children(func() {
							emptyState(emptyStateProps{
								Icon:        lucide.Globe(),
								Title:       a.t("dashboard.emptyTitle"),
								Description: a.t("dashboard.emptyDesc"),
								Action: func() {
									ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
										macPrimaryButton("dash-create-first", a.t("dashboard.createFirstSite"), pal).OnClick(a.action(func() {
											a.createSiteOpen = true
										}))
										if len(a.subscriptions) == 0 {
											macSecondaryButton("dash-follow-featured", a.t("dashboard.followFeatured"), pal).OnClick(a.action(func() {
												a.followFeaturedPlanets()
											}))
										}
									})
								},
							})
						})
						return
					}
					// 1. Borderless Daily Calendar (16 hidden style×position combinations) + original draggable badges & mini-heatmap.
					if a.pluginEnabledByID(writingCalendarPluginID) {
						a.viewDashboardCalendar(containerW)
					} else {
						a.viewCalendarStatsRow(time.Now(), a.writingActivityCounts(), containerW, func() bool { return false }, false)
					}
					// 2. Site Filter Shelf + 3:2 Letterpress Magazine Cards (drafts appear first naturally).
					a.viewDashboardArticles(containerW)
				})
			})
		})
	})
}

func (a *App) writingActivityCounts() map[string]int {
	counts := make(map[string]int, len(a.activity))
	for _, item := range a.activity {
		counts[item.Date] = item.Articles + item.Drafts
	}
	return counts
}

var onboardingIntroTransition = style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 340 * time.Millisecond}}), style.Enter(style.Translate(0, 12), style.Opacity(0), style.Scale(0.985)))

func (a *App) viewMastheadUtilityRail(badgesVisible bool) {
	pal := a.pal
	now := time.Now()
	rail := ui.Column().Key("dash-masthead-rail").Style(style.Align(style.End), style.Justify(style.Center), style.Gap(10), style.Height(80), style.NoShrink(true))
	railHovered := highlighted(rail)
	rail.Children(func() {
		// Top row: Shuffle layout + optional hide badges + Trophy button (Achievement Wall) on one clean baseline.
		ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
			if a.pluginEnabledByID(writingCalendarPluginID) {
				a.viewCalendarShuffleButton(now, railHovered)
			}
			if badgesVisible {
				hideBtn := ui.ButtonBase().Key("dash-badges-hide").
					Label(a.t("dashboard.badge.hide")).
					Style(style.Width(22), style.Height(22), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
					Tooltip(a.t("dashboard.badge.hideTooltip")).Style(motionMicroTransition)
				hideActive := highlighted(hideBtn)
				hideBtn.Style(interactiveBackground(pal))
				iconColor := func() style.Color {
					if railHovered() || hideActive() {
						return pal.prefsInk
					}
					return pal.prefsMuted.Alpha(0.55)
				}
				hideBtn.Children(func() {
					ui.Icon(lucide.EyeOff()).Style(style.Width(12.5), style.Height(12.5), style.TextColor(iconColor))
				})
				hideBtn.OnClick(a.action(func() {
					a.badgesHidden = true
				}))
			}
			badges := a.writingBadges()
			trophyTier, trophyTitleKey, hasAnyBadge := writingTrophyRank(badges)
			ui.Box().Key("dash-trophy-anchor").Children(func() {
				wallBtn := ui.ButtonBase().Key("dash-badges-wall").
					Ref(&a.badgeWallTrigger).
					Label(a.t("dashboard.badge.wallTitle")).
					Style(style.Width(28), style.Height(28), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
					Tooltip(a.t(trophyTitleKey) + " · " + a.t("dashboard.badge.wallTooltip")).Style(motionMicroTransition)
				trophyActive := highlighted(wallBtn)
				wallBtn.Style(interactiveBackground(pal))
				wallBtn.Children(func() {
					if bmp := trophyBitmapFor(trophyTier); bmp != nil {
						ui.Image(bmp).Grayscale(!hasAnyBadge).Style(style.Width(24), style.Height(24)).Style(style.When(!hasAnyBadge, style.Opacity(0.50)))
					} else {
						ui.Icon(lucide.Trophy()).Style(style.Width(13.5), style.Height(13.5), style.TextColor(pal.prefsMuted))
					}
				})
				wallBtn.OnClick(a.action(func() {
					a.openBadgeShowcase(-1)
				}))
				ui.Show(func() bool { return trophyActive() && !a.badgeWallOpen }, func() {
					a.viewTrophyHoverCard(badges, trophyTier, trophyTitleKey, hasAnyBadge)
				})
			})
		})
		// Directly below the Trophy: compact Day / Week / Month heatmap mode switcher.
		a.viewHeatmapModeSwitcher()
	})
}

var trophyHoverCardTransition = style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionOverlayDuration}, ExitDuration: motionMicroDuration}), style.Enter(style.Translate(6, 0), style.Opacity(0)), style.Exit(style.Translate(4, 0), style.Opacity(0)))

func (a *App) viewTrophyHoverCard(badges []store.WritingBadge, trophyTier, trophyTitleKey string, hasAnyBadge bool) {
	pal := a.pal
	unlocked := 0
	for _, b := range badges {
		if b.Unlocked {
			unlocked++
		}
	}
	progress := float32(0)
	if len(badges) > 0 {
		progress = float32(unlocked) / float32(len(badges))
	}
	ui.Column().Key("dash-trophy-hover-card").
		Style(style.Position(style.Absolute), style.Top(-6), style.Right(78), style.ZIndex(50), style.Width(206), style.Padding(10, 12, 10, 12), style.Gap(7), style.Radius(10), style.Background(pal.prefsCard), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: 0, Color: pal.prefsCardShadow})).Style(trophyHoverCardTransition).
		Children(func() {
			ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(7), style.MinWidth(0)).Children(func() {
					if bmp := trophyBitmapFor(trophyTier); bmp != nil {
						ui.Image(bmp).Grayscale(!hasAnyBadge).Style(style.Width(22), style.Height(22)).Style(style.When(!hasAnyBadge, style.Opacity(0.45)))
					}
					ui.Text(a.t(trophyTitleKey)).Style(style.Font(macPlanetFont), style.FontSize(12), style.FontWeight(600), style.TextColor(pal.prefsInk), style.NoWrap(true), style.Ellipsis("…"))
				})
				ui.Box().Style(style.Padding(1, 5, 1, 5), style.Radius(4), style.Background(pal.hover), style.NoShrink(true)).Children(func() {
					ui.Textf("%d/%d", unlocked, len(badges)).
						Style(style.Font(macPlanetFont), style.FontSize(10.5), style.FontWeight(600), style.FontFeatures("tnum"), style.TextColor(pal.prefsSecondary), style.NoWrap(true))
				})
			})
			ui.Row().Style(style.AlignSelf(style.Stretch), style.Height(3), style.Radius(1.5), style.Overflow(style.Clip), style.Background(pal.hover)).Children(func() {
				if progress > 0 {
					ui.Box().Style(style.Grow(progress), style.Height(3), style.Background(pal.prefsInk.Alpha(0.75)))
				}
				if rem := 1 - progress; rem > 0.001 {
					ui.Box().Style(style.Grow(rem), style.Height(3))
				}
			})
			ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					for _, b := range badges {
						spec := badgeVisualFor(b.Kind)
						dot := pal.prefsMuted.Alpha(0.25)
						if b.Unlocked {
							dot = spec.lightAccent
							if pal.dark {
								dot = spec.darkAccent
							}
						}
						ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot))
					}
				})
				ui.Text(a.t("dashboard.badge.wallTitle")).Style(style.Font(macPlanetFont), style.FontSize(10.5), style.TextColor(pal.prefsMuted), style.NoWrap(true))
			})
		})
}

func (a *App) viewHeatmapModeSwitcher() {
	pal := a.pal
	modes := [...]struct {
		mode  int
		key   string
		label string
	}{
		{activityModeDaily, "daily", a.t("dashboard.heatmap.daily")},
		{activityModeWeekly, "weekly", a.t("dashboard.heatmap.weekly")},
		{activityModeMonthly, "monthly", a.t("dashboard.heatmap.monthly")},
	}

	// Borderless editorial text switcher with a 1.5px ink underline echoing the date numeral rule.
	ui.Row().Key("dash-hm-switcher").Style(style.Align(style.Center), style.Gap(6)).Children(func() {
		for _, m := range modes {
			active := a.activityMode == m.mode
			btn := ui.ButtonBase().Key("dash-hm-mode-"+m.key).Label(m.label).
				Style(style.Height(22), style.Padding(0, 4, 0, 4), style.Radius(4), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Style(rowHoverTransition)
			fg := pal.prefsMuted
			if active {
				fg = pal.prefsInk
			} else {
				btn.Style(style.Hover(style.Background(pal.hover), style.TextColor(pal.prefsSecondary)), style.FocusVisible(style.Background(pal.hover), style.TextColor(pal.prefsSecondary)))
			}
			btn.Style(style.TextColor(fg))
			btn.Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(2)).Children(func() {
					txt := ui.Text(m.label).Style(style.Font(calendarSerifCNFont), style.FontSize(11.5), style.NoWrap(true))
					if active {
						txt.Style(style.FontWeight(600))
					}
					if active {
						ui.Box().Style(style.Width(12), style.Height(1.5), style.Background(pal.prefsInk))
					} else {
						ui.Box().Style(style.Width(12), style.Height(1.5))
					}
				})
			})
			btn.OnClick(a.action(func() {
				a.activityMode = m.mode
			}))
		}
	})
}

func (a *App) viewMiniHeatmap(counts map[string]int) {
	switch a.activityMode {
	case activityModeWeekly:
		a.viewWeeklyHeatmap(counts)
	case activityModeMonthly:
		a.viewMonthlyHeatmap(counts)
	default:
		a.viewDailyHeatmap(counts)
	}
}

func (a *App) viewDailyHeatmap(counts map[string]int) {
	pal := a.pal
	const weeks = 14
	today := time.Now()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	endOffset := int(time.Saturday - today.Weekday())
	endDay := today.AddDate(0, 0, endOffset)
	startDay := endDay.AddDate(0, 0, -(weeks*7 - 1))
	ui.Row().Style(style.Width(164), style.Height(80), style.Align(style.Center), style.Gap(4)).Children(func() {
		for w := range weeks {
			ui.Column().Key(fmt.Sprintf("hm-mw-%d", w)).Style(style.Gap(4)).Children(func() {
				for d := range 7 {
					day := startDay.AddDate(0, 0, w*7+d)
					key := day.Format("2006-01-02")
					n := counts[key]
					ui.Box().Key("hm-m-"+key).Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(heatmapColor(n, pal))).
						Tooltip(a.tf("dashboard.heatmapTooltip", key, n))
				}
			})
		}
	})
}

func (a *App) viewWeeklyHeatmap(counts map[string]int) {
	pal := a.pal
	const (
		cols  = 13
		rows  = 4
		weeks = cols * rows // 52 weeks (1 year), column-major oldest -> newest
	)
	today := time.Now()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	endOffset := int(time.Saturday - today.Weekday())
	endDay := today.AddDate(0, 0, endOffset)
	startDay := endDay.AddDate(0, 0, -(weeks*7 - 1))
	type weekBucket struct {
		start time.Time
		end   time.Time
		total int
	}
	buckets := make([]weekBucket, weeks)
	maxTotal := 1
	for w := range weeks {
		ws := startDay.AddDate(0, 0, w*7)
		we := ws.AddDate(0, 0, 6)
		sum := 0
		for d := range 7 {
			sum += counts[ws.AddDate(0, 0, d).Format("2006-01-02")]
		}
		buckets[w] = weekBucket{start: ws, end: we, total: sum}
		if sum > maxTotal {
			maxTotal = sum
		}
	}
	ui.Row().Key("hm-weekly").Style(style.Width(165), style.Height(80), style.Align(style.Center), style.Justify(style.Center), style.Gap(4)).Children(func() {
		for col := range cols {
			ui.Column().Key(fmt.Sprintf("hm-wkc-%d", col)).Style(style.Gap(4)).Children(func() {
				for row := range rows {
					idx := col*rows + row
					b := buckets[idx]
					label := fmt.Sprintf("%d/%d–%d/%d", int(b.start.Month()), b.start.Day(), int(b.end.Month()), b.end.Day())
					ui.Box().Key(fmt.Sprintf("hm-wk-%d", idx)).Style(style.Width(9), style.Height(9), style.Radius(4.5), style.Background(heatmapScaleColor(b.total, maxTotal, pal))).
						Tooltip(a.tf("dashboard.heatmap.weekTooltip", label, b.total))
				}
			})
		}
	})
}

func (a *App) viewMonthlyHeatmap(counts map[string]int) {
	pal := a.pal
	const (
		cols   = 6
		rows   = 2
		months = cols * rows // 12 months (1 year)
	)
	now := time.Now()
	firstOfCurMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	monthTotals := make(map[string]int, months)
	for dateKey, n := range counts {
		if len(dateKey) >= 7 && n > 0 {
			monthTotals[dateKey[:7]] += n
		}
	}
	type monthBucket struct {
		key   string
		total int
	}
	buckets := make([]monthBucket, months)
	maxTotal := 1
	for i := range months {
		m := firstOfCurMonth.AddDate(0, -(months - 1 - i), 0)
		key := m.Format("2006-01")
		tot := monthTotals[key]
		buckets[i] = monthBucket{key: key, total: tot}
		if tot > maxTotal {
			maxTotal = tot
		}
	}
	ui.Column().Key("hm-monthly").Style(style.Width(164), style.Height(80), style.Align(style.Center), style.Justify(style.Center), style.Gap(5)).Children(func() {
		for row := range rows {
			ui.Row().Style(style.Align(style.Center), style.Gap(5)).Children(func() {
				for col := range cols {
					b := buckets[row*cols+col]
					ui.Box().Key("hm-mo-"+b.key).Style(style.Width(22), style.Height(22), style.Radius(11), style.Background(heatmapScaleColor(b.total, maxTotal, pal))).
						Tooltip(a.tf("dashboard.heatmap.monthTooltip", b.key, b.total))
				}
			})
		}
	})
}

func heatmapInkBase(pal macPalette) style.Color {
	if pal.dark {
		return style.Hex("#e6ded0") // warm parchment ink for dark writing desk
	}
	return style.Hex("#3a3228") // warm sepia-sumi ink harmonizing with watercolor calendar
}

func heatmapScaleColor(count, maxCount int, pal macPalette) style.Color {
	if count <= 0 {
		return heatmapColor(0, pal)
	}
	ink := heatmapInkBase(pal)
	if maxCount <= 1 {
		return ink.Alpha(0.68)
	}
	ratio := float32(count) / float32(maxCount)
	switch {
	case ratio <= 0.25:
		return ink.Alpha(0.24)
	case ratio <= 0.50:
		return ink.Alpha(0.46)
	case ratio <= 0.75:
		return ink.Alpha(0.68)
	default:
		return ink.Alpha(0.88)
	}
}

type dashboardCardItem struct {
	entry   store.DashboardEntry
	isDraft bool
}

func (a *App) siteStatusDotColor(siteID string) style.Color {
	pal := a.pal
	for _, s := range a.dashboard.Sites {
		if s.ID == siteID {
			if s.PublishPending {
				return pal.amber
			}
			if s.HasPublished {
				return pal.green
			}
			return pal.prefsMuted
		}
	}
	return pal.prefsMuted
}

func (a *App) viewDashboardArticles(containerW float32) {
	c := ui.Current()
	pal := a.pal
	hoverBg, hoverBorder, topHighlight := letterpressSurfaceColors(pal)
	if a.articleFilterSiteID == dashboardFilterDrafts && len(a.dashboard.RecentDrafts) == 0 {
		a.articleFilterSiteID = ""
	} else if a.articleFilterSiteID != "" && a.articleFilterSiteID != dashboardFilterDrafts {
		found := false
		for _, s := range a.dashboard.Sites {
			if s.ID == a.articleFilterSiteID {
				found = true
				break
			}
		}
		if !found {
			a.articleFilterSiteID = ""
		}
	}
	ui.Column().Style(style.AlignSelf(style.Stretch), style.Gap(16)).Children(func() {
		// Unified Site Bookmark Shelf.
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Row().Style(style.Gap(6), style.Wrap(true), style.Align(style.Center), style.Grow(1), style.MinWidth(0)).Children(func() {
				a.siteBookmarkChip("art-filter-all", a.t("common.all"), nil, -1, style.Transparent, a.articleFilterSiteID == "", func() {
					a.articleFilterSiteID = ""
				})
				if len(a.dashboard.RecentDrafts) > 0 {
					a.draftBookmarkChip(a.tf("dashboard.draftsChip", len(a.dashboard.RecentDrafts)), a.articleFilterSiteID == dashboardFilterDrafts, func() {
						if a.articleFilterSiteID == dashboardFilterDrafts {
							a.articleFilterSiteID = ""
						} else {
							a.articleFilterSiteID = dashboardFilterDrafts
						}
					})
				}
				for i, s := range a.dashboard.Sites {
					idx, sid := i, s.ID
					dotColor := a.siteStatusDotColor(sid)
					var fullSite store.Site
					fullSite.Name = s.Name
					for _, candidate := range a.sites {
						if candidate.ID == sid {
							fullSite = candidate
							break
						}
					}
					fs := fullSite
					a.siteBookmarkChip("art-filter-"+sid, a.fallbackTitle(s.Name), &fs, idx, dotColor, a.articleFilterSiteID == sid, func() {
						if a.articleFilterSiteID == sid {
							a.selectSite(sid)
						} else {
							a.articleFilterSiteID = sid
						}
					})
				}
			})
			macIconButton("dash-sites-add", iconPlus, 26, 13, pal.prefsMuted, a.t("dashboard.newSiteTooltip")).OnClick(a.action(func() {
				a.newSiteName = ""
				a.newSiteAbout = ""
				a.createSiteError = ""
				a.createSiteOpen = true
			}))
		})
		// Collect cards: include all recent drafts consistently under "全部" and single-site filters.
		var items []dashboardCardItem
		if a.articleFilterSiteID == dashboardFilterDrafts {
			for _, d := range a.dashboard.RecentDrafts {
				items = append(items, dashboardCardItem{entry: d, isDraft: true})
			}
		} else {
			for _, d := range a.dashboard.RecentDrafts {
				if a.articleFilterSiteID != "" && d.SiteID != a.articleFilterSiteID {
					continue
				}
				items = append(items, dashboardCardItem{entry: d, isDraft: true})
			}
			for _, art := range a.dashboard.RecentArticles {
				if a.articleFilterSiteID != "" && art.SiteID != a.articleFilterSiteID {
					continue
				}
				items = append(items, dashboardCardItem{entry: art, isDraft: false})
			}
		}
		if len(items) == 0 {
			ui.Column().Style(style.AlignSelf(style.Stretch), style.Padding(24), style.Radius(10), style.Background(pal.prefsCard), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder)).Children(func() {
				ui.Text(a.t("dashboard.noMatchingPosts")).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.TextColor(pal.prefsMuted))
			})
			return
		}
		cols := dashboardCardColumns(containerW)
		if len(items) < cols {
			cols = len(items)
		}
		cardW := (containerW - float32(cols-1)*16) / float32(cols)
		titleViewportW := max(cardW-36, 120)
		reduceMotion := ui.Untrack(c.Preferences).ReduceMotion
		ui.Column().Style(style.AlignSelf(style.Stretch), style.Gap(22)).Children(func() {
			for rowStart := 0; rowStart < len(items); rowStart += cols {
				ui.Column().Style(style.AlignSelf(style.Stretch), style.Gap(0)).Children(func() {
					ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Stretch), style.Gap(16), style.Padding(0, 10, 0, 10)).Children(func() {
						for col := range cols {
							idx := rowStart + col
							if idx >= len(items) {
								ui.Box().Style(style.Grow(1), style.MinWidth(0))
								continue
							}
							item := items[idx]
							entry := item.entry
							siteID, itemID := entry.SiteID, entry.ID
							title := a.fallbackTitle(entry.Title)
							siteName := a.fallbackTitle(entry.SiteName)
							label := fmt.Sprintf("%s  ·  %s", title, siteName)
							prefix := "art:"
							cardKey := "dash-art-" + itemID
							if item.isDraft {
								prefix = "draft:"
								cardKey = "dash-draft-" + itemID
							}
							cacheKey := prefix + siteID + ":" + itemID
							metaLeft := siteName
							if item.isDraft {
								metaLeft = a.tf("dashboard.draftSuffix", siteName)
							}
							dotColor := a.siteStatusDotColor(siteID)
							shortDate := a.formatShortDate(entry.Modified)
							coverBmp := a.articleCovers[cacheKey]
							if coverBmp == nil {
								coverBmp = writingDeskCoverFor(cacheKey)
							}
							textW := ui.ShapeText(title, style.Of(style.Font(macPlanetFont), style.FontSize(18), style.FontWeight(600)), 0).Width
							overflow := textW - titleViewportW
							card := ui.ButtonBase().Key(cardKey).Label(label).
								Style(style.Grow(1), style.MinWidth(0), style.MinHeight(188), style.Radius(8), style.Background(pal.prefsCard), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 14, Spread: -2, Color: pal.prefsCardShadow}), style.Cursor(style.CursorPointer)).Style(motionMicroTransition)
							if overflow > 0 {
								card.Tooltip(title)
							}
							highlight := highlighted(card)
							hover := style.Of(style.Background(hoverBg), style.BorderColor(hoverBorder))
							card.Style(style.Hover(hover), style.FocusVisible(hover), style.Pressed(style.Background(pal.active), style.BorderColor(hoverBorder)))
							card.Children(func() {
								var start *time.Time
								if overflow > 0 && !reduceMotion {
									start = retain(&a.marqueeStarts, cacheKey+":"+title, func() *time.Time { return new(time.Time) })
								}
								wasScrolling := false
								ui.Dynamic(func() {
									revealed := highlight()
									var offsetX style.Attr
									scrollActive := revealed && start != nil
									if wasScrolling && !scrollActive {
										*start = time.Time{}
									}
									wasScrolling = scrollActive
									if scrollActive {
										const speedPx = float32(55)
										scrollDur := time.Duration(float64(overflow) / float64(speedPx) * float64(time.Second))
										if scrollDur < 1200*time.Millisecond {
											scrollDur = 1200 * time.Millisecond
										} else if scrollDur > 4500*time.Millisecond {
											scrollDur = 4500 * time.Millisecond
										}
										const (
											leadPause = 280 * time.Millisecond
											tailPause = 900 * time.Millisecond
											returnDur = 420 * time.Millisecond
										)
										tl := ui.NewTimeline(ui.TimelineOptions{
											Repeat:      ui.RepeatForever,
											RepeatDelay: 400 * time.Millisecond,
										})
										outward := tl.Tween(ui.Tween{From: 0, To: -overflow, Duration: scrollDur, Ease: ui.EaseOut}, ui.AtTime(leadPause))
										back := tl.Tween(ui.Tween{From: 0, To: overflow, Duration: returnDur, Ease: ui.EaseOut}, ui.AtTime(leadPause+scrollDur+tailPause))
										resumeMarquee(tl, start)
										offsetX = style.Dynamic(func() style.Attr { return style.Translate(outward.Get()+back.Get(), 0) })
									}

									ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(8), style.Overflow(style.Clip), style.Align(style.Start)).Children(func() {
										viewDarkroomCoverOverlay("cover-"+cardKey, coverBmp, revealed, pal)
										// Top 0.5px specular light edge (Letterpress Paper).
										ui.Box().Style(style.Height(0.5), style.AlignSelf(style.Stretch), style.ZIndex(1), style.Background(topHighlight))
										ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.ZIndex(1), style.Padding(16, 18, 16, 18), style.Gap(8), style.Align(style.Start)).Children(func() {
											// Top metadata: borderless dot + site · date on left, hover/focus action on right.
											ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
												ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
													ui.Box().Style(style.Width(5.5), style.Height(5.5), style.Radius(3), style.Background(dotColor), style.NoShrink(true))
													ui.Text(metaLeft+" · "+shortDate).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.prefsInk.Alpha(0.82)), style.NoWrap(true), style.Ellipsis("…"))
												})
												if revealed {
													actionText := a.t("dashboard.readAction")
													if item.isDraft {
														actionText = a.t("dashboard.continueWritingAction")
													}
													ui.Text(actionText).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(500), style.TextColor(pal.prefsInk), style.NoShrink(true), style.NoWrap(true))
												}
											})
											ui.Box().Style(style.Grow(1))
											// Single-line 18px editorial title; scrolls horizontally on hover/focus when overflowing.
											if scrollActive {
												ui.Row().Style(style.AlignSelf(style.Stretch), style.Height(26), style.Overflow(style.Clip), style.Align(style.Center), style.Justify(style.Start)).Children(func() {
													ui.Row().Style(style.Align(style.Center)).Style(offsetX).Children(func() {
														ui.Text(title).Style(style.Font(macPlanetFont), style.FontSize(18), style.FontWeight(600), style.LetterSpacing(-0.015), style.TextColor(pal.prefsInk), style.NoWrap(true))
													})
												})
											} else {
												ui.Row().Style(style.AlignSelf(style.Stretch), style.Height(26), style.Align(style.Center), style.Justify(style.Start)).Children(func() {
													ui.Text(title).Style(style.Font(macPlanetFont), style.FontSize(18), style.FontWeight(600), style.LetterSpacing(-0.015), style.TextColor(pal.prefsInk), style.MaxLines(1), style.Ellipsis("…"))
												})
											}
										})
									})
								})
							})
							card.OnClick(a.action(func() {
								if item.isDraft {
									a.openDraftByID(siteID, itemID)
								} else {
									a.openArticleForRead(siteID, itemID)
								}
							}))
						}
					})
					viewDashboardShelfLedge(pal, topHighlight)
				})
			}
		})
	})
}

func viewDashboardShelfLedge(pal macPalette, topHighlight style.Color) {
	ledgeBg := style.RGB(233, 235, 239)
	ledgeBottom := pal.prefsCardBorder
	ledgeShadow := style.RGBA(15, 23, 42, 0.08)
	if pal.dark {
		ledgeBg = style.RGB(44, 46, 52)
		ledgeBottom = style.RGBA(0, 0, 0, 0.45)
		ledgeShadow = style.RGBA(0, 0, 0, 0.42)
	}
	ui.Column().Style(style.AlignSelf(style.Stretch), style.Height(6), style.Radius(3), style.Overflow(style.Clip), style.Background(ledgeBg), style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 10, Spread: 0, Color: ledgeShadow})).
		Children(func() {
			ui.Box().Style(style.Height(0.5), style.AlignSelf(style.Stretch), style.Background(topHighlight))
			ui.Box().Style(style.Grow(1))
			ui.Box().Style(style.Height(0.5), style.AlignSelf(style.Stretch), style.Background(ledgeBottom))
		})
}

func (a *App) draftBookmarkChip(label string, active bool, onClick func()) {
	pal := a.pal
	bg := style.Transparent
	fg := pal.prefsSecondary
	if active {
		bg = pal.prefsNavActiveBg
		fg = pal.prefsInk
	}
	btn := ui.ButtonBase().Key("art-filter-drafts-btn").Label(label).
		Style(style.Radius(6), style.Padding(5, 10, 5, 9), style.Background(bg), style.Cursor(style.CursorPointer))
	if active {
		btn.Style(style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder)).Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: pal.prefsNavActiveShadow}))
	} else {
		btn.Style(style.Hover(style.Background(pal.hover)))
	}
	btn.Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(5)).Children(func() {
			ui.Icon(lucide.PenLine()).Style(style.Width(12), style.Height(12), style.TextColor(fg))
			txt := ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(fg), style.NoWrap(true))
			if active {
				txt.Style(style.FontWeight(600))
			}
		})
	})
	btn.OnClick(a.action(func() {
		onClick()
	}))
}

func (a *App) siteBookmarkChip(key, label string, site *store.Site, siteIdx int, dotColor style.Color, active bool, onClick func()) {
	pal := a.pal
	bg := style.Transparent
	fg := pal.prefsSecondary
	if active {
		bg = pal.prefsNavActiveBg
		fg = pal.prefsInk
	}
	btn := ui.ButtonBase().Key(key+"-btn").Label(label).
		Style(style.Radius(6), style.Padding(5, 10, 5, 8), style.Background(bg), style.Cursor(style.CursorPointer))
	if active {
		btn.Style(style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder)).Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: pal.prefsNavActiveShadow}))
	} else {
		btn.Style(style.Hover(style.Background(pal.hover)))
	}
	btn.Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			if site != nil {
				a.siteAvatar(*site, siteIdx, 16)
			}
			txt := ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(fg), style.NoWrap(true))
			if active {
				txt.Style(style.FontWeight(600))
			}
			if site != nil {
				ui.Box().Style(style.Width(5.5), style.Height(5.5), style.Radius(3), style.Background(dotColor), style.NoShrink(true))
			}
		})
	})
	btn.OnClick(a.action(func() {
		onClick()
	}))
}

func (a *App) viewComposePickerModal() {
	pal := a.pal
	a.macSheet(&a.composePickerOpen, macSheetProps{
		Title:        a.t("dashboard.composePickerTitle"),
		Width:        380,
		HideFooter:   true,
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(a.t("dashboard.composePickerPrompt")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.secondary))
		ui.Column().Style(style.Gap(4), style.AlignSelf(style.Stretch)).Children(func() {
			for i, s := range a.sites {
				if s.Archived {
					continue
				}
				idx, site := i, s
				siteID, siteName := site.ID, a.fallbackTitle(site.Name)
				interactiveRow("compose-pick-"+siteID, siteName, pal.subtle, pal.hover, pal.active).
					Style(style.Radius(6), style.Padding(8, 12, 8, 12)).
					Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(8), style.AlignSelf(style.Stretch)).Children(func() {
							a.siteAvatar(site, idx, 22)
							ui.Text(siteName).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.ink))
						})
					}).OnClick(a.action(func() {
					a.composePickerOpen = false
					a.startNewDraft(siteID)
				}))
			}
		})
	})
}

func heatmapColor(count int, pal macPalette) style.Color {
	ink := heatmapInkBase(pal)
	if count <= 0 {
		if pal.dark {
			return ink.Alpha(0.08)
		}
		return ink.Alpha(0.065)
	}
	switch {
	case count == 1:
		return ink.Alpha(0.26)
	case count <= 3:
		return ink.Alpha(0.48)
	case count <= 5:
		return ink.Alpha(0.70)
	default:
		return ink.Alpha(0.88)
	}
}

var _ = store.DashboardSite{}
