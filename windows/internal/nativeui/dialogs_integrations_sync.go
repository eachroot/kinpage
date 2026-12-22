package nativeui

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func (a *App) viewXSyncConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.xModalOpen, macSheetProps{
		Form:         []string{m.siteID, m.err, strconv.FormatBool(m.xAutoSync)},
		Title:        a.t("int.x.modalTitle"),
		Width:        500,
		PrimaryText:  a.t("int.x.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			ui.Row().Style(style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					macField("API Key", "", pal, func() {
						a.bindText(&m.xAPIKey).input().Password(true).Key("x-ak").Style(style.AlignSelf(style.Stretch))
					})
				})
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					macField("API Secret", "", pal, func() {
						a.bindText(&m.xAPISecret).input().Password(true).Key("x-as").Style(style.AlignSelf(style.Stretch))
					})
				})
			})
			ui.Row().Style(style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					macField("Access Token", "", pal, func() {
						a.bindText(&m.xAccessToken).input().Password(true).Key("x-at").Style(style.AlignSelf(style.Stretch))
					})
				})
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					macField("Access Secret", "", pal, func() {
						a.bindText(&m.xAccessSecret).input().Password(true).Key("x-ats").Style(style.AlignSelf(style.Stretch))
					})
				})
			})
			ui.Checkbox(bindValue(&m.xAutoSync, a.Refresh), a.t("int.x.autoSync")).Key("x-auto")
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		if err := a.backend.ConfigureXSync(m.siteID, m.xAPIKey, m.xAPISecret, m.xAccessToken, m.xAccessSecret, m.xAutoSync); err != nil {
			m.err = err.Error()
		} else {
			m.xConfigured = true
			m.err = ""
			m.msg = a.t("int.x.saved")
			m.xModalOpen = false
		}
	})
}

func (a *App) viewTelegramConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.tgModalOpen, macSheetProps{
		Form:         []string{m.siteID, m.err},
		Title:        a.t("int.tg.modalTitle"),
		Width:        460,
		PrimaryText:  a.t("int.tg.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("int.tg.chatIDField"), "", pal, func() {
				a.bindText(&m.tgChatID).input().Placeholder(a.t("int.tg.chatIDPlaceholder")).Key("tg-chat").Style(style.AlignSelf(style.Stretch))
			})
			macField("Bot Token", "", pal, func() {
				a.bindText(&m.tgToken).input().Password(true).Key("tg-token").Style(style.AlignSelf(style.Stretch))
			})
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		if err := a.backend.ConfigureTelegram(m.siteID, strings.TrimSpace(m.tgChatID), strings.TrimSpace(m.tgToken)); err != nil {
			m.err = err.Error()
		} else {
			m.tgConfigured = true
			m.tgToken = ""
			m.err = ""
			m.msg = a.t("int.tg.saved")
			m.tgModalOpen = false
		}
	})
}

func (a *App) viewAggregationConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.aggModalOpen, macSheetProps{
		Title:        a.t("int.agg.modalTitle"),
		Width:        500,
		PrimaryText:  a.t("int.agg.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("int.agg.sourcesField"), a.t("int.agg.sourcesHint"), pal, func() {
				a.bindText(&m.aggSources).area().Lines(6, 10).Key("agg-sources").Label(a.t("int.agg.sourcesField")).Style(style.AlignSelf(style.Stretch))
			})
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		if _, err := a.backend.UpdateSiteAggregation(m.siteID, m.aggSources); err != nil {
			m.err = err.Error()
		} else {
			m.err = ""
			m.msg = a.t("int.agg.saved")
			m.aggModalOpen = false
			a.Reload()
		}
	})
}

func (a *App) viewWeb3ConfigSheet(pal macPalette, m *integrationsModalState) {
	a.macSheet(&m.web3ModalOpen, macSheetProps{
		Form:         []string{m.siteID, m.err, strconv.FormatBool(m.web3Donate), strconv.FormatBool(m.web3Juicebox)},
		Title:        a.t("int.web3.modalTitle"),
		Width:        520,
		PrimaryText:  a.t("int.web3.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			ui.Checkbox(bindValue(&m.web3Donate, a.Refresh), a.t("int.web3.donateCheck")).Key("w3-donate")
			ui.Row().Style(style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					macField(a.t("int.web3.ethField"), "", pal, func() {
						a.bindText(&m.web3ETH).input().Placeholder(a.t("int.web3.ethPlaceholder")).Key("w3-eth").Style(style.AlignSelf(style.Stretch))
					})
				})
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					macField(a.t("int.web3.donateMsgField"), "", pal, func() {
						a.bindText(&m.web3Message).input().Key("w3-msg").Style(style.AlignSelf(style.Stretch))
					})
				})
			})
		})
		macInsetCard(pal, func() {
			ui.Row().Style(style.Gap(12), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Checkbox(bindValue(&m.web3Juicebox, a.Refresh), a.t("int.web3.juiceboxCheck")).Key("w3-jb")
				ui.Box().Style(style.Width(160)).Children(func() {
					a.bindText(&m.web3JuiceboxID).input().Placeholder("Juicebox ID").Key("w3-jbid").Style(style.AlignSelf(style.Stretch))
				})
			})
		})
		macInsetCard(pal, func() {
			macField(a.t("int.web3.farcasterField"), "", pal, func() {
				a.bindText(&m.web3Farcaster).area().Placeholder(`{"accountAssociation":{...}}`).Lines(3, 5).Key("w3-farcaster").Style(style.AlignSelf(style.Stretch))
			})
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		jbID := 0
		if s := strings.TrimSpace(m.web3JuiceboxID); s != "" {
			parsed, err := strconv.Atoi(s)
			if err != nil {
				m.err = a.t("int.web3.jbIntErr")
				return
			}
			jbID = parsed
		}
		raw, _ := json.Marshal(store.SiteWeb3Settings{
			AcceptsDonation:           m.web3Donate,
			AcceptsDonationMessage:    strings.TrimSpace(m.web3Message),
			AcceptsDonationETHAddress: strings.TrimSpace(m.web3ETH),
			JuiceboxEnabled:           m.web3Juicebox,
			JuiceboxProjectID:         jbID,
			FarcasterManifestJSON:     strings.TrimSpace(m.web3Farcaster),
		})
		if _, err := a.backend.UpdateSiteWeb3(m.siteID, string(raw)); err != nil {
			m.err = err.Error()
		} else {
			m.err = ""
			m.msg = a.t("int.web3.saved")
			m.web3ModalOpen = false
			a.Reload()
		}
	})
}
