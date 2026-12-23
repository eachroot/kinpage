package nativeui

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

// NavigationPending protects an active save/discard prompt from other close requests.
func (a *App) NavigationPending() bool { return a.unsavedDialogOpen }

// RequestExit uses the same dirty-editor guard as opening another document.
// Window callbacks invoke it on the UI thread.
func (a *App) RequestExit(leave func()) {
	a.guardUnsaved(leave)
	a.Refresh()
}

func (a *App) guardUnsaved(action func()) {
	a.resolveUnsaved(func(discard bool) {
		if discard {
			a.editorBuffer.MarkSaved()
			a.savedTitle = a.editorTitle
			a.savedSlug = a.editorSlug
			a.editorTagsDirty = false
		}
		action()
	})
}

// A fallible operation that removes the editor must keep its dirty state until it succeeds.
func (a *App) resolveUnsaved(action func(discard bool)) {
	if !a.isEditorDirty() {
		action(false)
		return
	}
	a.pendingNavAction = action
	a.unsavedDialogOpen = true
}

func (a *App) viewUnsavedDialog() {
	a.macThreeActionSheet(&a.unsavedDialogOpen,
		a.t("dialog.unsaved.title"),
		a.t("dialog.unsaved.message"),
		a.t("common.cancel"), a.t("dialog.unsaved.discard"), a.t("dialog.unsaved.saveAndContinue"), a.pal, func(result int) {
			// Every dismissal consumes the request, including a failed save.
			act := a.pendingNavAction
			a.pendingNavAction = nil
			if act == nil {
				return
			}
			switch result {
			case 1:
				act(true)
			case 2:
				if a.saveCurrentDraft() {
					act(false)
				}
			}
		})
}

const articleDateInputLayout = "2006-01-02 15:04"

func (a *App) openArticleSettings(art store.Article) {
	a.articleSettingsID = art.ID
	a.articleSettingsSlug = art.Slug
	a.articleSettingsType = art.ArticleType
	a.articleSettingsExtLink = art.ExternalLink
	a.articleSettingsInNav = art.IsIncludedInNavigation
	a.articleSettingsWeight = strconv.Itoa(art.NavigationWeight)
	dateStr := ""
	if !art.Created.IsZero() {
		dateStr = art.Created.Local().Format(articleDateInputLayout)
	}
	a.articleSettingsDate = dateStr
	a.articleSettingsOrigDate = dateStr
	a.articleSettingsErr = ""
	a.articleSettingsOpen = true
}

func (a *App) viewArticleSettingsModal() {
	pal := a.pal
	a.macSheet(&a.articleSettingsOpen, macSheetProps{
		Form:         []string{a.articleSettingsID, strconv.Itoa(a.articleSettingsType), strconv.FormatBool(a.articleSettingsInNav)},
		Title:        a.t("dialog.articleSettings.title"),
		Width:        480,
		PrimaryText:  a.t("dialog.articleSettings.save"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("dialog.articleSettings.dateField"), "", pal, func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
					ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						a.bindText(&a.articleSettingsDate).input().Placeholder("YYYY-MM-DD HH:MM").Key("art-set-date").Label(a.t("dialog.articleSettings.dateField")).Style(style.AlignSelf(style.Stretch))
					})
					macSecondaryButton("art-set-date-now", a.t("dialog.articleSettings.setNow"), pal).OnClick(a.action(func() {
						a.articleSettingsDate = time.Now().Format(articleDateInputLayout)
					}))
				})
			})
			macField(a.t("dialog.articleSettings.slugField"), "", pal, func() {
				a.bindText(&a.articleSettingsSlug).input().Placeholder(a.t("dialog.articleSettings.slugPlaceholder")).Key("art-set-slug").Label(a.t("dialog.articleSettings.slugLabel")).Style(style.AlignSelf(style.Stretch))
			})
			macField(a.t("dialog.articleSettings.typeField"), "", pal, func() {
				a.macSegmented("art-set-type", &a.articleSettingsType, []string{a.t("dialog.articleSettings.typeBlog"), a.t("dialog.articleSettings.typePage")}, pal)
			})
			macField(a.t("dialog.articleSettings.extLinkField"), "", pal, func() {
				a.bindText(&a.articleSettingsExtLink).input().Placeholder(a.t("dialog.articleSettings.extLinkPlaceholder")).Key("art-set-ext").Label(a.t("dialog.articleSettings.extLinkField")).Style(style.AlignSelf(style.Stretch))
			})
		})
		macInsetCard(pal, func() {
			ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Checkbox(bindValue(&a.articleSettingsInNav, a.Refresh), a.t("dialog.articleSettings.showInNav")).Key("art-set-nav")
				ui.Box().Style(style.Width(110)).Children(func() {
					a.bindText(&a.articleSettingsWeight).input().Placeholder(a.t("dialog.articleSettings.weightPlaceholder")).Key("art-set-weight").Label(a.t("dialog.articleSettings.weightLabel")).Style(style.AlignSelf(style.Stretch))
				})
			})
		})
		a.formError(&a.articleSettingsErr)
	}, func() {
		weight := 0
		if w := strings.TrimSpace(a.articleSettingsWeight); w != "" {
			parsed, err := strconv.Atoi(w)
			if err != nil {
				a.articleSettingsErr = a.t("dialog.articleSettings.weightIntErr")
				return
			}
			weight = parsed
		}
		var newCreated time.Time
		dateChanged := strings.TrimSpace(a.articleSettingsDate) != strings.TrimSpace(a.articleSettingsOrigDate)
		if dateChanged {
			rawDate := strings.TrimSpace(a.articleSettingsDate)
			parsedDate, err := time.ParseInLocation(articleDateInputLayout, rawDate, time.Local)
			if err != nil {
				parsedDate, err = time.ParseInLocation("2006-01-02", rawDate, time.Local)
				if err != nil {
					a.articleSettingsErr = a.t("dialog.articleSettings.dateFormatErr")
					return
				}
			}
			newCreated = parsedDate.UTC()
		}
		_, err := a.backend.UpdateArticleSettings(
			a.selectedSiteID,
			a.articleSettingsID,
			strings.TrimSpace(a.articleSettingsSlug),
			a.articleSettingsType,
			strings.TrimSpace(a.articleSettingsExtLink),
			a.articleSettingsInNav,
			weight,
		)
		if err != nil {
			a.articleSettingsErr = err.Error()
			return
		}
		if dateChanged {
			if _, err := a.backend.UpdateArticleDate(a.selectedSiteID, a.articleSettingsID, newCreated); err != nil {
				a.articleSettingsErr = err.Error()
				return
			}
		}
		a.articleSettingsOpen = false
		a.Reload()
		a.setStatus(a.t("status.artSettingsUpdated"))
	})
}

