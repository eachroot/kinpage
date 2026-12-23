package nativeui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dialogs are separate MyGo layers. Keep the layer for the lifetime of its
// open flag so DynamicOn can carry focus, selection direction and native
// undo history between versions of the form inside that layer.
type dialogView struct {
	backdrop, panel  s.Attr
	dismiss, content func()
	form             []string
	revision         uint64
}

type windowDialog struct {
	open *bool
	view *ui.Signal[*dialogView]
}

type dialogStack struct {
	window        *ui.Signal[windowState]
	current, next []*windowDialog
	locale        Locale
	force         bool
}

// Refresh a status or results area independently of the inputs around it.
// The applied window state already defers changes during composition.
func (stack *dialogStack) live(view func()) {
	ui.DynamicOn(stack.window.Get, func(windowState) { view() })
}

func (a *App) formError(message *string) {
	ui.DynamicOn(func() string {
		a.dialogs.window.Get()
		return *message
	}, func(msg string) {
		if msg != "" {
			ui.Text(msg).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(a.pal.danger))
		}
	})
}

func (stack *dialogStack) show(open *bool, view dialogView) {
	for _, dialog := range stack.current {
		if dialog.open == open {
			prev := dialog.view.Peek()
			view.revision = prev.revision
			if stack.force || view.form == nil || !slices.Equal(view.form, prev.form) {
				view.revision++
			}
			dialog.view.Set(&view)
			stack.next = append(stack.next, dialog)
			return
		}
	}
	stack.next = append(stack.next, &windowDialog{open: open, view: ui.NewSignal(&view)})
}

// A form with the same options can keep all of its inputs mounted, even
// the ones without focus. A change from outside the editor must still
// replace its displayed value and discard the previous value's history.
func (a *App) inputsChanged() bool {
	for field, input := range a.textFields {
		if input.Peek() != *field {
			return true
		}
	}
	return false
}

func (a *App) mountDialogs(window *ui.Signal[windowState]) {
	stack := &a.dialogs
	stack.window = window
	layers := ui.NewSignalFunc[[]*windowDialog](nil, nil)
	ui.Watch(window.Get, func(state, prev windowState) {
		stack.force = state.dark != prev.dark || state.locale != prev.locale || state.preferences != prev.preferences || stack.locale != a.Locale() || a.inputsChanged()
		stack.locale = a.Locale()
		stack.next = nil
		if !a.loadingInitial {
			a.viewDialogs()
		}
		stack.current = stack.next
		layers.Set(stack.current)
	})
	ui.OnCleanup(func() { *stack = dialogStack{} })
	ui.For(layers, func(d *windowDialog) *bool { return d.open }, func(d *windowDialog) {
		open := bindValue(d.open, func() { d.view.Peek().dismiss() })
		ui.DialogBase(open, func(back, panel ui.Element) {
			back.Style(s.Dynamic(func() s.Attr { return d.view.Get().backdrop }))
			panel.Style(s.Dynamic(func() s.Attr { return d.view.Get().panel }))
			ui.DynamicOn(func() uint64 { return d.view.Get().revision }, func(_ uint64) { d.view.Peek().content() })
		})
	})
}
