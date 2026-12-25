package localapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"windows/internal/store"
)

const mobileArticlesPath = "/v0/mobile/articles"

func TestArticlePreviewVisibleText(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"# 文章\n\n**邻页**用 [Markdown](https://example.org/private) 写作。", "文章 邻页用 Markdown 写作。"},
		{"![secret](private.jpg)\n\n第一行\n下一行 &amp; `代码`", "第一行 下一行 & 代码"},
		{"<script>private()</script>\n\n正文", "正文"},
		{"**" + strings.Repeat("邻📓", 91) + "**", strings.Repeat("邻📓", 90)},
	} {
		if got := articlePreview(tc.body); got != tc.want {
			t.Errorf("preview = %q, want %q", got, tc.want)
		}
	}
}

type articleListResponse struct {
	Articles []struct {
		ArticleID, SiteID, SiteName, Title, Preview, Status string
		UpdatedAt                                           int64
		PublishedAt                                         *int64
		ArticleURL                                          string
	}
}

func TestMobileArticlesAuthorization(t *testing.T) {
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	api := NewServer(Backend{OpenStore: func() (*store.Store, error) { return lib, nil }, WakePublications: func() { t.Fatal("read started publishing") }})
	handler := api.buildHandler(root)
	get := func(auth bool, want int, ids ...string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, mobileArticlesPath, nil)
		if auth {
			req.SetBasicAuth("Planet", "test-passcode")
		}
		for _, target := range ids {
			req.Header.Add(DesktopIDHeader, target)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("target %v: got %d %s, want %d with no-store", ids, rec.Code, rec.Body, want)
		}
		if want == http.StatusOK && strings.TrimSpace(rec.Body.String()) != `{"articles":[]}` {
			t.Fatalf("empty workspace must clear the mirror: %s", rec.Body)
		}
		if want == http.StatusPreconditionFailed && !strings.Contains(rec.Body.String(), "desktop_mismatch") {
			t.Fatalf("wrong target error: %s", rec.Body)
		}
	}
	get(true, http.StatusForbidden, id)
	if _, err := SaveConfig(root, true, 8086, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	get(false, http.StatusUnauthorized, id)
	get(true, http.StatusPreconditionFailed)
	get(true, http.StatusPreconditionFailed, testMobileArticle)
	get(true, http.StatusPreconditionFailed, id, id)
	get(true, http.StatusOK, strings.ToLower(id))
	for _, target := range []struct{ method, suffix string }{
		{http.MethodPost, ""}, {http.MethodGet, "/extra"}, {http.MethodGet, "?limit=1"},
	} {
		req := httptest.NewRequest(target.method, mobileArticlesPath+target.suffix, nil)
		req.Header.Set(DesktopIDHeader, id)
		req.SetBasicAuth("Planet", "test-passcode")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("unexpected route %s %s: %d", target.method, req.URL, rec.Code)
		}
	}
}

