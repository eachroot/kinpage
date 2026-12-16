package nativeui

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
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
	loaded bool
	saved  nostrcomments.Config
	draft  nostrcomments.Config
	rows   []nostrcomments.Record
	cancel context.CancelFunc
	sync   chan nostrCommentSyncResult
	page   int
	err    string
	msg    string

	legacyCheckedRevision uint64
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
			view:     func(c *ui.Context) { a.viewNostrCommentsSettings(c, backend) },
		},
	})
}

func (a *App) viewNostrCommentsSettings(c *ui.Context, backend nostrCommentsBackend) {
	siteID, state, pal := a.siteSettings.siteID, &a.siteSettings.nostrComments, a.pal
	if site := a.findSiteByID(siteID); site != nil && (!state.loaded || state.legacyCheckedRevision != site.ContentRevision) {
		_, state.legacyComments = sitegen.WithoutKinPinComments(*site)
		state.legacyCheckedRevision = site.ContentRevision
	}
	if !state.loaded {
		config, records, err := backend.NostrComments(siteID)
		if err != nil {
			state.err = err.Error()
		}
		state.saved, state.draft, state.loaded = config, config, true
		state.setRows(records)
	}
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

	macInsetCard(c, pal, func() {
		ui.Checkbox(c.Key("nostr-enabled"), &state.draft.Enabled, a.t("nostr.enableSite"))
		if state.legacyComments {
			ui.Text(c, a.t("nostr.legacyComments")).FontSize(12).TextColor(pal.prefsInk)
		}
		macField(c, a.t("nostr.relay"), "", pal, func() {
			ui.TextInput(c.Key("nostr-relay"), &state.draft.Relay).Placeholder(state.saved.RelayURL()).AlignSelf(ui.Stretch)
		})
		macField(c, a.t("nostr.root"), a.t("nostr.rootHelp"), pal, func() {
			if state.saved.Root == "" {
				ui.TextInput(c.Key("nostr-root"), &state.draft.Root).Placeholder("https://").AlignSelf(ui.Stretch)
			} else {
				ui.Text(c, state.saved.Root).FontSize(12).TextColor(pal.prefsInk)
			}
		})
		ui.Row(c).Gap(8).Children(func() {
			if macPrimaryButtonSmall(c, "nostr-save", a.t("nostr.save"), pal) {
				site, err := backend.ConfigureNostrComments(siteID, state.draft)
				if err != nil {
					state.err, state.msg = err.Error(), ""
				} else if site.NostrComments != nil {
					state.stop()
					state.saved, state.draft = *site.NostrComments, *site.NostrComments
					state.err, state.msg = "", a.t("nostr.republish")
					a.Reload()
				}
			}
			if state.saved.Enabled && state.sync == nil && macSecondaryButton(c, "nostr-sync", a.t("nostr.sync"), pal) {
				a.startNostrSync(backend, siteID, state)
			}
		})
		if state.sync != nil {
			ui.Text(c, a.t("nostr.syncing")).FontSize(12).TextColor(pal.prefsMuted)
		}
		if state.err != "" {
			ui.Text(c, state.err).FontSize(12).TextColor(pal.danger)
		} else if state.msg != "" {
			ui.Text(c, state.msg).FontSize(12).TextColor(pal.prefsMuted)
		}
	})
	a.viewNostrCommentInbox(c, backend, state, siteID)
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

func (a *App) viewNostrCommentInbox(c *ui.Context, backend nostrCommentsBackend, state *nostrCommentSiteState, siteID string) {
	if len(state.rows) == 0 {
		return
	}
	const pageSize = 15
	macInsetCard(c, a.pal, func() {
		ui.Text(c, a.t("nostr.inbox")).FontSize(14).FontWeight(600).TextColor(a.pal.prefsInk)
		ui.Text(c, a.t("nostr.inboxHelp")).FontSize(12).TextColor(a.pal.prefsMuted)
		lo := state.page * pageSize
		hi := min(lo+pageSize, len(state.rows))
		for _, record := range state.rows[lo:hi] {
			a.viewNostrCommentRecord(c.Key(record.Event.ID), backend, record, state, siteID)
		}
		ui.Row(c).Gap(8).Children(func() {
			if lo > 0 && macSecondaryButton(c, "nostr-prev", a.t("nostr.prev"), a.pal) {
				state.page--
			}
			if hi < len(state.rows) && macSecondaryButton(c, "nostr-next", a.t("nostr.next"), a.pal) {
				state.page++
			}
		})
	})
}

func (a *App) viewNostrCommentRecord(c *ui.Context, backend nostrCommentsBackend, record nostrcomments.Record, state *nostrCommentSiteState, siteID string) {
	decision := record.Decision
	label := a.t("nostr.pending")
	switch decision {
	case nostrcomments.Approved:
		label = a.t("nostr.approved")
	case nostrcomments.Hidden:
		label = a.t("nostr.hidden")
	}
	hairlineH(c, a.pal)
	ui.Text(c, label+" · "+time.Unix(record.Event.CreatedAt, 0).Local().Format("2006-01-02 15:04")).FontSize(11).TextColor(a.pal.prefsMuted)
	ui.Text(c, record.Event.Content).FontSize(13).TextColor(a.pal.prefsInk)
	ui.Row(c).Gap(8).Wrap().Children(func() {
		if record.Decision != nostrcomments.Approved && macSecondaryButton(c, "archive", a.t("nostr.archive"), a.pal) {
			decision = nostrcomments.Approved
		}
		if record.Decision != nostrcomments.Hidden && macSecondaryButton(c, "hide", a.t("nostr.hide"), a.pal) {
			decision = nostrcomments.Hidden
		}
		if record.Decision != nostrcomments.Pending && macSecondaryButton(c, "restore", a.t("nostr.restore"), a.pal) {
			decision = nostrcomments.Pending
		}
	})
	if decision != record.Decision {
		records, err := backend.ReviewNostrComment(siteID, record.Event.ID, decision)
		if err != nil {
			state.err, state.msg = err.Error(), ""
		} else {
			state.setRows(records)
			state.err, state.msg = "", a.t("nostr.republish")
		}
	}
}
