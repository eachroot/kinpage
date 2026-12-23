package nativeui

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/applog"
	"windows/internal/ipfs"
	"windows/internal/lucide"
	"windows/internal/services"
)

const (
	toolsTabAI       = 0
	toolsTabAPI      = 1
	toolsTabKeys     = 2
	toolsTabLogs     = 3
	toolsTabGeneral  = 4
	toolsTabFolders  = 5
	toolsTabOffline  = 6
	toolsTabTrash    = 7
	toolsTabTip      = 8
	toolsTabDataRepo = 9
	toolsTabRemote   = 10
	toolsTabPlugins  = 11
)

type toolsModalState struct {
	open            bool
	tab             int
	search          string
	returnSearch    string
	highlightID     string
	revealPluginRow string
	err             string
	msg             string

	// Secondary modal open states (Empty-State-First -> secondary sheet).
	aiModalOpen     bool
	keyModalOpen    bool
	folderModalOpen bool

	// Local AI chat (saved summary separated from modal draft).
	aiSavedBaseURL string
	aiSavedModel   string
	aiBaseURL      string
	aiModel        string
	aiToken        string
	aiProbe        services.AIProbeResult
	aiProbeMsg     string
	aiProbeErr     string
	aiPrompt       string
	aiHistory      []services.AIChatMessage
	api            localAPISettingsState
	remote         remoteWorkspaceState

	// IPNS keys.
	keys          []ipfs.KeyInfo
	importKeyName string

	// App logs.
	logCatIdx int
	logSearch string
	logs      []applog.Entry
}

var logCategories = [...]string{"", applog.CategoryKinPage, applog.CategoryIPFS, applog.CategoryAPI}

func (a *App) openToolsModal(tab int) {
	if plugin, ok := a.pluginForSettingsTab(tab); ok && !a.pluginEnabled(plugin) {
		return
	}
	a.toolsModal.open = true
	a.toolsModal.tab = tab
	a.toolsModal.search = ""
	a.toolsModal.returnSearch = ""
	a.toolsModal.highlightID = ""
	a.toolsModal.revealPluginRow = ""
	a.toolsModal.err = ""
	a.toolsModal.msg = ""
	a.toolsModal.aiModalOpen = false
	a.toolsModal.api.configOpen, a.toolsModal.api.passcode = false, ""
	a.toolsModal.keyModalOpen = false
	a.toolsModal.folderModalOpen = false
	a.toolsModal.remote.confirmRevoke = false
	a.refreshToolsTab(tab)
}

func (a *App) refreshToolsTab(tab int) {
	m := &a.toolsModal
	if a.backend == nil {
		return
	}
	if plugin, ok := a.pluginForSettingsTab(tab); ok {
		if a.pluginEnabled(plugin) && plugin.settings.refresh != nil {
			plugin.settings.refresh()
		}
		return
	}
	switch tab {
	case toolsTabKeys:
		if keys, err := a.backend.ListIPNSKeys(); err != nil {
			m.err = err.Error()
		} else {
			m.keys = keys
		}
	case toolsTabLogs:
		cat := logCategories[m.logCatIdx]
		m.logs = a.backend.AppLogs(cat)
	case toolsTabFolders:
		if list, err := a.backend.PublishedFolders(); err != nil {
			m.err = err.Error()
		} else {
			a.foldersModal.folders = list
		}
	case toolsTabOffline:
		if usage, err := a.backend.OfflineMediaUsage(); err != nil {
			m.err = err.Error()
		} else {
			a.offlineModal.usage = usage
		}
	case toolsTabTrash:
		if list, err := a.backend.RemovedSites(); err != nil {
			m.err = err.Error()
		} else {
			a.removedSites.sites = list
		}
		if arts, err := a.backend.RemovedArticles(); err != nil {
			if m.err == "" {
				m.err = err.Error()
			}
		} else {
			a.removedSites.articles = arts
		}
	}
}

