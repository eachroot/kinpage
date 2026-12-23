package nativeui

import (
	"cmp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rsc.io/qr"

	"windows/internal/lucide"
	"windows/internal/remoteworkspace"
)

const remoteWorkspacePluginID = "kinpage.kinlink"

type remoteWorkspaceBackend interface {
	RemoteWorkspaceStatus() (remoteworkspace.Status, error)
	DefaultRemoteRelay() string
	SetRemoteWorkspacePaused(bool) error
	ConfigureRemoteWorkspace(string) error
	NewRemotePairing() (remoteworkspace.Pairing, error)
	RevokeRemoteDevice(string) error
}

type remoteWorkspaceState struct {
	relay         string
	pairing       remoteworkspace.Pairing
	bitmap        *ui.Bitmap
	confirmRevoke bool
	revoke        remoteworkspace.Device
}

func (a *App) registerRemoteWorkspacePlugin(backend remoteWorkspaceBackend) {
	a.plugins = append(a.plugins, nativePlugin{
		id: remoteWorkspacePluginID, title: "settings.remote.title", description: "settings.remote.summary",
		icon:             lucide.Smartphone,
		start:            func() error { return backend.SetRemoteWorkspacePaused(false) },
		restoreOnStartup: true,
		stop: func() {
			_ = backend.SetRemoteWorkspacePaused(true)
			a.toolsModal.remote = remoteWorkspaceState{}
		},
		configure: func() {
			if a.toolsModal.tab != toolsTabRemote {
				a.openToolsModal(toolsTabRemote)
			}
		},
		dialogs: a.viewRevokeRemoteDevice,
		settings: &nativePluginSettings{
			tab: toolsTabRemote, targetID: "global-remote-workspace",
			keywords: []string{"kinlink", "邻通", "鄰通", "phone", "relay", "pairing", "qr", "远程", "遠端", "配对", "配對", "中继", "中繼"},
			view:     a.viewRemoteWorkspace,
			refresh: func() {
				if status, err := backend.RemoteWorkspaceStatus(); err == nil {
					a.toolsModal.remote.relay = cmp.Or(status.Relay, backend.DefaultRemoteRelay())
				}
			},
		},
	})
}

func (a *App) viewRemoteWorkspace() {
	backend, ok := a.backend.(remoteWorkspaceBackend)
	if !ok {
		return
	}
	status, err := backend.RemoteWorkspaceStatus()
	pal := a.pal
	if err != nil {
		ui.Text(err.Error()).Style(s.FontSize(12), s.TextColor(pal.danger))
		return
	}
	m := &a.toolsModal
	state := &m.remote
	macHighlightCard(pal, m.highlightID == "global-remote-workspace", func() {
		label, dot := a.t("settings.remote.off"), pal.muted
		if status.Connected {
			label, dot = a.t("settings.remote.online"), pal.green
		} else if status.Relay != "" {
			label = a.t("settings.remote.reconnecting")
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(dot))
			ui.Text(label).Style(s.Font(macPlanetFont), s.FontWeight(600), s.FontSize(13), s.TextColor(pal.prefsInk))
		})
		address := a.bindText(&state.relay)
		macField(a.t("settings.remote.address"), "", pal, func() {
			address.input().Placeholder("https://").Key("remote-relay-address").Style(s.AlignSelf(s.Stretch))
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Dynamic(func() {
				origin := strings.TrimSpace(address.Get())
				if origin != "" && origin != status.Relay {
					macSecondaryButton("remote-relay-connect", a.t("settings.remote.enable"), pal).OnClick(a.action(func() {
						a.setRemoteRelay(backend, origin)
					}))
				}
			})
			if status.Relay != "" {
				macSecondaryButton("remote-relay-off", a.t("settings.remote.disable"), pal).OnClick(a.action(func() {
					if err := a.setPluginEnabled(remoteWorkspacePluginID, false); err != nil {
						m.err = err.Error()
					}
				}))
			}
			if status.Connected {
				macSecondaryButton("remote-relay-pair", a.t("settings.remote.newPairing"), pal).OnClick(a.action(func() {
					a.generateRemoteQR(backend)
				}))
			}
		})
	})
	if state.bitmap != nil && status.Connected && status.PairingEnd.Equal(state.pairing.ExpiresAt) && time.Now().Before(status.PairingEnd) {
		macInsetCard(pal, func() {
			ui.Text(a.tf("settings.remote.scan", status.PairingEnd.Local().Format("15:04"))).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.prefsInk))
			ui.Image(state.bitmap).Style(s.Width(260), s.Height(260))
			macSecondaryButton("remote-copy-link", a.t("settings.remote.copy"), pal).OnClick(a.action(func() {
				a.copyToClipboard(state.pairing.Link, a.t("settings.remote.copied"))
			}))
		})
	}
	macInsetCard(pal, func() {
		ui.Text(a.t("settings.remote.devices")).Style(s.Font(macPlanetFont), s.FontWeight(600), s.FontSize(13), s.TextColor(pal.prefsInk))
		if len(status.Devices) == 0 {
			ui.Text(a.t("settings.remote.noDevices")).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.muted))
		}
		for _, device := range status.Devices {
			ui.Row().Key(device.ID).Style(s.Gap(12), s.Align(s.Center), s.Justify(s.SpaceBetween), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(device.Name).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.prefsInk))
					ui.Text(device.PairedAt.Local().Format("2006-01-02 15:04")).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.muted))
				})
				macSecondaryButton("remote-device-revoke-"+device.ID, a.t("settings.remote.revoke"), pal).OnClick(a.action(func() {
					state.revoke, state.confirmRevoke = device, true
				}))
			})
		}
	})
}

func (a *App) setRemoteRelay(backend remoteWorkspaceBackend, origin string) {
	m := &a.toolsModal
	if err := backend.ConfigureRemoteWorkspace(origin); err != nil {
		m.err = err.Error()
		return
	}
	status, _ := backend.RemoteWorkspaceStatus()
	m.remote.relay, m.remote.bitmap, m.err = status.Relay, nil, ""
}

func (a *App) generateRemoteQR(backend remoteWorkspaceBackend) {
	m := &a.toolsModal
	pairing, err := backend.NewRemotePairing()
	if err == nil {
		var encoded *qr.Code
		encoded, err = qr.Encode(pairing.Link, qr.M)
		if err == nil {
			m.remote.bitmap, err = ui.DecodeBitmap(encoded.PNG())
		}
	}
	if err != nil {
		m.err = err.Error()
		return
	}
	m.remote.pairing, m.err = pairing, ""
}

func (a *App) viewRevokeRemoteDevice() {
	m := &a.toolsModal
	if !m.open || !m.remote.confirmRevoke {
		return
	}
	a.macConfirmSheet(&m.remote.confirmRevoke, a.t("settings.remote.revoke"),
		a.tf("settings.remote.revokeConfirm", m.remote.revoke.Name), a.t("common.cancel"),
		a.t("settings.remote.revoke"), true, a.pal, func() {
			if err := a.backend.(remoteWorkspaceBackend).RevokeRemoteDevice(m.remote.revoke.ID); err != nil {
				m.err = err.Error()
			} else {
				m.err = ""
			}
		})
}
