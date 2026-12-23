package nativeui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/appplugin"
	"windows/internal/ideainbox"
	"windows/internal/lucide"
)

type ideaInboxClient interface {
	Call(context.Context, string, ideainbox.Request) (ideainbox.Result, error)
}

type ideaCallResult struct {
	request ideainbox.Request
	result  ideainbox.Result
	err     error
}

type ideaInboxState struct {
	client                             ideaInboxClient
	data                               ideainbox.Result
	pending                            chan ideaCallResult
	cancel                             context.CancelFunc
	captureOpen, draftOpen, deleteOpen bool
	deleteTarget                       *ideainbox.Entry
	captureMode                        int
	captureText, captureURL            string
	completeIdea, draftSiteID          string
	validation                         string
	listScroll, detailScroll           *ui.ScrollState
}

func (a *App) RegisterIdeaInbox(client ideaInboxClient) {
	a.ideaInbox.client = client
	a.ideaInbox.listScroll, a.ideaInbox.detailScroll = ui.NewScrollState(), ui.NewScrollState()
	a.plugins = slices.Insert(a.plugins, 0, nativePlugin{
		id: ideainbox.ID, title: "idea.title", description: "plugins.ideaDesc",
		enabledByDefault: true, rail: pluginRailWorkspace,
		icon: lucide.Lightbulb, open: a.loadIdeaInbox,
		workspace: a.viewIdeaInbox, dialogs: a.viewIdeaDialogs,
		modalOpen: func() bool { return a.ideaInbox.captureOpen || a.ideaInbox.draftOpen || a.ideaInbox.deleteOpen },
		stop:      a.stopIdeaInbox,
	})
}

func (a *App) stopIdeaInbox() {
	s := &a.ideaInbox
	if s.cancel != nil {
		s.cancel()
	}
	*s = ideaInboxState{client: s.client, listScroll: ui.NewScrollState(), detailScroll: ui.NewScrollState()}
}

func (a *App) openIdeaCapture() {
	if !a.pluginEnabledByID(ideainbox.ID) {
		return
	}
	s := &a.ideaInbox
	s.captureOpen, s.completeIdea, s.validation = true, "", ""
}

func (a *App) loadIdeaInbox() {
	s := &a.ideaInbox
	request := ideainbox.Request{Offset: s.data.Offset}
	if s.data.Selected != nil {
		request.IdeaID = s.data.Selected.ID
	}
	a.runIdeaAction("view.open", request)
}