func (a *App) viewToolsModal() {
	pal := a.pal
	m := &a.toolsModal
	a.macPreferencesWindow(&m.open, 960, 680, pal, []string{}, func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pal.prefsCanvas)).Children(func() {
			query := a.bindText(&m.search, func() {
				if strings.TrimSpace(m.search) != "" {
					m.returnSearch = ""
					m.highlightID = ""
				}
			})
			// Keep search mounted while navigation, plugin status and results
			// update. Logs and AI have their own text inputs within the pane.
			type section struct {
				query            string
				tab              int
				action, revision uint64
			}
			current := func() section {
				state := a.dialogs.window.Get()
				part := section{query.Get(), m.tab, state.action, state.revision}
				if m.tab == toolsTabLogs || m.tab == toolsTabAI {
					part.revision = 0
				}
				return part
			}
			// Left 232px grouped sidebar navigation with search bar.
			ui.Column().Style(style.Width(232), style.NoShrink(true), style.AlignSelf(style.Stretch), style.Background(pal.prefsSidebar), style.Padding(16, 10, 14, 10), style.Gap(10)).Children(func() {
				ui.Text(a.t("settings.globalTitle")).Style(style.Font(macPlanetFont), style.FontSize(15), style.FontWeight(600), style.TextColor(pal.prefsInk), style.Padding(0, 8, 2, 8))
				searchBar(query, a.t("settings.searchPlaceholder"))
				ui.DynamicOn(current, func(section) {
					if m.returnSearch != "" && strings.TrimSpace(m.search) == "" {
						macSettingsReturnButton("tools-return-search", a.t("settings.search.return"), pal).OnClick(a.action(func() {
							m.search = m.returnSearch
							m.returnSearch = ""
							m.highlightID = ""
						}))
					}
					type navSpec struct {
						idx   int
						label string
						icon  *ui.SVG
					}
					type navGroupSpec struct {
						heading string
						items   []navSpec
					}
					extensions := []navSpec{{toolsTabPlugins, a.t("plugins.tab"), lucide.Puzzle()}}
					for _, plugin := range a.plugins {
						if plugin.settings != nil && a.pluginEnabled(plugin) {
							extensions = append(extensions, navSpec{plugin.settings.tab, a.t(plugin.title), plugin.icon()})
						}
					}
					groups := []navGroupSpec{
						{
							heading: a.t("settings.groupGeneral"),
							items: []navSpec{
								{toolsTabGeneral, a.t("settings.tabGeneral"), lucide.SlidersHorizontal()},
							},
						},
						{
							heading: a.t("settings.groupData"),
							items: []navSpec{
								{toolsTabDataRepo, a.t("settings.tabDataRepo"), lucide.Database()},
								{toolsTabFolders, a.t("menu.publishedFolders"), lucide.FolderOpen()},
								{toolsTabOffline, a.t("menu.offlineStorage"), lucide.HardDrive()},
								{toolsTabTrash, a.t("menu.trash"), lucide.Trash2()},
							},
						},
						{
							heading: a.t("settings.groupTools"),
							items: []navSpec{
								{toolsTabKeys, a.t("menu.keyManager"), lucide.KeyRound()},
								{toolsTabLogs, a.t("menu.appLogs"), lucide.FileText()},
							},
						},
						{
							heading: a.t("settings.groupExtensions"),
							items:   extensions,
						},
					}
					searching := strings.TrimSpace(m.search) != ""
					var searchMatches []settingsSearchItem
					matchedTabs := map[int]bool{}
					if searching {
						searchMatches = a.matchSettingsSearch(m.search, a.globalSettingsSearchItems())
						for _, sm := range searchMatches {
							matchedTabs[sm.tab] = true
						}
					}
					a.scrollView(scrollKey{panel: "tools-nav"}).Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Column().Style(style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
							for _, grp := range groups {
								var visible []navSpec
								for _, tab := range grp.items {
									if !searching || matchedTabs[tab.idx] {
										visible = append(visible, tab)
									}
								}
								if len(visible) == 0 {
									continue
								}
								ui.Column().Style(style.Gap(2), style.AlignSelf(style.Stretch)).Children(func() {
									ui.Text(grp.heading).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.prefsMuted), style.Padding(0, 10, 4, 10))
									for _, tab := range visible {
										tIdx, tLbl := tab.idx, tab.label
										selected := !searching && m.tab == tIdx
										prefsNavRow(fmt.Sprintf("tools-nav-%d", tIdx), tLbl, selected, tab.icon, pal.prefsInk, pal).OnClick(a.action(func() {
											m.search = ""
											m.returnSearch = ""
											m.highlightID = ""
											if m.tab != tIdx {
												m.tab = tIdx
												m.err = ""
												m.msg = ""
												a.refreshToolsTab(m.tab)
											}
										}))
									}
								})
							}
						})
					})
				})
			})
			ui.Box().Style(style.Width(0.5), style.AlignSelf(style.Stretch), style.Background(pal.prefsCardBorder))
			// Right form pane + header + footer.
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.AlignSelf(style.Stretch), style.Background(pal.prefsCanvas)).Children(func() {
				ui.DynamicOn(current, func(section) {
					tabTitles := map[int]string{
						toolsTabGeneral:  a.t("settings.tabGeneral"),
						toolsTabDataRepo: a.t("settings.tabDataRepo"),
						toolsTabFolders:  a.t("menu.publishedFolders"),
						toolsTabOffline:  a.t("menu.offlineStorage"),
						toolsTabTrash:    a.t("menu.trash"),
						toolsTabKeys:     a.t("menu.keyManager"),
						toolsTabLogs:     a.t("menu.appLogs"),
						toolsTabPlugins:  a.t("plugins.tab"),
					}
					searching := strings.TrimSpace(m.search) != ""
					headerTitle := tabTitles[m.tab]
					if searching {
						headerTitle = a.t("settings.search.heading")
					} else if plugin, ok := a.pluginForSettingsTab(m.tab); ok && a.pluginEnabled(plugin) {
						headerTitle = a.t(plugin.title)
					}
					ui.Row().Style(style.Padding(20, 20, 12, 28), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.NoShrink(true), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Text(headerTitle).Style(style.Font(macPlanetFont), style.FontSize(18), style.FontWeight(600), style.LetterSpacing(-0.015), style.TextColor(pal.prefsInk))
						toolbarIconBtn("tools-close-x", lucide.X(), a.t("common.close")).OnClick(a.action(func() {
							m.open = false
						}))
					})
					a.scrollView(scrollKey{panel: "tools-content", tab: m.tab}).Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Column().Style(style.Padding(4, 28, 24, 28), style.Gap(14), style.AlignSelf(style.Stretch)).Children(func() {
							if searching {
								matches := a.matchSettingsSearch(m.search, a.globalSettingsSearchItems())
								suggestions := []string{
									a.t("settings.search.sugSleep"),
									a.t("settings.search.sugPort"),
									a.t("settings.search.sugDataRepo"),
									a.t("plugins.tab"),
								}
								a.viewSettingsSearchResults("global", m.search, matches, suggestions, func(it settingsSearchItem) {
									m.returnSearch = strings.TrimSpace(m.search)
									m.search = ""
									m.tab = it.tab
									m.highlightID = it.targetID
									if it.tab == toolsTabPlugins && it.targetID != "global-plugins" {
										m.revealPluginRow = it.targetID
									}
									m.err = ""
									m.msg = ""
									if plugin, ok := a.pluginForSettingsTab(it.tab); ok && plugin.configure != nil {
										a.openPluginConfiguration(plugin)
									} else {
										a.refreshToolsTab(m.tab)
									}
								}, func(sug string) {
									m.search = sug
								})
								return
							}
							switch m.tab {
							case toolsTabGeneral:
								a.viewToolsGeneral()
							case toolsTabDataRepo:
								a.viewToolsDataRepo()
							case toolsTabFolders:
								a.viewToolsFolders()
							case toolsTabOffline:
								a.viewToolsOffline()
							case toolsTabTrash:
								a.viewToolsTrash()
							case toolsTabKeys:
								a.viewToolsKeys()
							case toolsTabLogs:
								a.viewToolsLogs()
							case toolsTabPlugins:
								a.viewToolsPlugins()
							default:
								if plugin, ok := a.pluginForSettingsTab(m.tab); ok && a.pluginEnabled(plugin) {
									plugin.settings.view()
								}
							}
							if m.err != "" {
								ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
							} else if m.msg != "" {
								ui.Text(m.msg).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
							}
						})
					})
					prefsHairlineH(pal)
					ui.Row().Style(style.Padding(12, 28, 12, 28), style.Gap(8), style.Justify(style.End), style.Background(pal.prefsFooter), style.NoShrink(true), style.AlignSelf(style.Stretch)).Children(func() {
						macSecondaryButton("tools-close", a.t("common.close"), pal).OnClick(a.action(func() {
							m.open = false
						}))
					})
				})
			})
		})
	})

	// Secondary configuration modals rendered above the Settings window so
	// canceling or pressing Esc only closes the secondary sheet.
	a.viewToolsKeyImportSheet()
	a.viewToolsFolderAddSheet()
	a.viewUpdateConfigSheet()
}

