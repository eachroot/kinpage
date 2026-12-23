package store

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"windows/internal/feeds"
)

func TestSetSiteArchived(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.CreateSite("My Blog", "About")
	if err != nil {
		t.Fatal(err)
	}
	archived, err := s.SetSiteArchived(site.ID, true)
	if err != nil || !archived.Archived {
		t.Fatalf("expected archived site, got %+v, err=%v", archived, err)
	}
	unarchived, err := s.SetSiteArchived(site.ID, false)
	if err != nil || unarchived.Archived {
		t.Fatalf("expected unarchived site, got %+v, err=%v", unarchived, err)
	}
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSiteArchived(site.ID, true); err == nil {
		t.Fatal("expected error archiving removed site")
	}
}

func TestUpdateArticleDate(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.CreateSite("Blog", "")
	if err != nil {
		t.Fatal(err)
	}
	art, err := s.SaveArticle(site.ID, "", "Hello", "Body")
	if err != nil {
		t.Fatal(err)
	}
	customDate := time.Date(2024, 5, 20, 14, 30, 0, 0, time.UTC)
	updated, err := s.UpdateArticleDate(site.ID, art.ID, customDate)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Created.Equal(customDate) {
		t.Fatalf("expected created %v, got %v", customDate, updated.Created)
	}
	if _, err := s.UpdateArticleDate(site.ID, art.ID, time.Time{}); err == nil {
		t.Fatal("expected error for zero date")
	}
}

