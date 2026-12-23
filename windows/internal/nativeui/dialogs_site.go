package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/publicgateway"
	"windows/internal/publisher"
	"windows/internal/store"
)

const (
	siteSettingsTabBasic      = 0
	siteSettingsTabProfile    = 1
	siteSettingsTabTemplates  = 2
	siteSettingsTabCustomCode = 3
	siteSettingsTabPodcast    = 4
	siteSettingsTabDeploy     = 5
	siteSettingsTabServices   = 6
	siteSettingsTabX          = 7
	siteSettingsTabTelegram   = 8
	siteSettingsTabAggregate  = 9
	siteSettingsTabWeb3       = 10
	siteSettingsTabPublish    = 11
)

type siteSettingsState struct {
	open           bool
	tab            int
	siteID         string
	search         string
	returnSearch   string
	highlightID    string
	scroll         *ui.ScrollState
	name           string
	about          string
	slug           string
	author         string
	doNotIndex     bool
	domain         string
	ensName        string
	twitter        string
	github         string
	telegram       string
	mastodon       string
	discord        string
	roundAvatar    bool
	headEnabled    bool
	headExpanded   bool
	head           string
	bodyStartOn    bool
	bodyStartExp   bool
	bodyStart      string
	bodyEndOn      bool
	bodyEndExp     bool
	bodyEnd        string
	publishIPNS    bool
	prewarmPost    bool
	podcastLang    string
	podcastExp     bool
	podcastCats    string
	err            string
	removeConfirm  bool
	removeSiteName string
	nostrComments  nostrCommentSiteState
}

type publishModalState struct {
	open     bool
	siteName string
	result   publisher.Result
	err      string
	task     store.PublishTask
}

func (a *App) openSiteSettings(site store.Site) {
	a.siteSettings.nostrComments.stop()
	a.siteSettings = siteSettingsState{scroll: ui.NewScrollState(),
		open:        true,
		tab:         siteSettingsTabBasic,
		siteID:      site.ID,
		name:        site.Name,
		about:       site.About,
		slug:        site.Slug,
		author:      site.AuthorName,
		doNotIndex:  site.DoNotIndex,
		domain:      site.Domain,
		ensName:     siteENSName(site),
		twitter:     site.TwitterUsername,
		github:      site.GithubUsername,
		telegram:    site.TelegramUsername,
		mastodon:    site.MastodonUsername,
		discord:     site.DiscordLink,
		roundAvatar: site.SaveRoundAvatar,
		headEnabled: site.CustomCodeHeadEnabled,
		head:        site.CustomCodeHead,
		bodyStartOn: site.CustomCodeBodyStartEnabled,
		bodyStart:   site.CustomCodeBodyStart,
		bodyEndOn:   site.CustomCodeBodyEndEnabled,
		bodyEnd:     site.CustomCodeBodyEnd,
		publishIPNS: site.ShouldPublishIPNS(),
		prewarmPost: site.ShouldPrewarmNewPost(),
		podcastLang: site.PodcastLanguage,
		podcastExp:  site.PodcastExplicit,
		podcastCats: strings.Join(site.PodcastCategories, ", "),
	}
	a.loadIntegrationsState(site)
}

// Only structural changes should remount the form. Results and errors update separately.
func (a *App) siteForm() []string {
	st := &a.siteSettings
	if !st.open {
		return nil
	}
	options := []string{fmt.Sprint(st.tab)}
	switch st.tab {
	case siteSettingsTabBasic:
		options = append(options, fmt.Sprint(st.roundAvatar))
	case siteSettingsTabCustomCode:
		options = append(options, fmt.Sprint(st.headExpanded, st.bodyStartExp, st.bodyEndExp))
	case siteSettingsTabTemplates:
		options = append(options, a.integrations.templateName, fmt.Sprint(a.integrations.templateRevision))
	case siteSettingsTabNostrComments:
		options = append(options, fmt.Sprint(st.nostrComments.formRevision))
	}
	if site := a.findSiteByID(st.siteID); site != nil {
		options = append(options, site.Name, site.AvatarPNG)
	}
	for _, plugin := range a.plugins {
		if plugin.siteSettings != nil && a.pluginEnabled(plugin) {
			options = append(options, plugin.title)
		}
	}
	return append(options, st.siteID, st.returnSearch, st.highlightID)
}