func (a *App) viewToolsGeneral() {
	pal := a.pal
	m := &a.toolsModal

	// Language switcher card (immediate effect).
	macHighlightCard(pal, m.highlightID == "global-language", func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Text(a.t("settings.languageTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
				ui.Text(a.t("settings.languageDesc")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
			})
			locales := SupportedLocales()
			labels := make([]string, len(locales))
			curIdx := 0
			for i, loc := range locales {
				labels[i] = LocaleDisplayName(loc)
				if a.Locale() == loc {
					curIdx = i
				}
			}
			a.macSegmented("settings-locale-seg", &curIdx, labels, pal, func() {
				chosen := locales[curIdx]
				a.SetLocale(chosen)
				a.setStatus(a.tf("status.languageSwitched", LocaleDisplayName(chosen)))
			})
		})
	})
	if a.applyAppIcon != nil {
		a.viewAppIcons()
	}

	// Public IPFS Gateway selector card (immediate effect).
	macHighlightCard(pal, m.highlightID == "global-gateway", func() {
		ui.Column().Style(style.Gap(10), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(2), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Text(a.t("settings.gatewayTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
				ui.Text(a.t("settings.gatewayDesc")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
			})
			labels := make([]string, len(publicGatewayOptions))
			curIdx := 0
			curGW := a.PublicGateway()
			for i, opt := range publicGatewayOptions {
				labels[i] = opt.Label
				if opt.ID == curGW {
					curIdx = i
				}
			}
			a.macSegmented("settings-gateway-seg", &curIdx, labels, pal, func() {
				chosen := publicGatewayOptions[curIdx]
				a.SetPublicGateway(chosen.ID)
				a.setStatus(a.tf("status.gatewaySwitched", chosen.Label))
			})
		})
	})
	a.viewUpdateSettingsCard()

	// System behavior card (immediate effect).
	macHighlightCard(pal, m.highlightID == "global-sleep", func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(16), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Text(a.t("settings.systemTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
				ui.Text(a.t("settings.search.sleepSummary")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
			})
			preventSleep := a.backend != nil && a.backend.PreventSleep()

			ui.Checkbox(bindValue(&preventSleep, a.action(func() {
				if a.backend != nil {
					if err := a.backend.SetPreventSleep(preventSleep); err != nil {
						m.err = a.tf("status.preventSleepErr", err.Error())
					} else {
						m.err = ""
						if preventSleep {
							a.setStatus(a.t("status.preventSleepOn"))
						} else {
							a.setStatus(a.t("status.preventSleepOff"))
						}
					}
				}
			})), a.t("menu.preventSleep")).Key("settings-prevent-sleep")
		})
	})
}

