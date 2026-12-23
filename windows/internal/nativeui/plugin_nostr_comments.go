package nativeui

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/nostrcomments"
	"windows/internal/sitegen"
	"windows/internal/store"
)

const nostrCommentsPluginID = "kinpage.kintalk"
const siteSettingsTabNostrComments = 12

type nostrCommentsBackend interface {
	SetNostrCommentsPluginEnabled(bool)
	NostrComments(string) (nostrcomments.Config, []nostrcomments.Record, error)
	ConfigureNostrComments(string, nostrcomments.Config) (store.Site, error)
	SyncNostrComments(context.Context, string) ([]nostrcomments.Record, error)
	ReviewNostrComment(string, string, nostrcomments.Decision) ([]nostrcomments.Record, error)
}

type nostrCommentSyncResult struct {
	records []nostrcomments.Record
	err     error
}

type nostrCommentSiteState struct {
	loaded                bool
	saved                 nostrcomments.Config
	draft                 nostrcomments.Config
	rows                  []nostrcomments.Record
	cancel                context.CancelFunc
	sync                  chan nostrCommentSyncResult
	page                  int
	err                   string
	msg                   string
	legacyCheckedRevision uint64
	legacyChecked         bool
	formRevision          uint64
	legacyComments        bool
}

func (s *nostrCommentSiteState) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel, s.sync = nil, nil
	}
}

func (s *nostrCommentSiteState) setRows(rows []nostrcomments.Record) {
	s.rows = rows
	slices.SortStableFunc(s.rows, func(a, b nostrcomments.Record) int {
		return cmp.Compare(b.Event.CreatedAt, a.Event.CreatedAt)
	})
}

func (a *App) registerNostrCommentsPlugin(backend nostrCommentsBackend) {
	a.plugins = append(a.plugins, nativePlugin{
		id: nostrCommentsPluginID, title: "nostr.title", description: "nostr.description",
		icon: lucide.MessagesSquare, restoreOnStartup: true,
		start: func() error { backend.SetNostrCommentsPluginEnabled(true); return nil },
		stop: func() {
			backend.SetNostrCommentsPluginEnabled(false)
			a.siteSettings.nostrComments.stop()
			if a.siteSettings.tab == siteSettingsTabNostrComments {
				a.siteSettings.tab = siteSettingsTabBasic
			}
		},
		siteSettings: &nativePluginSiteSettings{
			tab:      siteSettingsTabNostrComments,
			keywords: []string{"kintalk", "邻语", "鄰語", "nostr", "comments", "relay", "评论", "留言", "中继", "評論", "中繼"},
			view:     func() { a.viewNostrCommentsSettings(backend) },
		},
	})
}

func (a *App) viewNostrCommentsSettings(backend nostrCommentsBackend) {
	siteID, state, pal := a.siteSettings.siteID, &a.siteSettings.nostrComments, a.pal
	if !state.loaded {
		config, records, err := backend.NostrComments(siteID)
		if err != nil {
			state.err = err.Error()
		}
		state.saved, state.draft, state.loaded = config, config, true
		state.setRows(records)
	}
	macInsetCard(pal, func() {
		ui.Checkbox(bindValue(&state.draft.Enabled, a.Refresh), a.t("nostr.enableSite")).Key("nostr-enabled")
		a.dialogs.live(func() {
			if site := a.findSiteByID(siteID); site != nil && (!state.legacyChecked || state.legacyCheckedRevision != site.ContentRevision) {
				_, state.legacyComments = sitegen.WithoutKinPinComments(*site)
				state.legacyCheckedRevision = site.ContentRevision
				state.legacyChecked = true
			}
			if state.legacyComments {
				ui.Text(a.t("nostr.legacyComments")).Style(style.FontSize(12), style.TextColor(pal.prefsInk))
			}
		})
		macField(a.t("nostr.relay"), "", pal, func() {
			a.bindText(&state.draft.Relay).input().Placeholder(state.saved.RelayURL()).Key("nostr-relay").Style(style.AlignSelf(style.Stretch))
		})
		macField(a.t("nostr.root"), a.t("nostr.rootHelp"), pal, func() {
			if state.saved.Root == "" {
				a.bindText(&state.draft.Root).input().Placeholder("https://").Key("nostr-root").Style(style.AlignSelf(style.Stretch))
			} else {
				ui.Text(state.saved.Root).Style(style.FontSize(12), style.TextColor(pal.prefsInk))
			}
		})
		a.dialogs.live(func() {
			select {
			case result := <-state.sync:
				state.stop()
				if result.err != nil {
					state.err = result.err.Error()
				} else {
					state.setRows(result.records)
					state.page = 0
					state.msg = a.tf("nostr.synced", len(state.rows))
				}
			default:
			}
			ui.Row().Style(style.Gap(8)).Children(func() {
				macPrimaryButtonSmall("nostr-save", a.t("nostr.save"), pal).OnClick(a.action(func() {
					site, err := backend.ConfigureNostrComments(siteID, state.draft)
					if err != nil {
						state.err, state.msg = err.Error(), ""
					} else if site.NostrComments != nil {
						state.stop()
						state.saved, state.draft = *site.NostrComments, *site.NostrComments
						state.formRevision++
						state.err, state.msg = "", a.t("nostr.republish")
						a.Reload()
					}
				}))
				if state.saved.Enabled && state.sync == nil {
					macSecondaryButton("nostr-sync", a.t("nostr.sync"), pal).OnClick(a.action(func() {
						a.startNostrSync(backend, siteID, state)
					}))
				}
			})
			if state.sync != nil {
				ui.Text(a.t("nostr.syncing")).Style(style.FontSize(12), style.TextColor(pal.prefsMuted))
			}
			if state.err != "" {
				ui.Text(state.err).Style(style.FontSize(12), style.TextColor(pal.danger))
			} else if state.msg != "" {
				ui.Text(state.msg).Style(style.FontSize(12), style.TextColor(pal.prefsMuted))
			}
		})
	})
	a.dialogs.live(func() { a.viewNostrCommentInbox(backend, state, siteID) })
}

