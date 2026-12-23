package nativeui

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/publicgateway"
	"windows/internal/store"
)

const macTopBarHeight float32 = 44

func (a *App) topBarHeight() float32 {
	c := ui.Current()
	bar := c.TitleBar().Peek()
	if bar.Height > macTopBarHeight {
		return bar.Height
	}
	return macTopBarHeight
}

func (a *App) topBarRightPad() float32 {
	c := ui.Current()
	bar := c.TitleBar().Peek()
	if bar.Right > 0 {
		return bar.Right + 10
	}
	return 14
}

func (a *App) topBarLeftPad() float32 {
	c := ui.Current()
	bar := c.TitleBar().Peek()
	if bar.Left > 0 {
		return bar.Left + 10
	}
	return 10
}

// viewSidebarHeader renders the 44px top bar integrated seamlessly into Column 1 (Sidebar):
// Brand icon + title on left, Sidebar collapse toggle on right.
func (a *App) viewSidebarHeader() {
	pal := a.pal
	h := a.topBarHeight()
	leftPad := float32(12)
	ui.Row().Style(s.Height(h), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(pal.sidebar), s.Padding(0, 8, 0, leftPad)).DragWindow().Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
			ui.Box().Style(s.Width(22), s.Height(22), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				ui.Icon(iconPlanet).Style(s.Width(17), s.Height(17), s.TextColor(pal.ink))
			})
			ui.Text("KinPage").Style(s.Font(macPlanetFont), s.FontSize(14), s.FontWeight(600), s.TextColor(pal.ink), s.NoWrap(true))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
			toolbarIconBtn("tb-import-site", lucide.FolderOpen(), a.t("menu.importPlanet")).OnClick(a.action(a.importPlanet))
			toolbarIconBtn("tb-toggle-sidebar", lucide.PanelLeftClose(), a.t("nav.collapseSidebar")).OnClick(a.action(func() {
				a.sidebarCollapsed = true
			}))
		})
	})
}

// viewListPaneHeader renders the 44px top bar integrated into Column 2 (ArticleListView),
// matching macOS navigationTitle + navigationSubtitle + filter menu icon.
func (a *App) viewListPaneHeader(title, subtitle string, isSubMode bool) {
	pal := a.pal
	h := a.topBarHeight()
	leftPad := float32(14)
	if a.sidebarCollapsed {
		leftPad = a.topBarLeftPad()
	}
	ui.Row().Style(s.Height(h), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Gap(8), s.Background(pal.canvas), s.Padding(0, 10, 0, leftPad)).DragWindow().Children(func() {
		if a.sidebarCollapsed {
			toolbarIconBtn("tb-expand-sidebar", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).OnClick(a.action(func() {
				a.sidebarCollapsed = false
			}))
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(15), s.FontWeight(600), s.LetterSpacing(-0.01), s.TextColor(pal.ink), s.MaxLines(1), s.Ellipsis("…")).Tooltip(title)
			if subtitle != "" {
				pillBg := pal.subtle
				pillBorder := pal.line
				pillFg := pal.muted
				if a.listFilter != listFilterAll {
					pillBg = pal.accent.Alpha(0.10)
					pillBorder = pal.accent.Alpha(0.28)
					pillFg = pal.accent
				}
				ui.Box().Style(s.Height(20), s.Padding(0, 7, 0, 7), s.Radius(10), s.Background(pillBg), s.BorderWidth(0.5), s.BorderColor(pillBorder), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Tooltip(subtitle).Children(func() {
					ui.Text(subtitle).Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(pillFg), s.NoWrap(true))
				})
			}
		})
		filterColor := pal.secondary
		if a.listFilter != listFilterAll {
			filterColor = pal.accent
		}
		toolbarIconBtnColored("list-filter-menu", lucide.ListFilter(), filterColor, a.t("filter.tooltip"), pal).Menu(func(m *ui.Menu) {
			m.Item(a.t("common.all")).Radio(a.listFilter == listFilterAll && a.starTypeFilter < 0).OnClick(a.action(func() {
				a.listFilter = listFilterAll
				a.starTypeFilter = -1
			}))
			if isSubMode {
				m.Item(a.t("filter.unread")).Radio(a.listFilter == listFilterUnread).OnClick(a.action(func() {
					a.listFilter = listFilterUnread
					a.starTypeFilter = -1
				}))
				m.Item(a.t("filter.starred")).Radio(a.listFilter == listFilterStarred && a.starTypeFilter < 0).OnClick(a.action(func() {
					a.listFilter = listFilterStarred
					a.starTypeFilter = -1
				}))
			} else {
				m.Item(a.t("filter.pages")).Radio(a.listFilter == listFilterPages).OnClick(a.action(func() {
					a.listFilter = listFilterPages
					a.starTypeFilter = -1
				}))
				m.Item(a.t("filter.nav")).Radio(a.listFilter == listFilterNav).OnClick(a.action(func() {
					a.listFilter = listFilterNav
					a.starTypeFilter = -1
				}))
				m.Separator()
				m.Item(a.t("filter.pinned")).Radio(a.listFilter == listFilterPinned).OnClick(a.action(func() {
					a.listFilter = listFilterPinned
					a.starTypeFilter = -1
				}))
				m.Item(a.t("filter.starred")).Radio(a.listFilter == listFilterStarred && a.starTypeFilter < 0).OnClick(a.action(func() {
					a.listFilter = listFilterStarred
					a.starTypeFilter = -1
				}))
			}
			m.Submenu(a.t("star.byType"), func(sm *ui.Menu) {
				sm.Item(a.t("star.all")).Radio(a.listFilter == listFilterStarred && a.starTypeFilter < 0).OnClick(a.action(func() {
					a.listFilter = listFilterStarred
					a.starTypeFilter = -1
				}))
				sm.Separator()
				for _, opt := range allStarTypes {
					sm.Item(a.t(opt.key)).Radio(a.listFilter == listFilterStarred && a.starTypeFilter == opt.id).OnClick(a.action(func() {
						a.listFilter = listFilterStarred
						a.starTypeFilter = opt.id
					}))
				}
			})
			m.Separator()
			searchLabel := a.t("filter.showSearch")
			if a.listSearchOpen {
				searchLabel = a.t("filter.hideSearch")
			}
			m.Item(searchLabel).Shortcut(ui.Ctrl, ui.KeyF).OnClick(a.action(a.toggleListSearch))
		})
	})
	hairlineH(pal)
}

