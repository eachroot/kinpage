package nativeui

import "github.com/egoist/mygo/ui"

type windowState struct {
	revision    uint64
	dark        bool
	size        ui.Size
	bar         ui.TitleBar
	preferences ui.Preferences
	locale      string
}

// Refresh publishes a completed model change on the window thread.
func (a *App) Refresh() {
	if a.revision != nil {
		a.revision.Set(a.revision.Peek() + 1)
	}
}

func (a *App) action(fn func()) func() {
	return func() {
		fn()
		a.Refresh()
	}
}

func (a *App) shortcut(mod ui.Modifiers, key ui.Key, fn func()) {
	ui.Shortcut(mod, key, a.action(fn))
}

// Controls own their signals for the lifetime of their mount. Commit their
// values to the existing model without recreating a focused text input.
func bindValue[T comparable](field *T, changed ...func()) *ui.Signal[T] {
	return observeField(ui.NewSignal(*field), field, changed)
}

// MyGo carries an input's caret, selection and undo history to its replacement
// when both edit the same signal. A field only lives while its view is mounted.
type textField struct {
	*ui.Signal[string]
	control interface {
		Focused() bool
		TextSelection() (int, int)
	}
	restore    bool
	start, end int
}

func (a *App) bindText(field *string, changed ...func()) *textField {
	if a.textFields == nil {
		a.textFields = make(map[*string]*textField)
	}
	next := &textField{}
	if prev := a.textFields[field]; prev != nil && prev.Peek() == *field {
		next.Signal = prev.Signal
		// Overlay inputs are outside DynamicOn's focus path. Save the active
		// selection before the new dialog claims its default focus.
		if prev.control != nil && ui.Untrack(prev.control.Focused) && (a.anyModalOpen() || a.editorMetaOpen) {
			next.restore = true
			next.start, next.end = prev.control.TextSelection()
		}
	} else {
		next.Signal = ui.NewSignal(*field)
	}
	a.textFields[field] = next
	ui.OnCleanup(func() {
		if a.textFields[field] == next {
			delete(a.textFields, field)
		}
	})
	observeField(next.Signal, field, changed)
	return next
}

func (f *textField) input() *ui.TextInputElement {
	return f.attach(ui.TextInput(f.Signal))
}

func (f *textField) attach(input *ui.TextInputElement) *ui.TextInputElement {
	f.control = input
	if f.restore {
		input.SetTextSelection(f.start, f.end).AutoFocus()
	}
	return input
}

func (f *textField) area() *ui.TextAreaElement {
	area := ui.TextArea(f.Signal)
	f.control = area
	if f.restore {
		area.SetTextSelection(f.start, f.end).AutoFocus()
	}
	return area
}

func observeField[T comparable](value *ui.Signal[T], field *T, changed []func()) *ui.Signal[T] {
	ui.Watch(value.Get, func(v, _ T) {
		if v == *field {
			return
		}
		*field = v
		for _, fn := range changed {
			fn()
		}
	})
	return value
}

// Track hover and keyboard focus when a control changes the contents of its children.
func highlighted(el ui.Element) func() bool {
	hover, focus := ui.NewSignal(false), ui.NewSignal(false)
	el.OnHover(hover.Set).OnFocus(func(focused bool) { focus.Set(focused && el.FocusVisible()) })
	return func() bool { return hover.Get() || focus.Get() }
}
