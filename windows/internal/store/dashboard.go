package store

import (
	"slices"
	"sort"
	"sync"
	"time"
)

type DashboardEntry struct {
	ID       string    `json:"id"`
	SiteID   string    `json:"siteId"`
	SiteName string    `json:"siteName"`
	Title    string    `json:"title"`
	Modified time.Time `json:"modified"`
}

type DashboardSite struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	ArticleCount   int        `json:"articleCount"`
	DraftCount     int        `json:"draftCount"`
	LastPublished  *time.Time `json:"lastPublished,omitempty"`
	HasPublished   bool       `json:"hasPublished"`
	PublishPending bool       `json:"publishPending"`
}

type DashboardSnapshot struct {
	SiteCount      int              `json:"siteCount"`
	ArticleCount   int              `json:"articleCount"`
	DraftCount     int              `json:"draftCount"`
	UnreadCount    int              `json:"unreadCount"`
	TotalChars     int              `json:"totalChars"`
	LongestTitle   string           `json:"-"`
	LongestChars   int              `json:"-"`
	Sites          []DashboardSite  `json:"sites"`
	RecentArticles []DashboardEntry `json:"recentArticles"`
	RecentDrafts   []DashboardEntry `json:"recentDrafts"`
}

// Dashboard returns one consistent, detached metadata snapshot. It performs no
// network or filesystem operations and never copies article or draft bodies.
func (s *Store) Dashboard() DashboardSnapshot {
	result := s.writingIn(time.Local).dashboard
	result.Sites = slices.Clone(result.Sites)
	for i, site := range result.Sites {
		if site.LastPublished != nil {
			published := *site.LastPublished
			result.Sites[i].LastPublished = &published
		}
	}
	result.RecentArticles = slices.Clone(result.RecentArticles)
	result.RecentDrafts = slices.Clone(result.RecentDrafts)
	return result
}

type writingRecord struct {
	created, modified time.Time
	title, content    string
	draft             bool
}

type writingSnapshot struct {
	dashboard DashboardSnapshot
	activity  []DailyActivity
	badges    []WritingBadge
}

func (s *Store) writingIn(loc *time.Location) writingSnapshot {
	s.mu.Lock()
	load := s.writingLocked(loc)
	s.mu.Unlock()
	return load()
}

// Capture immutable string references under the store lock. Count the bodies
// after unlocking, once per library revision and time zone, even with several
// phones polling. A write or external reload invalidates the cached function.
func (s *Store) writingLocked(loc *time.Location) func() writingSnapshot {
	if s.writing != nil && s.writingZone == loc {
		return s.writing
	}
	records := make([]writingRecord, 0, len(s.data.Articles)+len(s.data.Drafts))
	result := DashboardSnapshot{Sites: []DashboardSite{}, RecentArticles: []DashboardEntry{}, RecentDrafts: []DashboardEntry{}}
	indices := make(map[string]int)
	for _, site := range s.data.Sites {
		if site.Removed || site.DeletionPending {
			continue
		}
		entry := DashboardSite{ID: site.ID, Name: site.Name, HasPublished: site.LastPublishedCID != "", PublishPending: site.PublishPending || site.ContentRevision > site.PublishedRevision}
		if site.LastPublished != nil {
			published := *site.LastPublished
			entry.LastPublished = &published
		}
		indices[site.ID] = len(result.Sites)
		result.Sites = append(result.Sites, entry)
	}
	result.SiteCount = len(result.Sites)
	for _, article := range s.data.Articles {
		if article.Removed {
			continue
		}
		if index, ok := indices[article.SiteID]; ok {
			site := &result.Sites[index]
			site.ArticleCount++
			result.ArticleCount++
			records = append(records, writingRecord{created: article.Created, modified: article.Modified, title: article.Title, content: article.Content})
			result.RecentArticles = recentDashboardEntries(result.RecentArticles, DashboardEntry{article.ID, site.ID, site.Name, article.Title, article.Modified})
		}
	}
	for _, draft := range s.data.Drafts {
		if index, ok := indices[draft.SiteID]; ok {
			site := &result.Sites[index]
			site.DraftCount++
			result.DraftCount++
			records = append(records, writingRecord{created: draft.Created, modified: draft.Modified, content: draft.Content, draft: true})
			result.RecentDrafts = recentDashboardEntries(result.RecentDrafts, DashboardEntry{draft.ID, site.ID, site.Name, draft.Title, draft.Modified})
		}
	}
	for _, subscription := range s.data.Subscriptions {
		for _, item := range subscription.Feed.Items {
			if !item.Read {
				result.UnreadCount++
			}
		}
	}
	s.writingZone = loc
	s.writing = sync.OnceValue(func() writingSnapshot {
		for _, record := range records {
			n := countBodyChars(record.content)
			result.TotalChars += n
			if !record.draft && n > result.LongestChars {
				result.LongestChars, result.LongestTitle = n, record.title
			}
		}
		activity := writingActivity(records, loc)
		return writingSnapshot{result, activity, ComputeWritingBadges(activity, result)}
	})
	return s.writing
}

func countBodyChars(raw string) int {
	n := 0
	for _, r := range raw {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			n++
		}
	}
	return n
}

func recentDashboardEntries(entries []DashboardEntry, entry DashboardEntry) []DashboardEntry {
	entries = append(entries, entry)
	sort.Slice(entries, func(i, j int) bool {
		if !entries[i].Modified.Equal(entries[j].Modified) {
			return entries[i].Modified.After(entries[j].Modified)
		}
		if entries[i].SiteID != entries[j].SiteID {
			return entries[i].SiteID < entries[j].SiteID
		}
		return entries[i].ID < entries[j].ID
	})
	if len(entries) > 6 {
		entries = entries[:6]
	}
	return entries
}