func (a *App) viewSiteSettingsModal() {
	pal := a.pal
	st := &a.siteSettings
	m := &a.integrations
	a.macPreferencesWindow(&st.open, 960, 680, pal, a.siteForm(), func() {
		activeSite := a.findSiteByID(st.siteID)
		activeSiteName := a.fallbackTitle(st.name)
		if activeSite != nil {
			activeSiteName = a.fallbackTitle(activeSite.Name)
		}
		// Unified two-column macOS Sequoia Site Settings (12 tabs in 3 groups).
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pal.prefsCanvas)).Children(func() {
			query := a.bindText(&st.search, func() {
				if strings.TrimSpace(st.search) != "" {
					st.returnSearch = ""
					st.highlightID = ""
				}
			})
			// Left 232px cool-tinted sidebar navigation with site identity + search bar.
			ui.Column().Style(style.Width(232), style.NoShrink(true), style.AlignSelf(style.Stretch), style.Background(pal.prefsSidebar), style.Padding(16, 10, 12, 10), style.Gap(10)).Children(func() {
				// Window title + persistent current site identity pill.
				ui.Column().Style(style.Gap(6), style.Padding(0, 8, 2, 8), style.AlignSelf(style.Stretch)).Children(func() {
					ui.Text(a.t("siteSettings.windowTitle")).Style(style.Font(macPlanetFont), style.FontSize(15), style.FontWeight(600), style.TextColor(pal.prefsInk))
					ui.Row().Style(style.Align(style.Center), style.Gap(6), style.Padding(4, 8, 4, 6), style.Radius(6), style.Background(pal.hover), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.AlignSelf(style.Stretch)).Children(func() {
						if activeSite != nil {
							a.siteAvatarSquare(*activeSite, 0, 18)
						}
						ui.Text(activeSiteName).Style(style.Font(macPlanetFont), style.FontSize(12), style.FontWeight(500), style.TextColor(pal.prefsInk), style.NoWrap(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
					})
				})
				searchBar(query, a.t("settings.searchPlaceholder"))
				ui.DynamicOn(query.Get, func(_ string) {
					if st.returnSearch != "" && strings.TrimSpace(st.search) == "" {
						macSettingsReturnButton("ss-return-search", a.t("settings.search.return"), pal).OnClick(a.action(func() {
							st.search = st.returnSearch
							st.returnSearch = ""
							st.highlightID = ""
						}))
					}
					type navSpec struct {
						idx   int
						label string
						icon  *ui.SVG
						tint  style.Color
					}
					navGroup := func(heading string, items []navSpec) {
						ui.Column().Style(style.Gap(2), style.AlignSelf(style.Stretch)).Children(func() {
							ui.Text(heading).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.prefsMuted), style.Padding(0, 10, 5, 10))
							for _, tab := range items {
								tIdx, tLbl := tab.idx, tab.label
								selected := strings.TrimSpace(st.search) == "" && st.tab == tIdx
								prefsNavRow(fmt.Sprintf("ss-nav-%d", tIdx), tLbl, selected, tab.icon, tab.tint, pal).OnClick(a.action(func() {
									st.search = ""
									st.returnSearch = ""
									st.highlightID = ""
									st.tab = tIdx
									st.scroll.ScrollTo(0, 0)
									st.err = ""
									m.err = ""
									m.msg = ""
								}))
							}
						})
					}
					a.scrollView(scrollKey{panel: "site-nav"}).Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Column().Style(style.Gap(14), style.AlignSelf(style.Stretch)).Children(func() {
							navGroup(a.t("siteSettings.groupSite"), []navSpec{
								{siteSettingsTabBasic, a.t("siteSettings.navBasic"), lucide.SlidersHorizontal(), style.Hex("#2563eb")},
								{siteSettingsTabProfile, a.t("siteSettings.navSocial"), lucide.Globe(), style.Hex("#4f46e5")},
								{siteSettingsTabTemplates, a.t("siteSettings.navTemplates"), lucide.LayoutGrid(), style.Hex("#0d9488")},
								{siteSettingsTabCustomCode, a.t("siteSettings.navCustomCode"), lucide.Code(), style.Hex("#475569")},
								{siteSettingsTabPodcast, a.t("siteSettings.navPodcast"), lucide.Podcast(), style.Hex("#7c3aed")},
							})
							navGroup(a.t("siteSettings.groupPublish"), []navSpec{
								{siteSettingsTabPublish, a.t("siteSettings.navPublishBehavior"), lucide.Radio(), style.Hex("#0284c7")},
								{siteSettingsTabDeploy, a.t("siteSettings.navDeploy"), lucide.Upload(), style.Hex("#0284c7")},
								{siteSettingsTabServices, a.t("siteSettings.navServices"), lucide.Activity(), style.Hex("#d97706")},
							})
							navGroup(a.t("siteSettings.groupSync"), []navSpec{
								{siteSettingsTabX, a.t("siteSettings.navX"), lucide.Share2(), style.Hex("#475569")},
								{siteSettingsTabTelegram, a.t("siteSettings.navTelegram"), lucide.Send(), style.Hex("#0ea5e9")},
								{siteSettingsTabAggregate, a.t("siteSettings.navAggregate"), lucide.Rss(), style.Hex("#ea580c")},
								{siteSettingsTabWeb3, a.t("siteSettings.navWeb3"), lucide.Wallet(), style.Hex("#7c3aed")},
							})
							var extensions []navSpec
							for _, plugin := range a.plugins {
								if plugin.siteSettings != nil && a.pluginEnabled(plugin) {
									extensions = append(extensions, navSpec{plugin.siteSettings.tab, a.t(plugin.title), plugin.icon(), pal.accent})
								}
							}
							if len(extensions) > 0 {
								navGroup(a.t("plugins.tab"), extensions)
							}
						})
					})
				})
			})
			ui.Box().Style(style.Width(0.5), style.AlignSelf(style.Stretch), style.Background(pal.prefsCardBorder))
			// Right pane: soft canvas + elevated white inset cards + cool-tinted footer bar.
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.AlignSelf(style.Stretch), style.Background(pal.prefsCanvas)).Children(func() {
				ui.DynamicOn(query.Get, func(_ string) {
					tabTitles := map[int]string{
						siteSettingsTabBasic:      a.t("siteSettings.navBasic"),
						siteSettingsTabProfile:    a.t("siteSettings.titleSocial"),
						siteSettingsTabTemplates:  a.t("siteSettings.navTemplates"),
						siteSettingsTabCustomCode: a.t("siteSettings.navCustomCode"),
						siteSettingsTabPodcast:    a.t("siteSettings.navPodcast"),
						siteSettingsTabPublish:    a.t("siteSettings.navPublishBehavior"),
						siteSettingsTabDeploy:     a.t("siteSettings.navDeploy"),
						siteSettingsTabServices:   a.t("siteSettings.titleServices"),
						siteSettingsTabX:          a.t("siteSettings.navX"),
						siteSettingsTabTelegram:   a.t("siteSettings.titleTelegram"),
						siteSettingsTabAggregate:  a.t("siteSettings.titleAggregate"),
						siteSettingsTabWeb3:       a.t("siteSettings.titleWeb3"),
					}
					searching := strings.TrimSpace(st.search) != ""
					headerTitle := tabTitles[st.tab]
					if searching {
						headerTitle = a.t("settings.search.heading")
					} else if plugin, ok := a.siteSettingsPlugin(st.tab); ok {
						headerTitle = a.t(plugin.title)
					}
					ui.Row().Style(style.Padding(20, 20, 12, 28), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.NoShrink(true), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(10), style.MinWidth(0)).Children(func() {
							ui.Text(headerTitle).Style(style.Font(macPlanetFont), style.FontSize(18), style.FontWeight(600), style.LetterSpacing(-0.015), style.TextColor(pal.prefsInk), style.NoWrap(true))
							ui.Box().Style(style.Padding(2, 8, 2, 8), style.Radius(5), style.Background(pal.hover), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder)).Children(func() {
								ui.Text(activeSiteName).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsSecondary), style.NoWrap(true), style.Ellipsis("…"))
							})
						})
						toolbarIconBtn("ss-close-x", lucide.X(), a.t("common.close")).OnClick(a.action(func() {
							st.open = false
						}))
					})
					ui.ScrollView().TrackScroll(st.scroll).Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Column().Style(style.Padding(4, 28, 36, 28), style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
							if searching {
								searchItems := siteSettingsSearchItems()
								for _, plugin := range a.plugins {
									if plugin.siteSettings != nil && a.pluginEnabled(plugin) {
										searchItems = append(searchItems, settingsSearchItem{
											tab: plugin.siteSettings.tab, groupKey: "plugins.tab", tabKey: plugin.title,
											titleKey: plugin.title, summaryKey: plugin.description, keywords: plugin.siteSettings.keywords,
										})
									}
								}
								matches := a.matchSettingsSearch(st.search, searchItems)
								suggestions := []string{
									a.t("siteSettings.search.sugPrewarm"),
									a.t("siteSettings.navDeploy"),
									a.t("siteSettings.navTemplates"),
									a.t("siteSettings.navSocial"),
								}
								a.viewSettingsSearchResults("site", st.search, matches, suggestions, func(it settingsSearchItem) {
									st.returnSearch = strings.TrimSpace(st.search)
									st.search = ""
									st.tab = it.tab
									st.highlightID = it.targetID
									st.scroll.ScrollTo(0, 0)
									st.err = ""
									m.err = ""
									m.msg = ""
								}, func(sug string) {
									st.search = sug
								})
								return
							}
							switch st.tab {
							case siteSettingsTabBasic:
								macInsetCard(pal, func() {
									ui.Row().Style(style.Gap(14), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
										if site := a.findSiteByID(st.siteID); site != nil {
											a.siteAvatarSquare(*site, 0, 52)
										}
										ui.Column().Style(style.Gap(6), style.Grow(1), style.MinWidth(0)).Children(func() {
											ui.Text(a.t("siteSettings.avatarTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
											ui.Text(a.t("siteSettings.avatarPublishNote")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
											ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
												macSecondaryButton("ss-avatar-pick", a.t("siteSettings.avatarPick"), pal).OnClick(a.action(func() {
													if _, err := a.backend.SelectSiteAvatar(context.Background(), st.siteID); err != nil {
														st.err = err.Error()
													} else {
														st.err = ""
														a.Reload()
														a.setStatus(a.t("status.avatarUpdated"))
													}
												}))
												macSecondaryButton("ss-avatar-rm", a.t("siteSettings.avatarRemove"), pal).OnClick(a.action(func() {
													if _, err := a.backend.RemoveSiteAvatar(st.siteID); err != nil {
														st.err = err.Error()
													} else {
														st.err = ""
														a.Reload()
														a.setStatus(a.t("status.avatarRemoved"))
													}
												}))
											})

											ui.Checkbox(bindValue(&st.roundAvatar, a.action(func() {
												if _, err := a.backend.SetSaveRoundAvatar(st.siteID, st.roundAvatar); err != nil {
													st.err = err.Error()
												} else {
													a.Reload()
												}
											})), a.t("siteSettings.avatarRound")).Key("ss-avatar-round")
										})
									})
									if presets := a.backend.PresetAvatars(); len(presets) > 0 {
										prefsHairlineH(pal)
										ui.Column().Style(style.Gap(8), style.AlignSelf(style.Stretch)).Children(func() {
											ui.Text(a.t("siteSettings.avatarPresets")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
											ui.Row().Style(style.Gap(8), style.Wrap(true), style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
												for i, p := range presets {
													title := p.Title
													if title == "" {
														title = p.Key
													}
													btn := ui.ButtonBase().Key("ss-preset-"+p.Key).Label(title).
														Style(style.Width(40), style.Height(40), style.Radius(8), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip), style.Cursor(style.CursorPointer)).Tooltip(title)
													btn.Style(style.Hover(style.BorderWidth(0.5), style.BorderColor(pal.prefsInk)))
													btn.Children(func() {
														if bmp := a.bitmapForDataURL(p.PNG, siteAvatarBitmapMaxSide); bmp != nil {
															ui.Image(bmp).Style(style.Width(38), style.Height(38))
														} else {
															avatarCircleIndexed(title, i, 38)
														}
													})
													btn.OnClick(a.action(func() {
														if _, err := a.backend.ApplyPresetAvatar(st.siteID, p.Key); err != nil {
															st.err = err.Error()
														} else {
															st.err = ""
															a.Reload()
															a.setStatus(a.tf("status.presetAvatarApplied", title))
														}
													}))
												}
											})
										})
									}
								})
								macInsetCard(pal, func() {
									macField(a.t("siteSettings.nameField"), "", pal, func() {
										a.bindText(&st.name).input().Key("ss-name").Label(a.t("siteSettings.nameField")).Style(style.AlignSelf(style.Stretch))
									})
									macField(a.t("siteSettings.aboutField"), "", pal, func() {
										a.bindText(&st.about).area().Lines(3, 5).Key("ss-about").Label(a.t("siteSettings.aboutLabel")).Style(style.AlignSelf(style.Stretch))
									})
									ui.Row().Style(style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField(a.t("siteSettings.slugField"), "", pal, func() {
												a.bindText(&st.slug).input().Placeholder("my-planet").Key("ss-slug").Label(a.t("siteSettings.slugLabel")).Style(style.AlignSelf(style.Stretch))
											})
										})
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField(a.t("siteSettings.authorField"), "", pal, func() {
												a.bindText(&st.author).input().Placeholder(a.t("siteSettings.authorPlaceholder")).Key("ss-author").Label(a.t("siteSettings.authorField")).Style(style.AlignSelf(style.Stretch))
											})
										})
									})
								})
								macInsetCard(pal, func() {
									ui.Checkbox(bindValue(&st.doNotIndex, a.Refresh), a.t("siteSettings.doNotIndex")).Key("ss-noindex")
								})
								// Danger Zone card at the bottom of Basic settings.
								ui.Column().Style(style.Padding(14, 18, 14, 18), style.Gap(6), style.AlignSelf(style.Stretch), style.Background(pal.prefsCard), style.BorderWidth(0.5), style.BorderColor(pal.danger.Alpha(0.32)), style.Radius(10), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: pal.prefsCardShadow})).Children(func() {
									ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
										ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
											ui.Text(a.t("siteSettings.dangerTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.danger))
											ui.Text(a.t("siteSettings.dangerDesc")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
										})
										dangerBg := pal.danger.Alpha(0.10)
										if pal.dark {
											dangerBg = pal.danger.Alpha(0.16)
										}
										trashBtnLabel := a.t("siteSettings.moveToTrashBtn")
										rmBtn := ui.ButtonBase().Key("ss-remove-site").Label(trashBtnLabel).Style(style.Height(30), style.Padding(0, 12, 0, 12), style.Radius(6), style.Background(dangerBg), style.BorderWidth(0.5), style.BorderColor(pal.danger.Alpha(0.35)), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Style(rowHoverTransition)
										rmBtn.Style(style.Hover(style.Background(pal.danger.Alpha(0.20))))
										rmBtn.Children(func() {
											ui.Text(trashBtnLabel).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(500), style.TextColor(pal.danger), style.NoWrap(true))
										})
										rmBtn.OnClick(a.action(func() {
											st.removeSiteName = st.name
											st.removeConfirm = true
										}))
									})
								})
							case siteSettingsTabProfile:
								macInsetCard(pal, func() {
									macField(a.t("siteSettings.domainField"), "", pal, func() {
										a.bindText(&st.domain).input().Placeholder("example.com").Key("ss-domain").Label(a.t("siteSettings.domainField")).Style(style.AlignSelf(style.Stretch))
									})
									ui.Row().Style(style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField("Twitter / X", "", pal, func() {
												a.bindText(&st.twitter).input().Key("ss-twitter").Label(a.t("siteSettings.twitterLabel")).Style(style.AlignSelf(style.Stretch))
											})
										})
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField("GitHub", "", pal, func() {
												a.bindText(&st.github).input().Key("ss-github").Label(a.t("siteSettings.githubLabel")).Style(style.AlignSelf(style.Stretch))
											})
										})
									})
									ui.Row().Style(style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField("Telegram", "", pal, func() {
												a.bindText(&st.telegram).input().Key("ss-telegram").Label(a.t("siteSettings.telegramLabel")).Style(style.AlignSelf(style.Stretch))
											})
										})
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField("Mastodon", "", pal, func() {
												a.bindText(&st.mastodon).input().Key("ss-mastodon").Label("Mastodon").Style(style.AlignSelf(style.Stretch))
											})
										})
									})
									macField("Discord", "", pal, func() {
										a.bindText(&st.discord).input().Key("ss-discord").Label(a.t("siteSettings.discordLabel")).Style(style.AlignSelf(style.Stretch))
									})
								})
							case siteSettingsTabCustomCode:
								macHighlightCard(pal, st.highlightID == "site-custom-code", func() {
									codeSection := func(key, checkLabel, areaLabel string, enabled, expanded *bool, content *string) {
										ui.Column().Style(style.Gap(8), style.AlignSelf(style.Stretch)).Children(func() {
											ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
												ui.Checkbox(bindValue(enabled, a.Refresh), checkLabel).Key(key + "-on")
												expLabel := a.t("siteSettings.expandCode")
												if *expanded {
													expLabel = a.t("siteSettings.collapseCode")
												}
												macSecondaryButton(key+"-exp", expLabel, pal).OnClick(a.action(func() {
													*expanded = !*expanded
												}))
											})
											if *expanded {
												a.bindText(content).area().Lines(3, 5).Key(key).Label(areaLabel).Style(style.AlignSelf(style.Stretch))
											}
										})
									}
									codeSection("ss-head", a.t("siteSettings.headCheck"), a.t("siteSettings.headLabel"), &st.headEnabled, &st.headExpanded, &st.head)
									prefsHairlineH(pal)
									codeSection("ss-bs", a.t("siteSettings.bodyStartCheck"), a.t("siteSettings.bodyStartLabel"), &st.bodyStartOn, &st.bodyStartExp, &st.bodyStart)
									prefsHairlineH(pal)
									codeSection("ss-be", a.t("siteSettings.bodyEndCheck"), a.t("siteSettings.bodyEndLabel"), &st.bodyEndOn, &st.bodyEndExp, &st.bodyEnd)
								})
							case siteSettingsTabPublish:
								a.dialogs.live(func() {
									var curSite store.Site
									for _, s := range a.sites {
										if s.ID == st.siteID {
											curSite = s
											break
										}
									}
									macHighlightCard(pal, st.highlightID == "site-publish-address", func() {
										ui.Column().Style(style.Gap(8), style.AlignSelf(style.Stretch)).Children(func() {
											ui.Column().Style(style.Gap(2), style.AlignSelf(style.Stretch)).Children(func() {
												ui.Text(a.t("siteSettings.addressTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
												ui.Text(a.tf("siteSettings.addressGatewayNote", publicGatewayLabel(a.PublicGateway()))).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
											})
											pubURL := publicgateway.SiteURL(a.PublicGateway(), curSite)
											localURL := siteLocalGatewayURL(a.ipfsModal.status.Gateway, curSite)
											cfURL := ""
											if outcome, ok := a.publicationResults[st.siteID]; ok {
												for _, dep := range outcome.result.Deployments {
													if dep.Error == "" && strings.TrimSpace(dep.URL) != "" {
														cfURL = strings.TrimSpace(dep.URL)
														break
													}
												}
											}
											ens := siteENSName(curSite)
											ipnsDisplay := formatIPNSDisplay(curSite.IPNS, ens)
											ipnsCopy := strings.TrimSpace(curSite.IPNS)
											if ipnsCopy == "" && ens != "" {
												ipnsCopy = "ipns://" + ens
											}
											if pubURL == "" && localURL == "" && cfURL == "" && ipnsDisplay == "" && curSite.LastPublishedCID == "" {
												ui.Text(a.t("siteSettings.addressUnpublished")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsMuted))
											} else {
												if pubURL != "" {
													a.viewAddressRow("ss-addr-pub", a.t("siteSettings.publicAddress"), pubURL, true, pal)
												}
												if localURL != "" {
													prefsHairlineH(pal)
													a.viewAddressRow("ss-addr-local", a.t("siteSettings.localAddress"), localURL, true, pal)
												}
												if cfURL != "" {
													prefsHairlineH(pal)
													a.viewAddressRow("ss-addr-cf", "Cloudflare Pages", cfURL, true, pal)
												}
												if ipnsDisplay != "" {
													prefsHairlineH(pal)
													a.viewAddressRowWithCopy("ss-addr-ipns", "IPNS", ipnsDisplay, ipnsCopy, false, pal)
												}
												if curSite.LastPublishedCID != "" {
													prefsHairlineH(pal)
													a.viewAddressRow("ss-addr-cid", "CID", curSite.LastPublishedCID, false, pal)
												}
											}
										})
									})
								})
								macHighlightCard(pal, st.highlightID == "site-publish-ens", func() {
									curIPNS := ""
									if s := a.findSiteByID(st.siteID); s != nil {
										curIPNS = strings.TrimSpace(s.IPNS)
									}
									ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
										ui.Text(a.t("siteSettings.ensTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
										a.dialogs.live(func() {
											site := a.findSiteByID(st.siteID)
											if site == nil {
												return
											}
											if curENS := siteENSName(*site); curENS != "" {
												ui.Box().Style(style.Padding(2, 8, 2, 8), style.Radius(10), style.Background(pal.accent.Alpha(0.12))).Children(func() {
													ui.Text(curENS).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.accent), style.NoWrap(true))
												})
											}
										})
									})
									macField(a.t("siteSettings.ensLabel"), a.t("siteSettings.ensHint"), pal, func() {
										a.bindText(&st.ensName).input().
											Placeholder("yourname.eth").Key("ss-publish-ens").
											Label(a.t("siteSettings.ensLabel")).
											Style(style.AlignSelf(style.Stretch))
									})
									ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8), style.Wrap(true)).Children(func() {
										if curIPNS != "" {
											contentHash := "ipns://" + curIPNS
											macSecondaryButton("ss-ens-copy-hash", a.t("siteSettings.ensCopyContentHash"), pal).OnClick(a.action(func() {
												a.copyToClipboard(contentHash, a.tf("status.copiedValue", "Content Hash"))
											}))
										} else {
											ui.Box()
										}
										a.dialogs.live(func() {
											if strings.TrimSpace(st.ensName) != "" {
												macSecondaryButton("ss-ens-clear", a.t("siteSettings.ensUnbind"), pal).OnClick(a.action(func() {
													st.ensName = ""
												}))
											}
										})
									})
								})
								macHighlightCard(pal, st.highlightID == "site-publish-behavior", func() {
									ui.Text(a.t("siteSettings.publishBehaviorDesc")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsMuted))
									ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
										ui.Checkbox(bindValue(&st.publishIPNS, a.Refresh), a.t("siteSettings.publishIPNS")).Key("ss-ipns")
									})
									prefsHairlineH(pal)
									ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
										ui.Checkbox(bindValue(&st.prewarmPost, a.Refresh), a.t("siteSettings.prewarmPost")).Key("ss-prewarm")
									})
								})
							case siteSettingsTabPodcast:
								macInsetCard(pal, func() {
									ui.Row().Style(style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
										ui.Box().Style(style.Width(180), style.NoShrink(true)).Children(func() {
											macField(a.t("siteSettings.podcastLang"), "", pal, func() {
												a.bindText(&st.podcastLang).input().Placeholder("zh-cn / en").Key("ss-pod-lang").Label(a.t("siteSettings.podcastLang")).Style(style.AlignSelf(style.Stretch))
											})
										})
										ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
											macField(a.t("siteSettings.podcastCats"), a.t("siteSettings.podcastCatsHint"), pal, func() {
												a.bindText(&st.podcastCats).input().Placeholder("Technology, News").Key("ss-pod-cats").Label(a.t("siteSettings.podcastCats")).Style(style.AlignSelf(style.Stretch))
											})
										})
									})
									ui.Checkbox(bindValue(&st.podcastExp, a.Refresh), a.t("siteSettings.podcastExplicit")).Key("ss-pod-exp")
								})
							case siteSettingsTabTemplates:
								a.viewIntTemplates()
							case siteSettingsTabDeploy:
								a.dialogs.live(a.viewIntDeploy)
							case siteSettingsTabServices:
								a.dialogs.live(a.viewIntServices)
							case siteSettingsTabX:
								a.dialogs.live(a.viewIntX)
							case siteSettingsTabTelegram:
								a.dialogs.live(a.viewIntTelegram)
							case siteSettingsTabAggregate:
								a.dialogs.live(a.viewIntAggregate)
							case siteSettingsTabWeb3:
								a.dialogs.live(a.viewIntWeb3)
							default:
								if plugin, ok := a.siteSettingsPlugin(st.tab); ok {
									if st.tab == siteSettingsTabNostrComments {
										plugin.siteSettings.view()
									} else {
										a.dialogs.live(plugin.siteSettings.view)
									}
								}
							}
							a.dialogs.live(func() {
								if st.err != "" {
									ui.Text(st.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
								} else if m.err != "" {
									ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
								} else if m.msg != "" {
									ui.Text(m.msg).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsMuted))
								}
							})
						})
					})
					// Mac Sheet bottom action bar with 0.5px top border.
					isCoreTab := !searching && (st.tab == siteSettingsTabBasic || st.tab == siteSettingsTabProfile ||
						st.tab == siteSettingsTabCustomCode || st.tab == siteSettingsTabPodcast || st.tab == siteSettingsTabPublish)
					prefsHairlineH(pal)
					ui.Row().Style(style.Padding(12, 28, 12, 28), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Background(pal.prefsFooter), style.NoShrink(true), style.AlignSelf(style.Stretch)).Children(func() {
						if isCoreTab {
							ui.Text(a.t("siteSettings.republishScopeNote")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted), style.NoWrap(true))
						} else {
							ui.Box()
						}
						ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
							if isCoreTab {
								macSecondaryButton("ss-cancel", a.t("common.close"), pal).OnClick(a.action(func() {
									st.open = false
								}))
								macPrimaryButton("ss-save", a.t("siteSettings.saveBtn"), pal).OnClick(a.action(func() {
									a.saveSiteSettings()
								}))
							} else {
								macSecondaryButton("ss-close", a.t("common.close"), pal).OnClick(a.action(func() {
									st.open = false
								}))
							}
						})
					})
				})
			})
		})
	})
	a.macConfirmSheet(&st.removeConfirm,
		a.t("siteSettings.trashConfirmTitle"),
		a.tf("siteSettings.trashConfirmMsg", a.fallbackTitle(st.removeSiteName)),
		a.t("common.cancel"), a.t("siteSettings.moveToTrashBtn"), true, pal, func() {
			remove := func(_ bool) {
				if err := a.backend.RemoveSite(st.siteID); err != nil {
					st.err = err.Error()
					return
				}
				st.open = false
				if task := a.videoCompression; task != nil && task.siteID == st.siteID {
					a.cancelVideoCompression()
				}
				if a.selectedSiteID == st.siteID {
					a.resetEditor()
					a.selectedSiteID = ""
					a.mode = viewOverview
					a.drafts, a.articles = nil, nil
				}
				a.Reload()
				a.setStatus(a.t("status.siteMovedToTrash"))
			}
			if a.selectedSiteID == st.siteID {
				a.resolveUnsaved(remove)
			} else {
				remove(false)
			}
		})
	a.viewIntegrationsSecondarySheets()
}

