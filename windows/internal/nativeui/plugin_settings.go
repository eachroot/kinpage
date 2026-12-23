package nativeui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
)

func (a *App) viewToolsPlugins() {
	pal, settings := a.pal, &a.toolsModal
	ui.Text(a.t("plugins.builtIn")).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(pal.prefsInk))
	macHighlightCard(pal, settings.highlightID == "global-plugins", func() {
		for i, plugin := range a.plugins {
			if i > 0 {
				hairlineH(pal)
			}
			rowID := "plugin-row-" + plugin.id
			row := ui.Row().Key(rowID).Style(s.Gap(12), s.Align(s.Center), s.AlignSelf(s.Stretch))
			if settings.highlightID == rowID {
				row.Style(s.Background(pal.accent.Alpha(0.12))).Style(s.Radius(6))
			}
			if settings.revealPluginRow == rowID {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
				settings.revealPluginRow = ""
			}
			row.Children(func() {
				title := a.t(plugin.title)
				ui.Icon(plugin.icon()).Style(s.Width(20), s.Height(20), s.TextColor(pal.prefsSecondary))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(15), s.FontWeight(600), s.TextColor(pal.prefsInk))
					ui.Text(a.t(plugin.description)).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.prefsMuted))
				})
				enabled := a.pluginEnabled(plugin)
				if enabled && plugin.configure != nil {
					ghostIconButton("plugin-configure-"+plugin.id, a.t("nav.settings"), a.tf("plugins.configure", title), pal).OnClick(a.action(func() {
						settings.err, settings.msg = "", ""
						a.openPluginConfiguration(plugin)
					}))
				}
				if plugin.required {
					ui.Row().Style(s.Gap(5), s.NoShrink(true), s.Align(s.Center)).Children(func() {
						ui.Icon(lucide.Lock()).Style(s.Width(13), s.Height(13), s.TextColor(pal.prefsMuted))
						ui.Text(a.t("plugins.required")).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.prefsMuted), s.NoWrap(true))
					})
					return
				}
				next := enabled
				ui.Switch(bindValue(&next, a.action(func() {
					settings.err, settings.msg = "", ""
					if err := a.setPluginEnabled(plugin.id, next); err != nil {
						settings.err = err.Error()
					}
				})), "").Key("plugin-enabled-" + plugin.id).Label(a.tf("plugins.toggle", title))
			})
		}
	})
}