func toolbarLabeledBtn(key string, icon *ui.SVG, label, tip string, pal macPalette) ui.Element {
	if tip == "" {
		tip = label
	}
	btn := ui.ButtonBase().Key(key).Label(label).Style(s.Height(26), s.Padding(0, 8, 0, 7), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(tip).Style(rowHoverTransition)
	btn.Style(interactiveBackground(pal), s.TextColor(pal.secondary), s.Hover(s.TextColor(pal.ink)), s.Pressed(s.TextColor(pal.ink)), s.FocusVisible(s.TextColor(pal.ink)))
	btn.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(13.5), s.Height(13.5), s.NoShrink(true))
			}
			ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.NoWrap(true))
		})
	})
	return btn
}

// viewDetailToolbar renders the 44px top bar integrated into Column 3
// (ArticleView / Editor / Dashboard), matching macOS ArticleView.toolbar.
func (a *App) viewDetailToolbar(fields *editorFields) {
	pal := a.pal
	h := a.topBarHeight()
	rightPad := a.topBarRightPad()
	leftPad := float32(10)
	if a.sidebarCollapsed && (a.mode == viewOverview || a.postsCollapsed) {
		leftPad = a.topBarLeftPad()
	}

	ui.Row().Style(s.Height(h), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Background(pal.canvas), s.Padding(0, rightPad, 0, leftPad)).DragWindow().Children(func() {
		// Leading group: macOS toolbarPlanetView (always accessible in site/subscription mode).
		ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
			if a.sidebarCollapsed && (a.mode == viewOverview || a.postsCollapsed) {
				toolbarIconBtn("tb-expand-sidebar", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).OnClick(a.action(func() {
					a.sidebarCollapsed = false
				}))
			}
			if a.mode != viewOverview {
				toolbarIconBtn("tb-toggle-posts", lucide.PanelLeft(), a.t("nav.togglePosts")).OnClick(a.action(func() {
					a.postsCollapsed = !a.postsCollapsed
				}))
			}
			a.viewPublishHistoryButton("tb-publish-tasks")
			if a.mode == viewSite {
				if site := a.currentSite(); site != nil {
					siteID := site.ID
					ui.Box().Style(s.Width(1), s.Height(16), s.Margin(0, 4, 0, 4), s.Background(pal.line))
					toolbarLabeledBtn("site-new-post", lucide.SquarePen(), a.t("toolbar.writePost"), a.t("toolbar.writePost"), pal).OnClick(a.action(func() {
						a.guardUnsaved(func() { a.startNewDraft(siteID) })
					}))
					toolbarLabeledBtn("tb-quick-post", lucide.MessageSquarePlus(), a.t("toolbar.quickPost"), a.t("toolbar.quickPost"), pal).OnClick(a.action(func() {
						a.openQuickPostForSite(siteID)
					}))
					toolbarLabeledBtn("site-settings", lucide.Settings2(), a.t("toolbar.siteSettings"), a.t("toolbar.siteSettings"), pal).OnClick(a.action(func() {
						a.openSiteSettings(*site)
					}))
					if !a.editing {
						label := a.t("toolbar.publishSite")
						active, queued, stageLabel := a.sitePublishStatus(siteID)
						pending := active || queued
						if pending && stageLabel != "" {
							label = stageLabel
						}
						if pending {
							shortLabel := a.t("publish.badge.publishing")
							if queued && !active {
								shortLabel = a.t("publish.badge.queued")
							}
							ui.ButtonBase().Key("site-publish").Label(label).
								Style(s.Height(26), s.Padding(0, 8, 0, 7), s.Radius(6), s.Align(s.Center), s.Justify(s.Center)).Tooltip(label).Disabled(true).
								Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
										spinningLoaderIcon("site-publish-spin", 13.5, pal.accent)
										ui.Text(shortLabel).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.accent), s.NoWrap(true))
									})
								})
						} else {
							toolbarLabeledBtn("site-publish", lucide.Upload(), label, label, pal).OnClick(a.action(func() {
								a.triggerPublishSite(*site)
							}))
						}
					}
				}
			}
			if a.mode == viewSubscription {
				if sub := a.currentSubscription(); sub != nil {
					subURL := sub.URL
					ui.Box().Style(s.Width(1), s.Height(16), s.Margin(0, 4, 0, 4), s.Background(pal.line))
					toolbarIconBtn("sub-refresh", lucide.RefreshCw(), a.t("toolbar.refreshSub")).OnClick(a.action(func() {
						a.refreshSubscription(subURL)
					}))
					toolbarIconBtn("sub-more", lucide.Info(), a.t("toolbar.subActions")).Menu(func(m *ui.Menu) {
						m.Item(a.t("menu.subMarkAllRead")).OnClick(a.action(func() {
							if err := a.backend.MarkSubscriptionRead(subURL); err != nil {
								a.setError(a.tf("status.markReadErr", err.Error()))
							} else {
								a.Reload()
								a.setStatus(a.t("status.markedAllRead"))
							}
						}))
						m.Item(a.t("menu.subEdit")).OnClick(a.action(func() {
							a.editSubOldURL = sub.URL
							a.editSubNewURL = sub.URL
							a.editSubTitle = sub.CustomTitle
							a.editSubErr = ""
							a.editSubOpen = true
						}))
						m.Separator()
						m.Item(a.t("menu.subUnfollow")).Danger().OnClick(a.action(func() {
							a.unfollowURL = sub.URL
							a.unfollowTitle = subscriptionTitle(*sub)
							a.unfollowOpen = true
						}))
					})
				}
			}
		})
		// Flexible draggable middle area with global publish status capsule (while
		// publishing), TTS marquee (while speaking), sticky article title (when
		// scrolled), or subtle context title.
		ui.Row().Style(s.Grow(1), s.MinWidth(12), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(0, 4, 0, 4), s.Overflow(s.Clip)).DragWindow().Children(func() {
			if a.viewPublishStatusPill() {
				if a.pluginEnabledByID(articleSpeechPluginID) && a.speaker != nil && a.speaker.Speaking() {
					if speakingTitle := a.activeSpeakingTitle(); speakingTitle != "" {
						a.viewTTSMarqueePill(speakingTitle)
					}
				} else if a.ttsTitle != "" {
					a.ttsTitle = ""
				}
				return
			}
			if a.pluginEnabledByID(articleSpeechPluginID) && a.speaker != nil && a.speaker.Speaking() {
				if speakingTitle := a.activeSpeakingTitle(); speakingTitle != "" {
					a.viewTTSMarqueePill(speakingTitle)
					return
				}
			} else if a.ttsTitle != "" {
				a.ttsTitle = ""
			}
			ui.DynamicOn(func() string { title, _ := a.activeReadingProgress(); return title }, func(stickyTitle string) {
				if stickyTitle != "" {
					ui.Text(stickyTitle).Key("tb-sticky-title").Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(pal.ink), s.MaxLines(1), s.Ellipsis("…")).Style(stickyTitleTransition)
					return
				}
				ctxTitle := ""
				if a.mode == viewSite {
					if site := a.currentSite(); site != nil {
						ctxTitle = a.fallbackTitle(site.Name)
					}
				} else if cur, ok := a.currentSubItem(); ok {
					ctxTitle = cur.subTitle
				}
				if ctxTitle != "" {
					ui.Text(ctxTitle).Key("tb-ctx-title").Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(500), s.TextColor(pal.secondary), s.MaxLines(1), s.Ellipsis("…"))
				}
			})
		})
		// Trailing group: document/mode actions + global search & share.
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
			if fields != nil {
				ui.DynamicOn(func() bool {
					a.editorState.Version()
					return fields.title.Get() != a.savedTitle || strings.TrimSpace(fields.slug.Get()) != strings.TrimSpace(a.savedSlug) || a.editorTagsDirty || a.editorBuffer.Modified()
				}, func(_ bool) { a.viewDetailToolbarActions() })
			} else {
				a.viewDetailToolbarActions()
			}
			if a.mode != viewOverview {
				ui.Box().Style(s.Width(1), s.Height(16), s.Margin(0, 2, 0, 2), s.Background(pal.line))
				toolbarIconBtn("tb-search", lucide.Search(), a.t("toolbar.searchPosts")).OnClick(a.action(func() {
					a.openGlobalSearch()
				}))
			}
		})
	})
	ui.Show(func() bool { _, p := a.activeReadingProgress(); return p > 0 }, func() {
		ui.Row().Style(s.Height(1.5), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Background(pal.line)).Children(func() {
			ui.Box().Style(s.Width(func() s.Length { _, p := a.activeReadingProgress(); return s.Percent(100 * p) }), s.Height(1.5), s.Background(pal.ink.Alpha(0.58)))
		})
	}, func() { hairlineH(pal) })
}

