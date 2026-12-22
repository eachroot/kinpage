package nativeui

import (
	"context"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/updates"
)

type updateOperation struct {
	download bool
	silent   bool
	cancel   context.CancelFunc
	done     chan updateOutcome
}

type updateOutcome struct {
	check *updates.CheckInfo
	path  string
	err   error
}

type updateSettingsState struct {
	info       updates.SettingsInfo
	loaded     bool
	configOpen bool
	feedURL    string
	key        string
	auto       bool
	configErr  string
	check      *updates.CheckInfo
	downloaded bool
	opErr      string
	operation  *updateOperation
}

func (a *App) loadUpdateSettings() {
	m := &a.updateSettings
	if m.loaded || a.backend == nil {
		return
	}
	m.loaded = true
	info, err := a.backend.UpdateSettings()
	m.info = info
	if err != nil {
		m.opErr = err.Error()
	}
}

// CheckUpdatesOnStartup honors the user's saved trust configuration and opt-in.
func (a *App) CheckUpdatesOnStartup() {
	a.loadUpdateSettings()
	if a.updateSettings.info.Configured && a.updateSettings.info.Settings.AutoCheck {
		a.startUpdateOperation(false, true)
	}
}

func (a *App) startUpdateOperation(download, silent bool) {
	m := &a.updateSettings
	if a.backend == nil || m.operation != nil || !m.info.Configured || a.taskContext().Err() != nil {
		return
	}
	var selected updates.CheckInfo
	if download {
		if m.check == nil || !m.check.Available {
			return
		}
		selected = *m.check
	} else {
		m.check = nil
	}
	m.downloaded = false
	m.opErr = ""
	ctx, cancel := context.WithCancel(a.taskContext())
	task := &updateOperation{download: download, silent: silent, cancel: cancel, done: make(chan updateOutcome, 1)}
	m.operation = task
	backend, invalidate := a.backend, a.invalidateWindow
	go func() {
		defer cancel()
		var result updateOutcome
		if download {
			result.path, result.err = backend.DownloadUpdateContext(ctx, selected.Version, selected.SHA256)
		} else {
			value, err := backend.CheckUpdatesContext(ctx)
			result.check, result.err = &value, err
		}
		task.done <- result
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
}

func (a *App) finishUpdateOperation() {
	m := &a.updateSettings
	task := m.operation
	if task == nil {
		return
	}
	select {
	case result := <-task.done:
		m.operation = nil
		if result.err != nil {
			m.opErr = result.err.Error()
			if !task.silent {
				a.setError(a.tf("update.failed", m.opErr))
			}
			return
		}
		if task.download {
			m.downloaded = result.path != ""
			a.setStatus(a.t("update.downloaded"))
		} else {
			m.check = result.check
			if m.check.Available {
				a.setStatus(a.tf("update.available", m.check.Version))
			} else if !task.silent {
				a.setStatus(a.t("update.current"))
			}
		}
	default:
	}
}

func (a *App) openUpdateConfig() {
	m := &a.updateSettings
	m.feedURL, m.key, m.auto = m.info.Settings.FeedURL, m.info.Settings.PublicKey, m.info.Settings.AutoCheck
	m.configErr = ""
	m.configOpen = true
}

func (a *App) viewUpdateSettingsCard() {
	if a.backend == nil {
		return
	}
	a.loadUpdateSettings()
	m, pal := &a.updateSettings, a.pal
	macHighlightCard(pal, a.toolsModal.highlightID == "global-update", func() {
		ui.Column().Style(s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text(a.t("update.title")).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(pal.prefsInk))
			if m.info.CurrentVersion != "" {
				ui.Text(a.tf("update.version", m.info.CurrentVersion)).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted))
			}
			if m.operation != nil {
				progress := a.t("update.checking")
				if m.operation.download {
					progress = a.t("update.downloading")
				}
				ui.Text(progress).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.muted))
			} else if m.opErr != "" {
				ui.Text(m.opErr).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.danger))
			} else if m.downloaded {
				ui.Text(a.t("update.downloaded")).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.prefsMuted))
			} else if m.check != nil {
				status := a.t("update.current")
				if m.check.Available {
					status = a.tf("update.available", m.check.Version)
				}
				ui.Text(status).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.prefsMuted))
			} else if !m.info.Configured {
				ui.Text(a.t("update.noSource")).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.prefsMuted))
			}
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				if m.operation != nil {
					macSecondaryButton("cancel-update", a.t("common.cancel"), pal).OnClick(a.action(func() {
						m.operation.cancel()
						a.backend.CancelUpdateOperation()
						m.operation = nil
						m.check = nil
					}))
					return
				}
				macSecondaryButton("check-update", a.t("update.check"), pal).OnClick(a.action(func() {
					if m.info.Configured {
						a.startUpdateOperation(false, false)
					} else {
						a.openUpdateConfig()
					}
				}))
				macSecondaryButton("configure-update", a.t("update.configure"), pal).OnClick(a.action(func() {
					a.openUpdateConfig()
				}))
				if m.downloaded {
					macSecondaryButton("show-update", a.t("update.reveal"), pal).OnClick(a.action(func() {
						if err := a.backend.RevealDownloadedUpdate(); err != nil {
							m.opErr = err.Error()
						}
					}))
				} else if m.check != nil && m.check.Available {
					macPrimaryButtonSmall("download-update", a.t("update.download"), pal).OnClick(a.action(func() {
						a.startUpdateOperation(true, false)
					}))
				}
			})
		})
	})
}

func (a *App) viewUpdateConfigSheet() {
	m, pal := &a.updateSettings, a.pal
	a.macSheet(&m.configOpen, macSheetProps{
		Title:        a.t("update.configure"),
		Width:        500,
		PrimaryText:  a.t("update.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(a.t("update.trustHint")).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.muted))
		macField(a.t("update.feed"), "", pal, func() {
			a.bindText(&m.feedURL).input().Key("update-feed").Label(a.t("update.feed")).Style(s.AlignSelf(s.Stretch))
		})
		macField(a.t("update.publicKey"), "", pal, func() {
			a.bindText(&m.key).input().Key("update-key").Label(a.t("update.publicKey")).Style(s.AlignSelf(s.Stretch))
		})
		ui.Checkbox(bindValue(&m.auto, a.Refresh), a.t("update.autoCheck")).Key("update-on-start")
		if m.configErr != "" {
			ui.Text(m.configErr).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.danger))
		}
	}, func() {
		info, err := a.backend.SaveUpdateSettings(strings.TrimSpace(m.feedURL), strings.TrimSpace(m.key), m.auto)
		if err != nil {
			m.configErr = err.Error()
			return
		}
		m.info, m.check, m.downloaded, m.opErr = info, nil, false, ""
		m.configOpen = false
	})
}
