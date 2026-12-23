package nativeui

import (
	"context"
	"strings"

	"github.com/egoist/mygo/ui"

	"windows/internal/publicgateway"
	"windows/internal/store"
)

func (a *App) importPlanet() {
	if a.backend == nil {
		return
	}
	site, err := a.backend.ImportPlanet(context.Background())
	if err != nil {
		a.setError(a.tf("status.importPlanetErr", err.Error()))
		return
	}
	if site.ID == "" {
		return
	}
	a.Reload()
	a.guardUnsaved(func() {
		a.selectSite(site.ID)
		a.setStatus(a.tf("status.importPlanetDone", a.fallbackTitle(site.Name)))
	})
}

func (a *App) exportSite(siteID string, export func(context.Context, string) (string, error)) bool {
	path, err := export(context.Background(), siteID)
	if err != nil {
		a.setError(a.tf("status.exportSiteErr", err.Error()))
	} else if path != "" {
		a.setStatus(a.tf("status.exportSiteDone", path))
		return true
	}
	return false
}

func (a *App) sidebarSiteContextMenu(site store.Site) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		m.Item(a.t("toolbar.writePost")).Shortcut(ui.Ctrl, ui.KeyN).OnClick(a.action(func() {
			a.guardUnsaved(func() { a.startNewDraft(site.ID) })
		}))
		m.Item(a.t("toolbar.quickPost")).OnClick(a.action(func() {
			a.openQuickPostForSite(site.ID)
		}))
		m.Item(a.t("menu.siteImportArt")).OnClick(a.action(func() {
			if a.backend != nil {
				art, err := a.backend.ImportArticle(context.Background(), site.ID)
				if err != nil {
					a.setError(a.tf("status.importArtErr", err.Error()))
				} else if art.ID != "" {
					a.Reload()
					a.guardUnsaved(func() {
						a.openArticleForRead(site.ID, art.ID)
						a.setStatus(a.tf("status.importArtDone", a.fallbackTitle(art.Title)))
					})
				}
			}
		}))
		m.Item(a.t("menu.exportPlanet")).OnClick(a.action(func() {
			a.confirmAction(a.t("menu.exportPlanet"), a.tf("confirm.exportPlanet", a.fallbackTitle(site.Name)), a.t("common.export"), func() {
				if a.exportSite(site.ID, a.backend.ExportPlanet) {
					// The first backup may provision an IPNS identity.
					a.Reload()
				}
			})
		}))
		m.Item(a.t("menu.exportWebsite")).OnClick(a.action(func() {
			a.exportSite(site.ID, a.backend.ExportWebsite)
		}))
		m.Item(a.t("menu.siteSettings")).OnClick(a.action(func() {
			a.openSiteSettings(site)
		}))
		m.Separator()
		m.Item(a.t("menu.sitePublish")).Disabled(a.publishInProgress(site.ID)).OnClick(a.action(func() {
			a.triggerPublishSite(site)
		}))
		if outcome, ok := a.publicationResults[site.ID]; ok {
			m.Item(a.t("menu.sitePublishResult")).OnClick(a.action(func() {
				outcome.open = true
				a.publishModal = outcome
			}))
		}
		if pubURL := publicgateway.SiteURL(a.PublicGateway(), site); pubURL != "" {
			m.Item(a.t("menu.siteCopyURL")).OnClick(a.action(func() {
				a.copyToClipboard(pubURL, a.tf("status.copiedValue", a.t("siteSettings.publicAddress")))
			}))
			m.Item(a.t("menu.siteOpenURL")).OnClick(a.action(func() {
				a.openSiteURL(pubURL)
			}))
		}
		m.Item(a.t("menu.siteQuickRebuild")).OnClick(a.action(func() {
			if a.backend != nil {
				if n, err := a.backend.RebuildSite(site.ID, true); err != nil {
					a.setError(a.tf("status.quickRebuildErr", err.Error()))
				} else {
					a.setStatus(a.tf("status.quickRebuildDone", n))
				}
			}
		}))
		m.Item(a.t("menu.siteFullRebuild")).OnClick(a.action(func() {
			if a.backend != nil {
				if n, err := a.backend.RebuildSite(site.ID, false); err != nil {
					a.setError(a.tf("status.fullRebuildErr", err.Error()))
				} else {
					a.setStatus(a.tf("status.fullRebuildDone", n))
				}
			}
		}))
		archiveLabel := a.t("menu.siteArchive")
		if site.Archived {
			archiveLabel = a.t("menu.siteUnarchive")
		}
		m.Item(archiveLabel).OnClick(a.action(func() {
			if a.backend != nil {
				if _, err := a.backend.SetSiteArchived(site.ID, !site.Archived); err != nil {
					a.setError(a.tf("status.archiveErr", err.Error()))
				} else {
					if !site.Archived {
						a.archivedExpanded = true
					}
					a.Reload()
					if site.Archived {
						a.setStatus(a.tf("status.unarchived", a.fallbackTitle(site.Name)))
					} else {
						a.setStatus(a.tf("status.archived", a.fallbackTitle(site.Name)))
					}
				}
			}
		}))
		if len(a.sites) > 1 {
			m.Submenu(a.t("menu.reorder"), func(sm *ui.Menu) {
				sm.Item(a.t("menu.moveUp")).OnClick(a.action(func() {
					a.moveSiteOrder(site.ID, -1)
				}))
				sm.Item(a.t("menu.moveDown")).OnClick(a.action(func() {
					a.moveSiteOrder(site.ID, 1)
				}))
			})
		}
		m.Separator()
		m.Item(a.t("menu.siteMoveToTrash")).Danger().OnClick(a.action(func() {
			a.openSiteSettings(site)
			a.siteSettings.removeConfirm = true
		}))
	}
}

