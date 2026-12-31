package store

import (
	"slices"
	"time"
)

// WritingStats uses the desktop's calendar day. CurrentStreak can be shorter
// than the all-time best used by the streak badge.
type WritingStats struct {
	TotalChars      int      `json:"totalChars"`
	TotalDrafts     int      `json:"totalDrafts"`
	PublishedCount  int      `json:"publishedCount"`
	ActiveDaysCount int      `json:"activeDaysCount"`
	CurrentStreak   int      `json:"currentStreak"`
	BestStreak      int      `json:"bestStreak"`
	ActiveDates     []string `json:"activeDates"`
}

type MobileWorkspace struct {
	DesktopID string
	Sites     []PublishSite
	Stats     WritingStats
	Badges    []WritingBadge
}

// MobileWorkspace captures identity, sites and writing activity together.
// The legacy site list and pairing paths only need PublishWorkspace.
func (s *Store) MobileWorkspace(now time.Time) (MobileWorkspace, error) {
	s.mu.Lock()
	id, sites, err := s.publishWorkspaceLocked()
	if err != nil {
		s.mu.Unlock()
		return MobileWorkspace{}, err
	}
	load := s.writingLocked(now.Location())
	s.mu.Unlock()

	w := load()
	stats := WritingStats{
		TotalChars: w.dashboard.TotalChars, TotalDrafts: w.dashboard.DraftCount,
		PublishedCount: w.dashboard.ArticleCount, ActiveDaysCount: len(w.activity),
		ActiveDates: make([]string, len(w.activity)),
	}
	for i, day := range w.activity {
		stats.ActiveDates[i] = day.Date
	}
	for _, b := range w.badges {
		if b.Kind == BadgeKindStreak {
			stats.BestStreak = b.Value
		}
	}
	stats.CurrentStreak = currentWritingStreak(stats.ActiveDates, now)
	return MobileWorkspace{DesktopID: id, Sites: sites, Stats: stats, Badges: slices.Clone(w.badges)}, nil
}

// Keep yesterday's run until today ends. Future-dated articles cannot extend
// the current streak. Compare civil dates rather than elapsed hours across DST.
func currentWritingStreak(dates []string, now time.Time) int {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	index, found := slices.BinarySearch(dates, day.Format(time.DateOnly))
	if !found {
		index--
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for index >= 0 && dates[index] == day.Format(time.DateOnly) {
		n++
		index--
		day = day.AddDate(0, 0, -1)
	}
	return n
}
