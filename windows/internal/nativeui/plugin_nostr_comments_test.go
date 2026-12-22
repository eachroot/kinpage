package nativeui

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/nostrcomments"
	"windows/internal/store"
)

type nostrUIBackend struct {
	fakeBackend
	active bool
	config nostrcomments.Config
	record nostrcomments.Record
}

func (b *nostrUIBackend) SetNostrCommentsPluginEnabled(value bool) { b.active = value }
func (b *nostrUIBackend) NostrComments(string) (nostrcomments.Config, []nostrcomments.Record, error) {
	return b.config, nil, nil
}
func (b *nostrUIBackend) ConfigureNostrComments(_ string, config nostrcomments.Config) (store.Site, error) {
	b.config = config
	b.sites[0].NostrComments = &b.config
	return b.sites[0], nil
}
func (b *nostrUIBackend) SyncNostrComments(context.Context, string) ([]nostrcomments.Record, error) {
	return []nostrcomments.Record{b.record}, nil
}
func (b *nostrUIBackend) ReviewNostrComment(_, _ string, decision nostrcomments.Decision) ([]nostrcomments.Record, error) {
	b.record.Decision = decision
	return []nostrcomments.Record{b.record}, nil
}

func TestNativeNostrPluginSiteSettingsAndInbox(t *testing.T) {
	site := store.Site{ID: "site1", Name: "Notebook", CustomCodeBodyEndEnabled: true, CustomCodeBodyEnd: `<script src="https://pin.ethna.me/comments.js"></script>`}
	backend := &nostrUIBackend{
		fakeBackend: fakeBackend{sites: []store.Site{site}},
		config:      nostrcomments.Config{Enabled: true, Relay: "wss://trial.example", Root: "https://trial.example/"},
		record:      nostrcomments.Record{Event: nostrcomments.Event{ID: "event", Content: "Test public comment"}},
	}
	app := New(backend)
	if _, ok := app.siteSettingsPlugin(siteSettingsTabNostrComments); ok || backend.active {
		t.Fatal("Nostr comments should be disabled by default")
	}
	if err := app.setPluginEnabled(nostrCommentsPluginID, true); err != nil || !backend.active {
		t.Fatal("could not start the Nostr comments plugin", err)
	}
	app.openSiteSettings(site)
	app.siteSettings.search = "Nostr"
	tt := ui.NewTester(app.View, 1360, 900)
	tt.Frame()
	if err := tt.Click("Nostr 评论 (插件 · Nostr 评论)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(app.t("nostr.legacyComments")) {
		t.Fatal("site settings did not warn about the existing KinPin script")
	}
	app.sites[0].CustomCodeBodyEndEnabled = false
	app.sites[0].ContentRevision++
	app.Refresh()
	tt.Frame()
	if tt.HasText(app.t("nostr.legacyComments")) {
		t.Fatal("warning stayed visible after disabling the old script")
	}
	if err := tt.Click("同步评论"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for app.siteSettings.nostrComments.sync != nil && time.Now().Before(deadline) {
		app.Refresh()
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if !tt.HasText("Test public comment") {
		t.Fatal("the synced comment is missing from the native inbox")
	}
	if err := tt.Click("批准归档"); err != nil {
		t.Fatal(err)
	}
	if backend.record.Decision != nostrcomments.Approved {
		t.Fatal("the native review did not save its decision")
	}
	if err := app.setPluginEnabled(nostrCommentsPluginID, false); err != nil || backend.active || app.siteSettings.tab == siteSettingsTabNostrComments {
		t.Fatal("stopping comments did not close the contribution", err)
	}
}