func (a *App) sidebarSubContextMenu(sub store.Subscription) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		m.Item(a.t("menu.subRefresh")).OnClick(a.action(func() {
			a.refreshSubscription(sub.URL)
		}))
		m.Item(a.t("menu.subMarkAllRead")).OnClick(a.action(func() {
			if err := a.backend.MarkSubscriptionRead(sub.URL); err != nil {
				a.setError(a.tf("status.markReadErr", err.Error()))
			} else {
				a.reloadSubscriptions()
				a.setStatus(a.t("status.markedAllRead"))
			}
		}))
		m.Item(a.t("menu.subEdit")).OnClick(a.action(func() {
			a.editSubOldURL = sub.URL
			a.editSubNewURL = sub.URL
			a.editSubTitle = sub.CustomTitle
			a.editSubErr = ""
			a.editSubOpen = true
		}))
		if len(a.subscriptions) > 1 {
			m.Submenu(a.t("menu.reorder"), func(sm *ui.Menu) {
				sm.Item(a.t("menu.moveUp")).OnClick(a.action(func() {
					a.moveSubOrder(sub.URL, -1)
				}))
				sm.Item(a.t("menu.moveDown")).OnClick(a.action(func() {
					a.moveSubOrder(sub.URL, 1)
				}))
			})
		}
		m.Separator()
		m.Item(a.t("menu.subUnfollow")).Danger().OnClick(a.action(func() {
			a.unfollowURL = sub.URL
			a.unfollowTitle = subscriptionTitle(sub)
			a.unfollowOpen = true
		}))
	}
}

func (a *App) articleContextMenu(art store.Article) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		m.Item(a.t("menu.artEdit")).Shortcut(ui.Ctrl, ui.KeyE).OnClick(a.action(func() {
			a.guardUnsaved(func() {
				a.openArticleForRead(art.SiteID, art.ID)
				a.openArticleForEdit(art)
			})
		}))
		m.Item(a.t("menu.artSettings")).OnClick(a.action(func() {
			a.openArticleSettings(art)
		}))
		m.Item(a.t("menu.artRelated")).OnClick(a.action(func() {
			a.openRelatedArticles(art.SiteID, art.ID, "", "", art.Title)
		}))
		m.Separator()
		starLabel := a.t("menu.artAddStar")
		if art.Starred {
			starLabel = a.t("menu.artRemoveStar")
		}
		m.Item(starLabel).OnClick(a.action(func() {
			if a.backend != nil {
				if _, err := a.backend.SetArticleStar(art.SiteID, art.ID, !art.Starred, store.StarTypeDefault); err != nil {
					a.setError(a.tf("status.starErr", err.Error()))
				} else {
					a.Reload()
				}
			}
		}))
		m.Submenu(a.t("menu.artStarAs"), func(sm *ui.Menu) {
			for _, opt := range allStarTypes {
				optLabel := a.t(opt.key)
				sm.Item(optLabel).Radio(art.Starred && art.StarType == opt.id).OnClick(a.action(func() {
					if a.backend != nil {
						if _, err := a.backend.SetArticleStar(art.SiteID, art.ID, true, opt.id); err != nil {
							a.setError(a.tf("status.starErr", err.Error()))
						} else {
							a.Reload()
							a.setStatus(a.tf("status.starredAs", optLabel))
						}
					}
				}))
			}
			if art.Starred {
				sm.Separator()
				sm.Item(a.t("menu.artRemoveStar")).OnClick(a.action(func() {
					if a.backend != nil {
						if _, err := a.backend.SetArticleStar(art.SiteID, art.ID, false, store.StarTypeDefault); err != nil {
							a.setError(a.tf("status.unstarErr", err.Error()))
						} else {
							a.Reload()
							a.setStatus(a.t("status.unstarred"))
						}
					}
				}))
			}
		})
		pinLabel := a.t("menu.artPin")
		if art.Pinned != nil {
			pinLabel = a.t("menu.artUnpin")
		}
		m.Item(pinLabel).OnClick(a.action(func() {
			a.toggleArticlePinned(art)
		}))
		if a.hasOtherActiveSite(art.SiteID) {
			m.Item(a.t("menu.artMoveToSite")).OnClick(a.action(func() {
				a.openMoveArticleSheet(art)
			}))
		}
		m.Item(a.t("menu.artExport")).OnClick(a.action(func() {
			if a.backend != nil {
				if outPath, err := a.backend.ExportArticle(context.Background(), art.SiteID, art.ID); err != nil {
					a.setError(a.tf("status.exportArtErr", err.Error()))
				} else if outPath != "" {
					a.setStatus(a.tf("status.exportedArt", outPath))
				}
			}
		}))
		m.Separator()
		m.Item(a.t("menu.artDelete")).Danger().OnClick(a.action(func() {
			a.deleteArticleID = art.ID
			a.deleteArticleTitle = art.Title
			a.deleteArticleOpen = true
		}))
	}
}

