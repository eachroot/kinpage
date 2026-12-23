package nativeui

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

type yearReviewSummary struct {
	ActiveDays     int
	BestStreak     int
	TotalActions   int
	PublishedCount int
	DraftCount     int
	SiteCount      int
	TotalWords     int
	LongestTitle   string
	LongestWords   int
}

func (a *App) computeYearReview() yearReviewSummary {
	badges := a.writingBadges()
	var s yearReviewSummary
	s.PublishedCount = len(a.dashboard.RecentArticles)
	if len(a.articles) > s.PublishedCount {
		s.PublishedCount = len(a.articles)
	}
	s.DraftCount = len(a.dashboard.RecentDrafts)
	s.SiteCount = a.dashboard.SiteCount
	if len(a.sites) > s.SiteCount {
		s.SiteCount = len(a.sites)
	}
	for _, b := range badges {
		switch b.Kind {
		case store.BadgeKindActiveDays:
			s.ActiveDays = b.Value
		case store.BadgeKindStreak:
			s.BestStreak = b.Value
		case store.BadgeKindPublished:
			if b.Value > s.PublishedCount {
				s.PublishedCount = b.Value
			}
		}
	}
	for _, act := range a.activity {
		s.TotalActions += act.Articles + act.Drafts
	}
	for _, art := range a.dashboard.RecentArticles {
		key := "art:" + art.SiteID + ":" + art.ID
		wc := 0
		if a.articleWordCounts != nil {
			wc = a.articleWordCounts[key]
		}
		s.TotalWords += wc
		if wc > s.LongestWords {
			s.LongestWords = wc
			s.LongestTitle = a.fallbackTitle(art.Title)
		}
	}
	if s.LongestTitle == "" && len(a.dashboard.RecentArticles) > 0 {
		s.LongestTitle = a.fallbackTitle(a.dashboard.RecentArticles[0].Title)
	}
	return s
}

func yearReviewActiveChapter(scrollY, maxY float32) int {
	if maxY <= 1 {
		if scrollY > 120 {
			return 1
		}
		return 0
	}
	ratio := scrollY / maxY
	switch {
	case ratio < 0.25:
		return 0
	case ratio < 0.55:
		return 1
	case ratio < 0.85:
		return 2
	default:
		return 3
	}
}

