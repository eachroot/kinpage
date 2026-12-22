package nativeui

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/ipfs"
	"windows/internal/lucide"
	"windows/internal/offline"
	"windows/internal/store"
)

type ipfsModalState struct {
	open         bool
	status       ipfs.KuboStatus
	statusResult <-chan ipfs.KuboStatus
	repoSize     int64
	err          string
	msg          string
}

type offlineModalState struct {
	open  bool
	usage offline.Usage
	err   string
	msg   string
}

type foldersModalState struct {
	open        bool
	folders     []store.PublishedFolder
	newName     string
	autoPublish bool
	err         string
}

type removedSitesState struct {
	open     bool
	sites    []store.Site
	articles []store.Article
	err      string
}

func (a *App) openIPFSResourceModal() {
	a.openIPFSResInput = ""
	a.openIPFSResErr = ""
	a.openIPFSResOpen = true
}

func (a *App) viewOpenIPFSResourceSheet() {
	pal := a.pal
	a.macSheet(&a.openIPFSResOpen, macSheetProps{
		Title:        a.t("ipfs.openResourceTitle"),
		Width:        480,
		PrimaryText:  a.t("ipfs.openResourcePrimary"),
		CancelText:   a.t("common.cancel"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		macInsetCard(pal, func() {
			macField(a.t("ipfs.openResourceField"), "", pal, func() {
				a.bindText(&a.openIPFSResInput).initialInput().
					Placeholder(a.t("ipfs.openResourceHint")).Key("open-ipfs-res-input").
					Label(a.t("ipfs.openResourceLabel")).Style(style.AlignSelf(style.Stretch))
			})
		})
		if a.openIPFSResErr != "" {
			ui.Text(a.openIPFSResErr).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
	}, func() {
		if a.backend == nil {
			return
		}
		targetURL, err := a.backend.ResolveIPFSResourceURL(a.openIPFSResInput)
		if err != nil {
			a.openIPFSResErr = err.Error()
			return
		}
		if a.openExternal != nil {
			if err := a.openExternal(targetURL); err != nil {
				a.openIPFSResErr = a.tf("ipfs.openGatewayErr", err.Error())
				return
			}
		}
		a.openIPFSResOpen = false
		a.setStatus(a.tf("ipfs.openedGatewayStatus", targetURL))
	})
}

func (a *App) openIPFSModal() {
	a.ipfsModal.open = true
	a.refreshIPFSModal()
}

// MarkIPFSStatusDirty schedules a status read on the next frame. It is safe to
// call from the goroutine that starts the daemon.
func (a *App) MarkIPFSStatusDirty() {
	a.ipfsStatusDirty.Store(true)
}

func (a *App) refreshIPFSStatusIfDirty() {
	m := &a.ipfsModal
	if m.statusResult != nil {
		select {
		case status, ok := <-m.statusResult:
			m.statusResult = nil
			if ok && !a.ipfsStatusDirty.Load() {
				m.status = status
			}
		default:
			return
		}
	}
	if a.backend == nil || !a.ipfsStatusDirty.Swap(false) {
		return
	}
	backend, ctx, invalidate := a.backend, a.taskContext(), a.invalidateWindow
	result := make(chan ipfs.KuboStatus, 1)
	m.statusResult = result
	go func() {
		status, err := backend.IPFSStatus()
		// The daemon state is known even if one of its telemetry calls fails.
		if err == nil || status.Running {
			result <- status
		}
		close(result)
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
}

func (a *App) refreshIPFSStatus() error {
	a.ipfsStatusDirty.Store(false)
	status, err := a.backend.IPFSStatus()
	if err == nil || status.Running {
		// The fresh status supersedes any background result still in flight.
		a.ipfsModal.statusResult = nil
		a.ipfsModal.status = status
	}
	return err
}

func (a *App) refreshIPFSModal() {
	if err := a.refreshIPFSStatus(); err != nil {
		a.ipfsModal.err = err.Error()
	} else {
		a.ipfsModal.err = ""
	}
	if size, err := a.backend.IPFSRepoSize(); err == nil {
		a.ipfsModal.repoSize = size
	}
}

func (a *App) viewIPFSPopoverContent() {
	pal := a.pal
	m := &a.ipfsModal
	ui.Column().Style(style.Width(200), style.Padding(2), style.Gap(8)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Text(a.t("ipfs.statusTitle")).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(600), style.TextColor(pal.ink), style.NoWrap(true))
			toolbarIconBtn("ipfs-close", lucide.X(), a.t("common.close")).OnClick(a.action(func() {
				m.open = false
			}))
		})
		stateText := a.t("ipfs.stateNotRunning")
		dotColor := pal.danger
		if m.status.Disabled {
			stateText = a.t("ipfs.stateDisabled")
			dotColor = pal.muted
		} else if m.status.Running && m.status.Online {
			stateText = a.t("ipfs.stateOnline")
			dotColor = pal.green
		} else if m.status.Running {
			stateText = a.t("ipfs.stateLocal")
			dotColor = pal.amber
		}
		ui.Column().Style(style.Padding(8, 10, 8, 10), style.Gap(5), style.Background(pal.subtle), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Radius(6), style.AlignSelf(style.Stretch)).Children(func() {
			// Row 1: Status dot + state | Users icon + peer count.
			ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(3.5), style.Background(dotColor), style.NoShrink(true))
					ui.Text(stateText).Style(style.Font(macPlanetFont), style.FontSize(11.5), style.FontWeight(600), style.TextColor(pal.ink), style.MaxLines(1), style.Ellipsis("…"))
				})
				ui.Row().Style(style.Align(style.Center), style.Gap(3), style.NoShrink(true)).Tooltip(a.tf("ipfs.statusLine", stateText, m.status.Peers)).Children(func() {
					ui.Icon(lucide.Users()).Style(style.Width(11.5), style.Height(11.5), style.TextColor(pal.muted), style.NoShrink(true))
					ui.Textf("%d", m.status.Peers).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(pal.secondary), style.NoWrap(true))
				})
			})
			// Row 2: Kubo version.
			if m.status.Version != "" {
				ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Tooltip(a.tf("ipfs.kuboVersion", m.status.Version)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(5), style.NoShrink(true)).Children(func() {
						ui.Icon(lucide.Box()).Style(style.Width(11.5), style.Height(11.5), style.TextColor(pal.muted), style.NoShrink(true))
						ui.Text("Kubo").Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.muted), style.NoWrap(true))
					})
					ui.Text(m.status.Version).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(pal.secondary), style.NoWrap(true))
				})
			}
			// Row 3: Local gateway.
			if m.status.Gateway != "" {
				gwDisplay := strings.TrimPrefix(strings.TrimPrefix(m.status.Gateway, "http://"), "https://")
				ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Tooltip(a.tf("ipfs.localGateway", m.status.Gateway)).Children(func() {
					ui.Icon(lucide.Link()).Style(style.Width(11.5), style.Height(11.5), style.TextColor(pal.muted), style.NoShrink(true))
					ui.Text(gwDisplay).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(pal.secondary), style.MaxLines(1), style.Ellipsis("…"))
				})
			}
			// Row 4: Repo size.
			ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Tooltip(a.tf("ipfs.repoSizeLine", formatBytes(m.repoSize), m.status.RateIn, m.status.RateOut)).Children(func() {
				ui.Icon(lucide.HardDrive()).Style(style.Width(11.5), style.Height(11.5), style.TextColor(pal.muted), style.NoShrink(true))
				ui.Text(formatBytes(m.repoSize)).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(pal.secondary), style.NoWrap(true))
			})
			// Row 5: Down / Up bandwidth rates.
			ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(3), style.NoShrink(true)).Children(func() {
					ui.Icon(lucide.ArrowDown()).Style(style.Width(11), style.Height(11), style.TextColor(pal.muted), style.NoShrink(true))
					ui.Text(formatByteRate(m.status.RateIn)).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(pal.muted), style.NoWrap(true))
				})
				ui.Row().Style(style.Align(style.Center), style.Gap(3), style.NoShrink(true)).Children(func() {
					ui.Icon(lucide.ArrowUp()).Style(style.Width(11), style.Height(11), style.TextColor(pal.muted), style.NoShrink(true))
					ui.Text(formatByteRate(m.status.RateOut)).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(pal.muted), style.NoWrap(true))
				})
			})
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.danger))
		} else if m.msg != "" {
			ui.Text(m.msg).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.muted))
		}
		popAction := func(key string, icon *ui.SVG, label string, onClick func()) {
			row := interactiveRow(key, label, style.Transparent, pal.hover, pal.active).
				Style(style.MinHeight(28), style.Radius(6), style.Padding(4, 8, 4, 8)).
				Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(7), style.Grow(1), style.MinWidth(0)).Children(func() {
						if icon != nil {
							ui.Icon(icon).Style(style.Width(13.5), style.Height(13.5), style.TextColor(pal.secondary), style.NoShrink(true))
						}
						ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.ink), style.Grow(1), style.NoWrap(true))
					})
				})
			row.OnClick(a.action(func() {
				onClick()
			}))
		}
		ui.Column().Style(style.Gap(2), style.AlignSelf(style.Stretch)).Children(func() {
			popAction("ipfs-open-res", lucide.Globe(), a.t("menu.openIPFS"), func() {
				m.open = false
				a.openIPFSResourceModal()
			})
			popAction("ipfs-gc", lucide.Trash2(), a.t("ipfs.gcBtn"), func() {
				if err := a.backend.IPFSGarbageCollect(); err != nil {
					m.err = err.Error()
				} else {
					m.msg = a.t("ipfs.gcDone")
					a.refreshIPFSModal()
				}
			})
		})
		ui.Box().Style(style.Padding(1, 0, 1, 0), style.AlignSelf(style.Stretch)).Children(func() { hairlineH(pal) })
		ui.Row().Style(style.Gap(6), style.Justify(style.End), style.AlignSelf(style.Stretch)).Children(func() {
			macSecondaryButton("ipfs-refresh", a.t("common.refresh"), pal).OnClick(a.action(func() {
				a.refreshIPFSModal()
			}))
			isRunning := !m.status.Disabled && m.status.Running
			toggleLabel := a.t("ipfs.startNode")
			if isRunning {
				toggleLabel = a.t("ipfs.stopNode")
			}
			macPrimaryButtonSmall("ipfs-toggle", toggleLabel, pal).OnClick(a.action(func() {
				if err := a.backend.SetIPFSEnabled(!isRunning); err != nil {
					m.err = err.Error()
				} else {
					m.msg = a.t("ipfs.stateUpdated")
					a.refreshIPFSModal()
				}
			}))
		})
	})
}