var stickyTitleTransition = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}, ExitDuration: 140 * time.Millisecond}), s.Enter(s.Translate(0, 5), s.Opacity(0)), s.Exit(s.Translate(0, -4), s.Opacity(0)))

func (a *App) activeReadingProgress() (stickyTitle string, progress float32) {
	const stickyThreshold float32 = 72
	if a.mode == viewSite && !a.editing {
		art := a.currentArticle()
		if art == nil {
			return "", 0
		}
		if a.readerScroll.Y() > stickyThreshold {
			stickyTitle = a.fallbackTitle(art.Title)
		}
		if a.readerScroll.MaxY() > 0 && a.readerScroll.Y() > 0 {
			progress = a.readerScroll.Y() / a.readerScroll.MaxY()
		}
	} else if (a.mode == viewToday || a.mode == viewUnread || a.mode == viewStarred || a.mode == viewSubscription) && !a.subShowWebView {
		cur, ok := a.currentSubItem()
		if !ok {
			return "", 0
		}
		if a.subReaderScroll.Y() > stickyThreshold {
			stickyTitle = a.fallbackTitle(cur.item.Title)
		}
		if a.subReaderScroll.MaxY() > 0 && a.subReaderScroll.Y() > 0 {
			progress = a.subReaderScroll.Y() / a.subReaderScroll.MaxY()
		}
	}
	if progress < 0 {
		progress = 0
	} else if progress > 1 {
		progress = 1
	}
	return stickyTitle, progress
}

