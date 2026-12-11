package store

import (
	"errors"

	"windows/internal/nostrcomments"
)

func (s *Store) SetNostrComments(siteID string, config nostrcomments.Config) (Site, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.activeSite(siteID)
	if !ok {
		return Site{}, errors.New("站点不存在")
	}
	if site.NostrComments != nil && *site.NostrComments == config {
		return cloneSite(site), nil
	}
	if site.ContentRevision == ^uint64(0) {
		return Site{}, errors.New("站点修订版本已达到上限")
	}
	next := s.data
	markContentChange(&next, siteID, true)
	for i := range next.Sites {
		if next.Sites[i].ID == siteID {
			next.Sites[i].NostrComments = &config
			return cloneSite(next.Sites[i]), s.write(next)
		}
	}
	return Site{}, errors.New("站点不存在")
}
