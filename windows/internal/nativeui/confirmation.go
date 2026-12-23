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
	a.confirmPurge("confirm.purgeSite", name, func() {
		a.finishPurge("status.sitePurged", a.backend.PermanentlyDeleteSite(id))
	})
}

func (a *App) confirmPurgeArticle(siteID, id, title string) {
	a.confirmPurge("confirm.purgeArticle", title, func() {
		// A Local API delete leaves an unsaved editor dependent on files
		// in the trash. Already saved edits have their own copies.
		if a.editing && a.selectedSiteID == siteID && a.activeArticleID == id && a.activeDraftID != "" {
			a.reloadDrafts(siteID)
		}
		a.changeArticleLocation(siteID, id, func() bool {
			return a.finishPurge("status.artPurged", a.backend.PermanentlyDeleteArticle(siteID, id))
		})
	})
}

func (a *App) confirmPurge(message, name string, confirm func()) {
	label := a.t("dialog.removedSites.purgeBtn")
	a.confirmAction(label, a.tf(message, a.fallbackTitle(name)), label, confirm)
}

func (a *App) finishPurge(status string, err error) bool {
	if err != nil {
		if a.removedSites.open {
			a.removedSites.err = err.Error()
		} else {
			a.toolsModal.err = err.Error()
		}
		return false
	}
	if a.removedSites.open {
		a.openRemovedSitesModal()
	} else {
		a.toolsModal.err = ""
		a.refreshToolsTab(toolsTabTrash)
	}
	a.setStatus(a.t(status))
	return true
}