func (a *App) saveSiteSettings() {
	st := &a.siteSettings
	var err error
	switch st.tab {
	case siteSettingsTabBasic:
		if strings.TrimSpace(st.name) == "" {
			st.err = a.t("siteSettings.nameRequired")
			return
		}
		_, err = a.backend.UpdateSiteDetails(st.siteID, strings.TrimSpace(st.name), strings.TrimSpace(st.about), st.doNotIndex, strings.TrimSpace(st.slug), strings.TrimSpace(st.author))
	case siteSettingsTabProfile:
		raw, _ := json.Marshal(store.SiteProfile{
			Domain:           strings.TrimSpace(st.domain),
			TwitterUsername:  strings.TrimSpace(st.twitter),
			GithubUsername:   strings.TrimSpace(st.github),
			TelegramUsername: strings.TrimSpace(st.telegram),
			MastodonUsername: strings.TrimSpace(st.mastodon),
			DiscordLink:      strings.TrimSpace(st.discord),
		})
		_, err = a.backend.UpdateSiteProfile(st.siteID, string(raw))
	case siteSettingsTabCustomCode:
		// Preserve persisted publish behavior flags when saving Custom Code.
		pub, pre := st.publishIPNS, st.prewarmPost
		if cur := a.findSiteByID(st.siteID); cur != nil {
			pub = cur.ShouldPublishIPNS()
			pre = cur.ShouldPrewarmNewPost()
		}
		raw, _ := json.Marshal(store.SiteCustomCode{
			HeadEnabled:      st.headEnabled,
			Head:             st.head,
			BodyStartEnabled: st.bodyStartOn,
			BodyStart:        st.bodyStart,
			BodyEndEnabled:   st.bodyEndOn,
			BodyEnd:          st.bodyEnd,
			PublishAsIPNS:    &pub,
			PrewarmNewPost:   &pre,
		})
		_, err = a.backend.UpdateSiteCustomCode(st.siteID, string(raw))
	case siteSettingsTabPublish:
		ens := normalizeENSName(st.ensName)
		if ens != "" && !validENSName(ens) {
			st.err = a.t("siteSettings.ensInvalid")
			return
		}
		// Preserve persisted custom code fields when saving Publish Behavior.
		pub, pre := st.publishIPNS, st.prewarmPost
		code := store.SiteCustomCode{
			HeadEnabled:      st.headEnabled,
			Head:             st.head,
			BodyStartEnabled: st.bodyStartOn,
			BodyStart:        st.bodyStart,
			BodyEndEnabled:   st.bodyEndOn,
			BodyEnd:          st.bodyEnd,
			PublishAsIPNS:    &pub,
			PrewarmNewPost:   &pre,
		}
		cur := a.findSiteByID(st.siteID)
		if cur != nil {
			code.HeadEnabled = cur.CustomCodeHeadEnabled
			code.Head = cur.CustomCodeHead
			code.BodyStartEnabled = cur.CustomCodeBodyStartEnabled
			code.BodyStart = cur.CustomCodeBodyStart
			code.BodyEndEnabled = cur.CustomCodeBodyEndEnabled
			code.BodyEnd = cur.CustomCodeBodyEnd
		}
		raw, _ := json.Marshal(code)
		_, err = a.backend.UpdateSiteCustomCode(st.siteID, string(raw))
		if err == nil {
			existingENS := ""
			if cur != nil {
				existingENS = siteENSName(*cur)
			}
			// Sync ENS binding to SiteProfile.Domain without overwriting non-.eth custom domains or social links.
			if ens != existingENS && (ens != "" || existingENS != "") {
				prof := store.SiteProfile{Domain: ens}
				if cur != nil {
					prof.TwitterUsername = cur.TwitterUsername
					prof.GithubUsername = cur.GithubUsername
					prof.TelegramUsername = cur.TelegramUsername
					prof.MastodonUsername = cur.MastodonUsername
					prof.DiscordLink = cur.DiscordLink
				}
				profRaw, _ := json.Marshal(prof)
				if _, profErr := a.backend.UpdateSiteProfile(st.siteID, string(profRaw)); profErr != nil {
					err = profErr
				} else {
					st.ensName = ens
					st.domain = ens
				}
			}
		}
	case siteSettingsTabPodcast:
		var cats []string
		for _, part := range strings.Split(st.podcastCats, ",") {
			if p := strings.TrimSpace(part); p != "" {
				cats = append(cats, p)
			}
		}
		raw, _ := json.Marshal(cats)
		_, err = a.backend.UpdatePodcastSettings(st.siteID, strings.TrimSpace(st.podcastLang), st.podcastExp, string(raw))
	}
	if err != nil {
		st.err = err.Error()
		return
	}
	st.err = ""
	a.Reload()
	a.setStatus(a.t("status.siteSettingsSaved"))
}