func (a *App) runIdeaAction(method string, request ideainbox.Request) bool {
	s := &a.ideaInbox
	if !a.pluginEnabledByID(ideainbox.ID) || s.client == nil || s.pending != nil {
		return false
	}
	done := make(chan ideaCallResult, 1)
	s.pending = done
	ctx, cancel := context.WithCancel(a.taskContext())
	s.cancel = cancel
	client, invalidate := s.client, a.invalidateWindow
	go func() {
		defer cancel()
		result, err := client.Call(ctx, method, request)
		done <- ideaCallResult{request: request, result: result, err: err}
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
	return true
}

func (a *App) finishIdeaAction() {
	s := &a.ideaInbox
	select {
	case outcome := <-s.pending:
		s.pending = nil
		s.cancel = nil
		if outcome.err != nil {
			key := "idea.failed"
			switch {
			case outcome.request.Action == "delete-idea":
				key = "idea.deleteFailed"
			case outcome.err.Error() == "invalid-url":
				key = "idea.invalidURL"
			}
			a.setError(a.t(key))
			return
		}
		if s.data.Selected == nil || outcome.result.Selected == nil || s.data.Selected.ID != outcome.result.Selected.ID {
			s.detailScroll = ui.NewScrollState()
		}
		s.data = outcome.result
		if outcome.request.Action == "delete-idea" {
			a.setStatus(a.t("idea.deleted"))
		}
		if outcome.request.Action == "add-idea" && strings.TrimSpace(s.captureText) == outcome.request.Text {
			s.captureText, s.completeIdea, s.captureOpen = "", "", false
		}
		if outcome.request.Action == "capture-link" {
			if strings.TrimSpace(s.captureURL) == outcome.request.URL {
				s.captureURL = ""
			}
			if s.data.Selected != nil && s.data.Selected.Status != "" {
				a.setError(a.t("idea.fetchFailed"))
			}
		}
		if draft := outcome.result.Draft; draft != nil {
			if a.mode == viewPlugin && a.activePlugin == ideainbox.ID {
				a.guardUnsaved(func() { a.openDraftByID(draft.SiteID, draft.DraftID) })
			}
			a.setStatus(a.t("idea.draftSaved"))
		}
	default:
	}
}

func (a *App) viewIdeaInbox() {
	pal := a.pal
	s := &a.ideaInbox
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pal.canvas)).Children(func() {
		ui.Row().Style(style.Height(a.topBarHeight()), style.Padding(0, a.topBarRightPad(), 0, a.topBarLeftPad()), style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween)).DragWindow().Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				if a.sidebarCollapsed {
					toolbarIconBtn("idea-expand", lucide.PanelLeftOpen(), a.t("nav.expandSidebar")).OnClick(a.action(func() {
						a.sidebarCollapsed = false
					}))
				}
				ui.Text(a.t("idea.workspace")).Style(style.Font(macPlanetFont), style.FontSize(15), style.FontWeight(600), style.TextColor(pal.ink))
			})
			macPrimaryButtonSmall("idea-new", a.t("idea.capture"), pal).OnClick(a.action(func() {
				a.openIdeaCapture()
			}))
		})
		hairlineH(pal)
		if s.pending != nil {
			ui.Text(a.t("idea.working")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted), style.Padding(8, 20, 8, 20))
		}
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Width(220), style.NoShrink(true), style.AlignSelf(style.Stretch), style.Padding(12), style.Gap(8), style.Background(pal.prefsCanvas)).Children(func() {
				ui.ScrollView().Key("idea-list-scroll").TrackScroll(s.listScroll).Style(style.Grow(1), style.MinHeight(0), style.AlignSelf(style.Stretch)).Children(func() {
					if len(s.data.Entries) == 0 && s.pending == nil {
						ui.Text(a.t("idea.empty")).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.muted))
					}
					ui.Column().Style(style.Gap(4), style.AlignSelf(style.Stretch)).Children(func() {
						for _, entry := range s.data.Entries {
							bg := pal.prefsCanvas
							if s.data.Selected != nil && s.data.Selected.ID == entry.ID {
								bg = pal.selection
							}
							interactiveRow("idea-"+entry.ID, entry.Title, bg, pal.hover, pal.active).
								Style(style.Radius(6), style.Padding(8)).Children(func() {
								ui.Text(entry.Title).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.ink), style.MaxLines(2), style.Ellipsis("…"))
							}).OnClick(a.action(func() {
								a.runIdeaAction("view.action", ideainbox.Request{Action: "open-idea", IdeaID: entry.ID, Offset: s.data.Offset})
							}))
						}
					})
				})
				if s.data.Total > ideainbox.PageSize {
					ui.Row().Style(style.Gap(6)).Children(func() {
						if s.data.Offset > 0 {
							macSecondaryButton("idea-prev", a.t("idea.prev"), pal).OnClick(a.action(func() {
								a.runIdeaAction("view.open", ideainbox.Request{Offset: s.data.Offset - ideainbox.PageSize})
							}))
						}
						if s.data.Offset+ideainbox.PageSize < s.data.Total {
							macSecondaryButton("idea-next", a.t("idea.next"), pal).OnClick(a.action(func() {
								a.runIdeaAction("view.open", ideainbox.Request{Offset: s.data.Offset + ideainbox.PageSize})
							}))
						}
					})
				}
			})
			ui.Box().Style(style.Width(0.5), style.AlignSelf(style.Stretch), style.NoShrink(true), style.Background(pal.line))
			ui.ScrollView().Key("idea-detail-scroll").TrackScroll(s.detailScroll).Style(style.Grow(1), style.MinWidth(0), style.AlignSelf(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(12), style.Padding(22), style.AlignSelf(style.Stretch)).Children(func() { a.viewIdeaDetail() })
			})
		})
	})
}

