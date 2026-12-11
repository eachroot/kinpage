package nativeui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/localapi"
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

func (a *App) viewToolsLocalAPI(c *ui.Context) {
	pal := a.pal
	m := &a.toolsModal
	api := &m.api
	state, dot := a.t("tools.api.stateStopped"), pal.muted
	if api.status.Running {
		state, dot = a.tf("tools.api.stateRunning", api.status.Port), pal.green
	}
	macHighlightCard(c, pal, m.highlightID == "global-api-port", func() {
		ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).AlignSelf(ui.Stretch).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Size(8, 8).Radius(4).Background(dot)
				ui.Text(c, a.tf("tools.api.statusPrefix", state)).Font(macPlanetFont).FontWeight(600).FontSize(13).TextColor(pal.prefsInk)
			})
			ui.Row(c).Gap(6).Children(func() {
				if macSecondaryButton(c, "api-edit-btn", a.t("common.configure"), pal) {
					a.openAPIConfigSheet()
				}
				if len(api.status.Logs) > 0 && macSecondaryButton(c, "api-clear-logs", a.t("tools.api.clearLogs"), pal) {
					a.backend.ClearLocalAPILogs()
					a.refreshLocalAPISettings()
				}
			})
		})
		if api.startError != "" {
			ui.Text(c, api.startError).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	})
	if len(api.status.Logs) > 0 {
		macInsetCard(c, pal, func() {
			for i, entry := range api.status.Logs {
				ui.Text(c.Key(fmt.Sprintf("api-log-%d", i)), fmt.Sprintf("%s %s %s -> %d (%dms)", entry.Time, entry.Method, entry.Path, entry.Status, entry.DurationMs)).Font(macPlanetFont).FontSize(11).TextColor(pal.muted)
			}
		})
	}
}

func (a *App) viewToolsAPIConfigSheet(c *ui.Context) {
	pal := a.pal
	m := &a.toolsModal
	api := &m.api
	if !m.open {
		api.configOpen, api.passcode = false, ""
		return
	}
	submitted := macSheet(c, &api.configOpen, macSheetProps{
		Title:        a.t("settings.api.modalTitle"),
		Width:        480,
		PrimaryText:  a.t("tools.api.saveAndStartBtn"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(c, pal, func() {
			macField(c, a.t("tools.api.portPlaceholder"), "", pal, func() {
				ui.TextInput(c.Key("api-port"), &api.port).AutoFocus().AlignSelf(ui.Stretch)
			})
			ui.Checkbox(c.Key("api-auth"), &api.auth, a.t("tools.api.authCheck"))
			ui.Row(c).Gap(12).AlignSelf(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("tools.api.userField"), "", pal, func() { ui.TextInput(c.Key("api-user"), &api.username).AlignSelf(ui.Stretch) })
				})
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					macField(c, a.t("tools.api.passField"), "", pal, func() { ui.TextInput(c.Key("api-pass"), &api.passcode).Password().AlignSelf(ui.Stretch) })
				})
			})
		})
		if m.err != "" {
			ui.Text(c, m.err).Font(macPlanetFont).FontSize(12).TextColor(pal.danger)
		}
	})
	if !api.configOpen {
		api.passcode = ""
	}
	if !submitted {
		return
	}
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
}
