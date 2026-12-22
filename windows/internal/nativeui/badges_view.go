package nativeui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

const (
	badgeTrayHeight = float32(76)
	badgeTileSize   = float32(46)
)

type badgeVisualSpec struct {
	defaultTilt float32
	defaultPos  ui.Point
	textTopPad  float32
	shortTag    string
	lightSVG    *ui.SVG
	darkSVG     *ui.SVG
	lockedLight *ui.SVG
	lockedDark  *ui.SVG
	lightInk    s.Color
	darkInk     s.Color
	lightAccent s.Color
	darkAccent  s.Color
}

var (
	// 1. Scalloped flower seal (Total Active Days) — muted slate-lavender enamel.
	svgBadgeFlowerLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gfl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#f3f1fa"/><stop offset="100%" stop-color="#e2dff2"/></linearGradient></defs><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 3.8)" fill="#0f172a" opacity="0.09"/><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="url(#gfl)" stroke="#ffffff" stroke-width="2" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.5" fill="none" stroke="#c3bce2" stroke-width="0.9" stroke-dasharray="2 2"/></svg>`))
	svgBadgeFlowerDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gfd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#312f44"/><stop offset="100%" stop-color="#242333"/></linearGradient></defs><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 4)" fill="#000000" opacity="0.34"/><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="url(#gfd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.5" fill="none" stroke="#5c5686" stroke-width="0.9" stroke-dasharray="2 2"/></svg>`))

	// 2. Soft wavy crest (Writing Streak) — muted sage-celadon enamel.
	svgBadgeStreakLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gsl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#edf6f1"/><stop offset="100%" stop-color="#d9ebe1"/></linearGradient></defs><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" transform="translate(0 1.8)" fill="#0f172a" opacity="0.09"/><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="url(#gsl)" stroke="#ffffff" stroke-width="2" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.2" fill="none" stroke="#a9ccb9" stroke-width="0.9"/></svg>`))
	svgBadgeStreakDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gsd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#25362e"/><stop offset="100%" stop-color="#1d2a24"/></linearGradient></defs><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" transform="translate(0 2)" fill="#000000" opacity="0.34"/><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="url(#gsd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5" stroke-linejoin="round"/><circle cx="28" cy="28" r="16.2" fill="none" stroke="#456e59" stroke-width="0.9"/></svg>`))

	// 3. Rounded triangle stamp (Published Articles) — muted dusty-rose enamel.
	svgBadgeTriLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gtl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#faf0f2"/><stop offset="100%" stop-color="#eedde1"/></linearGradient></defs><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" transform="translate(0 1.8)" fill="#0f172a" opacity="0.09"/><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="url(#gtl)" stroke="#ffffff" stroke-width="2" stroke-linejoin="round"/><path d="M25.6 13.6C26.7 11.7 29.3 11.7 30.4 13.6L43.9 37.3C45 39.2 43.6 41.5 41.5 41.5H14.5C12.4 41.5 11 39.2 12.1 37.3Z" fill="none" stroke="#d8b5bf" stroke-width="0.9"/></svg>`))
	svgBadgeTriDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gtd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#3a2a30"/><stop offset="100%" stop-color="#2c2025"/></linearGradient></defs><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" transform="translate(0 2)" fill="#000000" opacity="0.34"/><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="url(#gtd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5" stroke-linejoin="round"/><path d="M25.6 13.6C26.7 11.7 29.3 11.7 30.4 13.6L43.9 37.3C45 39.2 43.6 41.5 41.5 41.5H14.5C12.4 41.5 11 39.2 12.1 37.3Z" fill="none" stroke="#6f4c58" stroke-width="0.9"/></svg>`))

	// 4. Brushed pewter medallion coin (Published Planet Sites).
	svgBadgeCoinLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gcl" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#f6f7f9"/><stop offset="52%" stop-color="#e8ebf0"/><stop offset="100%" stop-color="#dfe3eb"/></linearGradient></defs><circle cx="28" cy="29.8" r="21.5" fill="#0f172a" opacity="0.09"/><circle cx="28" cy="28" r="21.5" fill="url(#gcl)" stroke="#ffffff" stroke-width="2"/><circle cx="28" cy="28" r="17.2" fill="none" stroke="#c7cdd9" stroke-width="0.9"/><circle cx="28" cy="28" r="14.2" fill="none" stroke="#d8dde6" stroke-width="0.7" stroke-dasharray="1.5 2"/></svg>`))
	svgBadgeCoinDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><defs><linearGradient id="gcd" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#363942"/><stop offset="100%" stop-color="#262830"/></linearGradient></defs><circle cx="28" cy="30" r="21.5" fill="#000000" opacity="0.34"/><circle cx="28" cy="28" r="21.5" fill="url(#gcd)" stroke="rgba(255,255,255,0.18)" stroke-width="1.5"/><circle cx="28" cy="28" r="17.2" fill="none" stroke="#585e6e" stroke-width="0.9"/><circle cx="28" cy="28" r="14.2" fill="none" stroke="#454a57" stroke-width="0.7" stroke-dasharray="1.5 2"/></svg>`))

	// Shape-matched frosted silhouettes for locked badges in the Achievement Wall.
	svgBadgeFlowerLockedLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeFlowerLockedDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 4.2C30.4 4.2 32.1 6.1 34.3 6.8C36.6 7.5 39.1 6.7 41 8.1C42.9 9.5 43.2 12.1 44.6 14C46 15.9 48.6 16.7 49.3 19C50 21.2 48.8 23.6 48.8 26C48.8 28.4 50 30.8 49.3 33C48.6 35.3 46 36.1 44.6 38C43.2 39.9 42.9 42.5 41 43.9C39.1 45.3 36.6 44.5 34.3 45.2C32.1 45.9 30.4 47.8 28 47.8C25.6 47.8 23.9 45.9 21.7 45.2C19.4 44.5 16.9 45.3 15 43.9C13.1 42.5 12.8 39.9 11.4 38C10 36.1 7.4 35.3 6.7 33C6 30.8 7.2 28.4 7.2 26C7.2 23.6 6 21.2 6.7 19C7.4 16.7 10 15.9 11.4 14C12.8 12.1 13.1 9.5 15 8.1C16.9 6.7 19.4 7.5 21.7 6.8C23.9 6.1 25.6 4.2 28 4.2Z" transform="translate(0 2)" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeStreakLockedLight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeStreakLockedDark  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M28 5.5L34.5 8.2L41.5 9.6L45.1 15.6L49.5 21.2L48.7 28L49.5 34.8L45.1 40.4L41.5 46.4L34.5 47.8L28 50.5L21.5 47.8L14.5 46.4L10.9 40.4L6.5 34.8L7.3 28L6.5 21.2L10.9 15.6L14.5 9.6L21.5 8.2Z" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeTriLockedLight    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeTriLockedDark     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><path d="M24.2 9.4C25.9 6.4 30.1 6.4 31.8 9.4L48.5 38.6C50.2 41.6 48.1 45.3 44.6 45.3H11.4C7.9 45.3 5.8 41.6 7.5 38.6Z" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5" stroke-linejoin="round"/></svg>`))
	svgBadgeCoinLockedLight   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><circle cx="28" cy="28" r="21" fill="#f3f4f6" stroke="#d4d8e1" stroke-width="1.2" stroke-dasharray="3 2.5"/><circle cx="28" cy="28" r="15.5" fill="none" stroke="#e2e5ec" stroke-width="0.8"/></svg>`))
	svgBadgeCoinLockedDark    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="56" viewBox="0 0 56 56"><circle cx="28" cy="28" r="21" fill="#23252a" stroke="rgba(255,255,255,0.14)" stroke-width="1.2" stroke-dasharray="3 2.5"/><circle cx="28" cy="28" r="15.5" fill="none" stroke="rgba(255,255,255,0.06)" stroke-width="0.8"/></svg>`))
)