// viewYearReviewModal renders a purely local, scroll-storytelling annual
// writing retrospective with 4 sequential narrative chapters and live chapter
// progress tracking.
func (a *App) viewYearReviewModal() {
	if !a.yearReviewOpen {
		return
	}
	pal := a.pal
	summary := a.computeYearReview()
	badges := a.writingBadges()
	trophyTier, trophyTitleKey, hasAnyBadge := writingTrophyRank(badges)
	unlocked := 0
	for _, b := range badges {
		if b.Unlocked {
			unlocked++
		}
	}
	chapters := []string{
		a.t("yearReview.ch1"),
		a.t("yearReview.ch2"),
		a.t("yearReview.ch3"),
		a.t("yearReview.ch4"),
	}
	activeCh := ui.NewMemo(func() int { return yearReviewActiveChapter(a.yearReviewScroll.Y(), a.yearReviewScroll.MaxY()) })
	a.macSheet(&a.yearReviewOpen, macSheetProps{
		Title:        a.t("yearReview.title"),
		Width:        520,
		HideFooter:   true,
		CloseTooltip: a.t("common.close"),
	}, pal, func() {
		// Interactive sticky chapter indicator bar driven by scroll position and click navigation.
		ui.Row().Key("yr-chapter-bar").Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
			chapterTargets := [4]float32{0, 0.34, 0.68, 1.0}
			for i, ch := range chapters {
				idx := i
				btn := ui.ButtonBase().Key(fmt.Sprintf("yr-ch-%d", idx)).Label(ch).
					Style(style.Grow(1), style.Padding(4, 8, 4, 8), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Style(motionMicroTransition)
				btn.Style(style.Dynamic(func() style.Attr {
					if idx == activeCh.Get() {
						return style.Of(style.Background(pal.prefsInk), style.TextColor(pal.prefsCard))
					}
					return style.Of(style.Background(pal.hover.Alpha(.55)), style.TextColor(pal.prefsMuted), style.Hover(style.Background(pal.hover)), style.Pressed(style.Background(pal.active)))
				})).Children(func() {
					ui.Text(ch).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.NoWrap(true))
				})
				btn.OnClick(func() {
					if a.yearReviewScroll.MaxY() > 0 {
						a.yearReviewScroll.ScrollTo(0, a.yearReviewScroll.MaxY()*chapterTargets[idx])
					}
				})
			}
		})
		ui.ScrollView().Key("yr-story-scroll").TrackScroll(a.yearReviewScroll).Style(style.Height(380), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.AlignSelf(style.Stretch), style.Gap(14), style.Padding(2, 2, 16, 2)).Children(func() {
				chapterCard := func(idx int, eyebrow, headline, body string, visual func()) {
					border := func() style.Color {
						if idx == activeCh.Get() {
							return pal.prefsInk.Alpha(.28)
						}
						return pal.prefsCardBorder
					}
					ui.Column().Key(fmt.Sprintf("yr-card-%d", idx)).
						Style(style.AlignSelf(style.Stretch), style.Padding(18, 20, 18, 20), style.Gap(8), style.Radius(12), style.Background(pal.prefsCard), style.BorderWidth(0.5), style.BorderColor(border), style.Shadow(style.BoxShadow{X: 0, Y: 3, Blur: 10, Spread: 0, Color: pal.prefsCardShadow})).Style(style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionEnterDuration, Delay: time.Duration(idx) * 40 * time.Millisecond}}), style.Enter(style.Translate(0, 10), style.Opacity(0)))).Children(func() {
						ui.Text(eyebrow).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(600), style.TextColor(pal.prefsMuted))
						ui.Text(headline).Style(style.Font(macPlanetFont), style.FontSize(20), style.FontWeight(600), style.LetterSpacing(-0.02), style.TextColor(pal.prefsInk))
						if visual != nil {
							visual()
						}
						ui.Text(body).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.prefsSecondary))
					})
				}
				chapterCard(
					0,
					"01 · "+chapters[0],
					a.tf("yearReview.ch1Headline", summary.ActiveDays),
					a.tf("yearReview.ch1Body", summary.SiteCount, summary.PublishedCount, summary.DraftCount),
					nil,
				)
				chapterCard(
					1,
					"02 · "+chapters[1],
					a.tf("yearReview.ch2Headline", summary.BestStreak),
					a.tf("yearReview.ch2Body", summary.TotalActions),
					nil,
				)
				longestLine := a.t("yearReview.ch3NoArticle")
				if strings.TrimSpace(summary.LongestTitle) != "" {
					longestLine = a.tf("yearReview.ch3Body", summary.LongestTitle, a.formatWordCount(summary.LongestWords))
				}
				chapterCard(
					2,
					"03 · "+chapters[2],
					a.tf("yearReview.ch3Headline", a.formatWordCount(summary.TotalWords)),
					longestLine,
					nil,
				)
				chapterCard(
					3,
					"04 · "+chapters[3],
					a.t(trophyTitleKey),
					a.tf("yearReview.ch4Body", unlocked, len(badges)),
					func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(12), style.Padding(4, 0, 2, 0)).Children(func() {
							if bmp := trophyBitmapFor(trophyTier); bmp != nil {
								ui.Image(bmp).Grayscale(!hasAnyBadge).Style(style.Width(52), style.Height(52)).Style(style.When(!hasAnyBadge, style.Opacity(0.45)))
							} else {
								ui.Icon(lucide.Trophy()).Style(style.Width(32), style.Height(32), style.TextColor(pal.prefsMuted))
							}
							ui.Column().Style(style.Gap(3)).Children(func() {
								ui.Textf("%d / %d", unlocked, len(badges)).
									Style(style.Font(macPlanetFont), style.FontSize(16), style.FontWeight(600), style.FontFeatures("tnum"), style.TextColor(pal.prefsInk))
								ui.Text(a.t("yearReview.localOnlyNote")).Style(style.Font(macPlanetFont), style.FontSize(11), style.TextColor(pal.prefsMuted))
							})
						})
					},
				)
			})
		})
	})
}
