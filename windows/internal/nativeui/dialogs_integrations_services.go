package nativeui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/services"
)

func (a *App) integrationReadError(name string) {
	ui.Text(a.tf("int.srv.loadErr", name)).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(a.pal.danger))
}

func (a *App) disableServiceButton(kind, label string) {
	m := &a.integrations
	macSecondaryButton("srv-disable-"+kind, a.t("int.srv.disable")+" "+label, a.pal).OnClick(a.action(func() {
		var err error
		if kind == "pinnable" {
			err = a.backend.ConfigurePinnable(m.siteID, "")
		} else {
			err = a.backend.ConfigureService(m.siteID, kind, "", "")
		}
		if err != nil {
			m.err = err.Error()
			return
		}
		switch kind {
		case "plausible":
			m.saved.Plausible = false
			m.plausibleToken = ""
		case "filebase":
			m.saved.Filebase = false
			m.filebaseToken = ""
		case "pinnable":
			m.saved.Pinnable = false
			m.pinnableEndpoint = ""
		}
		m.err = ""
		delete(m.saved.ReadErrors, kind)
		m.msg = a.tf("int.srv.disabled", label)
	}))
}

func (a *App) viewPlausibleConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.plausibleModalOpen, macSheetProps{
		Form: []string{m.siteID},
		OnCancel: func() {
			m.plausibleToken = ""
			m.plausibleDomain = m.saved.PlausibleDomain
			m.plausibleScriptID = m.saved.PlausibleScriptID
			m.plausibleServer = m.saved.PlausibleServer
		},
		Title:        a.t("int.srv.plausibleModal"),
		Width:        480,
		PrimaryText:  a.t("int.srv.savePlausible"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			ui.Row().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("int.srv.domain"), "", pal, func() {
						a.bindText(&m.plausibleDomain).input().Label("Plausible " + a.t("int.srv.domain")).Key("srv-pl-dom").Style(s.AlignSelf(s.Stretch))
					})
				})
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField("Script ID", "", pal, func() {
						a.bindText(&m.plausibleScriptID).input().Key("srv-pl-sid").Style(s.AlignSelf(s.Stretch))
					})
				})
			})
			ui.Row().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField("API Key", "", pal, func() {
						a.bindText(&m.plausibleToken).input().Password(true).Label("Plausible API Key").Key("srv-pl-tok").Style(s.AlignSelf(s.Stretch))
					})
				})
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("int.srv.server"), "", pal, func() {
						a.bindText(&m.plausibleServer).input().Placeholder("https://plausible.io").Label("Plausible " + a.t("int.srv.server")).Key("srv-pl-srv").Style(s.AlignSelf(s.Stretch))
					})
				})
			})
		})
		a.formError(&m.err)
	}, func() {
		if err := a.backend.ConfigurePlausibleAt(m.siteID, strings.TrimSpace(m.plausibleDomain), strings.TrimSpace(m.plausibleToken), strings.TrimSpace(m.plausibleScriptID), strings.TrimSpace(m.plausibleServer)); err != nil {
			m.err = err.Error()
		} else {
			m.saved.Plausible = true
			m.saved.PlausibleDomain = strings.TrimSpace(m.plausibleDomain)
			m.saved.PlausibleServer = strings.TrimSpace(m.plausibleServer)
			m.saved.PlausibleScriptID = strings.TrimSpace(m.plausibleScriptID)
			m.plausibleToken = ""
			m.err = ""
			m.msg = a.t("int.srv.savedPlausible")
			m.plausibleModalOpen = false
		}
	})
}

