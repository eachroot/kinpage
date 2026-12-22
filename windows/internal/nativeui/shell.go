package nativeui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// View renders the entire native Planet window.
func (a *App) View() {
	c := ui.Current()
	a.revision = ui.NewSignal(uint64(0))
	a.editorFocus = ui.NewSignal("")
	ui.OnCleanup(func() { a.revision = nil })
	c.SetThemes(macTheme(false), macTheme(true))
	applied := ui.NewSignal(windowState{})
	ui.Watch(func() windowState {
		return windowState{
			revision: a.revision.Get(), dark: c.Theme().Dark, size: c.Size().Get(),
			bar: c.TitleBar().Get(), preferences: c.Preferences(), locale: c.Locale(),
		}
	}, func(state, _ windowState) {
		applied.Set(state)
		if a.editorInspiration.phase.Peek() != inspirationClosed &&
			(!a.editing || a.mode != viewSite || a.editorBuffer.Version() != a.editorInspiration.bufferVersion) {
			a.editorInspiration.phase.Set(inspirationClosed)
		}
	})
	ui.DynamicOn(applied.Get, func(state windowState) { a.renderWindow(state.dark) })
	a.viewStatusToasts()
}

func (a *App) renderWindow(dark bool) {
	a.markdownFrame++
	a.pal = paletteFor(dark)
	if a.loadingInitial {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.canvas), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(a.t("workspace.loading")).Style(s.Font(macPlanetFont), s.TextColor(a.pal.muted))
		})
		return
	}
	a.editorState.Theme = paperEditorTheme(a.pal)
	if !a.loaded || a.externalDirty.Swap(false) {
		a.Reload()
	}
	if a.subscriptionsDirty.Swap(false) {
		a.reloadSubscriptions()
	}
	a.finishSubscriptionTask()
	a.finishIdeaAction()
	a.finishVideoCompression()
	a.refreshIPFSStatusIfDirty()
	a.refreshPublicationJobs()
	a.finishUpdateOperation()
	if !a.anyModalOpen() {
		if a.editing {
			a.shortcut(ui.Ctrl, ui.KeyS, func() { a.saveCurrentDraft() })
		}
		a.shortcut(ui.Ctrl, ui.KeyK, func() {
			a.openGlobalSearch()
		})
		a.shortcut(ui.Ctrl, ui.KeyO, func() {
			a.openIPFSResourceModal()
		})
		a.shortcut(ui.Ctrl, ui.KeyN, func() {
			a.guardUnsaved(func() { a.startNewDraft(a.selectedSiteID) })
		})
		a.shortcut(ui.Ctrl, ui.KeyD, func() {
			a.openQuickPost()
		})
		a.shortcut(ui.Ctrl, ui.KeyComma, func() {
			a.openToolsModal(toolsTabGeneral)
		})
		if a.mode == viewSite && !a.editing {
			a.shortcut(ui.Ctrl, ui.KeyE, func() {
				if art := a.currentArticle(); art != nil {
					a.openArticleForEdit(*art)
				}
			})
		}
		if a.mode != viewOverview {
			a.shortcut(ui.Ctrl, ui.KeyF, func() {
				a.listSearchOpen = !a.listSearchOpen
				if !a.listSearchOpen {
					a.postSearchQuery = ""
					a.subSearchQuery = ""
				}
			})
		}
		if a.listSearchOpen {
			a.shortcut(0, ui.KeyEscape, func() {
				a.listSearchOpen = false
				a.postSearchQuery = ""
				a.subSearchQuery = ""
			})
		}
	}
	pal := a.pal
	// Full-height 3-column macOS NavigationView split geometry:
	// Column 1 (Sidebar, resizable) | Column 2 (ArticleList) | Column 3 (Article/Editor/Dashboard).
	renderMain := func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Background(pal.canvas)).Children(func() {
			switch a.mode {
			case viewPlugin:
				a.viewPluginWorkspace()
			case viewToday, viewUnread, viewStarred, viewSubscription:
				a.viewSubscriptionWorkspace()
			case viewSite:
				if a.currentSite() != nil {
					a.viewSiteWorkspace()
				} else {
					a.viewDashboardPane()
				}
			default:
				a.viewDashboardPane()
			}
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas)).Children(func() {
		a.viewNavRail()
		ui.Box().Style(s.Width(0.5), s.AlignSelf(s.Stretch), s.Background(pal.line), s.NoShrink(true))
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch)).Children(func() {
			if a.sidebarCollapsed {
				renderMain()
			} else {
				if a.sidebarWidth < 220 {
					a.sidebarWidth = 228
				}
				a.sidebarSize = bindValue(&a.sidebarWidth, a.scheduleLayoutPrefsSave)
				ui.Split(a.sidebarSize,
					func() { a.viewSidebar() },
					renderMain,
				).Reset(228).Key("sidebar-split").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.canvas))
			}
		})
	})
	a.viewCreateSiteModal()
	a.viewComposePickerModal()
	a.viewBadgeWallModal()
	a.viewYearReviewModal()
	a.viewArticleSettingsModal()
	a.viewMoveArticleSheet()
	a.viewQuickPostModal()
	a.viewDeleteArticleDialog()
	a.viewFollowModal()
	a.viewEditSubscriptionModal()
	a.viewUnfollowDialog()
	a.viewGlobalSearchModal()
	a.viewRelatedArticlesModal()
	a.viewSiteSettingsModal()
	a.viewPublishModal()
	a.viewOfflineModal()
	a.viewOpenIPFSResourceSheet()
	a.viewFoldersModal()
	a.viewRemovedSitesModal()
	a.viewToolsModal()
	for _, plugin := range a.plugins {
		if a.pluginEnabled(plugin) && plugin.dialogs != nil {
			plugin.dialogs()
		}
	}
	a.viewTemplatePreviewSheet()
	a.viewUnsavedDialog()
	// Release embedded subscription WebView when leaving subscription mode or returning to Reader View.
	inSubMode := a.mode == viewToday || a.mode == viewUnread || a.mode == viewStarred || a.mode == viewSubscription
	if (!inSubMode || !a.subShowWebView) && a.subWebView != nil {
		a.destroySubWebView()
	}
	a.scheduleLayoutPrefsSave()
	for key, doc := range a.markdownDocuments {
		if doc.frame != a.markdownFrame {
			delete(a.markdownDocuments, key)
		}
	}
}

