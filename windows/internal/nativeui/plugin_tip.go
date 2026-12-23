package nativeui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/services"
)

const tipCreatorPluginID = "kinpage.tip-creator"

func (a *App) registerTipCreatorPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: tipCreatorPluginID, title: "settings.tabTip", description: "settings.tip.desc",
		icon:      lucide.Heart,
		open:      func() { a.openTipModal("") },
		stop:      func() { a.tipModalOpen = false },
		dialogs:   a.viewTipCreatorSheet,
		modalOpen: func() bool { return a.tipModalOpen },
		settings: &nativePluginSettings{
			tab: toolsTabTip, targetID: "global-tip",
			keywords: []string{"tip", "donate", "eth", "打赏", "打賞", "创作者", "創作者", "赞助", "贊助"},
			view:     a.viewToolsTip,
		},
	})
}

func (a *App) viewToolsTip() {
	pal := a.pal
	settingsEmptyState("settings-tip-open", lucide.Heart(), a.t("settings.tip.desc"), a.t("settings.tip.openBtn"), pal).OnClick(a.action(func() {
		a.openPlugin(tipCreatorPluginID)
	}))
}

func (a *App) openTipModal(recipient string) {
	if !a.pluginEnabledByID(tipCreatorPluginID) {
		return
	}
	a.tipRecipient = strings.TrimSpace(recipient)
	if a.tipAmount == "" {
		a.tipAmount = "0.005"
	}
	a.tipErr = ""
	a.tipModalOpen = true
}

func (a *App) viewTipCreatorSheet() {
	pal := a.pal
	a.macSheet(&a.tipModalOpen, macSheetProps{
		Form:         []string{},
		Title:        a.t("dialog.tip.title"),
		Width:        460,
		PrimaryText:  a.t("dialog.tip.primary"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		clearError := func() {
			if a.tipErr != "" {
				a.tipErr = ""
				a.Refresh()
			}
		}
		recipient := a.bindText(&a.tipRecipient, clearError)
		amount := a.bindText(&a.tipAmount, clearError)
		macInsetCard(pal, func() {
			macField(a.t("dialog.tip.recipientField"), "", pal, func() {
				recipient.input().Placeholder(a.t("dialog.tip.recipientPlaceholder")).Key("tip-recipient").Label(a.t("dialog.tip.recipientLabel")).Style(s.AlignSelf(s.Stretch))
			})
			macField(a.t("dialog.tip.amountField"), "", pal, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center), s.AlignSelf(s.Stretch)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						amount.input().Placeholder("0.005").Key("tip-amount").Label(a.t("dialog.tip.amountLabel")).Style(s.AlignSelf(s.Stretch))
					})
					for _, preset := range []string{"0.001", "0.005", "0.01"} {
						p := preset
						macSecondaryButton("tip-preset-"+p, p+" ETH", pal).OnClick(func() { amount.Set(p) })
					}
				})
			})
		})
		ui.Dynamic(func() {
			if uri, err := services.BuildTipPaymentURI(recipient.Get(), amount.Get()); err == nil {
				ui.Text("EIP-681: "+uri).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.muted), s.MaxLines(2), s.Ellipsis("…"))
			}
		})
		a.formError(&a.tipErr)
	}, func() {
		uri, err := services.BuildTipPaymentURI(a.tipRecipient, a.tipAmount)
		if err != nil {
			a.tipErr = err.Error()
			return
		}
		if a.openExternal != nil {
			if err := a.openExternal(uri); err != nil {
				a.tipErr = a.tf("status.tipOpenErr", err.Error())
				return
			}
		}
		a.tipModalOpen = false
		a.setStatus(a.tf("status.tipOpened", a.tipRecipient))
	})
}