func (a *App) openOfflineModal() {
	a.offlineModal = offlineModalState{open: true}
	usage, err := a.backend.OfflineMediaUsage()
	if err != nil {
		a.offlineModal.err = err.Error()
	} else {
		a.offlineModal.usage = usage
	}
}

func (a *App) viewOfflineModal() {
	pal := a.pal
	m := &a.offlineModal
	a.macSheet(&m.open, macSheetProps{
		Title:        a.t("dialog.offline.title"),
		Width:        440,
		HideFooter:   true,
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Column().Style(style.Padding(12), style.Gap(6), style.Background(pal.subtle), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Radius(6), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Text(a.tf("dialog.offline.managedFiles", m.usage.ManagedFiles, formatBytes(m.usage.TotalBytes))).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.ink))
			ui.Text(a.tf("dialog.offline.reclaimableSpace", m.usage.ReclaimableFiles, formatBytes(m.usage.ReclaimableBytes))).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		} else if m.msg != "" {
			ui.Text(m.msg).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		}
		ui.Row().Style(style.Gap(8), style.Justify(style.End), style.AlignSelf(style.Stretch)).Children(func() {
			macSecondaryButton("offline-clean", a.t("dialog.offline.cleanBtn"), pal).OnClick(a.action(func() {
				usage, err := a.backend.CleanupOfflineMedia()
				if err != nil {
					m.err = err.Error()
				} else {
					m.usage = usage
					m.msg = a.tf("dialog.offline.reclaimedMsg", formatBytes(usage.ReclaimedBytes))
				}
			}))
			macPrimaryButtonSmall("offline-close", a.t("common.close"), pal).OnClick(a.action(func() {
				m.open = false
			}))
		})
	})
}

