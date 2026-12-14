package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/egoist/mygo"
	"windows/internal/nostrcomments"
	"windows/internal/store"
)

func nostrTrialSite(t *testing.T, origin, relay string) (*Library, string, store.Site, store.Article) {
	t.Helper()
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	lib := &Library{}
	lib.SetNostrCommentsPluginEnabled(true)
	site, err := lib.CreateSite("Kinpage Nostr Trial", "A synthetic publication used to test Nostr comments.")
	if err != nil {
		t.Fatal(err)
	}
	site, err = lib.ApplyBuiltinTemplate(site.ID, "notebook")
	if err != nil {
		t.Fatal(err)
	}
	article, err := lib.SaveArticle(site.ID, "", "A field note on small things", "This is a synthetic article published by Kinpage for the Nostr comments trial.\n\nLeave a comment or reply using a Nostr browser signer.")
	if err != nil {
		t.Fatal(err)
	}
	site, err = lib.ConfigureNostrComments(site.ID, nostrcomments.Config{Enabled: true, Relay: relay, Root: origin})
	if err != nil {
		t.Fatal(err)
	}
	return lib, root, site, article
}

func nostrTestEvent(t *testing.T, topic, content string) nostrcomments.Event {
	t.Helper()
	key, err := btcec.NewPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	event := nostrcomments.Event{
		PubKey: hex.EncodeToString(schnorr.SerializePubKey(key.PubKey())), CreatedAt: time.Now().Unix(),
		Kind: nostrcomments.Kind, Tags: [][]string{{"I", topic}, {"K", "web"}, {"i", topic}, {"k", "web"}},
		Content: content,
	}
	hash := event.EventHash()
	sig, err := schnorr.Sign(key, hash[:])
	if err != nil {
		t.Fatal(err)
	}
	event.ID, event.Signature = hex.EncodeToString(hash[:]), hex.EncodeToString(sig.Serialize())
	return event
}

func TestNostrCommentsStagedAndRemovedWithoutMutatingCache(t *testing.T) {
	lib, root, site, article := nostrTrialSite(t, "https://journal.example", "wss://relay.example/comments")
	stage := func(site store.Site) []byte {
		t.Helper()
		dir, err := lib.stageSiteSnapshot(root, site, []store.Article{article}, nil)
		if err != nil {
			t.Fatal(err)
		}
		page, err := os.ReadFile(filepath.Join(dir, article.ID, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	lib.SetNostrCommentsPluginEnabled(false)
	before := stage(site)
	if strings.Contains(string(before), "data-kinpage-comments") {
		t.Fatal("disabled plugin wrote a comment panel")
	}
	lib.SetNostrCommentsPluginEnabled(true)
	topic := site.NostrComments.Topic(article.ID)
	signed := nostrTestEvent(t, topic, "archived <script>alert(1)</script>")
	hidden := nostrTestEvent(t, topic, "only visible in the desktop inbox")
	if err := nostrcomments.SaveRecords(root, site.ID, []nostrcomments.Record{
		{Event: signed, Decision: nostrcomments.Approved},
		{Event: hidden, Decision: nostrcomments.Hidden},
	}); err != nil {
		t.Fatal(err)
	}
	rendered := string(stage(site))
	for _, expected := range []string{"data-kinpage-comments", topic, "comments.js", "archived &lt;script&gt;", hidden.ID} {
		if !strings.Contains(rendered, expected) {
			t.Errorf("published article does not contain %q", expected)
		}
	}
	if strings.Contains(rendered, hidden.Content) || strings.Contains(rendered, "<script>alert(1)</script>") {
		t.Fatal("a hidden comment or executable comment text leaked into the site")
	}
	if _, err := lib.ConfigureNostrComments(site.ID, nostrcomments.Config{
		Enabled: true, Root: "https://other.example", Relay: "wss://other.example",
	}); err == nil {
		t.Fatal("changing the fixed thread root should be rejected")
	}
	disabled, err := lib.ConfigureNostrComments(site.ID, nostrcomments.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if string(stage(disabled)) != string(before) || disabled.NostrComments.Root != site.NostrComments.Root {
		t.Fatal("disabling the site changed the base renderer output or reset the thread root")
	}
}

// Optional public trial export. The generated directory can be served unchanged
// by a test host after this publisher process exits.
func TestNostrTrialSnapshot(t *testing.T) {
	destination := os.Getenv("KINPAGE_NOSTR_TRIAL_OUTPUT")
	origin := os.Getenv("KINPAGE_NOSTR_TRIAL_ORIGIN")
	if destination == "" || origin == "" {
		t.Skip("set KINPAGE_NOSTR_TRIAL_OUTPUT and KINPAGE_NOSTR_TRIAL_ORIGIN")
	}
	relay := os.Getenv("KINPAGE_NOSTR_TRIAL_RELAY")
	if relay == "" {
		relay = "wss://" + strings.TrimPrefix(strings.TrimRight(origin, "/"), "https://") + "/relay"
	}
	lib, root, site, article := nostrTrialSite(t, origin, relay)
	if id := os.Getenv("KINPAGE_NOSTR_TRIAL_ARTICLE"); id != "" {
		article.ID = id
	}
	if os.Getenv("KINPAGE_NOSTR_TRIAL_ARCHIVE") == "1" {
		events, err := nostrcomments.Fetch(t.Context(), relay, []string{site.NostrComments.Topic(article.ID)})
		if err != nil {
			t.Fatal(err)
		}
		var records []nostrcomments.Record
		for _, event := range events {
			records = append(records, nostrcomments.Record{Event: event, Decision: nostrcomments.Approved})
		}
		if len(records) < 2 {
			t.Fatalf("expected the public relay's signed comment and reply, read %d events", len(records))
		}
		if err := nostrcomments.SaveRecords(root, site.ID, records); err != nil {
			t.Fatal(err)
		}
		t.Logf("verified and archived %d signed events from the public relay", len(records))
	}
	dir, err := lib.stageSiteSnapshot(root, site, []store.Article{article}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(destination, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	t.Logf("article path /%s/, thread %s", article.ID, site.NostrComments.Topic(article.ID))
}