func (a *App) viewToolsDataRepo() {
	pal := a.pal
	m := &a.toolsModal
	dataDir := ""
	if a.backend != nil {
		dataDir = a.backend.DataDir()
	}
	macHighlightCard(pal, m.highlightID == "global-data-repo", func() {
		ui.Column().Style(style.Gap(4), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Text(a.t("settings.dataDirTitle")).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(600), style.TextColor(pal.prefsInk))
			ui.Text(a.t("settings.dataDirDesc")).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted))
			if dataDir != "" {
				ui.Box().Style(style.Padding(6, 10, 6, 10), style.Radius(6), style.Background(pal.hover), style.AlignSelf(style.Stretch)).Children(func() {
					ui.Text(dataDir).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsSecondary), style.MaxLines(2), style.Ellipsis("…"))
				})
			}
		})
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			macSecondaryButton("settings-move-data", a.t("menu.moveDataDir"), pal).OnClick(a.action(func() {
				if a.backend != nil {
					if dst, err := a.backend.MoveDataDir(context.Background()); err != nil {
						m.err = a.tf("status.moveDataDirErr", err.Error())
					} else if dst != "" {
						m.err = ""
						m.msg = a.tf("status.moveDataDirDone", dst)
					}
				}
			}))
			macSecondaryButton("settings-refresh-data", a.t("menu.refreshData"), pal).OnClick(a.action(func() {
				a.Reload()
				m.err = ""
				m.msg = a.t("status.dataRefreshed")
			}))
		})
	})
}

