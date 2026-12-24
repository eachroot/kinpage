package store

import "time"

// MobileEntry is a read-only snapshot of the fields needed by the phone.
// A draft has its own ID even when it edits a published article.
type MobileEntry struct {
	Site                     *Site
	ID, Title, Content, Slug string
	Created, Modified        time.Time
	Draft                    bool
}

// MobileEntries reads both collections under one lock so moves and deletions
// cannot produce a partial mirror. Strings are immutable. Only public site
// addressing fields are copied, once per site.
func (s *Store) MobileEntries() []MobileEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sites := make(map[string]*Site, len(s.data.Sites))
	for _, site := range s.data.Sites {
		if !site.Removed && !site.DeletionPending {
			sites[site.ID] = &Site{
				ID: site.ID, Name: site.Name, Domain: site.Domain,
				IPNS: site.IPNS, LastPublishedCID: site.LastPublishedCID,
			}
		}
	}
	entries := make([]MobileEntry, 0, len(s.data.Articles)+len(s.data.Drafts))
	for _, a := range s.data.Articles {
		if site := sites[a.SiteID]; site != nil && !a.Removed {
			entries = append(entries, MobileEntry{
				Site: site, ID: a.ID, Title: a.Title, Content: a.Content, Slug: a.Slug,
				Created: a.Created, Modified: a.Modified,
			})
		}
	}
	for _, d := range s.data.Drafts {
		if site := sites[d.SiteID]; site != nil {
			entries = append(entries, MobileEntry{
				Site: site, ID: d.ID, Title: d.Title, Content: d.Content, Draft: true,
				Created: d.Created, Modified: d.Modified,
			})
		}
	}
	return entries
}
