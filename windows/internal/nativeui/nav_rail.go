package nativeui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
)

const navRailWidth float32 = 48

// viewNavRail renders the fixed leftmost vertical icon rail (Activity Bar),
// keeping core workspace navigation, quick tools, IPFS node status, and Global
// Settings always one click away—even when the sidebar drawer is collapsed.
func (a *App) viewNavRail() {
	pal := a.pal
	railBg := pal.prefsSidebar
	if pal.dark {
		railBg = pal.prefsSidebar
	}
	railBtn := func(key string, icon *ui.SVG, label, tip string, active bool) ui.Element {
		if tip == "" {
			tip = label
		}
		btn := ui.ButtonBase().Key(key).Label(label).
			Style(s.Width(34), s.Height(34), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(tip).Style(rowHoverTransition)
		fg := pal.secondary
		switch {
		case active:
			if pal.dark {
				btn.Style(s.Background(s.RGBA(255, 255, 255, 0.12)))
			} else {
				btn.Style(s.Background(s.RGBA(15, 23, 42, 0.08)))
			}
			fg = pal.ink
		default:
			btn.Style(interactiveBackground(pal))
		}
		btn.Style(s.TextColor(fg), s.Hover(s.TextColor(pal.ink)), s.FocusVisible(s.TextColor(pal.ink)), s.Pressed(s.TextColor(pal.ink)))
		btn.Children(func() {
			ui.Icon(icon).Style(s.Width(17), s.Height(17))
		})
		return btn
	}
	viewPluginButtons := func(position pluginRailPosition) {
		for _, plugin := range a.plugins {
			if plugin.rail != position || !a.pluginEnabled(plugin) {
				continue
			}
			title := a.t(plugin.title)
			active := a.mode == viewPlugin && a.activePlugin == plugin.id ||
				plugin.modalOpen != nil && plugin.modalOpen()
			railBtn("rail-plugin-"+plugin.id, plugin.icon(), title, title, active).OnClick(a.action(func() {
				a.openPlugin(plugin.id)
			}))
		}
	}
	rail := ui.Column().Key("nav-rail").Style(s.Width(navRailWidth), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Background(railBg), s.Align(s.Center), s.Padding(8, 0, 10, 0), s.Gap(6))
	rail.Children(func() {
		// Top primary navigation & quick tools.
		homeActive := a.mode == viewOverview && !a.toolsModal.open && !a.publicationHistory.open
		railBtn("rail-home", lucide.House(), a.t("nav.overview"), a.t("nav.overview"), homeActive).OnClick(a.action(func() {
			a.guardUnsaved(func() {
				a.mode = viewOverview
				a.editing = false
				a.clearStatus()
				a.Reload()
			})
		}))
		viewPluginButtons(pluginRailWorkspace)
		railBtn("rail-write", lucide.SquarePen(), a.t("toolbar.writePost"), a.t("toolbar.writePost"), a.editing).OnClick(a.action(func() {
			if a.mode == viewSite && a.selectedSiteID != "" {
				siteID := a.selectedSiteID
				a.guardUnsaved(func() { a.startNewDraft(siteID) })
			} else {
				a.guardUnsaved(func() { a.handleDashboardCompose() })
			}
		}))
		railBtn("rail-quick-post", lucide.MessageSquarePlus(), a.t("toolbar.quickPost"), a.t("toolbar.quickPost"), a.quickPostOpen).OnClick(a.action(a.openQuickPost))
		railBtn("rail-search", lucide.Search(), a.t("toolbar.searchPosts"), a.t("toolbar.searchPosts"), a.searchModalOpen).OnClick(a.action(func() {
			a.openGlobalSearch()
		}))
		// Publish Tasks button with live accent dot when a publication is active.
		_, _, _, _, pubActive := a.activePublishSummary()
		pubBtn := ui.ButtonBase().Key("rail-publish-tasks").Label(a.t("publish.tasks")).
			Style(s.Width(34), s.Height(34), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(a.t("publish.tasks")).Style(rowHoverTransition)
		pubFg := pal.secondary
		switch {
		case a.publicationHistory.open:
			if pal.dark {
				pubBtn.Style(s.Background(s.RGBA(255, 255, 255, 0.12)))
			} else {
				pubBtn.Style(s.Background(s.RGBA(15, 23, 42, 0.08)))
			}
			pubFg = pal.ink
		default:
			pubBtn.Style(interactiveBackground(pal))
		}
		pubBtn.Style(s.TextColor(pubFg), s.Hover(s.TextColor(pal.ink)), s.FocusVisible(s.TextColor(pal.ink)), s.Pressed(s.TextColor(pal.ink)))
		pubBtn.Children(func() {
			ui.Box().Style(s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(lucide.ListTodo()).Style(s.Width(17), s.Height(17))
				if pubActive {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Width(6), s.Height(6), s.Radius(3), s.Background(pal.accent))
				}
			})
		})
		pubBtn.OnClick(a.action(func() {
			a.openPlugin(publishTasksPluginID)
		}))
		ui.Box().Style(s.Width(20), s.Height(0.5), s.Margin(2, 0, 2, 0), s.Background(pal.line))
		viewPluginButtons(pluginRailTools)
		trashActive := a.toolsModal.open && a.toolsModal.tab == toolsTabTrash
		railBtn("rail-trash", lucide.Trash2(), a.t("menu.trash"), a.t("menu.trash"), trashActive).OnClick(a.action(func() {
			a.openToolsModal(toolsTabTrash)
		}))
		// Flexible draggable spacer separating top nav from bottom utilities.
		ui.Box().Style(s.Grow(1), s.MinHeight(12), s.AlignSelf(s.Stretch)).DragWindow()
		// Bottom utility group: IPFS status popover + Global Settings.
		dotColor := pal.green
		ipfsLabel := a.t("ipfs.online")
		st := a.ipfsModal.status
		switch {
		case st.Disabled:
			dotColor = pal.muted
			ipfsLabel = a.t("ipfs.disabled")
		case st.Running && st.Online:
			dotColor = pal.green
			if st.Peers > 0 {
				ipfsLabel = a.tf("ipfs.onlinePeers", st.Peers)
			}
		case st.Running:
			dotColor = pal.amber
			ipfsLabel = a.t("ipfs.local")
		default:
			dotColor = pal.danger
			ipfsLabel = a.t("ipfs.offline")
		}
		ipfsBtn := ui.ButtonBase().Key("sys-ipfs").Label(a.t("ipfs.node")).
			Style(s.Width(34), s.Height(34), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(ipfsLabel + " · " + a.t("ipfs.viewStatus")).Style(rowHoverTransition)
		ipfsFg := pal.secondary
		if a.ipfsModal.open {
			ipfsBtn.Style(s.Background(pal.active))
			ipfsFg = pal.ink
		} else {
			ipfsBtn.Style(s.Hover(s.Background(pal.hover)), s.FocusVisible(s.Background(pal.hover)))
		}
		ipfsBtn.Style(s.TextColor(ipfsFg), s.Hover(s.TextColor(pal.ink)), s.FocusVisible(s.TextColor(pal.ink)))
		ipfsBtn.Children(func() {
			ui.Box().Style(s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(lucide.Globe()).Style(s.Width(17), s.Height(17))
				ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Right(0), s.Width(7), s.Height(7), s.Radius(3.5), s.Background(dotColor), s.BorderWidth(1.5), s.BorderColor(railBg))
			})
		})
		// Both popovers live in the rail. Refresh that pane without replacing
		// the active editor and its inactive text controls.
		ipfsBtn.OnClick(func() {
			a.settingsPopoverOpen = false
			a.ipfsModal.open = !a.ipfsModal.open
			if a.ipfsModal.open {
				a.refreshIPFSModal()
			}
			a.Refresh()
		})
		settingsPlugin, pluginTab := a.pluginForSettingsTab(a.toolsModal.tab)
		settingsActive := a.settingsPopoverOpen || (a.toolsModal.open && a.toolsModal.tab != toolsTabTrash &&
			(!pluginTab || settingsPlugin.rail == pluginRailHidden))
		settingsBtn := railBtn("sidebar-open-settings", lucide.Settings(), a.t("nav.settings"), a.t("nav.appSettings"), settingsActive)
		settingsBtn.OnClick(func() {
			a.ipfsModal.open = false
			a.settingsPopoverOpen = !a.settingsPopoverOpen
			a.Refresh()
		})
	})
	// Keep both popovers flush with the rail divider.
	railPopover := func(open *bool, content func()) {
		ui.PopoverBase(rail, bindValue(open, a.Refresh), func(panel ui.Element) {
			panel.Style(
				s.Padding(6), s.Radius(10), s.Background(pal.prefsCard),
				s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder),
				s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: pal.shadowColor}),
			).Children(content)
		}, ui.Placement{Side: ui.SideRight, Align: s.End, Offset: -1})
	}
	railPopover(&a.ipfsModal.open, a.viewIPFSPopoverContent)
	railPopover(&a.settingsPopoverOpen, a.viewRailSettingsPopoverContent)
}