func (a *App) activeSpeakingTitle() string {
	if a.mode == viewSite && !a.editing {
		if art := a.currentArticle(); art != nil {
			return a.fallbackTitle(art.Title)
		}
	}
	if cur, ok := a.currentSubItem(); ok {
		return a.fallbackTitle(cur.item.Title)
	}
	return ""
}

func spinningLoaderIcon(key string, size float32, color s.Color) ui.Element {
	c := ui.Current()
	icon := ui.Icon(lucide.LoaderCircle()).Key(key).Style(s.Width(size), s.Height(size), s.TextColor(color), s.NoShrink(true))
	if !ui.Untrack(c.Preferences).ReduceMotion {
		spin := ui.Loop(900*time.Millisecond, ui.Linear)
		icon.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
	}
	return icon
}

// viewWaveText renders a restrained per-character traveling wave for ongoing
// status text, automatically degrading to static text when Reduce Motion is on.
func viewWaveText(text string, pal macPalette) {
	c := ui.Current()
	if ui.Untrack(c.Preferences).ReduceMotion {
		ui.Text(text).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.secondary), s.MaxWidth(180), s.MaxLines(1), s.Ellipsis("…"))
		return
	}
	loop := ui.Loop(2000*time.Millisecond, ui.Linear)
	runes := []rune(text)
	const (
		stagger = 0.045
		window  = 0.26
		liftPx  = 2.2
	)
	ui.Row().Style(s.Align(s.Center), s.Padding(3, 0, 3, 0), s.MaxWidth(180)).Children(func() {
		for i, r := range runes {
			if r == ' ' {
				ui.Box().Style(s.Width(3.5), s.NoShrink(true))
				continue
			}
			ch := ui.Text(string(r)).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.secondary), s.NoWrap(true), s.NoShrink(true))
			ch.Style(s.Dynamic(func() s.Attr {
				progress := float64(loop.Get())
				phase := math.Mod(progress-float64(i)*stagger+4.0, 1.0)
				dy := float32(0)
				alpha := float32(0.80)
				if phase < window {
					wave := math.Sin((phase / window) * math.Pi)
					dy = float32(-liftPx * wave)
					alpha = float32(0.80 + 0.20*wave)
				}
				return s.Of(s.Translate(0, dy), s.Opacity(alpha))
			}))
		}
	})
}

