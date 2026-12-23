package nativeui

import "github.com/egoist/mygo/ui"

type windowState struct {
	revision, action uint64
	dark             bool
	size             ui.Size
	bar              ui.TitleBar
	preferences      ui.Preferences
	locale           string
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
		a.actionID++
		a.Refresh()
	}
}

func (a *App) shortcut(mod ui.Modifiers, key ui.Key, fn func()) {
	ui.Shortcut(mod, key, a.action(fn))
}

func (a *App) observeWindowPointer(ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputPointerDown:
		a.pointerHeld.Set(ev.Button == 0)
	case ui.InputPointerUp:
		// Capture runs before the drag handler commits the new position.
		ui.Current().Post(func() { a.pointerHeld.Set(false) })
	case ui.InputKeyDown:
		a.pointerHeld.Set(false)
	}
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
	composing  *ui.Signal[*textField]
	first      bool
	restore    bool
	start, end int
}

func (a *App) bindText(field *string, changed ...func()) *textField {
	if a.textFields == nil {
		a.textFields = make(map[*string]*textField)
	}
	prev := a.textFields[field]
	// List filters are bound even while their search input is hidden.
	next := &textField{composing: a.composing, first: prev == nil || prev.control == nil}
	if prev != nil && prev.Peek() == *field {
		next.Signal = prev.Signal
		// Restore the selection when an explicit action changes the
		// contents of the metadata popover.
		if prev.control != nil && ui.Untrack(prev.control.Focused) && a.editorMetaOpen && !a.anyModalOpen() {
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

func (f *textField) watchComposition(composing func() bool) {
	owner := f.composing
	if owner == nil {
		return
	}
	// An outside click may remove a popup before its input gets the
	// composition-end event. Only the current owner may release the hold.
	release := func() {
		if owner.Peek() == f {
			owner.Set(nil)
		}
	}
	ui.OnCleanup(release)
	ui.Watch(composing, func(active, prev bool) {
		if active {
			owner.Set(f)
		} else if prev {
			// The final text edit follows the end of composition.
			ui.Current().Post(func() {
				if owner.Peek() == f && !ui.Untrack(composing) {
					release()
				}
			})
		}
	})
}

// Native autofocus is for opening the form only. A later request would
// override the text editor that MyGo is restoring.
func (f *textField) initialInput() *ui.TextInputElement {
	input := f.input()
	if f.first {
		input.AutoFocus()
	}
	return input
}

func (f *textField) input() *ui.TextInputElement {
	return f.attach(ui.TextInput(f.Signal))
}

func (f *textField) attach(input *ui.TextInputElement) *ui.TextInputElement {
	f.control = input
	f.watchComposition(input.Composing)
	if f.restore {
		input.SetTextSelection(f.start, f.end).AutoFocus()
	}
	return input
}

func (f *textField) area() *ui.TextAreaElement {
	area := ui.TextArea(f.Signal)
	f.control = area
	f.watchComposition(area.Composing)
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

// DynamicOn mounts a replacement before disposing the old tree. Transfer only
// state still in use and drop it when the last view of that key goes away.
type mounted[T any] struct {
	value T
	users int
}

func retain[K comparable, T any](items *map[K]*mounted[T], key K, init func() T) T {
	if *items == nil {
		*items = make(map[K]*mounted[T])
	}
	entry := (*items)[key]
	if entry == nil {
		entry = &mounted[T]{value: init()}
		(*items)[key] = entry
	}
	entry.users++
	ui.OnCleanup(func() {
		entry.users--
		if entry.users == 0 && (*items)[key] == entry {
			delete(*items, key)
		}
	})
	return entry.value
}

type scrollKey struct {
	panel string
	tab   int
	sheet *bool
}

func (a *App) scrollView(key scrollKey) ui.Element {
	return ui.ScrollView().TrackScroll(retain(&a.panelScrolls, key, ui.NewScrollState))
}
