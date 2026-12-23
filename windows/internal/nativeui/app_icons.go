package nativeui

import (
	"errors"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/desktopshortcut"
	"windows/internal/lucide"
	"windows/resources"
)

func (a *App) AppIcon() resources.AppIcon {
	return resources.NormalizeAppIcon(a.appIcon)
}

func (a *App) SetAppIconHandlers(apply func(resources.AppIcon) error, shortcut func(resources.AppIcon, bool) (bool, error)) {
	a.applyAppIcon = apply
	a.applyShortcut = shortcut
}

func (a *App) viewAppIcons() {
	pal := a.pal
	icons := resources.AppIcons()
	if a.appIconPreviews == nil {
		a.appIconPreviews = make(map[resources.AppIcon]*ui.Bitmap)
		for _, icon := range icons {
			a.appIconPreviews[icon], _ = ui.DecodeBitmap(icon.PNG())
		}
	}
	macHighlightCard(pal, a.toolsModal.highlightID == "global-app-icon", func() {
		title := a.t("settings.appIconTitle")
		ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(pal.prefsInk))
		current := a.AppIcon()
		choice := current
		selectedIcon := bindValue(&choice, a.action(func() { a.changeAppIcon(choice) }))
		ui.Row().Role(ui.RoleRadioGroup).Label(title).Style(s.Wrap(true), s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
			for _, icon := range icons {
				label := a.t("settings.appIcon." + string(icon))
				tile := ui.RadioBase(selectedIcon, icon).Key("settings-app-icon-"+string(icon)).Label(label).
					Style(s.MinWidth(88), s.Padding(10, 12, 8, 12), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Cursor(s.CursorPointer))
				selected := current == icon
				if selected {
					tile.Style(s.Background(pal.active)).Style(s.BorderWidth(0.5), s.BorderColor(pal.prefsSecondary))
				} else {
					tile.Style(s.Hover(s.Background(pal.hover)))
				}
				tile.Children(func() {
					ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Image(a.appIconPreviews[icon]).Style(s.Width(46), s.Height(46))
						ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.prefsInk), s.NoWrap(true))
					})
					if selected {
						ui.Icon(lucide.Check()).Style(s.Position(s.Absolute), s.Top(5), s.Right(5), s.Width(12), s.Height(12), s.TextColor(pal.prefsInk))
					}
				})
			}
		})

		if a.applyShortcut != nil {
			ui.Row().Children(func() {
				macSecondaryButton("settings-desktop-shortcut", a.t("settings.desktopShortcut"), pal).OnClick(a.action(func() {
					a.syncDesktopShortcut(true)
				}))
			})
		}
	})
}

func (a *App) changeAppIcon(icon resources.AppIcon) {
	previous := a.AppIcon()
	err := a.applyAppIcon(icon)
	if err == nil {
		a.appIcon = icon
		err = a.maybeSaveLayoutPrefs()
	}
	if err != nil {
		a.appIcon = previous
		err = errors.Join(err, a.applyAppIcon(previous))
		a.setError(a.tf("settings.appIconFailed", err.Error()))
		return
	}
	a.syncDesktopShortcut(false)
}

func (a *App) syncDesktopShortcut(create bool) {
	if a.applyShortcut == nil {
		return
	}
	_, err := a.applyShortcut(a.AppIcon(), create)
	switch {
	case errors.Is(err, desktopshortcut.ErrOccupied):
		a.setError(a.t("settings.desktopShortcutOccupied"))
	case err != nil:
		a.setError(a.tf("settings.desktopShortcutFailed", err.Error()))
	case create:
		a.setStatus(a.t("settings.desktopShortcutReady"))
	}
}