func badgeVisualFor(kind store.WritingBadgeKind) badgeVisualSpec {
	switch kind {
	case store.BadgeKindActiveDays:
		return badgeVisualSpec{
			defaultTilt: -6,
			defaultPos:  ui.Point{X: 8, Y: 10},
			shortTag:    "DAYS",
			lightSVG:    svgBadgeFlowerLight,
			darkSVG:     svgBadgeFlowerDark,
			lockedLight: svgBadgeFlowerLockedLight,
			lockedDark:  svgBadgeFlowerLockedDark,
			lightInk:    s.Hex("#4c4375"),
			darkInk:     s.Hex("#cac4ed"),
			lightAccent: s.Hex("#6d62a8"),
			darkAccent:  s.Hex("#9c93d4"),
		}
	case store.BadgeKindStreak:
		return badgeVisualSpec{
			defaultTilt: 5,
			defaultPos:  ui.Point{X: 62, Y: 20},
			shortTag:    "STREAK",
			lightSVG:    svgBadgeStreakLight,
			darkSVG:     svgBadgeStreakDark,
			lockedLight: svgBadgeStreakLockedLight,
			lockedDark:  svgBadgeStreakLockedDark,
			lightInk:    s.Hex("#2d5e46"),
			darkInk:     s.Hex("#a6d6be"),
			lightAccent: s.Hex("#478567"),
			darkAccent:  s.Hex("#78b899"),
		}
	case store.BadgeKindPublished:
		return badgeVisualSpec{
			defaultTilt: -5,
			defaultPos:  ui.Point{X: 118, Y: 9},
			textTopPad:  6,
			shortTag:    "POSTS",
			lightSVG:    svgBadgeTriLight,
			darkSVG:     svgBadgeTriDark,
			lockedLight: svgBadgeTriLockedLight,
			lockedDark:  svgBadgeTriLockedDark,
			lightInk:    s.Hex("#7d4655"),
			darkInk:     s.Hex("#e3b6c3"),
			lightAccent: s.Hex("#a66375"),
			darkAccent:  s.Hex("#c98b9d"),
		}
	default:
		return badgeVisualSpec{
			defaultTilt: 4,
			defaultPos:  ui.Point{X: 174, Y: 18},
			shortTag:    "PLANET",
			lightSVG:    svgBadgeCoinLight,
			darkSVG:     svgBadgeCoinDark,
			lockedLight: svgBadgeCoinLockedLight,
			lockedDark:  svgBadgeCoinLockedDark,
			lightInk:    s.Hex("#454e61"),
			darkInk:     s.Hex("#cfd6e3"),
			lightAccent: s.Hex("#68738a"),
			darkAccent:  s.Hex("#9aa4b8"),
		}
	}
}

func (a *App) writingBadges() []store.WritingBadge {
	return store.ComputeWritingBadges(a.activity, a.dashboard)
}

func (a *App) badgeTitle(kind store.WritingBadgeKind) string {
	switch kind {
	case store.BadgeKindActiveDays:
		return a.t("dashboard.badge.activeDays.title")
	case store.BadgeKindStreak:
		return a.t("dashboard.badge.streak.title")
	case store.BadgeKindPublished:
		return a.t("dashboard.badge.published.title")
	default:
		return a.t("dashboard.badge.planet.title")
	}
}

func (a *App) badgeStatText(b store.WritingBadge) string {
	switch b.Kind {
	case store.BadgeKindActiveDays:
		return a.tf("dashboard.badge.activeDays.stat", b.Value)
	case store.BadgeKindStreak:
		return a.tf("dashboard.badge.streak.stat", b.Value)
	case store.BadgeKindPublished:
		return a.tf("dashboard.badge.published.stat", b.Value)
	default:
		return a.tf("dashboard.badge.planet.stat", b.Value)
	}
}

