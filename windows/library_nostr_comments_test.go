package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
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
	site, err := lib.CreateSite("KinPage Nostr Trial", "A synthetic publication used to test Nostr comments.")
	if err != nil {
		t.Fatal(err)
	}
	site, err = lib.ApplyBuiltinTemplate(site.ID, "notebook")
	if err != nil {
		t.Fatal(err)
	}
	prefill, _, err := lib.NostrComments(site.ID)
	if err != nil || prefill.Enabled || prefill.Relay != nostrcomments.DefaultRelay {
		t.Fatalf("unexpected initial comment settings: %+v, %v", prefill, err)
	}
	article, err := lib.SaveArticle(site.ID, "", "A field note on small things", "This is a synthetic article published by KinPage for the Nostr comments trial.\n\nLeave a comment or reply using a Nostr browser signer.")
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

func TestNostrDefaultRelayAndCustomRelaySurviveReenable(t *testing.T) {
	lib, _, site, _ := nostrTrialSite(t, "https://journal.example", " ")
	if cfg := site.NostrComments; cfg.Relay != "wss://kintalk.eachroot.com/" || !cfg.Enabled {
		t.Fatalf("missing default relay: %+v", cfg)
	}
	if _, err := lib.ConfigureNostrComments(site.ID, nostrcomments.Config{Enabled: true, Relay: "https://invalid.example/"}); err == nil {
		t.Fatal("invalid custom relay silently fell back to the shared relay")
	}
	const custom = "wss://relay.example/comments"
	for _, edit := range []nostrcomments.Config{
		{Enabled: true, Relay: custom}, {}, {Enabled: true},
	} {
		if _, err := lib.ConfigureNostrComments(site.ID, edit); err != nil {
			t.Fatal(err)
		}
		saved, _, err := lib.NostrComments(site.ID)
		if err != nil || saved.Enabled != edit.Enabled || saved.Relay != custom || saved.Root != site.NostrComments.Root {
			t.Fatalf("saved config after %+v: %+v, %v", edit, saved, err)
		}
	}
}

func TestNostrWidgetReplacesOnlyRetiredKinPinScript(t *testing.T) {
	lib, root, site, article := nostrTrialSite(t, "https://journal.example", "")
	const custom = `<script>const mark = "</body>"</script>`
	const old = `<script defer src="https://pin.ethna.me/comments.js" data-slug="blog" data-site="demo"></script>`
	code, err := json.Marshal(store.SiteCustomCode{BodyEndEnabled: true, BodyEnd: custom + old})
	if err != nil {
		t.Fatal(err)
	}
	site, err = lib.UpdateSiteCustomCode(site.ID, string(code))
	if err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true, false} {
		lib.SetNostrCommentsPluginEnabled(enabled)
		dir, err := lib.stageSiteSnapshot(root, site, []store.Article{article}, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{"index.html", "page1.html", "archive.html", filepath.Join(article.ID, "index.html")} {
			page, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			rendered := string(page)
			if strings.Contains(rendered, "pin.ethna.me/comments.js") || !strings.Contains(rendered, custom) {
				t.Fatalf("%s: only the retired KinPin script should be skipped", file)
			}
			widget := strings.Index(rendered, "../kinpage-plugins/kintalk/comments.js")
			if enabled && filepath.Dir(file) == article.ID {
				if widget < strings.Index(rendered, custom) || !strings.Contains(rendered, `"relay":"wss://kintalk.eachroot.com/"`) {
					t.Fatal("expected the local widget after retained custom code with the default relay configured")
				}
			} else if widget >= 0 {
				t.Fatalf("%s: unexpected Nostr script", file)
			}
		}
	}
	saved, _, _, err := lib.deploymentSite(site.ID)
	if err != nil || !saved.CustomCodeBodyEndEnabled || saved.CustomCodeBodyEnd != custom+old {
		t.Fatalf("publishing changed stored code: %v", err)
	}
}

