package store

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestMobileWritingCalendarAndDashboard(t *testing.T) {
	loc := time.FixedZone("desk", 8*3600)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 15, 0, 0, loc).UTC() }
	published := day(1)
	s := &Store{data: data{
		DesktopID: "test",
		Sites: []Site{
			{ID: "live", Archived: true, LastPublished: &published},
			{ID: "other", LastPublishedCID: "cid"},
			{ID: "removed", Removed: true, LastPublishedCID: "cid"},
			{ID: "pending", DeletionPending: true, LastPublishedCID: "cid"},
		},
		Articles: []Article{
			{SiteID: "live", ID: "oldest", Created: day(1), Modified: day(1), Content: "文 字\t📓\r\n", Title: "Longest"},
			{SiteID: "live", Removed: true, Created: day(8), Content: "deleted"},
			{SiteID: "removed", Created: day(8), Content: "recycled"},
			{SiteID: "missing", Created: day(8), Content: "unknown"},
		},
		Drafts: []Draft{
			{SiteID: "live", Created: day(1), Modified: day(10), Content: "一　静"},
			{SiteID: "pending", Created: day(8), Content: "pending"},
		},
	}}
	for d := 2; d <= 7; d++ {
		s.data.Articles = append(s.data.Articles, Article{
			ID: fmt.Sprint(d), SiteID: "live", Created: day(d), Modified: day(d), Content: "a",
		})
	}
	read := func(d int) MobileWorkspace {
		t.Helper()
		w, err := s.MobileWorkspace(day(d).In(loc))
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	desk := s.Dashboard()
	if len(desk.RecentArticles) != 6 || desk.TotalChars != 12 || desk.LongestTitle != "Longest" || desk.LongestChars != 3 {
		t.Fatalf("dashboard omitted older bodies: %+v", desk)
	}
	*desk.Sites[0].LastPublished = time.Time{}
	desk.RecentArticles[0].ID = "changed"
	if again := s.Dashboard(); !again.Sites[0].LastPublished.Equal(day(1)) || again.RecentArticles[0].ID != "7" {
		t.Fatal("dashboard allowed callers to mutate cached data")
	}
	w := read(11)
	if w.Stats.TotalChars != desk.TotalChars || w.Stats.PublishedCount != 7 || w.Stats.TotalDrafts != 1 ||
		w.Stats.ActiveDaysCount != 8 || w.Stats.ActiveDates[0] != "2026-12-01" || w.Stats.ActiveDates[7] != "2026-12-10" ||
		w.Stats.CurrentStreak != 1 || w.Stats.BestStreak != 7 || w.Badges[1].Tier != 2 || w.Badges[3].Value != 2 ||
		!slices.Equal(w.Badges, ComputeWritingBadges(s.writingActivityIn(loc), desk)) {
		t.Fatalf("desktop and mobile differ: %+v", w)
	}
	w.Badges[1].Tier = 42
	w.Stats.ActiveDates[0] = "changed"
	if next := read(12); next.Stats.CurrentStreak != 0 || next.Stats.ActiveDates[0] != "2026-12-01" || next.Badges[1].Tier != 2 {
		t.Fatalf("stale or mutable snapshot: %+v", next)
	}
	if got := read(5).Stats.CurrentStreak; got != 5 {
		t.Fatalf("future article affected current streak: %d", got)
	}
	if max := buildBadge("published", BadgeKindPublished, 101, publishedTiers); max.NextGoal != 0 || max.Progress != 1 {
		t.Fatalf("wrong progress at maximum tier: %+v", max)
	}
}

func TestMobileWritingRefreshAfterExternalWrite(t *testing.T) {
	root := t.TempDir()
	desktop, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := desktop.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := desktop.MobileWorkspace(time.Now())
	if err != nil || before.Stats.TotalChars != 0 {
		t.Fatalf("initial workspace: %+v %v", before, err)
	}
	other, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = other.SaveArticle(site.ID, "", "Title", "A B"); err != nil {
		t.Fatal(err)
	}
	if changed, err := desktop.ReloadIfExternallyModified(); err != nil || !changed {
		t.Fatalf("reload: %v %v", changed, err)
	}
	after, err := desktop.MobileWorkspace(time.Now())
	if err != nil || after.DesktopID != before.DesktopID || after.Stats.TotalChars != 2 ||
		!after.Badges[2].Unlocked || desktop.Dashboard().TotalChars != 2 {
		t.Fatalf("stale data after reload: %+v %v", after, err)
	}
}