func (a *App) badgeTooltip(b store.WritingBadge) string {
	title := a.badgeTitle(b.Kind)
	stat := a.badgeStatText(b)
	if b.NextGoal > 0 {
		return fmt.Sprintf("%s · %s (%d/%d) — %s", title, stat, b.Value, b.NextGoal, a.t("dashboard.badge.dragHint"))
	}
	return fmt.Sprintf("%s · %s — %s", title, stat, a.t("dashboard.badge.dragHint"))
}

func clampBadgePoint(pt ui.Point, maxX, maxY float32) ui.Point {
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	if pt.X < 0 {
		pt.X = 0
	} else if pt.X > maxX {
		pt.X = maxX
	}
	if pt.Y < 0 {
		pt.Y = 0
	} else if pt.Y > maxY {
		pt.Y = maxY
	}
	return pt
}

func badgePointsNear(a, b ui.Point) bool {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx >= -1 && dx <= 1 && dy >= -1 && dy <= 1
}

func (a *App) ensureBadgeDragOffset(b store.WritingBadge, maxX, maxY float32) *ui.Point {
	if a.badgeDragOffsets == nil {
		a.badgeDragOffsets = make(map[string]*ui.Point, 4)
	}
	pt, ok := a.badgeDragOffsets[b.ID]
	if !ok || pt == nil {
		initial := badgeVisualFor(b.Kind).defaultPos
		if saved, hasSaved := a.badgePositions[b.ID]; hasSaved {
			initial = saved
		}
		clamped := clampBadgePoint(initial, maxX, maxY)
		pt = &clamped
		a.badgeDragOffsets[b.ID] = pt
		return pt
	}
	if a.badgeDraggingID != b.ID {
		*pt = clampBadgePoint(*pt, maxX, maxY)
	}
	return pt
}

func (a *App) commitBadgePosition(b store.WritingBadge, live ui.Point, maxX, maxY float32) {
	clamped := clampBadgePoint(live, maxX, maxY)
	def := clampBadgePoint(badgeVisualFor(b.Kind).defaultPos, maxX, maxY)
	if badgePointsNear(clamped, def) {
		delete(a.badgePositions, b.ID)
		return
	}
	if a.badgePositions == nil {
		a.badgePositions = make(map[string]ui.Point, 4)
	}
	a.badgePositions[b.ID] = clamped
}

func (a *App) bringBadgeToFront(id string) {
	if idx := slices.Index(a.badgeZOrder, id); idx >= 0 {
		a.badgeZOrder = slices.Delete(a.badgeZOrder, idx, idx+1)
	}
	a.badgeZOrder = append(a.badgeZOrder, id)
}

func (a *App) badgeZIndex(id string, dragging bool) int {
	if dragging {
		return 40
	}
	if idx := slices.Index(a.badgeZOrder, id); idx >= 0 {
		return 10 + idx
	}
	return 5
}

func (a *App) hasCustomBadgePositions() bool {
	if len(a.badgePositions) == 0 {
		return false
	}
	for _, b := range a.writingBadges() {
		pt, ok := a.badgePositions[b.ID]
		if !ok {
			continue
		}
		if !badgePointsNear(pt, badgeVisualFor(b.Kind).defaultPos) {
			return true
		}
	}
	return false
}

func (a *App) resetBadgePositions() {
	a.badgePositions = nil
	a.badgeDragOffsets = nil
	a.badgeZOrder = nil
	a.badgeDraggingID = ""
	a.setStatus(a.t("dashboard.badge.resetDone"))
}

// viewDashboardBadgeTray renders the restrained, freely draggable micro-badge
// board to the right of the editorial date masthead, returning true when the
// floating badge board is expanded.
func (a *App) viewDashboardBadgeTray(availW float32) bool {
	c := ui.Current()
	badges := a.writingBadges()
	var unlocked []store.WritingBadge
	for _, b := range badges {
		if b.Unlocked {
			unlocked = append(unlocked, b)
		}
	}

	// Narrow layout, hidden state, or zero unlocked badges: show a quiet compact trophy pill.
	if a.badgesHidden || availW < 185 || len(unlocked) == 0 {
		a.badgeDraggingID = ""
		a.viewCompactBadgePill(len(unlocked), len(badges))
		return false
	}
	boardW := availW
	if boardW > 520 {
		boardW = 520
	}
	maxX := boardW - badgeTileSize
	maxY := badgeTrayHeight - badgeTileSize
	reduceMotion := ui.Untrack(c.Preferences).ReduceMotion
	ui.Box().Key("dash-badge-board").Style(s.Width(boardW), s.Height(badgeTrayHeight)).Children(func() {
		for _, b := range unlocked {
			badge := b
			spec := badgeVisualFor(badge.Kind)
			offset := a.ensureBadgeDragOffset(badge, maxX, maxY)
			bounds := ui.Rect{X: 0, Y: 0, W: maxX, H: maxY}
			position := bindValue(offset)
			dragging := ui.NewSignal(false)
			btn := ui.ButtonBase().Key("dash-badge-"+badge.ID).
				Label(a.badgeTitle(badge.Kind)).
				Style(s.Width(badgeTileSize), s.Height(badgeTileSize), s.Position(s.Absolute), s.Left(0), s.Top(0), s.Cursor(s.CursorGrab)).
				Tooltip(a.badgeTooltip(badge)).
				Draggable(position, ui.DraggableOptions{Bounds: &bounds, Dragging: dragging,
					OnDragEnd: func(ui.Point) {
						a.badgeDraggingID = ""
						a.commitBadgePosition(badge, position.Peek(), maxX, maxY)
						a.scheduleLayoutPrefsSave()
					}})
			hover := highlighted(btn)
			ui.Watch(dragging.Get, func(active, _ bool) {
				if active {
					a.badgeDraggingID = badge.ID
					a.bringBadgeToFront(badge.ID)
				}
			})
			btn.Style(s.Dynamic(func() s.Attr { return s.ZIndex(a.badgeZIndex(badge.ID, dragging.Get())) }), s.When(dragging, s.Cursor(s.CursorGrabbing)))
			btn.Children(func() {
				face := ui.Box().Style(s.Width(badgeTileSize), s.Height(badgeTileSize), motionMicroTransition, s.Dynamic(func() s.Attr {
					tilt, scale := spec.defaultTilt, float32(1)
					if dragging.Get() {
						tilt = 0
						if !reduceMotion {
							scale = 1.10
						}
					} else if hover() && !reduceMotion {
						scale = 1.07
					}
					return s.Of(s.Rotate(tilt), s.Scale(scale))
				}))
				face.Children(func() {
					a.viewBadgeGraphic(badge, spec, badgeTileSize, false)
				})
			})
			btn.OnClick(a.action(func() {
				a.openBadgeShowcaseByID(badge.ID)
			}))
		}
	})
	return true
}