func (a *App) viewDashboardPane() {
	a.viewDashboardToolbar()
	a.viewDashboard()
}

func (a *App) viewCreateSiteModal() {
	pal := a.pal
	a.macSheet(&a.createSiteOpen, macSheetProps{
		Title:        a.t("dialog.createSite.title"),
		Width:        440,
		PrimaryText:  a.t("common.create"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		a.bindText(&a.newSiteName).input().Placeholder(a.t("dialog.createSite.namePlaceholder")).Key("modal-site-name").Label(a.t("dialog.createSite.nameLabel")).AutoFocus().Style(s.AlignSelf(s.Stretch))
		a.bindText(&a.newSiteAbout).area().Placeholder(a.t("dialog.createSite.aboutPlaceholder")).Lines(2, 4).Key("modal-site-about").Label(a.t("dialog.createSite.aboutLabel")).Style(s.AlignSelf(s.Stretch))
		if a.createSiteError != "" {
			ui.Text(a.createSiteError).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.danger))
		}
	}, func() {
		name := strings.TrimSpace(a.newSiteName)
		if name == "" {
			a.createSiteError = a.t("dialog.createSite.nameRequired")
			return
		}
		site, err := a.backend.CreateSite(name, strings.TrimSpace(a.newSiteAbout))
		if err != nil {
			a.createSiteError = err.Error()
			return
		}
		a.createSiteOpen = false
		a.createSiteError = ""
		a.Reload()
		a.selectSite(site.ID)
		a.setStatus(a.tf("status.siteCreated", site.Name))
	})
}