func (a *App) viewIdeaDetail() {
	s, pal := &a.ideaInbox, a.pal
	entry := s.data.Selected
	if entry == nil {
		ui.Text(a.t("idea.select")).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.muted))
		return
	}
	ui.Text(entry.Title).Style(style.Font(macPlanetFont), style.FontSize(22), style.FontWeight(600), style.TextColor(pal.ink))
	for _, line := range []string{entry.Author, entry.SourceURL} {
		if line != "" {
			ui.Text(line).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.secondary))
		}
	}
	failed := entry.Status != ""
	if failed {
		ui.Text(a.t("idea.fetchFailed")).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.secondary))
	}
	if s.pending == nil {
		ui.Row().Style(style.Gap(6), style.Wrap(true)).Children(func() {
			if failed {
				macSecondaryButton("idea-retry", a.t("idea.retry"), pal).OnClick(a.action(func() {
					a.runIdeaAction("task.run", ideainbox.Request{Action: "capture-link", URL: entry.InputURL})
				}))
				macSecondaryButton("idea-complete", a.t("idea.complete"), pal).OnClick(a.action(func() {
					s.captureMode, s.captureText, s.captureOpen = 0, "", true
					s.completeIdea, s.validation = entry.ID, ""
				}))
			} else {
				macPrimaryButtonSmall("idea-write", a.t("idea.write"), pal).OnClick(a.action(func() {
					s.draftSiteID, s.draftOpen = "", true
					for _, site := range a.sites {
						if !site.Archived && (s.draftSiteID == "" || site.ID == a.selectedSiteID) {
							s.draftSiteID = site.ID
						}
					}
				}))
			}
			macSecondaryButton("idea-delete", a.t("idea.delete"), pal).OnClick(a.action(func() {
				s.deleteTarget, s.deleteOpen = entry, true
			}))
		})
	}
	if failed {
		return
	}
	for _, paragraph := range strings.Split(entry.Text, "\n\n") {
		ui.Text(paragraph).Style(style.Font(macPlanetFont), style.FontSize(14), style.TextColor(pal.ink), style.AlignSelf(style.Stretch))
	}
}

func (a *App) viewIdeaDialogs() {
	a.viewIdeaCapture()
	a.viewIdeaDraft()
	a.viewIdeaDelete()
}

func (a *App) viewIdeaDelete() {
	s := &a.ideaInbox
	entry := s.deleteTarget
	if entry == nil {
		return
	}
	a.macConfirmSheet(&s.deleteOpen, a.t("idea.delete"),
		a.tf("idea.deletePrompt", a.fallbackTitle(entry.Title)), a.t("common.cancel"), a.t("common.delete"), true, a.pal, func() {
			if !a.runIdeaAction("view.action", ideainbox.Request{Action: "delete-idea", IdeaID: entry.ID, Offset: s.data.Offset}) {
				a.setError(a.t("idea.deleteFailed"))
			}
		})
	if !s.deleteOpen {
		s.deleteTarget = nil
	}
}

func (a *App) viewIdeaCapture() {
	s, pal := &a.ideaInbox, a.pal
	if !s.captureOpen {
		return
	}
	linkMode := s.captureMode == 1 && s.completeIdea == ""
	primary := a.t("idea.save")
	if linkMode {
		primary = a.t("idea.fetch")
	}
	a.macSheet(&s.captureOpen, macSheetProps{
		Form:  []string{s.completeIdea, primary},
		Title: a.t("idea.capture"), Width: 460, PrimaryText: primary,
		CancelText: a.t("common.cancel"), CloseTooltip: a.t("common.close"),
	}, pal, func() {
		if s.completeIdea == "" {
			a.macSegmented("idea-capture-mode", &s.captureMode, []string{a.t("idea.note"), a.t("idea.link")}, pal)
		}
		if linkMode {
			a.bindText(&s.captureURL).initialInput().Placeholder("https://").Key("idea-url").Label(a.t("idea.link")).Style(style.AlignSelf(style.Stretch))
		} else {
			a.bindText(&s.captureText).area().Lines(5, 10).Key("idea-text").Label(a.t("idea.note")).Style(style.AlignSelf(style.Stretch))
		}
		ui.DynamicOn(func() string { a.dialogs.window.Get(); return s.validation }, func(key string) {
			if key != "" {
				ui.Text(a.t(key)).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.danger))
			}
		})
	}, func() {
		s.validation = ""
		request := ideainbox.Request{Action: "add-idea", Text: strings.TrimSpace(s.captureText), IdeaID: s.completeIdea}
		method := "view.action"
		if linkMode {
			method = "task.run"
			request = ideainbox.Request{Action: "capture-link", URL: strings.TrimSpace(s.captureURL)}
			if _, err := appplugin.ArticleURL(request.URL); err != nil {
				s.validation = "idea.invalidURL"
				return
			}
		} else if request.Text == "" || len(request.Text) > ideainbox.MaxTextSize {
			s.validation = "idea.invalidNote"
			return
		}
		if !a.runIdeaAction(method, request) {
			s.validation = "idea.working"
			return
		}
		if linkMode {
			s.captureOpen = false
		}
	})
}