func (a *App) viewCompactBadgePill(unlockedCount, totalCount int) {
	pal := a.pal
	label := a.tf("dashboard.badge.compactLabel", unlockedCount, totalCount)
	tooltip := a.t("dashboard.badge.wallTooltip")
	if a.badgesHidden && unlockedCount > 0 {
		tooltip = a.t("dashboard.badge.showTooltip")
	}
	pill := ui.ButtonBase().Key("dash-badges-compact").
		Label(label).
		Style(s.Height(28), s.Padding(0, 10, 0, 9), s.Radius(14), s.Background(pal.prefsCard), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: pal.prefsCardShadow}), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
		Tooltip(tooltip).Style(rowHoverTransition)
	pill.Style(s.Hover(s.Background(pal.hover)))
	pill.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
			if a.badgesHidden && unlockedCount > 0 {
				ui.Icon(lucide.Eye()).Style(s.Width(12.5), s.Height(12.5), s.TextColor(pal.prefsSecondary))
				ui.Text(a.t("dashboard.badge.expandAll")).
					Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(500), s.TextColor(pal.prefsSecondary), s.NoWrap(true))
				return
			}
			tierKey, _, hasAny := writingTrophyRank(a.writingBadges())
			if bmp := trophyBitmapFor(tierKey); bmp != nil {
				ui.Image(bmp).Grayscale(!hasAny).Style(s.Width(16), s.Height(16)).Style(s.When(!hasAny, s.Opacity(0.55)))
			} else {
				ui.Icon(lucide.Trophy()).Style(s.Width(12.5), s.Height(12.5), s.TextColor(pal.prefsMuted))
			}
			ui.Textf("%d/%d", unlockedCount, totalCount).
				Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(pal.prefsSecondary), s.NoWrap(true))
		})
	})
	pill.OnClick(a.action(func() {
		if a.badgesHidden && unlockedCount > 0 {
			a.badgesHidden = false
		} else {
			a.openBadgeShowcase(-1)
		}
	}))
}

func (a *App) viewBadgeGraphic(b store.WritingBadge, spec badgeVisualSpec, size float32, forceLockedStyle bool) {
	pal := a.pal
	locked := !b.Unlocked || forceLockedStyle
	if bmp := medalBitmapFor(b.Kind); bmp != nil {
		ui.Box().Style(s.Width(size), s.Height(size)).Children(func() {
			img := ui.Image(bmp).Grayscale(locked).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
			if locked {
				img.Style(ui.LiveOpacity(0.30))
				return
			}
			valText := fmt.Sprintf("%d", b.Value)
			if b.Value > 999 {
				valText = "999+"
			}
			pillH := float32(15)
			pillPadX := float32(4.5)
			fontSize := float32(9.5)
			if size >= 76 {
				pillH = 20
				pillPadX = 7
				fontSize = 11.5
			}
			ui.Box().Style(s.Height(pillH), s.Padding(0, pillPadX, 0, pillPadX), s.Radius(pillH/2), s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Background(pal.prefsCard), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: pal.prefsCardShadow})).Children(func() {
				ui.Text(valText).
					Style(s.Font(macPlanetFont), s.FontSize(fontSize), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(pal.prefsInk), s.NoWrap(true))
			})
		})
		return
	}
	var svg *ui.SVG
	var ink s.Color
	if locked {
		if pal.dark {
			svg = spec.lockedDark
			ink = pal.prefsMuted
		} else {
			svg = spec.lockedLight
			ink = pal.prefsMuted
		}
	} else {
		if pal.dark {
			svg = spec.darkSVG
			ink = spec.darkInk
		} else {
			svg = spec.lightSVG
			ink = spec.lightInk
		}
	}
	numSize := float32(13.5)
	tagSize := float32(6.5)
	topPad := spec.textTopPad
	if size >= 76 {
		numSize = 23
		tagSize = 9
		topPad = spec.textTopPad * 1.7
	} else if size >= 52 {
		numSize = 16
		tagSize = 7.5
		topPad = spec.textTopPad * 1.2
	}
	ui.Box().Style(s.Width(size), s.Height(size)).Children(func() {
		ui.Image(svg).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
		ui.Column().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(topPad, 0, 0, 0), s.Gap(0)).Children(func() {
			valText := fmt.Sprintf("%d", b.Value)
			if locked && b.Value == 0 {
				valText = "—"
			} else if b.Value > 999 {
				valText = "999+"
				numSize -= 2.5
			}
			ui.Text(valText).
				Style(s.Font(macPlanetFont), s.FontSize(numSize), s.FontWeight(700), s.LetterSpacing(-0.02), s.FontFeatures("tnum"), s.TextColor(ink), s.NoWrap(true))
			ui.Text(spec.shortTag).
				Style(s.Font(macPlanetFont), s.FontSize(tagSize), s.FontWeight(600), s.LetterSpacing(0.04), s.TextColor(ink.Alpha(0.72)), s.NoWrap(true))
		})
	})
}

func badgeMaxTiers(kind store.WritingBadgeKind) int {
	if kind == store.BadgeKindPlanet {
		return 4
	}
	return 5
}