// viewPublishStatusPill renders a global, non-blocking top-toolbar capsule while
// any site is publishing asynchronously, showing the site name, live stage with
// a restrained character-wave motion, and queued count across every view.
func (a *App) viewPublishStatusPill() bool {
	siteID, siteName, stageLabel, queued, active := a.activePublishSummary()
	if !active {
		return false
	}
	pal := a.pal
	tip := a.tf("publish.pill.tooltip", siteName, stageLabel)
	pillBg := pal.pillBg
	pillBorder := pal.accent.Alpha(0.32)
	pill := ui.ButtonBase().Key("tb-publish-status").Label(tip).
		Style(s.Height(26), s.Padding(0, 10, 0, 10), s.Radius(13), s.Background(pillBg), s.BorderWidth(0.5), s.BorderColor(pillBorder), s.Align(s.Center), s.Cursor(s.CursorPointer)).Tooltip(tip).Style(stickyTitleTransition)
	pill.Style(s.Hover(s.Background(pal.hover), s.BorderWidth(0.5), s.BorderColor(pal.accent.Alpha(0.55))), s.FocusVisible(s.Background(pal.hover), s.BorderWidth(0.5), s.BorderColor(pal.accent.Alpha(0.55))), s.Pressed(s.Background(pal.active)))
	pill.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(pal.accent), s.NoShrink(true))
			if !(a.mode == viewSite && a.selectedSiteID == siteID) {
				ui.Text(siteName).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(600), s.TextColor(pal.ink), s.MaxWidth(120), s.MaxLines(1), s.Ellipsis("…"))
				ui.Text("·").Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.muted), s.NoWrap(true), s.NoShrink(true))
			}
			viewWaveText(stageLabel, pal)
			if queued > 0 {
				ui.Box().Style(s.Padding(1, 5, 1, 5), s.Radius(8), s.Background(pal.accent.Alpha(0.14)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Text(a.tf("publish.pill.queued", queued)).Style(s.Font(macPlanetFont), s.FontSize(10.5), s.FontWeight(600), s.TextColor(pal.accent), s.NoWrap(true))
				})
			}
		})
	})
	pill.OnClick(a.action(func() {
		targetID := siteID
		a.guardUnsaved(func() { a.selectSite(targetID) })
	}))
	return true
}