func (a *App) startNostrSync(backend nostrCommentsBackend, siteID string, state *nostrCommentSiteState) {
	ctx, cancel := context.WithCancel(a.taskContext())
	done := make(chan nostrCommentSyncResult, 1)
	state.cancel, state.sync, state.err, state.msg = cancel, done, "", ""
	invalidate := a.invalidateWindow
	go func() {
		records, err := backend.SyncNostrComments(ctx, siteID)
		done <- nostrCommentSyncResult{records, err}
		if invalidate != nil && ctx.Err() == nil {
			invalidate()
		}
	}()
}

func (a *App) viewNostrCommentInbox(backend nostrCommentsBackend, state *nostrCommentSiteState, siteID string) {
	if len(state.rows) == 0 {
		return
	}
	const pageSize = 15
	macInsetCard(a.pal, func() {
		ui.Text(a.t("nostr.inbox")).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(a.pal.prefsInk))
		ui.Text(a.t("nostr.inboxHelp")).Style(style.FontSize(12), style.TextColor(a.pal.prefsMuted))
		lo := state.page * pageSize
		hi := min(lo+pageSize, len(state.rows))
		for _, record := range state.rows[lo:hi] {
			a.viewNostrCommentRecord(backend, record, state, siteID)
		}
		ui.Row().Style(style.Gap(8)).Children(func() {
			if lo > 0 {
				macSecondaryButton("nostr-prev", a.t("nostr.prev"), a.pal).OnClick(a.action(func() {
					state.page--
				}))
			}
			if hi < len(state.rows) {
				macSecondaryButton("nostr-next", a.t("nostr.next"), a.pal).OnClick(a.action(func() {
					state.page++
				}))
			}
		})
	})
}

func (a *App) viewNostrCommentRecord(backend nostrCommentsBackend, record nostrcomments.Record, state *nostrCommentSiteState, siteID string) {
	review := func(decision nostrcomments.Decision) {
		records, err := backend.ReviewNostrComment(siteID, record.Event.ID, decision)
		if err != nil {
			state.err, state.msg = err.Error(), ""
		} else {
			state.setRows(records)
			state.err, state.msg = "", a.t("nostr.republish")
		}
	}
	label := a.t("nostr.pending")
	switch record.Decision {
	case nostrcomments.Approved:
		label = a.t("nostr.approved")
	case nostrcomments.Hidden:
		label = a.t("nostr.hidden")
	}
	hairlineH(a.pal)
	ui.Text(label+" · "+time.Unix(record.Event.CreatedAt, 0).Local().Format("2006-01-02 15:04")).Style(style.FontSize(11), style.TextColor(a.pal.prefsMuted))
	ui.Text(record.Event.Content).Style(style.FontSize(13), style.TextColor(a.pal.prefsInk))
	ui.Row().Key("nostr-actions-"+record.Event.ID).Style(style.Gap(8), style.Wrap(true)).Children(func() {
		if record.Decision != nostrcomments.Approved {
			macSecondaryButton("nostr-archive-"+record.Event.ID, a.t("nostr.archive"), a.pal).OnClick(a.action(func() {
				review(nostrcomments.Approved)
			}))
		}
		if record.Decision != nostrcomments.Hidden {
			macSecondaryButton("nostr-hide-"+record.Event.ID, a.t("nostr.hide"), a.pal).OnClick(a.action(func() {
				review(nostrcomments.Hidden)
			}))
		}
		if record.Decision != nostrcomments.Pending {
			macSecondaryButton("nostr-restore-"+record.Event.ID, a.t("nostr.restore"), a.pal).OnClick(a.action(func() {
				review(nostrcomments.Pending)
			}))
		}
	})
}