func (a *App) draftContextMenu(draft store.Draft) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		m.Item(a.t("menu.draftOpen")).OnClick(a.action(func() {
			a.guardUnsaved(func() { a.openDraft(draft) })
		}))
		m.Separator()
		m.Item(a.t("menu.draftDelete")).Danger().OnClick(a.action(func() {
			if a.backend != nil {
				if err := a.backend.DeleteDraft(draft.SiteID, draft.ID); err != nil {
					a.setError(a.tf("status.deleteDraftErr", err.Error()))
				} else {
					a.cancelDraftVideoCompression(draft.SiteID, draft.ID, "")
					if a.editing && a.activeDraftID == draft.ID {
						a.editing = false
						a.activeDraftID = ""
						a.activeArticleID = ""
					}
					a.Reload()
					a.setStatus(a.t("status.draftDeleted"))
				}
			}
		}))
	}
}

func (a *App) subItemContextMenu(entry subItemEntry) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		readLabel := a.t("menu.subMarkUnread")
		if !entry.item.Read {
			readLabel = a.t("menu.subMarkRead")
		}
		m.Item(readLabel).OnClick(a.action(func() {
			if err := a.setSubscriptionRead(entry.subURL, entry.effective, !entry.item.Read); err != nil {
				a.setError(a.tf("status.readStateErr", err.Error()))
			}
		}))
		starLabel := a.t("menu.artAddStar")
		if entry.item.Starred {
			starLabel = a.t("menu.artRemoveStar")
		}
		m.Item(starLabel).OnClick(a.action(func() {
			if err := a.setSubscriptionStar(entry.subURL, entry.effective, !entry.item.Starred, store.StarTypeDefault); err != nil {
				a.setError(a.tf("status.starErr", err.Error()))
			}
		}))
		m.Submenu(a.t("menu.artStarAs"), func(sm *ui.Menu) {
			for _, opt := range allStarTypes {
				sm.Item(a.t(opt.key)).Radio(entry.item.Starred && entry.item.StarType == opt.id).OnClick(a.action(func() {
					if err := a.setSubscriptionStar(entry.subURL, entry.effective, true, opt.id); err != nil {
						a.setError(a.tf("status.starErr", err.Error()))
					}
				}))
			}
			if entry.item.Starred {
				sm.Separator()
				sm.Item(a.t("menu.artRemoveStar")).OnClick(a.action(func() {
					if err := a.setSubscriptionStar(entry.subURL, entry.effective, false, store.StarTypeDefault); err != nil {
						a.setError(a.tf("status.unstarErr", err.Error()))
					}
				}))
			}
		})
		m.Separator()
		m.Item(a.t("menu.artRelated")).OnClick(a.action(func() {
			a.openRelatedArticles("", "", entry.subURL, entry.effective, entry.item.Title)
		}))
		if link := strings.TrimSpace(entry.item.Link); link != "" && a.openExternal != nil {
			m.Item(a.t("menu.openInBrowser")).OnClick(a.action(func() {
				if err := a.openExternal(link); err != nil {
					a.setError(a.tf("status.openLinkErr", err.Error()))
				}
			}))
		}
	}
}