func (a *App) isIPFSOnline() bool {
	if a.backend == nil {
		return false
	}
	st, err := a.backend.IPFSStatus()
	return err == nil && st.Online
}

func (a *App) viewToolsFolders() {
	pal := a.pal
	m := &a.toolsModal
	folders := a.foldersModal.folders
	ipfsOnline := a.isIPFSOnline()
	if !ipfsOnline {
		settingsPrerequisiteNote(pal, a.t("settings.prereq.foldersPublishIPFS"))
	}
	if len(folders) == 0 {
		settingsEmptyState("folders-empty-add", lucide.FolderOpen(), a.t("settings.folders.emptyDesc"), a.t("common.add"), pal).OnClick(a.action(func() {
			a.foldersModal.newName = ""
			a.foldersModal.autoPublish = false
			a.foldersModal.err = ""
			m.folderModalOpen = true
		}))
		return
	}
	ui.Row().Style(style.Justify(style.End), style.AlignSelf(style.Stretch)).Children(func() {
		macPrimaryButtonSmall("folders-add-btn", a.t("dialog.folders.addBtn"), pal).OnClick(a.action(func() {
			a.foldersModal.newName = ""
			a.foldersModal.autoPublish = false
			a.foldersModal.err = ""
			m.folderModalOpen = true
		}))
	})
	macInsetCard(pal, func() {
		for i, f := range folders {
			fid := f.ID
			if i > 0 {
				prefsHairlineH(pal)
			}
			ui.Row().Key("settings-folder-row-"+fid).Style(style.Padding(4, 0, 4, 0), style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Text(a.fallbackTitle(f.Name)).Style(style.Font(macPlanetFont), style.FontWeight(600), style.FontSize(13), style.TextColor(pal.prefsInk))
					ui.Text(f.Path).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.prefsMuted), style.MaxLines(1), style.Ellipsis("…"))
				})
				macSecondaryButton("settings-folder-pub-"+fid, a.t("common.publish"), pal).OnClick(a.action(func() {
					if _, err := a.backend.PublishFolder(fid); err != nil {
						m.err = err.Error()
					} else {
						m.err = ""
						a.refreshToolsTab(toolsTabFolders)
					}
				}))
				macSecondaryButton("settings-folder-rm-"+fid, a.t("common.remove"), pal).OnClick(a.action(func() {
					if err := a.backend.RemovePublishedFolder(fid); err != nil {
						m.err = err.Error()
					} else {
						m.err = ""
						a.refreshToolsTab(toolsTabFolders)
					}
				}))
			})
		}
	})
}

func (a *App) viewToolsFolderAddSheet() {
	pal := a.pal
	m := &a.toolsModal
	fm := &a.foldersModal
	a.macSheet(&m.folderModalOpen, macSheetProps{
		Form:         []string{},
		Title:        a.t("settings.folders.modalTitle"),
		Width:        440,
		PrimaryText:  a.t("common.add"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("dialog.folders.nameLabel"), "", pal, func() {
				a.bindText(&fm.newName).initialInput().Placeholder(a.t("dialog.folders.namePlaceholder")).Key("folder-sheet-name").Label(a.t("dialog.folders.nameLabel")).Style(style.AlignSelf(style.Stretch))
			})
			ui.Checkbox(bindValue(&fm.autoPublish, a.Refresh), a.t("dialog.folders.autoPublish")).Key("folder-sheet-auto")
		})
		a.formError(&fm.err)
	}, func() {
		if _, err := a.backend.AddPublishedFolder(context.Background(), strings.TrimSpace(fm.newName), fm.autoPublish); err != nil {
			fm.err = err.Error()
			return
		}
		fm.newName = ""
		fm.err = ""
		m.folderModalOpen = false
		a.refreshToolsTab(toolsTabFolders)
	})
}