func (a *App) viewRailSettingsPopoverContent() {
	pal := a.pal
	popRow := func(key string, icon *ui.SVG, label, shortcut string, onClick func()) {
		row := interactiveRow(key, label, s.Transparent, pal.hover, pal.active).
			Style(s.MinHeight(30), s.Radius(6), s.Padding(4, 10, 4, 10)).
			Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
					if icon != nil {
						ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(pal.secondary), s.NoShrink(true))
					}
					ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(12.5), s.TextColor(pal.ink), s.Grow(1), s.NoWrap(true))
					if shortcut != "" {
						ui.Text(shortcut).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.muted), s.NoWrap(true), s.NoShrink(true))
					}
				})
			})
		row.OnClick(a.action(func() {
			a.settingsPopoverOpen = false
			onClick()
		}))
	}
	ui.Column().Style(s.Width(200), s.Padding(2), s.Gap(4)).Children(func() {
		// Common setting 1: Inline language switcher.
		ui.Column().Style(s.Padding(4, 6, 4, 6), s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(lucide.Globe()).Style(s.Width(13), s.Height(13), s.TextColor(pal.muted), s.NoShrink(true))
				ui.Text(a.t("menu.language")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(500), s.TextColor(pal.muted))
			})
			locales := SupportedLocales()
			trackBg := s.RGBA(15, 23, 42, 0.055)
			pillBg := s.Hex("#ffffff")
			pillShadow := s.RGBA(15, 23, 42, 0.08)
			if pal.dark {
				trackBg = s.RGBA(255, 255, 255, 0.06)
				pillBg = s.RGBA(255, 255, 255, 0.14)
				pillShadow = s.RGBA(0, 0, 0, 0.24)
			}
			ui.Row().Key("rail-locale-seg").Style(s.AlignSelf(s.Stretch), s.Padding(2), s.Radius(7), s.Background(trackBg), s.Gap(2), s.Align(s.Center)).Children(func() {
				for _, loc := range locales {
					label := LocaleDisplayName(loc)
					active := a.Locale() == loc
					fg := pal.prefsSecondary
					if active {
						fg = pal.prefsInk
					}
					btn := ui.ButtonBase().Key("rail-locale-"+string(loc)).Label(label).
						Style(s.Grow(1), s.MinWidth(0), s.Height(24), s.Padding(0, 3, 0, 3), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Style(rowHoverTransition)
					if active {
						btn.Style(s.Background(pillBg)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: pillShadow}))
					} else {
						btn.Style(s.Hover(s.Background(pal.hover)), s.FocusVisible(s.Background(pal.hover)))
					}
					btn.Children(func() {
						txt := ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(fg), s.NoWrap(true))
						if active {
							txt.Style(s.FontWeight(600))
						}
					})
					btn.OnClick(a.action(func() {
						if !active {
							a.SetLocale(loc)
							a.setStatus(a.tf("status.languageSwitched", label))
						}
					}))
				}
			})
		})
		// Common setting 2: Prevent system sleep toggle.
		if a.backend != nil {
			preventSleep := a.backend.PreventSleep()

			ui.Box().Style(s.Padding(4, 6, 4, 6), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Checkbox(bindValue(&preventSleep, a.action(func() {
					if err := a.backend.SetPreventSleep(preventSleep); err != nil {
						a.setError(a.tf("status.preventSleepErr", err.Error()))
					} else if preventSleep {
						a.setStatus(a.t("status.preventSleepOn"))
					} else {
						a.setStatus(a.t("status.preventSleepOff"))
					}
				})), a.t("menu.preventSleep")).Key("rail-prevent-sleep")
			})
		}
		ui.Box().Style(s.Padding(2, 0, 2, 0), s.AlignSelf(s.Stretch)).Children(func() { hairlineH(pal) })
		popRow("rail-refresh-data", lucide.RefreshCw(), a.t("menu.refreshData"), "", func() {
			a.Reload()
			a.setStatus(a.t("status.dataRefreshed"))
		})
		popRow("rail-check-updates", lucide.Download(), a.t("update.check"), "", func() {
			a.openToolsModal(toolsTabGeneral)
		})
		ui.Box().Style(s.Padding(2, 0, 2, 0), s.AlignSelf(s.Stretch)).Children(func() { hairlineH(pal) })
		popRow("rail-more-settings", lucide.Settings(), a.t("menu.moreSettings"), "Ctrl+,", func() {
			a.openToolsModal(toolsTabGeneral)
		})
	})
}