func TestArticleAndSubscriptionStarTypes(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.CreateSite("Blog", "")
	if err != nil {
		t.Fatal(err)
	}
	art, err := s.SaveArticle(site.ID, "", "Task Post", "Body")
	if err != nil {
		t.Fatal(err)
	}
	starred, err := s.SetArticleStar(site.ID, art.ID, true, StarTypeTodo)
	if err != nil || !starred.Starred || starred.StarType != StarTypeTodo {
		t.Fatalf("expected todo star, got %+v, err=%v", starred, err)
	}
	cleared, err := s.SetArticleStar(site.ID, art.ID, false, StarTypeHeart)
	if err != nil || cleared.Starred || cleared.StarType != StarTypeDefault {
		t.Fatalf("expected cleared star reset to default, got %+v, err=%v", cleared, err)
	}
	if _, err := s.SetArticleStar(site.ID, art.ID, true, 99); err == nil {
		t.Fatal("expected invalid starType error")
	}

	// Legacy JSON compatibility: starred:true without starType defaults to StarTypeDefault.
	var legacy Article
	if err := json.Unmarshal([]byte(`{"id":"a1","siteId":"s1","title":"Old","starred":true}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if !legacy.Starred || legacy.StarType != StarTypeDefault {
		t.Fatalf("legacy star compatibility failed: %+v", legacy)
	}

	// Subscription star types.
	subURL := "https://example.com/feed.xml"
	if _, err := s.SaveSubscription(subURL, feeds.Feed{
		Title: "Example",
		Items: []feeds.Item{{ID: "i1", Title: "Item 1"}},
	}); err != nil {
		t.Fatal(err)
	}
	subs, err := s.ListSubscriptions()
	if err != nil || len(subs) != 1 {
		t.Fatalf("expected 1 sub, got %d, err=%v", len(subs), err)
	}
	key := feeds.ItemKey(subs[0].Feed.Items[0])
	if err := s.SetSubscriptionStar(subURL, key, true, StarTypeSparkles); err != nil {
		t.Fatal(err)
	}
	subs, _ = s.ListSubscriptions()
	if !subs[0].Feed.Items[0].Starred || subs[0].Feed.Items[0].StarType != StarTypeSparkles {
		t.Fatalf("expected sparkles star on sub item, got %+v", subs[0].Feed.Items[0])
	}
}

func TestMoveArticleRecordAndSlugDeduplication(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	siteA, _ := s.CreateSite("Site A", "")
	siteB, _ := s.CreateSite("Site B", "")
	artA, _ := s.SaveArticle(siteA.ID, "", "About A", "Body A")
	artB, _ := s.SaveArticle(siteB.ID, "", "About B", "Body B")
	if _, err := s.UpdateArticleSettings(siteA.ID, artA.ID, "about", 0, "", false, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateArticleSettings(siteB.ID, artB.ID, "about", 0, "", false, 1); err != nil {
		t.Fatal(err)
	}

	moved, err := s.MoveArticleRecord(siteA.ID, artA.ID, siteB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if moved.SiteID != siteB.ID {
		t.Fatalf("expected siteID %s, got %s", siteB.ID, moved.SiteID)
	}
	if moved.Slug != "about-2" {
		t.Fatalf("expected deduplicated slug about-2, got %q", moved.Slug)
	}
	artsA, _ := s.ListArticles(siteA.ID)
	artsB, _ := s.ListArticles(siteB.ID)
	if len(artsA) != 0 || len(artsB) != 2 {
		t.Fatalf("expected 0 in A and 2 in B, got %d and %d", len(artsA), len(artsB))
	}
}

func TestMoveArticleKeepsDraftConflictAndUniqueSlug(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	from, err := s.CreateSite("from", "")
	if err != nil {
		t.Fatal(err)
	}
	to, err := s.CreateSite("to", "")
	if err != nil {
		t.Fatal(err)
	}
	create := func(site string) Article {
		t.Helper()
		a, err := s.SaveArticle(site, "", "About", "original")
		if err != nil {
			t.Fatal(err)
		}
		a, err = s.UpdateArticleSettings(site, a.ID, "about", 0, "", false, 0)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := create(from.ID)
	create(to.ID)
	stale, err := s.SaveDraft(from.ID, "", a.ID, "old", "changes to old")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveArticle(from.ID, a.ID, "new", "newer version"); err != nil {
		t.Fatal(err)
	}
	fresh, err := s.SaveDraft(from.ID, "", a.ID, "new", "changes to new")
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.SaveDraft(from.ID, "", a.ID, "other", "another edit")
	if err != nil {
		t.Fatal(err)
	}
	moved, err := s.MoveArticleRecord(from.ID, a.ID, to.ID)
	if err != nil {
		t.Fatal(err)
	}
	bases := make(map[string]*time.Time)
	for _, d := range s.data.Drafts {
		bases[d.ID] = d.BaseModified
	}
	if bases[fresh.ID] == bases[other.ID] {
		t.Fatal("moved drafts share a mutable revision")
	}
	_, snapshot, _, err := s.DraftSnapshot(to.ID, other.ID)
	if err != nil || snapshot.BaseModified == nil || !snapshot.BaseModified.Equal(moved.Modified) {
		t.Fatalf("incorrect revision after move: %v, %v", snapshot.BaseModified, err)
	}
	*snapshot.BaseModified = time.Time{}
	for _, id := range []string{fresh.ID, other.ID} {
		_, d, _, err := s.DraftSnapshot(to.ID, id)
		if err != nil || d.BaseModified == nil || !d.BaseModified.Equal(moved.Modified) {
			t.Errorf("mutating a snapshot changed revision of draft %s: %v, %v", id, d.BaseModified, err)
		}
	}
	if _, err = s.PublishDraft(to.ID, stale.ID, stale.Title, stale.Content); err == nil || err.Error() != "原文章已更改，请先检查草稿以免覆盖新内容" {
		t.Fatalf("move lost original conflict: %v", err)
	}
	published, err := s.PublishDraft(to.ID, fresh.ID, fresh.Title, fresh.Content)
	if err != nil || published.ID != moved.ID || published.Slug != "about-2" || published.Content != fresh.Content {
		t.Fatalf("current revision should remain publishable at moved URL: %q %v", published.Slug, err)
	}
}