func (a *App) openFoldersModal() {
	a.foldersModal.open = true
	a.foldersModal.err = ""
	if list, err := a.backend.PublishedFolders(); err != nil {
		a.foldersModal.err = err.Error()
	} else {
		a.foldersModal.folders = list
	}
}

func (a *App) viewFoldersModal() {
	pal := a.pal
	m := &a.foldersModal
	a.macSheet(&m.open, macSheetProps{
		Title:        a.t("dialog.folders.title"),
		Width:        520,
		CancelText:   a.t("common.close"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
			a.bindText(&m.newName).input().Placeholder(a.t("dialog.folders.namePlaceholder")).Key("folder-new-name").Label(a.t("dialog.folders.nameLabel")).Style(style.Grow(1))
			ui.Checkbox(bindValue(&m.autoPublish, a.Refresh), a.t("dialog.folders.autoPublish")).Key("folder-auto")
			macPrimaryButtonSmall("folder-add", a.t("dialog.folders.addBtn"), pal).OnClick(a.action(func() {
				if _, err := a.backend.AddPublishedFolder(context.Background(), strings.TrimSpace(m.newName), m.autoPublish); err != nil {
					m.err = err.Error()
				} else {
					m.newName = ""
					a.openFoldersModal()
				}
			}))
		})
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
		a.scrollView(scrollKey{panel: "folders"}).Style(style.Height(220), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(6)).Children(func() {
				if len(m.folders) == 0 {
					ui.Text(a.t("dialog.folders.empty")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
				}
				for _, f := range m.folders {
					fid := f.ID
					ui.Row().Key("folder-row-"+fid).Style(style.Padding(8), style.Gap(8), style.Align(style.Center), style.Background(pal.subtle), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Radius(6), style.AlignSelf(style.Stretch)).Children(func() {
						ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
							ui.Text(a.fallbackTitle(f.Name)).Style(style.Font(macPlanetFont), style.FontWeight(600), style.FontSize(12), style.TextColor(pal.ink))
							ui.Text(f.Path).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.muted))
						})
						macSecondaryButton("folder-pub-"+fid, a.t("common.publish"), pal).OnClick(a.action(func() {
							if _, err := a.backend.PublishFolder(fid); err != nil {
								m.err = err.Error()
							} else {
								a.openFoldersModal()
							}
						}))
						macSecondaryButton("folder-rm-"+fid, a.t("common.remove"), pal).OnClick(a.action(func() {
							if err := a.backend.RemovePublishedFolder(fid); err != nil {
								m.err = err.Error()
							} else {
								a.openFoldersModal()
							}
						}))
					})
				}
			})
		})
	})
}