func (a *App) hasOtherActiveSite(excludeSiteID string) bool {
	for _, s := range a.sites {
		if !s.Archived && s.ID != excludeSiteID {
			return true
		}
	}
	return false
}

func (a *App) openMoveArticleSheet(art store.Article) {
	a.moveArticleID = art.ID
	a.moveArticleTitle = art.Title
	a.moveArticleFromSiteID = art.SiteID
	a.moveArticleTargetSiteID = ""
	for _, s := range a.sites {
		if !s.Archived && s.ID != art.SiteID {
			a.moveArticleTargetSiteID = s.ID
			break
		}
	}
	a.moveArticleErr = ""
	a.moveArticleOpen = true
}

func (a *App) viewMoveArticleSheet() {
	pal := a.pal
	a.macSheet(&a.moveArticleOpen, macSheetProps{
		Title:        a.t("dialog.moveArticle.title"),
		Width:        420,
		PrimaryText:  a.t("common.move"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(a.tf("dialog.moveArticle.prompt", a.fallbackTitle(a.moveArticleTitle))).
			Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.secondary))
		macInsetCard(pal, func() {
			for _, s := range a.sites {
				if s.Archived || s.ID == a.moveArticleFromSiteID {
					continue
				}
				targetID := s.ID
				active := a.moveArticleTargetSiteID == targetID
				bg, fg := style.Transparent, pal.ink
				if active {
					bg, fg = pal.accent, style.Hex("#ffffff")
				}
				btn := ui.ButtonBase().Key("move-target-"+targetID).Label(a.fallbackTitle(s.Name)).
					Style(style.AlignSelf(style.Stretch), style.Padding(8, 10, 8, 10), style.Radius(6), style.Background(bg), style.Cursor(style.CursorPointer)).Style(rowHoverTransition)
				if !active {
					btn.Style(style.Hover(style.Background(pal.hover)))
				}
				btn.Children(func() {
					ui.Text(a.fallbackTitle(s.Name)).Style(style.Font(macPlanetFont), style.FontSize(13), style.FontWeight(500), style.TextColor(fg))
				})
				btn.OnClick(a.action(func() {
					a.moveArticleTargetSiteID = targetID
				}))
			}
		})
		if a.moveArticleErr != "" {
			ui.Text(a.moveArticleErr).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		if a.moveArticleTargetSiteID == "" {
			a.moveArticleErr = a.t("dialog.moveArticle.targetRequired")
			return
		}
		if a.backend == nil {
			return
		}
		from, id, target := a.moveArticleFromSiteID, a.moveArticleID, a.moveArticleTargetSiteID
		a.moveArticleOpen = false
		a.changeArticleLocation(from, id, func() bool {
			if _, err := a.backend.MoveArticle(from, id, target); err != nil {
				a.moveArticleErr = err.Error()
				a.moveArticleOpen = true
				return false
			}
			a.moveArticleErr = ""
			name := target
			if site := a.findSiteByID(target); site != nil {
				name = a.fallbackTitle(site.Name)
			}
			a.setStatus(a.tf("status.artMoved", name))
			return true
		})
	})
}

