package localapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"windows/internal/store"
)

func TestMobileWorkspaceWritingSnapshot(t *testing.T) {
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = SaveConfig(root, true, 8086, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	server := NewServer(Backend{
		OpenStore:        func() (*store.Store, error) { return lib, nil },
		WakePublications: func() { t.Fatal("reading stats started a publication") },
	})
	direct := server.buildHandler(root)
	type snapshot struct {
		Daily        struct{ Date string }
		WritingStats struct {
			TotalChars, TotalDrafts, PublishedCount, ActiveDaysCount, CurrentStreak, BestStreak int
			ActiveDates                                                                         []string
		}
		Badges []struct {
			ID, Kind                           string
			Value, Tier, CurrentGoal, NextGoal int
			Progress                           float64
			Unlocked                           bool
		}
	}
	read := func(paired bool) snapshot {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v0/mobile/workspace", nil)
		res := httptest.NewRecorder()
		if paired {
			server.ServePairedMobile(res, req)
		} else {
			req.SetBasicAuth("Planet", "test-passcode")
			direct.ServeHTTP(res, req)
		}
		var body snapshot
		if res.Code != 200 || res.Header().Get("Cache-Control") != "no-store" ||
			json.Unmarshal(res.Body.Bytes(), &body) != nil || len(body.Badges) != 4 ||
			body.WritingStats.ActiveDates == nil || strings.Contains(res.Body.String(), "PRIVATE") {
			t.Fatalf("invalid workspace: %d %s", res.Code, res.Body)
		}
		return body
	}
	empty := read(false)
	if len(empty.WritingStats.ActiveDates) != 0 {
		t.Fatal(empty)
	}
	for i, kind := range []string{"active_days", "streak", "published", "planet"} {
		b := empty.Badges[i]
		if b.ID != kind || b.Kind != kind || b.Unlocked || b.NextGoal <= 0 || b.Progress != 0 {
			t.Fatal(b)
		}
	}
	site, err := lib.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	post, err := lib.SaveArticle(site.ID, "", "PRIVATE", "邻 页\n📓")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := lib.SaveDraft(site.ID, "", "", "PRIVATE", "PRIVATE\tD")
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.SetPublished(site.ID, "ipns", "cid"); err != nil {
		t.Fatal(err)
	}
	got := read(false)
	if paired := read(true); !reflect.DeepEqual(got, paired) {
		t.Fatalf("direct %+v paired %+v", got, paired)
	}
	s := got.WritingStats
	if s.TotalChars != 11 || s.TotalDrafts != 1 || s.PublishedCount != 1 ||
		s.CurrentStreak != 1 || s.BestStreak != 1 || s.ActiveDaysCount != 1 ||
		!reflect.DeepEqual(s.ActiveDates, []string{post.Created.In(time.Local).Format(time.DateOnly)}) {
		t.Fatalf("stats: %+v", s)
	}
	if b := got.Badges[2]; b.Value != 1 || b.Tier != 1 || !b.Unlocked || b.CurrentGoal != 1 || b.NextGoal != 5 || b.Progress != 0.2 {
		t.Fatalf("published: %+v", b)
	}
	if got.Badges[1].Unlocked || !got.Badges[3].Unlocked {
		t.Fatal(got.Badges)
	}
	if err := lib.DeleteArticle(site.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if updated := read(true); updated.Badges[2].Unlocked || updated.WritingStats.TotalChars != 8 {
		t.Fatal(updated)
	}
	if err := lib.DeleteDraft(site.ID, draft.ID); err != nil {
		t.Fatal(err)
	}
	if updated := read(false); updated.WritingStats.TotalChars != 0 || updated.Badges[0].Unlocked || !updated.Badges[3].Unlocked {
		t.Fatal(updated)
	}
	if err := lib.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if updated := read(true); !reflect.DeepEqual(updated, empty) {
		t.Fatalf("site removal: %+v", updated)
	}
}
