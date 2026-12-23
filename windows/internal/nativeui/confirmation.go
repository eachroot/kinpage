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

func (a *App) confirmDeleteDraft(siteID, draftID, title string) {
	a.confirmAction(a.t("toolbar.deleteDraft"), a.tf("confirm.deleteDraft", a.fallbackTitle(title)), a.t("toolbar.deleteDraft"), func() { a.deleteDraft(siteID, draftID) })
}

func (a *App) confirmPurgeSite(id, name string) {
	a.confirmPurge("confirm.purgeSite", "status.sitePurged", name, func() error { return a.backend.PermanentlyDeleteSite(id) })
}

func (a *App) confirmPurgeArticle(siteID, id, title string) {
	a.confirmPurge("confirm.purgeArticle", "status.artPurged", title, func() error { return a.backend.PermanentlyDeleteArticle(siteID, id) })
}

func (a *App) confirmPurge(message, status, name string, purge func() error) {
	label := a.t("dialog.removedSites.purgeBtn")
	a.confirmAction(label, a.tf(message, a.fallbackTitle(name)), label, func() {
		if err := purge(); err != nil {
			if a.removedSites.open {
				a.removedSites.err = err.Error()
			} else {
				a.toolsModal.err = err.Error()
			}
			return
		}
		if a.removedSites.open {
			a.openRemovedSitesModal()
		} else {
			a.refreshToolsTab(toolsTabTrash)
		}
		a.setStatus(a.t(status))
	})
}
