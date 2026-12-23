package nativeui

// Store the selected item's identity in the callback. A refresh can reorder the list
// while the confirmation is visible.
type confirmationState struct {
	open                   bool
	title, message, button string
	confirm                func()
}

func (a *App) confirmAction(title, message, button string, confirm func()) {
	a.confirmation = confirmationState{open: true, title: title, message: message, button: button, confirm: confirm}
}

func (a *App) viewConfirmation() {
	c := &a.confirmation
	if !c.open {
		c.confirm = nil
		return
	}
	a.macConfirmSheet(&c.open, c.title, c.message, a.t("common.cancel"), c.button, true, a.pal, func() {
		confirm := c.confirm
		c.confirm = nil
		if confirm != nil {
			confirm()
		}
	})
}
