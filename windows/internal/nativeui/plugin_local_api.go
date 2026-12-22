package nativeui

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/localapi"
	"windows/internal/lucide"
)

const localAPIPluginID = "kinpage.local-api"

type localAPISettingsState struct {
	status     localapi.Status
	startError string
	configOpen bool
	port       string
	auth       bool
	username   string
	passcode   string
}

func (a *App) registerLocalAPIPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: localAPIPluginID, title: "menu.localAPI", description: "plugins.localAPIDesc",
		icon: lucide.Terminal, start: a.startLocalAPIPlugin, stop: a.stopLocalAPIPlugin,
		restoreOnStartup: true,
		configure:        a.openAPIConfigSheet,
		dialogs:          a.viewToolsAPIConfigSheet,
		settings: &nativePluginSettings{
			tab: toolsTabAPI, targetID: "global-api-port",
			keywords: []string{"api", "rest", "port", "http", "auth", "passcode", "端口", "接口", "认证", "监听", "連接埠", "驗證"},
			view:     a.viewToolsLocalAPI, refresh: a.refreshLocalAPISettings,
		},
	})
}

func (a *App) startLocalAPIPlugin() error {
	a.toolsModal.api.startError = ""
	if err := a.backend.StartLocalAPIPlugin(); err != nil {
		// Keep the enabled plugin's settings accessible so an occupied port can
		// be fixed without editing the configuration file.
		a.toolsModal.api.startError = err.Error()
		a.setError(err.Error())
	}
	return nil
}

func (a *App) stopLocalAPIPlugin() {
	a.toolsModal.api = localAPISettingsState{}
	a.backend.StopLocalAPIPlugin()
}

func (a *App) refreshLocalAPISettings() {
	m := &a.toolsModal
	status, err := a.backend.LocalAPIStatus()
	if err != nil {
		m.err = err.Error()
		return
	}
	m.api.status = status
}

func (a *App) openAPIConfigSheet() {
	if !a.pluginEnabledByID(localAPIPluginID) {
		return
	}
	m := &a.toolsModal
	api := &m.api
	api.port = strconv.Itoa(api.status.Port)
	api.auth, api.username = api.status.AuthEnabled, api.status.Username
	api.passcode, m.err = "", ""
	api.configOpen = true
}

func (a *App) viewToolsLocalAPI() {
	pal := a.pal
	m := &a.toolsModal
	api := &m.api
	state, dot := a.t("tools.api.stateStopped"), pal.muted
	if api.status.Running {
		state, dot = a.tf("tools.api.stateRunning", api.status.Port), pal.green
	}
	macHighlightCard(pal, m.highlightID == "global-api-port", func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(dot))
				ui.Text(a.tf("tools.api.statusPrefix", state)).Style(s.Font(macPlanetFont), s.FontWeight(600), s.FontSize(13), s.TextColor(pal.prefsInk))
			})
			ui.Row().Style(s.Gap(6)).Children(func() {
				macSecondaryButton("api-edit-btn", a.t("common.configure"), pal).OnClick(a.action(func() {
					a.openAPIConfigSheet()
				}))
				if len(api.status.Logs) > 0 {
					macSecondaryButton("api-clear-logs", a.t("tools.api.clearLogs"), pal).OnClick(a.action(func() {
						a.backend.ClearLocalAPILogs()
						a.refreshLocalAPISettings()
					}))
				}
			})
		})
		if api.startError != "" {
			ui.Text(api.startError).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.danger))
		}
	})
	if len(api.status.Logs) > 0 {
		macInsetCard(pal, func() {
			for i, entry := range api.status.Logs {
				ui.Textf("%s %s %s -> %d (%dms)", entry.Time, entry.Method, entry.Path, entry.Status, entry.DurationMs).Key(fmt.Sprintf("api-log-%d", i)).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.muted))
			}
		})
	}
}

func (a *App) viewToolsAPIConfigSheet() {
	pal := a.pal
	m := &a.toolsModal
	api := &m.api
	if !m.open {
		api.configOpen, api.passcode = false, ""
		return
	}
	a.macSheet(&api.configOpen, macSheetProps{
		Form:         []string{m.err, strconv.FormatBool(api.auth)},
		Title:        a.t("settings.api.modalTitle"),
		Width:        480,
		PrimaryText:  a.t("tools.api.saveAndStartBtn"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("tools.api.portPlaceholder"), "", pal, func() {
				a.bindText(&api.port).initialInput().Key("api-port").Style(s.AlignSelf(s.Stretch))
			})
			ui.Checkbox(bindValue(&api.auth, a.Refresh), a.t("tools.api.authCheck")).Key("api-auth")
			ui.Row().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("tools.api.userField"), "", pal, func() {
						a.bindText(&api.username).input().Key("api-user").Style(s.AlignSelf(s.Stretch))
					})
				})
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("tools.api.passField"), "", pal, func() {
						a.bindText(&api.passcode).input().Password(true).Key("api-pass").Style(s.AlignSelf(s.Stretch))
					})
				})
			})
		})
		if m.err != "" {
			ui.Text(m.err).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.danger))
		}
	}, func() {
		port, err := strconv.Atoi(strings.TrimSpace(api.port))
		if err != nil {
			m.err = a.t("tools.api.portIntErr")
			return
		}
		status, err := a.backend.ConfigureLocalAPI(port, api.auth, strings.TrimSpace(api.username), api.passcode)
		if err != nil {
			if status.Port > 0 {
				api.status, api.startError = status, err.Error()
				api.passcode = ""
			}
			m.err = err.Error()
			return
		}
		api.status, api.startError, api.passcode, api.configOpen = status, "", "", false
		m.err, m.msg = "", a.t("tools.api.savedMsg")
	})
	if !api.configOpen {
		api.passcode = ""
	}
}