func (a *App) viewToolsOffline() {
	pal := a.pal
	m := &a.toolsModal
	usage := a.offlineModal.usage
	macInsetCard(pal, func() {
		ui.Text(a.tf("dialog.offline.managedFiles", usage.ManagedFiles, formatBytes(usage.TotalBytes))).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.prefsInk))
		ui.Text(a.tf("dialog.offline.reclaimableSpace", usage.ReclaimableFiles, formatBytes(usage.ReclaimableBytes))).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.prefsMuted))
		ui.Row().Style(style.Gap(8)).Children(func() {
			macSecondaryButton("settings-offline-clean", a.t("dialog.offline.cleanBtn"), pal).OnClick(a.action(func() {
				next, err := a.backend.CleanupOfflineMedia()
				if err != nil {
					m.err = err.Error()
				} else {
					a.offlineModal.usage = next
					m.err = ""
					m.msg = a.tf("dialog.offline.reclaimedMsg", formatBytes(next.ReclaimedBytes))
				}
			}))
			macSecondaryButton("settings-offline-refresh", a.t("common.refresh"), pal).OnClick(a.action(func() {
				a.refreshToolsTab(toolsTabOffline)
			}))
		})
	})
}

func (a *App) viewToolsTrash() {
	pal := a.pal
	m := &a.toolsModal
	sites := a.removedSites.sites
	articles := a.removedSites.articles
	if len(sites) == 0 && len(articles) == 0 {
		settingsEmptyState("trash-empty-state", lucide.Trash2(), a.t("dialog.removedSites.empty"), "", pal)
		return
	}
	if len(sites) > 0 {
		ui.Text(a.t("trash.sitesHeading")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.prefsMuted), style.Padding(0, 4, 2, 4))
		macInsetCard(pal, func() {
			for i, s := range sites {
				sid := s.ID
				if i > 0 {
					prefsHairlineH(pal)
				}
				ui.Row().Key("settings-rm-site-"+sid).Style(style.Padding(4, 0, 4, 0), style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
					ui.Text(a.fallbackTitle(s.Name)).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.prefsInk), style.Grow(1))
					macPrimaryButtonSmall("settings-restore-site-"+sid, a.t("common.restore"), pal).OnClick(a.action(func() {
						if _, err := a.backend.RestoreSite(sid); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							a.Reload()
							a.refreshToolsTab(toolsTabTrash)
							a.setStatus(a.t("status.siteRestored"))
						}
					}))
					macSecondaryButton("settings-purge-site-"+sid, a.t("dialog.removedSites.purgeBtn"), pal).OnClick(a.action(func() {
						if err := a.backend.PermanentlyDeleteSite(sid); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							a.refreshToolsTab(toolsTabTrash)
						}
					}))
				})
			}
		})
	}
	if len(articles) > 0 {
		ui.Text(a.t("trash.articlesHeading")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.prefsMuted), style.Padding(6, 4, 2, 4))
		macInsetCard(pal, func() {
			for i, art := range articles {
				aid, sid := art.ID, art.SiteID
				if i > 0 {
					prefsHairlineH(pal)
				}
				ui.Row().Key("settings-rm-art-"+aid).Style(style.Padding(4, 0, 4, 0), style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
					ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
						ui.Text(a.fallbackTitle(art.Title)).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(pal.prefsInk), style.MaxLines(1), style.Ellipsis("…"))
						ui.Text(a.trashSiteName(sid)).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.prefsMuted), style.MaxLines(1), style.Ellipsis("…"))
					})
					macPrimaryButtonSmall("settings-restore-art-"+aid, a.t("common.restore"), pal).OnClick(a.action(func() {
						if _, err := a.backend.RestoreArticle(sid, aid); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							a.Reload()
							a.refreshToolsTab(toolsTabTrash)
							a.setStatus(a.t("status.artRestored"))
						}
					}))
					macSecondaryButton("settings-purge-art-"+aid, a.t("dialog.removedSites.purgeBtn"), pal).OnClick(a.action(func() {
						if err := a.backend.PermanentlyDeleteArticle(sid, aid); err != nil {
							m.err = err.Error()
						} else {
							m.err = ""
							a.refreshToolsTab(toolsTabTrash)
							a.setStatus(a.t("status.artPurged"))
						}
					}))
				})
			}
		})
	}
}