// A remount creates a new timeline. Seek it to the original playback
// position without replaying a completed announcement.
func resumeMarquee(tl *ui.Timeline, start *time.Time) {
	now := ui.Current().Now()
	if start.IsZero() {
		*start = now
		return
	}
	tl.Seek(now.Sub(*start))
	if !tl.Settled() {
		tl.Play()
	}
}

// viewTTSMarqueePill renders a compact, restrained speaking indicator whose
// title plays a single eased scroll pass when it exceeds the pill viewport,
// then rests at the start. Under Reduced Motion, the title remains static and
// ellipsized with the full title available in the tooltip.
func (a *App) viewTTSMarqueePill(title string) {
	c := ui.Current()
	pal := a.pal
	a.ttsTitle = title
	const (
		viewportW = float32(180)
		speedPx   = float32(32)
	)
	textW := ui.ShapeText(title, s.Of(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500)), 0).Width
	overflow := textW - viewportW
	reduceMotion := ui.Untrack(c.Preferences).ReduceMotion
	tip := title + " · " + a.t("toolbar.stopSpeak")
	pill := ui.ButtonBase().Key("tb-tts-marquee").Label(a.t("toolbar.stopSpeak")).
		Style(s.Height(24), s.Padding(0, 10, 0, 8), s.Radius(12), s.Background(pal.pillBg), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Align(s.Center), s.Cursor(s.CursorPointer)).Tooltip(tip).Style(motionMicroTransition)
	pill.Style(s.Hover(s.Background(pal.hover)), s.Pressed(s.Background(pal.active)))
	var offsetX s.Attr
	scrollActive := overflow > 0 && !reduceMotion
	if scrollActive {
		scrollDur := time.Duration(float64(overflow) / float64(speedPx) * float64(time.Second))
		if scrollDur < 1400*time.Millisecond {
			scrollDur = 1400 * time.Millisecond
		} else if scrollDur > 4000*time.Millisecond {
			scrollDur = 4000 * time.Millisecond
		}
		const (
			leadPause = 1000 * time.Millisecond
			tailPause = 1000 * time.Millisecond
			returnDur = 420 * time.Millisecond
		)
		tl := ui.NewTimeline(ui.TimelineOptions{})
		outward := tl.Tween(ui.Tween{From: 0, To: -overflow, Duration: scrollDur, Ease: ui.EaseOut}, ui.AtTime(leadPause))
		back := tl.Tween(ui.Tween{From: 0, To: overflow, Duration: returnDur, Ease: ui.EaseOut}, ui.AtTime(leadPause+scrollDur+tailPause))
		resumeMarquee(tl, retain(&a.marqueeStarts, "speech:"+title, func() *time.Time { return new(time.Time) }))
		offsetX = s.Dynamic(func() s.Attr { return s.Translate(outward.Get()+back.Get(), 0) })
	}
	pill.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(lucide.Volume2()).Style(s.Width(12.5), s.Height(12.5), s.TextColor(pal.ink), s.NoShrink(true))
			if scrollActive {
				ui.Box().Style(s.Width(viewportW), s.Height(16), s.Overflow(s.Clip)).Children(func() {
					ui.Row().Style(s.Align(s.Center)).Style(offsetX).Children(func() {
						ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.ink), s.NoWrap(true))
					})
				})
			} else {
				ui.Box().Style(s.MaxWidth(viewportW), s.Height(16), s.Align(s.Center)).Children(func() {
					ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.ink), s.MaxLines(1), s.Ellipsis("…"))
				})
			}
		})
	})
	pill.OnClick(a.action(func() {
		a.toggleSpeak("", "")
	}))
}