func (a *App) viewFilebaseConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.filebaseModalOpen, macSheetProps{
		Form:         []string{m.siteID},
		OnCancel:     func() { m.filebaseToken = ""; m.filebaseBucket = m.saved.FilebaseBucket },
		Title:        a.t("int.srv.filebaseModal"),
		Width:        460,
		PrimaryText:  a.t("int.srv.saveFilebase"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("int.srv.filebasePinName"), "", pal, func() {
				a.bindText(&m.filebaseBucket).input().Label(a.t("int.srv.filebasePinName")).Key("srv-fb-name").Style(s.AlignSelf(s.Stretch))
			})
			macField("Filebase Token", "", pal, func() {
				a.bindText(&m.filebaseToken).input().Password(true).Label("Filebase Token").Key("srv-fb-tok").Style(s.AlignSelf(s.Stretch))
			})
		})
		a.formError(&m.err)
	}, func() {
		if strings.TrimSpace(m.filebaseToken) == "" {
			if m.saved.Filebase && strings.TrimSpace(m.filebaseBucket) == m.saved.FilebaseBucket {
				m.filebaseModalOpen = false
				m.err = ""
				return
			}
			m.err = a.t("int.srv.secretRequired")
			return
		}
		if err := a.backend.ConfigureService(m.siteID, "filebase", strings.TrimSpace(m.filebaseBucket), strings.TrimSpace(m.filebaseToken)); err != nil {
			m.err = err.Error()
		} else {
			m.saved.Filebase = true
			m.saved.FilebaseBucket = strings.TrimSpace(m.filebaseBucket)
			m.filebaseToken = ""
			m.err = ""
			m.msg = a.t("int.srv.savedFilebase")
			m.filebaseModalOpen = false
		}
	})
}

func (a *App) kinpinStatusLabel(status string) (string, s.Color) {
	pal := a.pal
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pending":
		return a.t("int.srv.kinpinStatus.pending"), pal.amber
	case "syncing":
		return a.t("int.srv.kinpinStatus.syncing"), pal.amber
	case "ready":
		return a.t("int.srv.kinpinStatus.ready"), pal.green
	case "degraded":
		return a.t("int.srv.kinpinStatus.degraded"), pal.amber
	case "error":
		return a.t("int.srv.kinpinStatus.error"), pal.danger
	default:
		return "", pal.green
	}
}