func TestMobileArticlesMirrorTracksSavedEdits(t *testing.T) {
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	first, err := lib.CreateSite("Journal", "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := lib.CreateSite("Notes", "")
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveConfig(root, true, 8086, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	api := NewServer(Backend{OpenStore: func() (*store.Store, error) { return lib, nil }, WakePublications: func() { t.Fatal("read started publishing") }})
	direct := api.buildHandler(root)
	read := func() articleListResponse {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, mobileArticlesPath, nil)
		req.Header.Set(DesktopIDHeader, id)
		req.Header.Set("X-Kinpage-Desktop-Id", id)
		paired := httptest.NewRecorder()
		api.ServePairedMobile(paired, req)
		req.SetBasicAuth("Planet", "test-passcode")
		rec := httptest.NewRecorder()
		direct.ServeHTTP(rec, req)
		if paired.Code != http.StatusOK || rec.Code != http.StatusOK || paired.Body.String() != rec.Body.String() || paired.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("paired %d %s, direct %d %s", paired.Code, paired.Body, rec.Code, rec.Body)
		}
		var list articleListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || list.Articles == nil ||
			strings.Contains(rec.Body.String(), "PRIVATE_TAIL") || strings.Contains(rec.Body.String(), `"content":`) {
			t.Fatalf("invalid mirror: %s", rec.Body)
		}
		for i := 1; i < len(list.Articles); i++ {
			if list.Articles[i-1].UpdatedAt < list.Articles[i].UpdatedAt {
				t.Fatal("not sorted by last update")
			}
		}
		return list
	}
	post, err := lib.SaveArticle(first.ID, "", "Field notes", "# Write\n\n[**offline**](https://example.org/private).\n")
	if err != nil {
		t.Fatal(err)
	}
	post, err = lib.UpdateArticleSettings(first.ID, post.ID, "field-notes", 0, "", false, 1)
	if err != nil {
		t.Fatal(err)
	}
	post, err = lib.UpdateArticleDate(first.ID, post.ID, time.UnixMilli(1700000000123))
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.SetPublished(first.ID, "k51journal", "bafyexample"); err != nil {
		t.Fatal(err)
	}
	draft, err := lib.SaveDraft(first.ID, "", post.ID, "Revising", strings.Repeat("邻页📓", 90)+"PRIVATE_TAIL")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.SetSiteArchived(first.ID, true); err != nil {
		t.Fatal(err)
	}
	list := read()
	if len(list.Articles) != 2 || list.Articles[0].ArticleID == list.Articles[1].ArticleID {
		t.Fatalf("published and draft must coexist on a read-only site: %+v", list)
	}
	for _, row := range list.Articles {
		if row.SiteID != first.ID || row.SiteName != first.Name {
			t.Fatalf("wrong site: %+v", row)
		}
		switch row.ArticleID {
		case post.ID:
			if row.Status != "published" || row.Title != post.Title || row.Preview != "Write offline." ||
				row.UpdatedAt != post.Modified.UnixMilli() || row.PublishedAt == nil || *row.PublishedAt != post.Created.UnixMilli() ||
				row.ArticleURL != "https://ethna.me/ipns/k51journal/field-notes/" {
				t.Fatalf("published entry: %+v", row)
			}
		case draft.ID:
			if row.Status != "draft" || row.Title != draft.Title || row.UpdatedAt != draft.Modified.UnixMilli() ||
				row.PublishedAt != nil || row.ArticleURL != "" || !strings.HasPrefix(row.Preview, "邻页📓") || strings.ContainsRune(row.Preview, utf8.RuneError) {
				t.Fatalf("draft entry: %+v", row)
			}
		default:
			t.Fatalf("unexpected entry: %+v", row)
		}
	}
	if _, err := lib.SetSiteArchived(first.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.MoveArticleRecord(first.ID, post.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.SaveDraft(first.ID, "", "", "Independent", "first site"); err != nil {
		t.Fatal(err)
	}
	list = read()
	if len(list.Articles) != 3 {
		t.Fatalf("expected both sites: %+v", list)
	}
	for _, row := range list.Articles {
		if (row.ArticleID == draft.ID || row.ArticleID == post.ID) && (row.SiteID != second.ID || row.SiteName != second.Name || row.ArticleURL != "") {
			t.Fatalf("stale owner/link after move: %+v", row)
		}
	}
	if err := lib.RemoveSite(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := lib.DeleteArticle(second.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	lib, err = store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if list := read(); len(list.Articles) != 1 || list.Articles[0].ArticleID != draft.ID || list.Articles[0].Status != "draft" {
		t.Fatalf("expected only the detached draft: %+v", list)
	}
	if err := lib.DeleteDraft(second.ID, draft.ID); err != nil {
		t.Fatal(err)
	}
	if list := read(); len(list.Articles) != 0 {
		t.Fatalf("stale records after deletion: %+v", list)
	}
}

func TestMobileArticlesKeepsEveryRecordWhenPreviewsAreLarge(t *testing.T) {
	lib, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	site := store.Site{ID: testMobileOperation, Name: "Journal", IPNS: "k51journal", Domain: "journal.example.org"}
	posts := make([]store.Article, 420)
	for i := range posts {
		posts[i] = store.Article{ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", i), SiteID: site.ID,
			Title: fmt.Sprintf("Post %d", i), Content: strings.Repeat("邻页📓", 100), Created: time.UnixMilli(1700000000000 + int64(i))}
	}
	if err := lib.Import(site, posts, json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	api := NewServer(Backend{
		OpenStore:        func() (*store.Store, error) { return lib, nil },
		WakePublications: func() {},
		PublicGateway:    func() string { return "aleph" },
	})
	req := httptest.NewRequest(http.MethodGet, mobileArticlesPath, nil)
	req.Header.Set(DesktopIDHeader, id)
	rec := httptest.NewRecorder()
	api.ServePairedMobile(rec, req)
	var list articleListResponse
	if rec.Code != http.StatusOK || rec.Body.Len() > 256<<10 || json.Unmarshal(rec.Body.Bytes(), &list) != nil || len(list.Articles) != len(posts) {
		t.Fatalf("got %d, %d bytes, %d rows", rec.Code, rec.Body.Len(), len(list.Articles))
	}
	for i, row := range list.Articles {
		post := posts[len(posts)-i-1]
		if row.ArticleID != post.ID || row.UpdatedAt != post.Created.UnixMilli() ||
			row.ArticleURL != "https://ipfs.aleph.cloud/ipns/k51journal/"+post.ID+"/" ||
			row.Preview == "" || strings.ContainsRune(row.Preview, utf8.RuneError) {
			t.Fatalf("row %d: %+v", i, row)
		}
	}
}