// Resolve unsaved edits before mutating the article. A failed operation must
// leave the original editor intact, even when the user chose to discard.
func (a *App) changeArticleLocation(siteID, id string, change func() bool) {
	editing := a.editing && a.selectedSiteID == siteID && a.activeArticleID == id
	apply := func(_ bool) {
		if !change() {
			return
		}
		if editing {
			a.cancelDraftVideoCompression(siteID, a.activeDraftID, "")
			a.resetEditor()
		} else if a.selectedSiteID == siteID && a.selectedReadID == id {
			a.selectedReadID = ""
		}
		a.Reload()
	}
	if editing {
		a.resolveUnsaved(apply)
	} else {
		apply(false)
	}
}

func (a *App) viewDeleteArticleDialog() {
	a.macConfirmSheet(&a.deleteArticleOpen,
		a.t("dialog.deleteArticle.title"),
		a.tf("dialog.deleteArticle.message", a.fallbackTitle(a.deleteArticleTitle)),
		a.t("common.cancel"), a.t("siteSettings.moveToTrashBtn"), true, a.pal, func() {
			siteID, id := a.selectedSiteID, a.deleteArticleID
			if a.backend != nil && siteID != "" && id != "" {
				a.changeArticleLocation(siteID, id, func() bool {
					if err := a.backend.DeleteArticle(siteID, id); err != nil {
						a.setError(a.tf("status.deleteArtErr", err.Error()))
						return false
					}
					a.setStatus(a.t("status.artDeleted"))
					return true
				})
			}
			a.deleteArticleID = ""
			a.deleteArticleTitle = ""
		})
	if !a.deleteArticleOpen {
		a.deleteArticleID = ""
		a.deleteArticleTitle = ""
	}
}

func (a *App) openQuickPost() {
	if a.mode == viewSite {
		a.openQuickPostForSite(a.selectedSiteID)
		return
	}
	a.openQuickPostForSite("")
}

func (a *App) openQuickPostForSite(preferredSiteID string) {
	var activeSites []store.Site
	for _, s := range a.sites {
		if !s.Archived {
			activeSites = append(activeSites, s)
		}
	}
	if len(activeSites) == 0 {
		a.createSiteOpen = true
		return
	}
	preferredValid := false
	if preferredSiteID != "" {
		for _, s := range activeSites {
			if s.ID == preferredSiteID {
				a.quickPostSiteID = s.ID
				preferredValid = true
				break
			}
		}
	}
	if !preferredValid {
		validSelected := false
		for _, s := range activeSites {
			if s.ID == a.quickPostSiteID {
				validSelected = true
				break
			}
		}
		if !validSelected {
			a.quickPostSiteID = activeSites[0].ID
			for _, s := range activeSites {
				if s.ID == a.selectedSiteID {
					a.quickPostSiteID = s.ID
					break
				}
			}
		}
	}
	a.quickPostTitle = ""
	a.quickPostContent = ""
	a.quickPostAttachmentName = ""
	a.quickPostAttachmentB64 = ""
	a.quickPostDiscardConfirm = false
	a.quickPostErr = ""
	a.quickPostOpen = true
}