func (a *App) viewToolsKeys() {
	pal := a.pal
	m := &a.toolsModal
	if len(m.keys) == 0 {
		settingsEmptyState("keys-empty-import", lucide.KeyRound(), a.t("tools.keys.empty"), a.t("tools.keys.importBtn"), pal).OnClick(a.action(func() {
			m.importKeyName = ""
			m.err = ""
			m.keyModalOpen = true
		}))
		return
	}
	ui.Row().Style(style.Justify(style.End), style.AlignSelf(style.Stretch)).Children(func() {
		macPrimaryButtonSmall("key-imp-open", a.t("tools.keys.importBtn"), pal).OnClick(a.action(func() {
			m.importKeyName = ""
			m.err = ""
			m.keyModalOpen = true
		}))
	})
	macInsetCard(pal, func() {
		for i, k := range m.keys {
			name := k.Name
			if i > 0 {
				prefsHairlineH(pal)
			}
			ui.Row().Key("key-row-"+name).Style(style.Padding(4, 0, 4, 0), style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Text(name).Style(style.Font(macPlanetFont), style.FontWeight(600), style.FontSize(12.5), style.TextColor(pal.ink))
					ui.Text(k.ID).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.muted))
				})
				// Kubo reserves "self" for the node identity. It cannot be exported.
				if name == "self" {
					return
				}
				macSecondaryButton("key-exp-"+name, a.t("common.export"), pal).OnClick(a.action(func() {
					if path, err := a.backend.ExportIPNSKey(context.Background(), name); err != nil {
						m.err = err.Error()
					} else if path != "" {
						m.err = ""
						m.msg = a.tf("tools.keys.exportedMsg", path)
					}
				}))
			})
		}
	})
}

func (a *App) viewToolsKeyImportSheet() {
	pal := a.pal
	m := &a.toolsModal
	a.macSheet(&m.keyModalOpen, macSheetProps{
		Form:         []string{},
		Title:        a.t("settings.keys.modalTitle"),
		Width:        440,
		PrimaryText:  a.t("tools.keys.importBtn"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("tools.keys.importPlaceholder"), "", pal, func() {
				a.bindText(&m.importKeyName).initialInput().Placeholder(a.t("tools.keys.importPlaceholder")).Label(a.t("tools.keys.importPlaceholder")).Key("key-imp-name").Style(style.AlignSelf(style.Stretch))
			})
		})
		a.formError(&m.err)
	}, func() {
		name := strings.TrimSpace(m.importKeyName)
		if name == "" {
			m.err = a.t("tools.keys.nameRequired")
			return
		}
		id, err := a.backend.ImportIPNSKey(context.Background(), name)
		if err != nil {
			m.err = err.Error()
			return
		}
		m.importKeyName = ""
		m.err = ""
		m.msg = a.tf("tools.keys.importedMsg", id)
		m.keyModalOpen = false
		a.refreshToolsTab(toolsTabKeys)
	})
}

func (a *App) viewToolsLogs() {
	pal := a.pal
	m := &a.toolsModal
	query := a.bindText(&m.logSearch)
	labels := logCategories
	labels[0] = a.t("common.all")
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Wrap(true), style.AlignSelf(style.Stretch)).Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			a.macSegmented("log-cat", &m.logCatIdx, labels[:], pal, func() {
				a.refreshToolsTab(toolsTabLogs)
			})
			ui.Box().Style(style.Width(180)).Children(func() {
				searchBar(query, a.t("tools.logs.searchPlaceholder"))
			})
		})
		ui.Row().Style(style.Gap(6)).Children(func() {
			macSecondaryButton("log-refresh", a.t("common.refresh"), pal).OnClick(a.action(func() {
				a.refreshToolsTab(toolsTabLogs)
			}))
			macSecondaryButton("log-clear", a.t("tools.logs.clearBtn"), pal).OnClick(a.action(func() {
				a.backend.ClearAppLogs(logCategories[m.logCatIdx])
				a.refreshToolsTab(toolsTabLogs)
			}))
		})
	})
	ui.DynamicOn(query.Get, func(search string) {
		q := strings.ToLower(strings.TrimSpace(search))
		var filtered []applog.Entry
		for _, entry := range m.logs {
			if q == "" ||
				strings.Contains(strings.ToLower(entry.Message), q) ||
				strings.Contains(strings.ToLower(entry.Category), q) ||
				strings.Contains(strings.ToLower(entry.Time), q) {
				filtered = append(filtered, entry)
			}
		}
		macInsetCard(pal, func() {
			if len(m.logs) == 0 {
				ui.Text(a.t("tools.logs.empty")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				return
			}
			if len(filtered) == 0 {
				ui.Text(a.t("tools.logs.noMatch")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				return
			}
			for i, entry := range filtered {
				ui.Textf("[%s] [%s] %s", entry.Time, entry.Category, entry.Message).Key(fmt.Sprintf("app-log-%d", i)).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.TextColor(pal.secondary))
			}
		})
	})
}