func (a *App) viewKinPinServiceCard(pal macPalette, m *integrationsModalState) {
	if !m.kinpinConfigured {
		settingsEmptyState("srv-kp-empty-add", lucide.Upload(), a.t("int.srv.kinpinEmpty"), a.t("common.add"), pal).OnClick(a.action(func() {
			m.err = ""
			m.kinpinTestMsg = ""
			m.kinpinTestErr = ""
			m.openKinPinEditor()
		}))
		return
	}
	dotColor := pal.green
	statusLabel := ""
	if m.kinpinStatus != nil {
		statusLabel, dotColor = a.kinpinStatusLabel(m.kinpinStatus.Status)
	}
	macInsetCard(pal, func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(dotColor), s.NoShrink(true))
					ui.Text("KinPin").Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(pal.prefsInk))
					if statusLabel != "" {
						ui.Box().Style(s.Padding(1, 7, 1, 7), s.Radius(99), s.Background(dotColor.Alpha(0.14))).Children(func() {
							ui.Text(statusLabel).Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(500), s.TextColor(dotColor), s.NoWrap(true))
						})
					}
				})
				meta := strings.TrimSpace(m.kinpinSlug)
				if srv := strings.TrimSpace(m.kinpinServer); srv != "" {
					if meta != "" {
						meta += " · " + srv
					} else {
						meta = srv
					}
				}
				if meta != "" {
					ui.Text(meta).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.MaxLines(1), s.Ellipsis("…"))
				}
			})
			ui.Row().Style(s.Gap(6), s.NoShrink(true)).Children(func() {
				macSecondaryButton("srv-kp-sync", a.t("int.srv.reqKinPinSync"), pal).OnClick(a.action(func() {
					if st, err := a.backend.RequestKinPinSync(m.siteID); err != nil {
						m.err = err.Error()
					} else {
						stCopy := st
						m.kinpinStatus = &stCopy
						if st.URL != "" {
							m.kinpinLastURL = st.URL
						}
						m.err = ""
						m.msg = a.t("int.srv.reqKinPinDone")
					}
				}))
				macSecondaryButton("srv-kp-status", a.t("int.srv.refreshKinPin"), pal).OnClick(a.action(func() {
					if st, err := a.backend.KinPinStatus(m.siteID); err != nil {
						m.err = err.Error()
					} else {
						stCopy := st
						m.kinpinStatus = &stCopy
						if st.URL != "" {
							m.kinpinLastURL = st.URL
						}
						m.err = ""
					}
				}))
				macSecondaryButton("srv-kp-edit", a.t("common.edit"), pal).OnClick(a.action(func() {
					m.err = ""
					m.kinpinTestMsg = ""
					m.kinpinTestErr = ""
					m.openKinPinEditor()
				}))
			})
		})
		if st := m.kinpinStatus; st != nil {
			prefsHairlineH(pal)
			ui.Column().Style(s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
				if st.URL != "" {
					if st.Current != nil {
						a.viewAddressRow("srv-kp-url", a.t("int.srv.kinpinHostedURL"), st.URL, true, pal)
					} else {
						ui.Text(a.t("int.srv.kinpinWaitingFirst")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted))
					}
				}
				if st.Current != nil {
					if st.Current.URL != "" {
						a.viewAddressRow("srv-kp-cur-url", a.t("int.srv.kinpinCurrentURL"), st.Current.URL, true, pal)
					}
					if site := a.findSiteByID(m.siteID); site != nil && site.LastPublishedCID != "" {
						if services.KinPinSiteMatchesCID(*st, site.LastPublishedCID) {
							ui.Text(a.t("int.srv.kinpinMatched")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.green))
						} else {
							ui.Text(a.t("int.srv.kinpinPendingMatch")).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.amber))
						}
					}
				}
				if st.Observed != "" && (st.Current == nil || st.Observed != st.Current.Path) {
					ui.Text(a.tf("int.srv.kinpinObserved", st.Observed)).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.MaxLines(1), s.Ellipsis("…"))
				}
				if st.LastError != "" {
					ui.Text(st.LastError).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.danger))
				}
				if len(st.Snapshots) > 1 {
					ui.Text(a.tf("int.srv.kinpinSnapshots", len(st.Snapshots))).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(500), s.TextColor(pal.prefsSecondary))
					start := len(st.Snapshots) - 3
					if start < 0 {
						start = 0
					}
					for i := len(st.Snapshots) - 1; i >= start; i-- {
						snap := st.Snapshots[i]
						label := snap.ID
						if snap.VerifiedAt != "" {
							label = snap.ID + " · " + snap.VerifiedAt
						}
						a.viewAddressRow(fmt.Sprintf("srv-kp-snap-%d", i), label, snap.URL, true, pal)
					}
				}
			})
		} else if m.kinpinLastURL != "" {
			prefsHairlineH(pal)
			ui.Text(m.kinpinLastURL).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.MaxLines(1), s.Ellipsis("…"))
		}
	})
}

func (m *integrationsModalState) openKinPinEditor() {
	m.kinpinBeforeEdit = services.KinPinConfigInfo{Server: m.kinpinServer, Slug: m.kinpinSlug, Source: m.kinpinSource}
	m.kinpinModalOpen = true
}