func (a *App) viewQuickPostModal() {
	pal := a.pal
	if a.quickPostDiscardConfirm {
		a.macConfirmSheet(&a.quickPostDiscardConfirm,
			a.t("dialog.quickPost.discardTitle"),
			a.t("dialog.quickPost.discardMsg"),
			a.t("dialog.quickPost.keepEditing"), a.t("dialog.quickPost.discard"), true, pal, func() {
				a.quickPostOpen = false
				a.quickPostTitle = ""
				a.quickPostContent = ""
				a.quickPostAttachmentName = ""
				a.quickPostAttachmentB64 = ""
			})
		return
	}

	if !a.quickPostOpen {
		return
	}
	var activeSites []store.Site
	options := []string{a.quickPostSiteID, a.quickPostAttachmentName}
	for _, s := range a.sites {
		if !s.Archived {
			activeSites = append(activeSites, s)
			options = append(options, s.ID, s.Name)
		}
	}
	a.macSheet(&a.quickPostOpen, macSheetProps{
		Form: options,
		OnCancel: func() {
			hasDraft := strings.TrimSpace(a.quickPostTitle) != "" || strings.TrimSpace(a.quickPostContent) != "" || a.quickPostAttachmentName != ""
			if hasDraft {
				a.quickPostOpen = true
				a.quickPostDiscardConfirm = true
			}
		},
		Title:        a.t("dialog.quickPost.title"),
		Width:        500,
		PrimaryText:  a.t("dialog.quickPost.primary"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if len(activeSites) > 1 {
			ui.Row().Style(style.Gap(6), style.Wrap(true), style.Align(style.Center)).Children(func() {
				ui.Text(a.t("dialog.quickPost.publishTo")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				for _, s := range activeSites {
					active := a.quickPostSiteID == s.ID
					bg, fg := pal.subtle, pal.ink
					if active {
						bg, fg = pal.accent, style.Hex("#ffffff")
					}
					chip := ui.ButtonBase().Key("qp-site-"+s.ID).Label(a.fallbackTitle(s.Name)).
						Style(style.Padding(4, 10, 4, 10), style.Radius(6), style.Background(bg), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Cursor(style.CursorPointer)).Style(rowHoverTransition)
					if !active {
						chip.Style(style.Hover(style.Background(pal.hover)))
					}
					chip.Children(func() {
						ui.Text(a.fallbackTitle(s.Name)).Style(style.Font(macPlanetFont), style.FontSize(12), style.FontWeight(500), style.TextColor(fg), style.NoWrap(true))
					})
					chip.OnClick(a.action(func() {
						a.quickPostSiteID = s.ID
					}))
				}
			})
		}
		a.bindText(&a.quickPostTitle).initialInput().Placeholder(a.t("dialog.quickPost.titlePlaceholder")).Key("qp-title").Label(a.t("dialog.quickPost.titleLabel")).Style(style.AlignSelf(style.Stretch))
		a.bindText(&a.quickPostContent).area().Placeholder(a.t("dialog.quickPost.contentPlaceholder")).Lines(5, 12).Key("qp-content").Label(a.t("dialog.quickPost.contentLabel")).Style(style.AlignSelf(style.Stretch))
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8), style.AlignSelf(style.Stretch)).Children(func() {
			macSecondaryButton("qp-pick-att", a.t("dialog.quickPost.addMedia"), pal).OnClick(a.action(func() {
				if a.backend != nil {
					name, b64, err := a.backend.PickQuickPostAttachment(context.Background())
					if err != nil {
						a.quickPostErr = err.Error()
					} else if name != "" {
						a.quickPostAttachmentName = name
						a.quickPostAttachmentB64 = b64
						a.quickPostErr = ""
					}
				}
			}))
			if a.quickPostAttachmentName != "" {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Text(a.quickPostAttachmentName).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.secondary), style.MaxLines(1), style.Ellipsis("…"))
					macSecondaryButton("qp-rm-att", a.t("common.remove"), pal).OnClick(a.action(func() {
						a.quickPostAttachmentName = ""
						a.quickPostAttachmentB64 = ""
					}))
				})
			}
		})
		a.formError(&a.quickPostErr)
	}, func() {
		if strings.TrimSpace(a.quickPostTitle) == "" && strings.TrimSpace(a.quickPostContent) == "" && a.quickPostAttachmentName == "" {
			a.quickPostErr = a.t("dialog.quickPost.emptyErr")
			return
		}
		art, err := a.backend.QuickPost(a.quickPostSiteID, strings.TrimSpace(a.quickPostTitle), a.quickPostContent, a.quickPostAttachmentName, a.quickPostAttachmentB64)
		if err != nil {
			a.quickPostErr = err.Error()
			return
		}
		a.quickPostOpen = false
		a.quickPostAttachmentName = ""
		a.quickPostAttachmentB64 = ""
		a.Reload()
		// A quick post is independent of the draft behind the sheet.
		if !a.isEditorDirty() {
			a.openArticleForRead(art.SiteID, art.ID)
		}
		if site := a.findSiteByID(art.SiteID); site != nil {
			a.enqueuePublication(*site, art.ID)
		}
	})

}

func (a *App) toggleArticlePinned(art store.Article) {
	if a.backend == nil || a.selectedSiteID == "" {
		return
	}
	nextPinned := art.Pinned == nil
	if _, err := a.backend.SetArticlePinned(a.selectedSiteID, art.ID, nextPinned); err != nil {
		a.setError(a.tf("status.pinErr", err.Error()))
		return
	}
	a.Reload()
	if nextPinned {
		a.setStatus(a.tf("status.pinnedArt", a.fallbackTitle(art.Title)))
	} else {
		a.setStatus(a.tf("status.unpinnedArt", a.fallbackTitle(art.Title)))
	}
}
