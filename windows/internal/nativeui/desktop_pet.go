package nativeui

import (
	"errors"
	"image"

	"github.com/egoist/mygo"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"windows/internal/desktoppet"
)

const desktopPetPluginID = "kinpage.desktop-pet"

func (a *App) registerDesktopPetPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: desktopPetPluginID, title: "plugins.desktopPet", description: "plugins.desktopPetDesc", icon: lucide.PawPrint,
		start: a.startDesktopPet,
		stop: func() {
			a.CloseDesktopPet()
			a.notifyDesktopPetChange()
		},
	})
}

type desktopPetPrefs struct {
	Enabled    bool  `json:"enabled,omitempty"`
	X          int32 `json:"x,omitempty"`
	Y          int32 `json:"y,omitempty"`
	Positioned bool  `json:"positioned,omitempty"`
}

// RestoreDesktopPet restores the saved visibility once the native main window
// is available. The pet lives independently of the main window's visibility.
func (a *App) RestoreDesktopPet(anchor uintptr) {
	a.desktopPetAnchor = anchor
	if a.DesktopPetAvailable() && a.DesktopPetEnabled() {
		plugin, _ := a.pluginByID(desktopPetPluginID)
		if err := a.startNativePlugin(plugin); err != nil {
			a.setError(err.Error())
		}
	}
}

func (a *App) DesktopPetAvailable() bool {
	return desktoppet.Supported && a.desktopPetAnchor != 0
}

func (a *App) DesktopPetEnabled() bool { return a.pluginEnabledByID(desktopPetPluginID) }

func (a *App) DesktopPetLabel() string { return a.t("settings.desktopPet") }

func (a *App) SetOnDesktopPetChange(fn func()) { a.onDesktopPetChange = fn }

// SetDesktopPetEnabled applies and saves a visibility change on the UI thread.
func (a *App) SetDesktopPetEnabled(enabled bool) bool {
	if err := a.setPluginEnabled(desktopPetPluginID, enabled); err != nil {
		a.setError(err.Error())
		return false
	}
	return true
}

func (a *App) startDesktopPet() error {
	if a.desktopPet != nil {
		return nil
	}
	if !a.DesktopPetAvailable() {
		return errors.New(a.t("plugins.desktopPetUnavailable"))
	}
	var position *image.Point
	if a.desktopPetPrefs.Positioned {
		saved := image.Pt(int(a.desktopPetPrefs.X), int(a.desktopPetPrefs.Y))
		position = &saved
	}
	pet, err := desktoppet.Open(a.desktopPetAnchor, position, a.rememberDesktopPetPosition)
	if err != nil {
		return errors.New(a.tf("status.desktopPetError", err.Error()))
	}
	a.desktopPet = pet
	pet.SetOnContextMenu(func() { a.desktopPetVisibilityMenu().Popup(nil) })
	a.notifyDesktopPetChange()
	return nil
}

func (a *App) notifyDesktopPetChange() {
	if a.onDesktopPetChange != nil {
		a.onDesktopPetChange()
	}
}

func (a *App) desktopPetVisibilityMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{{
		Label:   a.DesktopPetLabel(),
		Type:    mygo.MenuItemCheckbox,
		Checked: a.DesktopPetEnabled(),
		Click: func(item *mygo.MenuItem, _ *mygo.Window) {
			a.SetDesktopPetEnabled(item.IsChecked())
		},
	}})
}

func (a *App) rememberDesktopPetPosition(point image.Point) {
	a.desktopPetPrefs.X = int32(point.X)
	a.desktopPetPrefs.Y = int32(point.Y)
	a.desktopPetPrefs.Positioned = true
	a.maybeSaveLayoutPrefs()
}

// CloseDesktopPet tears down the overlay on the UI thread without changing
// the saved visibility, which is restored when the application starts again.
func (a *App) CloseDesktopPet() {
	if a.desktopPet != nil {
		a.desktopPet.Close()
		a.desktopPet = nil
	}
}