func (a *App) viewKinPinConfigSheet(pal macPalette, m *integrationsModalState) {
	tokenPlaceholder := ""
	if m.kinpinConfigured {
		tokenPlaceholder = a.t("int.srv.kinpinTokenKeep")
	}
	a.macSheet(&m.kinpinModalOpen, macSheetProps{
		OnCancel: func() {
			saved := m.kinpinBeforeEdit
			m.kinpinServer, m.kinpinSlug, m.kinpinSource = saved.Server, saved.Slug, saved.Source
			m.kinpinToken, m.kinpinTestMsg, m.kinpinTestErr, m.err = "", "", "", ""
		},
		Form:         []string{m.siteID, tokenPlaceholder},
		Title:        a.t("int.srv.kinpinModal"),
		Width:        480,
		PrimaryText:  a.t("int.srv.saveKinPin"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			ui.Row().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("int.srv.kinpinServer"), "", pal, func() {
						a.bindText(&m.kinpinServer).initialInput().Placeholder(services.DefaultKinPinBaseURL).Key("srv-kp-srv").Style(s.AlignSelf(s.Stretch))
					})
				})
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(a.t("int.srv.kinpinSlug"), "", pal, func() {
						a.bindText(&m.kinpinSlug).input().Placeholder("puremix").Key("srv-kp-slug").Style(s.AlignSelf(s.Stretch))
					})
				})
			})
			macField(a.t("int.srv.kinpinToken"), "", pal, func() {
				a.bindText(&m.kinpinToken).input().Placeholder(tokenPlaceholder).Password(true).Key("srv-kp-tok").Style(s.AlignSelf(s.Stretch))
			})
			macField(a.t("int.srv.kinpinSource"), "", pal, func() {
				a.bindText(&m.kinpinSource).input().Placeholder(a.t("int.srv.kinpinSourceHint")).Key("srv-kp-src").Style(s.AlignSelf(s.Stretch))
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.AlignSelf(s.Stretch)).Children(func() {
				macSecondaryButton("srv-kp-test", a.t("int.srv.testKinPin"), pal).OnClick(a.action(func() {
					if err := a.backend.TestKinPinConnection(m.siteID, strings.TrimSpace(m.kinpinServer), strings.TrimSpace(m.kinpinToken)); err != nil {
						m.kinpinTestErr = err.Error()
						m.kinpinTestMsg = ""
					} else {
						m.kinpinTestErr = ""
						m.kinpinTestMsg = a.t("int.srv.testKinPinOk")
					}
				}))
				if m.kinpinConfigured {
					macSecondaryButton("srv-kp-disable", a.t("int.srv.disableKinPin"), pal).OnClick(a.action(func() {
						if err := a.backend.DisableKinPin(m.siteID); err != nil {
							m.err = err.Error()
						} else {
							m.kinpinConfigured = false
							m.kinpinToken = ""
							m.kinpinLastURL = ""
							m.kinpinStatus = nil
							m.kinpinTestMsg = ""
							m.kinpinTestErr = ""
							m.err = ""
							m.msg = a.t("int.srv.disabledKinPin")
							m.kinpinModalOpen = false
						}
					}))
				}
			})
			a.dialogs.live(func() {
				if m.kinpinTestMsg != "" {
					ui.Text(m.kinpinTestMsg).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.green))
				}
			})
			a.formError(&m.kinpinTestErr)
		})
		a.formError(&m.err)
	}, func() {
		server := strings.TrimSpace(m.kinpinServer)
		slug := strings.ToLower(strings.TrimSpace(m.kinpinSlug))
		source := strings.TrimSpace(m.kinpinSource)
		token := strings.TrimSpace(m.kinpinToken)
		if err := a.backend.ConfigureKinPin(m.siteID, server, slug, source, token); err != nil {
			m.err = err.Error()
		} else {
			m.kinpinServer = server
			m.kinpinSlug = slug
			m.kinpinSource = source
			m.kinpinToken = ""
			m.kinpinConfigured = true
			m.kinpinTestMsg = ""
			m.kinpinTestErr = ""
			m.err = ""
			m.msg = a.t("int.srv.savedKinPin")
			m.kinpinModalOpen = false
		}
	})
}

func (a *App) viewPinnableConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.pinnableModalOpen, macSheetProps{
		Form:         []string{m.siteID},
		OnCancel:     func() { m.pinnableEndpoint = "" },
		Title:        a.t("int.srv.pinnableModal"),
		Width:        460,
		PrimaryText:  a.t("int.srv.savePinnable"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField("Pinnable Endpoint", "", pal, func() {
				a.bindText(&m.pinnableEndpoint).input().Password(true).Label("Pinnable Endpoint").Key("srv-pin-ep").Style(s.AlignSelf(s.Stretch))
			})
		})
		a.formError(&m.err)
	}, func() {
		if strings.TrimSpace(m.pinnableEndpoint) == "" {
			if m.saved.Pinnable {
				m.pinnableModalOpen = false
				m.err = ""
				return
			}
			m.err = a.t("int.srv.secretRequired")
			return
		}
		if err := a.backend.ConfigurePinnable(m.siteID, strings.TrimSpace(m.pinnableEndpoint)); err != nil {
			m.err = err.Error()
		} else {
			m.saved.Pinnable = true
			m.pinnableEndpoint = ""
			m.err = ""
			m.msg = a.t("int.srv.savedPinnable")
			m.pinnableModalOpen = false
		}
	})
}
