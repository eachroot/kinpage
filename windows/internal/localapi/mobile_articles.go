package localapi

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"windows/internal/preview"
	"windows/internal/publicgateway"
	"windows/internal/store"
)

const (
	mobilePreviewRunes   = 180
	androidResponseLimit = 256 << 10
)

type mobileArticle struct {
	ArticleID   string `json:"articleId"`
	SiteID      string `json:"siteId"`
	SiteName    string `json:"siteName"`
	Title       string `json:"title"`
	Preview     string `json:"preview"`
	Status      string `json:"status"`
	UpdatedAt   int64  `json:"updatedAt"`
	PublishedAt *int64 `json:"publishedAt,omitempty"`
	ArticleURL  string `json:"articleUrl,omitempty"`
}

func (srv *Server) writeMobileArticles(w http.ResponseWriter, lib *store.Store) {
	gateway := publicgateway.Default
	if srv.backend.PublicGateway != nil {
		gateway = srv.backend.PublicGateway()
	}
	entries := lib.MobileEntries()
	articles := make([]mobileArticle, 0, len(entries))
	bases := make(map[string]string)
	for _, entry := range entries {
		modified := entry.Modified
		if modified.IsZero() {
			modified = entry.Created
		}
		row := mobileArticle{
			ArticleID: entry.ID, SiteID: entry.Site.ID, SiteName: entry.Site.Name, Title: entry.Title,
			Preview: articlePreview(entry.Content), Status: "draft", UpdatedAt: max(0, modified.UnixMilli()),
		}
		if !entry.Draft {
			row.Status = "published"
			if !entry.Created.IsZero() {
				published := entry.Created.UnixMilli()
				row.PublishedAt = &published
			}
			base, ok := bases[row.SiteID]
			if !ok {
				site := *entry.Site
				if site.IPNS != "" {
					site.Domain = "" // Match the IPNS share link used by publish tasks.
				}
				base = publicgateway.SiteURL(gateway, site)
				bases[row.SiteID] = base
			}
			row.ArticleURL = publicgateway.ArticleURL(base, store.Article{ID: entry.ID, Slug: entry.Slug})
		}
		articles = append(articles, row)
	}
	slices.SortFunc(articles, func(a, b mobileArticle) int {
		return cmp.Or(cmp.Compare(b.UpdatedAt, a.UpdatedAt), cmp.Compare(a.SiteID, b.SiteID), cmp.Compare(a.ArticleID, b.ArticleID))
	})
	writeMobileArticleList(w, articles)
}

// Android replaces its entire mirror on success. Shorten previews to fit
// its response budget, never drop records or apply the task page limit.
func writeMobileArticleList(w http.ResponseWriter, articles []mobileArticle) {
	payload := struct {
		Articles []mobileArticle `json:"articles"`
	}{articles}
	for limit := mobilePreviewRunes; ; limit /= 2 {
		data, err := json.Marshal(payload)
		if err != nil {
			writeMobileError(w, http.StatusInternalServerError, "library_unavailable")
			return
		}
		if len(data) <= androidResponseLimit || limit == 0 {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write(data)
			return
		}
		for i := range articles {
			articles[i].Preview = mobilePreview(articles[i].Preview, limit/2)
		}
	}
}

func articlePreview(markdown string) string {
	// A workspace refresh reads the entire library. Bound the parser's input
	// even for long manuscripts, and never fetch or embed linked media.
	const maxSourceRunes = 16 << 10
	return mobilePreview(preview.MarkdownText(mobilePreview(markdown, maxSourceRunes)), mobilePreviewRunes)
}

func mobilePreview(text string, limit int) string {
	text = strings.TrimSpace(text)
	for i := range text {
		if limit == 0 {
			return text[:i]
		}
		limit--
	}
	return text
}
