package main

import "github.com/egoist/mygo/ui"

func (d *desktopFlow) replaceText(label, value string) {
	d.t.Helper()
	d.click(label)
	d.Key(ui.Ctrl, ui.KeyA)
	d.Type(value)
}