func (a *App) viewIdeaDraft() {
	s, pal := &a.ideaInbox, a.pal
	entry := s.data.Selected
	if !s.draftOpen || entry == nil {
		return
	}
	markdown := entry.Text
	if entry.SourceURL != "" {
		angle := a.t("idea.anglePrompt")
		var excerpt string
		if entry.OwnText {
			angle = entry.Text
		} else if entry.Text != "" {
			firstParagraph, _, _ := strings.Cut(entry.Text, "\n\n")
			runes := []rune(firstParagraph)
			quote := string(runes[:min(len(runes), 240)])
			if len(runes) > 240 {
				quote += "…"
			}
			escape := strings.NewReplacer("\\", "\\\\", "<", "&lt;", ">", "&gt;", "&", "&amp;", "[", "\\[", "]", "\\]")
			excerpt = "\n\n> " + escape.Replace(strings.Join(strings.Fields(quote), " "))
		}
		source := strings.NewReplacer("<", "%3C", ">", "%3E", " ", "%20").Replace(entry.SourceURL)
		markdown = fmt.Sprintf("## %s\n\n%s\n\n## %s\n\n- \n\n## %s\n\n<%s>%s\n",
			a.t("idea.angle"), angle, a.t("idea.outline"), a.t("idea.source"), source, excerpt)
	}
	primary := ""
	if s.draftSiteID != "" && s.pending == nil {
		primary = a.t("idea.saveDraft")
	}
	a.macSheet(&s.draftOpen, macSheetProps{
		Title: a.t("idea.write"), Width: 520, PrimaryText: primary,
		CancelText: a.t("common.cancel"), CloseTooltip: a.t("common.close"),
	}, pal, func() {
		ui.Text(a.t("idea.targetSite")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.secondary))
		if s.draftSiteID == "" {
			ui.Text(a.t("idea.noSites")).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
		}
		a.scrollView(scrollKey{panel: "draft-sites"}).Key("idea-sites").Style(style.Height(100), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(4), style.AlignSelf(style.Stretch)).Children(func() {
				for _, site := range a.sites {
					if site.Archived {
						continue
					}
					bg := pal.subtle
					if s.draftSiteID == site.ID {
						bg = pal.selection
					}
					interactiveRow("idea-draft-site-"+site.ID, a.fallbackTitle(site.Name), bg, pal.hover, pal.active).
						Style(style.Radius(6), style.Padding(8)).Children(func() {
						ui.Text(a.fallbackTitle(site.Name)).Style(style.Font(macPlanetFont), style.TextColor(pal.ink))
					}).OnClick(a.action(func() {
						s.draftSiteID = site.ID
					}))
				}
			})
		})
		ui.Text(entry.Title).Style(style.Font(macPlanetFont), style.FontSize(15), style.FontWeight(600), style.TextColor(pal.ink))
		a.scrollView(scrollKey{panel: "draft-preview"}).Key("idea-draft-preview").Style(style.Height(140), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Text(markdown).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.secondary), style.AlignSelf(style.Stretch))
		})
	}, func() {
		if a.runIdeaAction("view.action", ideainbox.Request{
			Action: "write-draft", IdeaID: entry.ID, Offset: s.data.Offset,
			Draft: ideainbox.Draft{IdeaID: entry.ID, SiteID: s.draftSiteID, Title: entry.Title, Markdown: markdown},
		}) {
			s.draftOpen = false
		}
	})
}
