package main

import "windows/internal/nativeui"

type desktopWindow interface {
	IsDestroyed() bool
	IsMinimized() bool
	Restore()
	Show()
	Focus()
	Hide()
	Update(func())
}

// All state transitions run on the window thread, including the answer
// coming back from the system message box.
type desktopLifecycle struct {
	win                  desktopWindow
	app                  *nativeui.App
	publishing           func() bool
	confirmPublishExit   func(func(bool))
	finishQuit           func()
	confirming, quitting bool
}

func (d *desktopLifecycle) activate() {
	if d.quitting || d.win.IsDestroyed() {
		return
	}
	if d.win.IsMinimized() {
		d.win.Restore()
	}
	d.win.Show()
	d.win.Focus()
}

// The second process has already handed control to the running instance.
// Plain launches and launches with arguments both restore the same window.
func (d *desktopLifecycle) secondInstance(_ []string, _ string) { d.activate() }

func (d *desktopLifecycle) requestQuit() {
	if d.quitting || d.confirming || d.win.IsDestroyed() {
		return
	}
	d.confirming = true
	d.win.Update(func() {
		if d.win.IsDestroyed() || d.app.NavigationPending() {
			d.confirming = false
			return
		}
		d.activate()
		if !d.publishing() && !d.app.HasPendingPublications() {
			d.requestEditorExit()
			return
		}
		d.confirmPublishExit(func(ok bool) {
			d.win.Update(func() {
				if !d.confirming || d.quitting {
					return
				}
				if !ok || d.win.IsDestroyed() {
					d.confirming = false
					return
				}
				d.requestEditorExit()
			})
		})
	})
}

func (d *desktopLifecycle) requestEditorExit() {
	d.confirming = false
	d.app.RequestExit(func() {
		d.quitting = true
		d.finishQuit()
	})
}

func (d *desktopLifecycle) closeWindow(hasTray bool) {
	if d.quitting || d.confirming || d.app.NavigationPending() {
		return
	}
	if hasTray {
		d.win.Hide()
		return
	}
	d.requestQuit()
}