func (a *App) viewDetailToolbarActions() {
	pal := a.pal
	if a.mode == viewSite {
		if a.editing {
			if a.isEditorDirty() {
				ui.Box().Style(s.Padding(2, 7, 2, 7), s.Radius(10), s.Background(pal.amber.Alpha(0.12)), s.BorderWidth(0.5), s.BorderColor(pal.amber.Alpha(0.32))).Children(func() {
					ui.Text(a.t("toolbar.unsaved")).Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(500), s.TextColor(pal.amber), s.NoWrap(true))
				})
			}
			toolbarLabeledBtn("editor-save", lucide.Save(), a.t("toolbar.saveDraft"), a.t("toolbar.saveDraft"), pal).OnClick(a.action(func() {
				a.saveCurrentDraft()
			}))
			if a.activeDraftID != "" {
				toolbarIconBtn("editor-delete", lucide.Trash2(), a.t("toolbar.deleteDraft")).OnClick(a.action(func() {
					a.deleteCurrentDraft()
				}))
			}
			if job, ok := a.isCurrentArticlePublishInFlight(); ok {
				stage := a.publishJobLabel(job)
				btn := ui.ButtonBase().Key("editor-publish-inflight").Label(stage).
					Style(s.Height(26), s.Padding(0, 10, 0, 8), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Background(pal.accent.Alpha(0.12)), s.BorderWidth(0.5), s.BorderColor(pal.accent.Alpha(0.32)), s.Cursor(s.CursorPointer)).Tooltip(a.tf("status.articleAlreadyPublishing", stage)).Style(rowHoverTransition)
				btn.Style(s.Hover(s.Background(pal.accent.Alpha(0.18))), s.FocusVisible(s.Background(pal.accent.Alpha(0.18))))
				btn.Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
						spinningLoaderIcon("editor-publish-spin", 13, pal.accent)
						ui.Text(stage).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.accent), s.NoWrap(true))
					})
				})
				btn.OnClick(a.action(func() {
					a.publicationHistory = publishHistoryState{open: true, taskID: job.Task.TaskID}
				}))
				return
			}
			publishLabel := a.t("common.publish")
			if a.publishInProgress(a.selectedSiteID) {
				publishLabel = a.t("toolbar.queuePublish")
			}
			macPrimaryButtonSmall("editor-publish", publishLabel, pal).OnClick(a.action(func() {
				a.publishCurrentDraft()
			}))
			return
		}
		if art := a.currentArticle(); art != nil {
			toolbarIconBtn("reader-edit", lucide.PencilLine(), a.t("toolbar.editArticle")).OnClick(a.action(func() {
				a.openArticleForEdit(*art)
			}))
			// Compact segmented icon pair for local & remote browser preview.
			ui.Row().Key("reader-open-pair").Style(s.Height(28), s.Radius(6), s.Padding(1), s.Background(pal.pillBg), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Align(s.Center), s.Overflow(s.Clip), s.NoShrink(true)).Children(func() {
				pairBtn := func(key string, icon *ui.SVG, tip string) ui.Element {
					btn := ui.ButtonBase().Key(key).Label(tip).Style(s.Width(26), s.Height(25), s.Radius(4.5), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(tip).Style(rowHoverTransition)
					btn.Style(interactiveBackground(pal), s.TextColor(pal.secondary), s.Hover(s.TextColor(pal.ink)), s.Pressed(s.TextColor(pal.ink)), s.FocusVisible(s.TextColor(pal.ink)))
					btn.Children(func() {
						ui.Icon(icon).Style(s.Width(14), s.Height(14))
					})
					return btn
				}
				pairBtn("reader-open-local", lucide.Monitor(), a.t("toolbar.openLocal")).OnClick(a.action(func() {
					if site := a.currentSite(); site != nil {
						if u := articleLocalGatewayURL(a.resolvedLocalGateway(), *site, *art); u != "" {
							a.openSiteURL(u)
						} else {
							a.setError(a.t("status.articleLocalUnavailable"))
						}
					}
				}))
				ui.Box().Style(s.Width(0.5), s.Height(12), s.Background(pal.prefsCardBorder))
				pairBtn("reader-open-remote", lucide.Globe(), a.t("toolbar.openRemote")).OnClick(a.action(func() {
					if site := a.currentSite(); site != nil {
						base := publicgateway.SiteURL(a.PublicGateway(), *site)
						if u := publicgateway.ArticleURL(base, *art); u != "" {
							a.openSiteURL(u)
						} else {
							a.setError(a.t("status.articleRemoteUnavailable"))
						}
					}
				}))
			})
			speakLabel := a.t("toolbar.speak")
			if a.speaker != nil && a.speaker.Speaking() {
				speakLabel = a.t("toolbar.stopSpeak")
			}
			pinLabel := a.t("toolbar.pin")
			if art.Pinned != nil {
				pinLabel = a.t("toolbar.unpin")
			}
			toolbarIconBtn("reader-more", lucide.Ellipsis(), a.t("toolbar.moreArticleActions")).Menu(func(m *ui.Menu) {
				m.Item(pinLabel).OnClick(a.action(func() {
					a.toggleArticlePinned(*art)
				}))
				m.Item(a.t("toolbar.articleSettings")).OnClick(a.action(func() {
					a.openArticleSettings(*art)
				}))
				m.Item(a.t("toolbar.relatedArticles")).OnClick(a.action(func() {
					a.openRelatedArticles(art.SiteID, art.ID, "", "", art.Title)
				}))
				if a.pluginEnabledByID(articleSpeechPluginID) {
					m.Item(speakLabel).OnClick(a.action(func() {
						a.toggleSpeak(art.Title, art.Content)
					}))
				}
				m.Separator()
				m.Item(a.t("menu.artDelete")).OnClick(a.action(func() {
					a.deleteArticleID = art.ID
					a.deleteArticleTitle = art.Title
					a.deleteArticleOpen = true
				}))
			})
		}
		return
	}
	if a.mode == viewToday || a.mode == viewUnread || a.mode == viewStarred || a.mode == viewSubscription {
		if cur, ok := a.currentSubItem(); ok {
			subURL, key := cur.subURL, cur.effective
			starIcon := lucide.Star()
			starColor := pal.secondary
			starLabel := a.t("toolbar.star")
			if cur.item.Starred {
				starIcon = iconStarSolid
				starColor = pal.yellow
				starLabel = a.t("toolbar.unstar")
			}
			toolbarIconBtnColored("sub-star", starIcon, starColor, starLabel, pal).OnClick(a.action(func() {
				if err := a.setSubscriptionStar(subURL, key, !cur.item.Starred, store.StarTypeDefault); err != nil {
					a.setError(a.tf("status.starErr", err.Error()))
				}
			}))
			readLabel := a.t("menu.subMarkUnread")
			readColor := pal.secondary
			if !cur.item.Read {
				readLabel = a.t("menu.subMarkRead")
				readColor = pal.accent
			}
			toolbarIconBtnColored("sub-toggle-read", lucide.CircleDot(), readColor, readLabel, pal).OnClick(a.action(func() {
				if err := a.setSubscriptionRead(subURL, key, !cur.item.Read); err != nil {
					a.setError(a.tf("status.readStateErr", err.Error()))
				}
			}))
			speakIcon := lucide.Volume2()
			speakLabel := a.t("toolbar.speak")
			if a.speaker != nil && a.speaker.Speaking() {
				speakIcon = lucide.VolumeX()
				speakLabel = a.t("toolbar.stopSpeak")
			}
			if a.pluginEnabledByID(articleSpeechPluginID) {
				toolbarIconBtn("sub-speak", speakIcon, speakLabel).OnClick(a.action(func() {
					a.toggleSpeak(cur.item.Title, htmlToReadableMarkdown(subscriptionExcerptSource(cur.item)))
				}))
			}
			toolbarIconBtn("sub-related", lucide.FileText(), a.t("toolbar.relatedArticles")).OnClick(a.action(func() {
				a.openRelatedArticles("", "", subURL, key, cur.item.Title)
			}))
			if link := strings.TrimSpace(cur.item.Link); link != "" {
				webIcon := lucide.Globe()
				webLabel := a.t("toolbar.viewOriginalWeb")
				webColor := pal.secondary
				if a.subShowWebView {
					webIcon = lucide.FileText()
					webLabel = a.t("toolbar.switchReaderMode")
					webColor = pal.accent
				}
				toolbarIconBtnColored("sub-toggle-web", webIcon, webColor, webLabel, pal).OnClick(a.action(func() {
					if a.newWebView != nil {
						a.subShowWebView = !a.subShowWebView
						if !a.subShowWebView {
							a.destroySubWebView()
						}
					} else if a.openExternal != nil {
						if err := a.openExternal(link); err != nil {
							a.setError(a.tf("status.openWebErr", err.Error()))
						}
					}
				}))
			}
		}
		return
	}

	// Overview (Dashboard) mode actions: clean macOS icon buttons matching detail toolbar.
	toolbarIconBtn("tb-search", lucide.Search(), a.t("toolbar.searchPosts")).OnClick(a.action(func() {
		a.openGlobalSearch()
	}))
	toolbarIconBtn("dash-compose", lucide.SquarePen(), a.t("toolbar.writePost")).OnClick(a.action(func() {
		a.handleDashboardCompose()
	}))
}