func (a *App) viewPublishModal() {
	pal := a.pal
	pm := &a.publishModal
	a.macSheet(&pm.open, macSheetProps{
		Title:        a.tf("publishModal.title", pm.siteName),
		Width:        500,
		PrimaryText:  a.t("common.done"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if pm.task.TaskID != "" {
			a.viewAddressRow("pm-task-id", a.t("publish.task.id"), pm.task.TaskID, false, pal)
		}
		if pm.err != "" {
			ui.Text(a.tf("publishModal.failed", pm.err)).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.danger))
		} else {
			siteForURL := store.Site{
				IPNS:             pm.result.IPNS,
				LastPublishedCID: pm.result.CID,
			}
			for _, s := range a.sites {
				if s.Name == pm.siteName || (pm.result.IPNS != "" && s.IPNS == pm.result.IPNS) {
					if siteForURL.Domain == "" {
						siteForURL.Domain = s.Domain
					}
					if siteForURL.IPNS == "" {
						siteForURL.IPNS = s.IPNS
					}
					if siteForURL.LastPublishedCID == "" {
						siteForURL.LastPublishedCID = s.LastPublishedCID
					}
					break
				}
			}
			pubURL := publicgateway.SiteURL(a.PublicGateway(), siteForURL)
			localURL := siteLocalGatewayURL(a.ipfsModal.status.Gateway, siteForURL)
			ui.Column().Style(style.Padding(12), style.Gap(8), style.Background(pal.subtle), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Radius(6), style.AlignSelf(style.Stretch)).Children(func() {
				if pubURL != "" {
					a.viewAddressRow("pm-addr-pub", a.tf("publishModal.publicAddress", publicGatewayLabel(a.PublicGateway())), pubURL, true, pal)
				}
				if localURL != "" {
					prefsHairlineH(pal)
					a.viewAddressRow("pm-addr-local", a.t("siteSettings.localAddress"), localURL, true, pal)
				}
				if pm.result.CID != "" {
					if pubURL != "" || localURL != "" {
						prefsHairlineH(pal)
					}
					a.viewAddressRow("pm-addr-cid", "CID", pm.result.CID, false, pal)
				}
				ipnsDisplay := formatIPNSDisplay(pm.result.IPNS, siteENSName(siteForURL))
				if ipnsDisplay != "" {
					ipnsCopy := strings.TrimSpace(pm.result.IPNS)
					if ipnsCopy == "" {
						ipnsCopy = "ipns://" + siteENSName(siteForURL)
					}
					prefsHairlineH(pal)
					a.viewAddressRowWithCopy("pm-addr-ipns", "IPNS", ipnsDisplay, ipnsCopy, false, pal)
				}
				if pm.result.KinPinURL != "" {
					prefsHairlineH(pal)
					a.viewAddressRow("pm-addr-kinpin", "KinPin", pm.result.KinPinURL, pm.result.KinPinHasCurrent, pal)
				}
				ui.Text(a.tf("publishModal.revision", pm.result.Revision)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				for i, target := range pm.result.Deployments {
					if target.Error != "" {
						ui.Text(a.tf("publishModal.targetFailed", target.Target, target.Error)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.amber))
					} else if target.URL != "" {
						prefsHairlineH(pal)
						a.viewAddressRow(fmt.Sprintf("pm-addr-dep-%d", i), a.tf("publishModal.targetDone", target.Target), target.URL, true, pal)
					} else {
						ui.Text(a.tf("publishModal.targetDone", target.Target)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.ink))
					}
				}
				if pm.result.Pending {
					ui.Text(a.t("publishModal.ipnsPending")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.amber))
				}
				if pm.result.PinnableWarning != "" {
					ui.Text(a.tf("publishModal.pinnableWarn", pm.result.PinnableWarning)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.amber))
				}
				if pm.result.TelegramWarning != "" {
					ui.Text(a.tf("publishModal.telegramWarn", pm.result.TelegramWarning)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.amber))
				}
			})
		}
	}, func() {
		pm.open = false
	})
}