func TestNostrCommentsStagedAndRemovedWithoutMutatingCache(t *testing.T) {
	lib, root, site, article := nostrTrialSite(t, "https://journal.example", "wss://relay.example/comments")
	article.Slug = "field-note"
	var staged string
	stage := func(site store.Site) []byte {
		t.Helper()
		dir, err := lib.stageSiteSnapshot(root, site, []store.Article{article}, nil)
		if err != nil {
			t.Fatal(err)
		}
		staged = dir
		if !lib.nostrCommentsOn.Load() || !site.NostrComments.Enabled {
			for _, path := range []string{nostrcomments.AssetsPath, filepath.Join(article.ID, "comments.json"), filepath.Join(article.Slug, "comments.json")} {
				if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
					t.Fatalf("disabled comments contributed %s: %v", path, err)
				}
			}
		}
		page, err := os.ReadFile(filepath.Join(dir, article.ID, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		alias, err := os.ReadFile(filepath.Join(dir, article.Slug, "index.html"))
		if err != nil || !bytes.Equal(page, alias) {
			t.Fatalf("custom URL and ID must serve the same article and comment panel: %v", err)
		}
		return page
	}
	lib.SetNostrCommentsPluginEnabled(false)
	before := stage(site)
	if strings.Contains(string(before), "data-kintalk-comments") || strings.Contains(string(before), "comments.js") {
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
	for _, expected := range []string{"data-kintalk-comments", topic, site.NostrComments.Relay, "archived &lt;script&gt;", hidden.ID} {
		if !strings.Contains(rendered, expected) {
			t.Errorf("published article does not contain %q", expected)
		}
	}
	const script = `<script src="../kinpage-plugins/kintalk/comments.js" defer></script>`
	if strings.Count(rendered, "comments.js") != 1 || !strings.Contains(rendered, script+"\n</body>") ||
		strings.Index(rendered, script) < strings.Index(rendered, "data-comment-config") ||
		strings.Contains(rendered, "comments.css") || strings.Contains(rendered, "verify.js") {
		t.Fatal("expected a single local widget script at the end of the article body")
	}
	path := filepath.Join(nostrcomments.AssetsPath, "comments.js")
	scriptBytes, err := os.ReadFile(filepath.Join(staged, path))
	if err != nil {
		t.Fatal(err)
	}
	// The publisher and its embedded kit must reuse the same panel. Otherwise
	// the kit inserts a second form and leaves the archived thread disconnected.
	if !bytes.Contains(scriptBytes, []byte(`[data-kintalk-comments]`)) {
		t.Fatal("embedded widget cannot reuse the published KinTalk panel")
	}
	localBytes, err := os.ReadFile(filepath.Join("internal", "nostrcomments", "web", "comments.js"))
	if err != nil || len(scriptBytes) == 0 || !bytes.Equal(scriptBytes, localBytes) {
		t.Fatalf("published widget differs from the bundled script: %v", err)
	}
	archive, err := os.ReadFile(filepath.Join(staged, article.ID, "comments.json"))
	var approved []nostrcomments.Event
	if err != nil || json.Unmarshal(archive, &approved) != nil || len(approved) != 1 || approved[0].ID != signed.ID {
		t.Fatalf("expected only the approved comment in the archive: %v", err)
	}
	aliasArchive, err := os.ReadFile(filepath.Join(staged, article.Slug, "comments.json"))
	if err != nil || !bytes.Equal(archive, aliasArchive) {
		t.Fatalf("custom URL must serve the same moderated archive: %v", err)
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

func TestNostrCommentsOnImportedArticleSlug(t *testing.T) {
	lib, root, site, article := nostrTrialSite(t, "https://journal.example", "")
	site.Imported = true
	if err := os.MkdirAll(filepath.Join(root, "imports", site.ID, article.ID), 0700); err != nil {
		t.Fatal(err)
	}
	// Imported URLs can exist only in the original metadata.
	raw := json.RawMessage(`{"id":"` + site.ID + `","templateName":"Plain","articles":[{"id":"` + article.ID + `","slug":"field-note","link":"/field-note/"}]}`)
	dir, err := lib.stageSiteSnapshot(root, site, []store.Article{article}, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{article.ID, "field-note"} {
		page, err := os.ReadFile(filepath.Join(dir, path, "index.html"))
		if err != nil || bytes.Count(page, []byte("data-kintalk-comments")) != 1 || !bytes.Contains(page, []byte(site.NostrComments.Topic(article.ID))) {
			t.Errorf("missing shared comment thread at %s: %v", path, err)
		}
		archive, err := os.ReadFile(filepath.Join(dir, path, "comments.json"))
		if err != nil || string(archive) != "[]" {
			t.Errorf("missing empty archive at %s: %v", path, err)
		}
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