func (a *App) badgeWallTooltip(b store.WritingBadge) string {
	title := a.badgeTitle(b.Kind)
	stat := a.badgeStatText(b)
	tierText := a.t("dashboard.badge.locked")
	if b.Unlocked {
		tierText = fmt.Sprintf("Lv.%d", b.Tier)
	}
	if b.NextGoal > 0 {
		return fmt.Sprintf("%s · %s · %s · %s", title, tierText, stat, a.tf("dashboard.badge.nextGoal", b.Value, b.NextGoal))
	}
	return fmt.Sprintf("%s · %s · %s · %s", title, tierText, stat, a.t("dashboard.badge.maxTier"))
}

func (a *App) openBadgeShowcase(idx int) {
	badges := a.writingBadges()
	if idx < 0 || idx >= len(badges) {
		idx = 0
		for i, b := range badges {
			if b.Unlocked {
				idx = i
				break
			}
		}
	}
	a.badgeShowcaseIdx = idx
	a.resetBadgeSpin()
	a.badgeWallOpen = true
}

func (a *App) openBadgeShowcaseByID(id string) {
	badges := a.writingBadges()
	for i, b := range badges {
		if b.ID == id {
			a.openBadgeShowcase(i)
			return
		}
	}
	a.openBadgeShowcase(-1)
}

func (a *App) resetBadgeSpin() {
	a.badgeSpinY = 0
	a.badgeSpinX = 0
	a.badgeSpinDragging = false

}

func (a *App) stepBadgeShowcase(delta, total int) {
	if total <= 0 {
		return
	}
	a.badgeShowcaseIdx = (a.badgeShowcaseIdx + delta%total + total) % total
	a.resetBadgeSpin()
}

func badgeAchievementCode(b store.WritingBadge) string {
	prefix := "SITE"
	switch b.Kind {
	case store.BadgeKindActiveDays:
		prefix = "DAYS"
	case store.BadgeKindStreak:
		prefix = "STRK"
	case store.BadgeKindPublished:
		prefix = "PUBL"
	}
	if !b.Unlocked {
		return fmt.Sprintf("KP-%s-00", prefix)
	}
	return fmt.Sprintf("KP-%s-L%d-%02d", prefix, b.Tier, b.Value)
}

func (a *App) badgeEncourageText(b store.WritingBadge) string {
	if !b.Unlocked {
		if b.NextGoal > 0 {
			return a.tf("dashboard.badge.nextGoal", b.Value, b.NextGoal)
		}
		return a.t("dashboard.badge.locked")
	}
	if b.NextGoal > 0 {
		return a.badgeStatText(b) + " · " + a.tf("dashboard.badge.nextGoal", b.Value, b.NextGoal)
	}
	return a.badgeStatText(b) + " · " + a.t("dashboard.badge.maxTier")
}

func normalizeAngle180(deg float32) float32 {
	d := float32(math.Mod(float64(deg), 360))
	if d > 180 {
		d -= 360
	} else if d < -180 {
		d += 360
	}
	return d
}

