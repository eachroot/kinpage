package nativeui

import (
	"context"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) viewDeployConfigSheet(pal macPalette, m *integrationsModalState) {
	if m.deployKindIdx < 0 || m.deployKindIdx >= len(deployKinds) {
		m.deployKindIdx = 0
	}
	kind := deployKinds[m.deployKindIdx]
	label := deployLabels[m.deployKindIdx]
	existing := m.deployInfos[kind]
	isCloudflare := kind == "cloudflare"
	a.macSheet(&m.deployModalOpen, macSheetProps{
		Form:         []string{m.siteID, kind, strconv.FormatBool(existing.Configured)},
		Title:        a.tf("int.deploy.modalTitle", label),
		Width:        500,
		PrimaryText:  a.t("int.deploy.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			nameField := a.t("int.deploy.nameField")
			serverField := a.t("int.deploy.serverField")
			if isCloudflare {
				nameField = a.t("int.deploy.cfProjectField")
				serverField = a.t("int.deploy.cfAccountField")
			} else {
				nameField = a.t("int.deploy.sshTargetField")
				serverField = a.t("int.deploy.sshKeyField")
			}
			ui.Row().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(nameField, "", pal, func() {
						a.bindText(&m.deployName).input().Key("dep-name").Label(a.t("int.deploy.nameLabel")).Style(s.AlignSelf(s.Stretch))
					})
				})
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					macField(serverField, "", pal, func() {
						server := a.bindText(&m.deployServer)
						server.input().Key("dep-server").Label(a.t("int.deploy.serverLabel")).Style(s.AlignSelf(s.Stretch))
						if !isCloudflare {
							macSecondaryButton("dep-select-key", a.t("deploy.pickSSH"), pal).OnClick(a.action(func() {
								path, err := a.backend.SelectSSHKey(context.Background())
								if err != nil {
									m.err = err.Error()
								} else if path != "" {
									m.deployServer = path
									server.Set(path)
									m.err = ""
								}
							}))
						}
					})
				})
			})
			if isCloudflare {
				tokenHint := ""
				if existing.Configured {
					tokenHint = a.t("int.deploy.tokenKeepHint")
				}
				macField(a.t("int.deploy.tokenField"), tokenHint, pal, func() {
					a.bindText(&m.deployToken).input().Password(true).Key("dep-token").Label(a.t("int.deploy.tokenLabel")).Style(s.AlignSelf(s.Stretch))
				})
			}
			ui.Row().Style(s.Gap(20), s.Wrap(true)).Children(func() {
				ui.Checkbox(bindValue(&m.deployAuto, a.Refresh), a.t("int.deploy.auto")).Key("dep-auto")
				if !isCloudflare {
					ui.Checkbox(bindValue(&m.deployDelete, a.Refresh), a.t("int.deploy.deleteRemote")).Key("dep-del")
				}
			})
		})
		a.formError(&m.err)
	}, func() {
		if err := a.backend.ConfigureDeployment(m.siteID, kind, strings.TrimSpace(m.deployName), strings.TrimSpace(m.deployServer), strings.TrimSpace(m.deployToken), m.deployAuto, m.deployDelete); err != nil {
			m.err = err.Error()
		} else {
			m.deployToken = ""
			a.refreshDeploySummary(kind)
			m.err = ""
			m.msg = a.tf("int.deploy.saved", label)
			m.deployModalOpen = false
		}
	})
}
