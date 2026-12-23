package nativeui

import (
	"net/url"
	"strings"
)

// NavigateInternalLink intercepts planet:// links, relative article links
// (UUID or slug), or URLs matching a local site or subscribed Planet and
// switches selection directly inside the app. Returns true if handled.
func (a *App) NavigateInternalLink(rawURL string) bool {
	target := strings.TrimSpace(rawURL)
	u, err := url.Parse(target)
	if err != nil || target == "" || u.User != nil {
		return false
	}
	navigate := func(action func()) bool {
		a.guardUnsaved(action)
		return true
	}

	// Resolve the full path before switching sites. A link to a file or
	// an unknown page on a local domain still belongs in the browser.
	path := strings.Trim(strings.TrimPrefix(u.Path, "./"), "/")
	openArticle := func(siteID string) bool {
		if path == "" || strings.Contains(path, "/") {
			return false
		}
		articles := a.articles
		if siteID != a.selectedSiteID {
			if a.backend == nil {
				return false
			}
			var err error
			articles, err = a.backend.Articles(siteID)
			if err != nil {
				return false
			}
		}
		for _, art := range articles {
			if strings.EqualFold(art.ID, path) || strings.EqualFold(art.Slug, path) {
				return navigate(func() { a.openArticleForRead(siteID, art.ID) })
			}
		}
		return false
	}
	if u.Scheme == "" {
		return u.Host == "" && a.mode == viewSite && a.selectedSiteID != "" && openArticle(a.selectedSiteID)
	}
	if (u.Scheme != "planet" && u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, s := range a.sites {
		if strings.EqualFold(s.Domain, host) || (u.Scheme == "planet" && strings.EqualFold(s.IPNS, host)) {
			if path != "" {
				return openArticle(s.ID)
			}
			return navigate(func() { a.selectSite(s.ID) })
		}
	}
	for _, sub := range a.subscriptions {
		if strings.EqualFold(sub.URL, target) || (path == "" && (strings.EqualFold(sub.URL, host) || strings.HasPrefix(host, strings.ToLower(sub.URL)+"."))) {
			return navigate(func() { a.openSubscriptionView(viewSubscription, sub.URL) })
		}
		if feed, err := url.Parse(sub.URL); u.Scheme == "planet" && err == nil && strings.EqualFold(feed.Hostname(), host) {
			return navigate(func() { a.openSubscriptionView(viewSubscription, sub.URL) })
		}
	}
	return false
}