func (a *App) viewBadgeWallModal() {
	c := ui.Current()
	if !a.badgeWallOpen {
		if a.badgeWallWasOpen {
			a.badgeWallWasOpen = false
			a.badgeWallTrigger.Focus()
		}
		return
	}
	a.badgeWallWasOpen = true
	pal := a.pal
	badges := a.writingBadges()
	if len(badges) == 0 {
		a.badgeWallOpen = false
		return
	}
	if a.badgeShowcaseIdx < 0 || a.badgeShowcaseIdx >= len(badges) {
		a.badgeShowcaseIdx = 0
	}
	unlockedCount := 0
	for _, b := range badges {
		if b.Unlocked {
			unlockedCount++
		}
	}
	trophyTier, trophyTitleKey, hasAnyBadge := writingTrophyRank(badges)
	reduceMotion := ui.Untrack(c.Preferences).ReduceMotion
	cur := badges[a.badgeShowcaseIdx]
	spec := badgeVisualFor(cur.Kind)
	accent := spec.lightAccent
	if pal.dark {
		accent = spec.darkAccent
	}
	code := badgeAchievementCode(cur)
	backdropColor := s.RGBA(255, 255, 255, 0.92)
	if pal.dark {
		backdropColor = s.RGBA(18, 19, 22, 0.92)
	}
	if reduceMotion {
		a.badgeSpinX, a.badgeSpinY = 0, 0
	}
	rotation := ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.16}}
	spinX, spinY := ui.NewAnimated(a.badgeSpinX, rotation), ui.NewAnimated(a.badgeSpinY, rotation)
	dragging := ui.NewSignal(false)
	ui.DialogBase(bindValue(&a.badgeWallOpen, a.Refresh), func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(backdropColor)).Style(s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionOverlayDuration, Ease: motionEaseOut}, ExitDuration: motionMicroDuration}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0))))
		// Keyboard navigation across achievements (Left/Right arrows).
		panel.OverlayShortcut(0, ui.KeyLeft, a.action(func() { a.stepBadgeShowcase(-1, len(badges)) }))
		panel.OverlayShortcut(0, ui.KeyRight, a.action(func() { a.stepBadgeShowcase(1, len(badges)) }))
		panel.Key("badge-showcase-dialog").Style(s.Width(s.Fill), s.Height(s.Fill)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			// Top-right standalone close button, offset below the hidden
			// titlebar caption strip so it cannot be misclicked as window Close.
			closeTop := float32(22)
			if bar := c.TitleBar().Peek(); bar.Height > 0 || bar.Right > 0 {
				closeTop = a.topBarHeight() + 20
			}
			closeBg := pal.prefsCard.Alpha(0.85)
			closeLabel := a.t("dashboard.badge.closeDetail")
			closeBtn := ui.ButtonBase().Key("badge-showcase-close").
				Label(closeLabel).
				Style(s.Position(s.Absolute), s.Top(closeTop), s.Right(24), s.Height(32), s.Padding(0, 12, 0, 10), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Cursor(s.CursorPointer)).
				Tooltip(closeLabel).Style(motionMicroTransition)
			closeBtn.Style(s.Background(closeBg), interactiveBackground(pal))
			closeBtn.Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
					ui.Icon(lucide.X()).Style(s.Width(14), s.Height(14), s.TextColor(pal.prefsInk))
					ui.Text(closeLabel).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.prefsInk), s.NoWrap(true))
				})
			})
			closeBtn.OnClick(a.action(func() {
				a.badgeWallOpen = false
			}))
			// Centered frameless two-column focal showcase.
			ui.Row().Key("badge-showcase-content").
				Style(s.MaxWidth(780), s.Padding(24, 32, 24, 32), s.Gap(48), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// Left column: 3D interactive medallion stage + hover/focus-revealed arrows.
				ui.Column().Style(s.Align(s.Center), s.Gap(18), s.NoShrink(true)).Children(func() {
					stage := ui.Box().Key("badge-showcase-stage").
						Style(s.Width(316), s.Height(248), s.Align(s.Center), s.Justify(s.Center)).Focusable().FocusRing(false)
					highlight := highlighted(stage)
					showNav := func() bool { return len(badges) > 1 && !dragging.Get() && highlight() }
					stage.Children(func() {
						// Central 3D interactive medallion (press and drag to inspect in 3D).
						const medallionSize = float32(204)
						medallion := ui.Box().Key("badge-showcase-medallion").
							Style(s.Width(medallionSize), s.Height(medallionSize), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorGrab))
						if !reduceMotion {
							var last ui.Point
							medallion.Style(s.When(dragging, s.Cursor(s.CursorGrabbing))).OnPointer(func(ev ui.PointerEvent) {
								if ev.Button != 0 {
									return
								}
								switch ev.Kind {
								case ui.PointerPress:
									last = ev.Window
									dragging.Set(true)
									a.pointerHeld.Set(true)
									a.badgeSpinDragging = true
								case ui.PointerMove:
									if !dragging.Peek() {
										return
									}
									a.badgeSpinY += (ev.Window.X - last.X) * .65
									a.badgeSpinX = max(-28, min(28, a.badgeSpinX-(ev.Window.Y-last.Y)*.45))
									last = ev.Window
									spinX.Jump(a.badgeSpinX)
									spinY.Jump(a.badgeSpinY)
								case ui.PointerRelease, ui.PointerCancel:
									dragging.Set(false)
									a.pointerHeld.Set(false)
									a.badgeSpinDragging = false
									a.badgeSpinX = 0
									a.badgeSpinY = float32(math.Round(float64(a.badgeSpinY)/180)) * 180
									spinX.Set(0)
									spinY.Set(a.badgeSpinY)
								}
							})
						}
						medallion.Children(func() {
							ui.Dynamic(func() {
								renderX, renderY := spinX.Get(), spinY.Get()
								normY := normalizeAngle180(renderY)
								showingBack := !reduceMotion && math.Abs(float64(normY)) > 90
								sinY := float32(math.Sin(float64(normY) * math.Pi / 180.0))
								sinX := float32(math.Sin(float64(renderX) * math.Pi / 180.0))
								edgeShiftX := -sinY * 10.5
								edgeShiftY := sinX * 5.0
								// Subtle ambient glow under unlocked badge.
								if cur.Unlocked {
									ui.Box().Style(s.Position(s.Absolute), s.Width(medallionSize+12), s.Height(medallionSize+12)).
										PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
										alpha := float32(0.14)
										if pal.dark {
											alpha = 0.22
										}
										p.FillRadialGradient(r, ui.RadialGradient{
											Center: ui.Point{X: 0.5, Y: 0.5},
											Radius: r.W * 0.5,
											Stops: []ui.GradientStop{
												{At: 0, Color: accent.Alpha(alpha)},
												{At: 0.65, Color: accent.Alpha(alpha * 0.25)},
												{At: 1, Color: s.Transparent},
											},
										}, r.W/2)
									})
								}
								// 7-layer metallic silhouette extrusion behind the active face for solid 3D edge thickness.
								if !reduceMotion && (math.Abs(float64(edgeShiftX)) > 0.25 || math.Abs(float64(edgeShiftY)) > 0.25) {
									if rimBmp := medalRimBitmapFor(cur.Kind); rimBmp != nil {
										const layers = 7
										for i := layers; i >= 1; i-- {
											frac := float32(i) / float32(layers)
											layerOpacity := float32(0.95 - 0.28*frac)
											rimLayer := ui.Box().Style(s.Position(s.Absolute), s.ZIndex(0), s.Width(medallionSize), s.Height(medallionSize), s.Align(s.Center), s.Justify(s.Center), s.Opacity(layerOpacity)).Style(s.Translate(edgeShiftX*frac, edgeShiftY*frac+0.8*frac)).Style(s.RotateX(renderX)).Style(s.RotateY(renderY)).Style(s.Perspective(840)).
												PassThrough(true)
											if !cur.Unlocked {
												rimLayer.Style(ui.LiveOpacity(0.38))
											}
											rimLayer.Children(func() {
												ui.Image(rimBmp).Grayscale(!cur.Unlocked).Style(s.Width(medallionSize), s.Height(medallionSize))
											})
										}
									}
								}
								// Active 3D badge face (strictly single-sided to prevent 90° backface bleed).
								face := ui.Box().Key("badge-showcase-face").
									Style(s.ZIndex(2), s.Width(medallionSize), s.Height(medallionSize), s.Align(s.Center), s.Justify(s.Center))
								if !reduceMotion {
									face.Style(s.RotateX(renderX)).Style(s.RotateY(renderY)).Style(s.Perspective(840))
								}
								face.Children(func() {
									if showingBack {
										// Silhouette-matched brushed metallic back face, reverse-mirrored so engraving reads normally.
										ui.Box().Style(s.Width(medallionSize), s.Height(medallionSize), s.Align(s.Center), s.Justify(s.Center)).Style(s.ScaleX(-1), s.ScaleY(1)).Children(func() {
											if backBmp := medalBackBitmapFor(cur.Kind, pal.dark); backBmp != nil {
												ui.Image(backBmp).Grayscale(!cur.Unlocked).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.ZIndex(0)).Style(s.When(!cur.Unlocked, s.Opacity(0.45)))
											}
											ui.Column().Style(s.ZIndex(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(24)).Children(func() {
												ui.Text("KINPAGE").Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(600), s.LetterSpacing(0.14), s.TextColor(pal.prefsMuted))
												ui.Text(a.badgeTitle(cur.Kind)).Style(s.Font(macPlanetFont), s.FontSize(14), s.FontWeight(600), s.TextColor(pal.prefsInk), s.NoWrap(true))
												ui.Text(code).Style(s.Font(macPlanetFont), s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(pal.prefsSecondary))
											})
										})
									} else {
										a.viewBadgeGraphic(cur, spec, medallionSize, !cur.Unlocked)
										// Subtle dynamic specular sheen shifting with 3D rotation angle.
										if !reduceMotion && cur.Unlocked && (math.Abs(float64(normY)) > 1 || math.Abs(float64(renderX)) > 1) {
											sheenX := 0.5 + sinY*0.35
											ui.Box().Style(s.Position(s.Absolute), s.Width(medallionSize-16), s.Height(medallionSize-16), s.Radius((medallionSize-16)/2), s.Overflow(s.Clip)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
												p.FillRadialGradient(r, ui.RadialGradient{
													Center: ui.Point{X: sheenX, Y: 0.35},
													Radius: r.W * 0.55,
													Stops: []ui.GradientStop{
														{At: 0, Color: s.RGBA(255, 255, 255, 0.24)},
														{At: 0.55, Color: s.RGBA(255, 255, 255, 0.05)},
														{At: 1, Color: s.Transparent},
													},
												}, r.W/2)
											})
										}
										if !cur.Unlocked {
											ui.Box().Style(s.Width(32), s.Height(32), s.Radius(16), s.Position(s.Absolute), s.Right(14), s.Bottom(14), s.Align(s.Center), s.Justify(s.Center), s.Background(pal.prefsCard), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder)).Children(func() {
												ui.Icon(lucide.Lock()).Style(s.Width(15), s.Height(15), s.TextColor(pal.prefsMuted))
											})
										}
									}
								})
							})
						})
						// Hover / focus-revealed circular prev/next navigation buttons.
						ui.Show(showNav, func() {
							prevLabel := "上一枚成就"
							nextLabel := "下一枚成就"
							if a.locale == LocaleEn {
								prevLabel = "Previous achievement"
								nextLabel = "Next achievement"
							} else if a.locale == LocaleZhTW {
								prevLabel = "上一枚成就"
								nextLabel = "下一枚成就"
							}
							renderNavArrow := func(key, aria string, icon *ui.SVG, isLeft bool, onClick func()) {
								btn := ui.ButtonBase().Key(key).Label(aria).
									Style(s.Position(s.Absolute), s.Top(106), s.Width(36), s.Height(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: pal.prefsCardShadow}), s.Cursor(s.CursorPointer)).Tooltip(aria).Style(s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motionEaseOut}, ExitDuration: motionMicroDuration, Colors: true}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0))))
								if isLeft {
									btn.Style(s.Left(4))
								} else {
									btn.Style(s.Right(4))
								}
								btn.Style(s.Background(pal.prefsCard), interactiveBackground(pal))
								btn.Children(func() {
									ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(pal.prefsInk))
								})
								btn.OnClick(a.action(func() {
									onClick()
								}))
							}
							renderNavArrow("badge-showcase-prev", prevLabel, lucide.ChevronLeft(), true, func() {
								a.stepBadgeShowcase(-1, len(badges))
							})
							renderNavArrow("badge-showcase-next", nextLabel, lucide.ChevronRight(), false, func() {
								a.stepBadgeShowcase(1, len(badges))
							})
						})
					})
					// Restrained pagination dots below the badge.
					if len(badges) > 1 {
						ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
							for i, b := range badges {
								idx := i
								isCur := idx == a.badgeShowcaseIdx
								dotSize := float32(6)
								dotColor := pal.prefsMuted.Alpha(0.28)
								if isCur {
									dotSize = 7
									dotColor = pal.prefsInk
								}
								dot := ui.ButtonBase().Key(fmt.Sprintf("badge-dot-%d", idx)).
									Label(a.badgeTitle(b.Kind)).Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(a.badgeTitle(b.Kind))
								dot.Children(func() {
									ui.Box().Style(s.Width(dotSize), s.Height(dotSize), s.Radius(dotSize/2), s.Background(dotColor)).Style(motionMicroTransition)
								})
								dot.OnClick(a.action(func() {
									a.badgeShowcaseIdx = idx
									a.resetBadgeSpin()
								}))
							}
						})
					}
				})
				// Right column: Editorial title, encouragement, metadata columns, and circular actions.
				ui.Column().Style(s.Width(340), s.MinWidth(0), s.Gap(18), s.Align(s.Start)).Children(func() {
					// Subtle trophy rank eyebrow.
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Tooltip(a.t("dashboard.badge.wallSubtitle")).Children(func() {
						if bmp := trophyBitmapFor(trophyTier); bmp != nil {
							ui.Image(bmp).Grayscale(!hasAnyBadge).Style(s.Width(22), s.Height(22)).Style(s.When(!hasAnyBadge, s.Opacity(0.45)))
						}
						ui.Text(a.t(trophyTitleKey)).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(600), s.TextColor(pal.prefsSecondary))
						ui.Textf("%d / %d", unlockedCount, len(badges)).
							Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(pal.prefsMuted))
					})
					// Title + description block.
					ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
							ui.Text(a.badgeTitle(cur.Kind)).
								Style(s.Font(macPlanetFont), s.FontSize(26), s.FontWeight(700), s.LetterSpacing(-0.02), s.TextColor(pal.prefsInk))
							tierLabel := a.t("dashboard.badge.locked")
							tierBg := pal.hover
							tierFg := pal.prefsMuted
							if cur.Unlocked {
								tierLabel = fmt.Sprintf("Lv.%d", cur.Tier)
								tierBg = accent.Alpha(0.14)
								tierFg = accent
							}
							ui.Box().Style(s.Padding(2, 8, 2, 8), s.Radius(10), s.Background(tierBg)).Children(func() {
								ui.Text(tierLabel).Style(s.Font(macPlanetFont), s.FontSize(11), s.FontWeight(600), s.TextColor(tierFg), s.NoWrap(true))
							})
						})
						ui.Text(a.badgeEncourageText(cur)).
							Style(s.Font(macPlanetFont), s.FontSize(14), s.TextColor(pal.prefsSecondary))
					})
					// Two-column metadata (progress & achievement code), matching reference layout.
					progressLabel := "当前进度"
					codeLabel := "成就编号"
					if a.locale == LocaleEn {
						progressLabel = "Progress"
						codeLabel = "Achievement ID"
					} else if a.locale == LocaleZhTW {
						progressLabel = "目前進度"
						codeLabel = "成就編號"
					}
					progressValue := a.badgeStatText(cur)
					if cur.Unlocked && cur.NextGoal == 0 {
						progressValue = a.t("dashboard.badge.maxTier")
					}
					ui.Row().Style(s.Gap(32), s.Padding(4, 0, 4, 0)).Children(func() {
						ui.Column().Style(s.Gap(4)).Children(func() {
							ui.Text(progressLabel).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.prefsInk))
							ui.Text(progressValue).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontFeatures("tnum"), s.TextColor(pal.prefsMuted))
						})
						ui.Column().Style(s.Gap(4)).Children(func() {
							ui.Text(codeLabel).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.prefsInk))
							ui.Text(code).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontFeatures("tnum"), s.TextColor(pal.prefsMuted))
						})
					})
					// Bottom circular icon action buttons (Copy / Year Review / Toggle Desk / Reset Layout).
					renderCircleAction := func(key, label string, icon *ui.SVG, primary bool) ui.Element {
						btn := ui.ButtonBase().Key(key).Label(label).
							Style(s.Width(40), s.Height(40), s.Radius(20), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(label).Style(motionMicroTransition)
						var fg s.Color
						if primary {
							fg = pal.prefsCanvas
							btn.Style(s.Background(pal.prefsInk), s.Hover(s.Background(pal.prefsInk.Alpha(0.86))), s.FocusVisible(s.Background(pal.prefsInk.Alpha(0.86))), s.Pressed(s.Background(pal.prefsInk.Alpha(0.76))))
						} else {
							fg = pal.prefsInk
							btn.Style(s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder))
							btn.Style(s.Background(pal.prefsCard), interactiveBackground(pal))
						}
						btn.Children(func() {
							ui.Icon(icon).Style(s.Width(17), s.Height(17), s.TextColor(fg))
						})
						return btn
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Padding(4, 0, 0, 0)).Children(func() {
						copyLabel := a.t("common.copy")
						renderCircleAction("badge-showcase-copy", copyLabel, lucide.Copy(), true).OnClick(a.action(func() {
							summary := strings.TrimSpace(fmt.Sprintf("%s · %s (%s)", a.badgeTitle(cur.Kind), a.badgeEncourageText(cur), code))
							a.copyToClipboard(summary, a.tf("status.copiedValue", a.badgeTitle(cur.Kind)))
						}))
						renderCircleAction("badge-wall-year-review", a.t("yearReview.openBtn"), lucide.Sparkles(), true).OnClick(a.action(func() {
							a.badgeWallOpen = false
							a.yearReviewScroll = ui.NewScrollState()
							a.yearReviewOpen = true
						}))
						if !reduceMotion {
							flipLabel := "翻转背面"
							if a.locale == LocaleEn {
								flipLabel = "Flip badge"
							} else if a.locale == LocaleZhTW {
								flipLabel = "翻轉背面"
							}
							renderCircleAction("badge-showcase-flip", flipLabel, lucide.RotateCw(), false).OnClick(func() {
								a.badgeSpinX = 0
								if math.Abs(float64(normalizeAngle180(a.badgeSpinY))) > 90 {
									a.badgeSpinY = 0
								} else {
									a.badgeSpinY = 180
								}
								spinX.Set(0)
								spinY.Set(a.badgeSpinY)
							})
						}
						toggleLabel := a.t("dashboard.badge.hideOnDesk")
						toggleIcon := lucide.EyeOff()
						if a.badgesHidden {
							toggleLabel = a.t("dashboard.badge.showOnDesk")
							toggleIcon = lucide.Eye()
						}
						toggleBtn := ui.ButtonBase().Key("badge-wall-toggle").Label(toggleLabel).
							Style(s.Height(36), s.Padding(0, 12, 0, 10), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Cursor(s.CursorPointer)).Tooltip(toggleLabel).Style(motionMicroTransition)
						toggleBtn.Style(s.Background(pal.prefsCard), interactiveBackground(pal))
						toggleBtn.Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Icon(toggleIcon).Style(s.Width(15), s.Height(15), s.TextColor(pal.prefsInk), s.NoShrink(true))
								ui.Text(toggleLabel).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(pal.prefsInk), s.NoWrap(true))
							})
						})
						toggleBtn.OnClick(a.action(func() {
							a.badgesHidden = !a.badgesHidden
						}))
						if a.hasCustomBadgePositions() {
							renderCircleAction("badge-wall-reset", a.t("dashboard.badge.resetLayout"), lucide.RotateCcw(), false).OnClick(a.action(func() {
								a.resetBadgePositions()
							}))
						}
					})
				})
			})
		})
	})

}