func (a *App) trashSiteName(siteID string) string {
	for _, s := range a.sites {
		if s.ID == siteID {
			return a.fallbackTitle(s.Name)
		}
	}
	for _, s := range a.removedSites.sites {
		if s.ID == siteID {
			return a.fallbackTitle(s.Name)
		}
	}
	return siteID
}

func (a *App) openRemovedSitesModal() {
	a.removedSites.open = true
	a.removedSites.err = ""
	if list, err := a.backend.RemovedSites(); err != nil {
		a.removedSites.err = err.Error()
	} else {
		a.removedSites.sites = list
	}
	if arts, err := a.backend.RemovedArticles(); err != nil {
		if a.removedSites.err == "" {
			a.removedSites.err = err.Error()
		}
	} else {
		a.removedSites.articles = arts
	}
}

func (a *App) viewRemovedSitesModal() {
	pal := a.pal
	m := &a.removedSites
	a.macSheet(&m.open, macSheetProps{
		Title:        a.t("dialog.removedSites.title"),
		Width:        500,
		CancelText:   a.t("common.close"),
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if m.err != "" {
			ui.Text(m.err).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
		}
		a.scrollView(scrollKey{panel: "removed"}).Style(style.Height(260), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(8)).Children(func() {
				if len(m.sites) == 0 && len(m.articles) == 0 {
					ui.Text(a.t("dialog.removedSites.empty")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
					return
				}
				if len(m.sites) > 0 {
					ui.Text(a.t("trash.sitesHeading")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.muted))
					for _, s := range m.sites {
						sid := s.ID
						ui.Row().Key("rm-site-"+sid).Style(style.Padding(8), style.Gap(8), style.Align(style.Center), style.Background(pal.subtle), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Radius(6), style.AlignSelf(style.Stretch)).Children(func() {
							ui.Text(a.fallbackTitle(s.Name)).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.ink), style.Grow(1))
							macPrimaryButtonSmall("restore-site-"+sid, a.t("common.restore"), pal).OnClick(a.action(func() {
								if _, err := a.backend.RestoreSite(sid); err != nil {
									m.err = err.Error()
								} else {
									a.Reload()
									a.openRemovedSitesModal()
									a.setStatus(a.t("status.siteRestored"))
								}
							}))
							macSecondaryButton("purge-site-"+sid, a.t("dialog.removedSites.purgeBtn"), pal).OnClick(a.action(func() {
								if err := a.backend.PermanentlyDeleteSite(sid); err != nil {
									m.err = err.Error()
								} else {
									a.openRemovedSitesModal()
								}
							}))
						})
					}
				}
				if len(m.articles) > 0 {
					ui.Text(a.t("trash.articlesHeading")).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.muted))
					for _, art := range m.articles {
						aid, sid := art.ID, art.SiteID
						ui.Row().Key("rm-art-"+aid).Style(style.Padding(8), style.Gap(8), style.Align(style.Center), style.Background(pal.subtle), style.BorderWidth(0.5), style.BorderColor(pal.line), style.Radius(6), style.AlignSelf(style.Stretch)).Children(func() {
							ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
								ui.Text(a.fallbackTitle(art.Title)).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.ink), style.MaxLines(1), style.Ellipsis("…"))
								ui.Text(a.trashSiteName(sid)).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.muted), style.MaxLines(1), style.Ellipsis("…"))
							})
							macPrimaryButtonSmall("restore-art-"+aid, a.t("common.restore"), pal).OnClick(a.action(func() {
								if _, err := a.backend.RestoreArticle(sid, aid); err != nil {
									m.err = err.Error()
								} else {
									a.Reload()
									a.openRemovedSitesModal()
									a.setStatus(a.t("status.artRestored"))
								}
							}))
							macSecondaryButton("purge-art-"+aid, a.t("dialog.removedSites.purgeBtn"), pal).OnClick(a.action(func() {
								if err := a.backend.PermanentlyDeleteArticle(sid, aid); err != nil {
									m.err = err.Error()
								} else {
									a.openRemovedSitesModal()
									a.setStatus(a.t("status.artPurged"))
								}
							}))
						})
					}
				}
			})
		})
	})
}

func formatByteRate(bps float64) string {
	switch {
	case bps >= 1<<20:
		return fmt.Sprintf("%.1f MB/s", bps/(1<<20))
	case bps >= 1<<10:
		return fmt.Sprintf("%.1f KB/s", bps/(1<<10))
	default:
		return fmt.Sprintf("%.0f B/s", bps)
	}
}

func formatBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.2f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
