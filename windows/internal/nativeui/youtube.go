package nativeui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/preview"
)

func (a *App) viewYouTubeCard(key string, seg preview.YouTubeSegment, pal macPalette) {
	if a.imgLoader == nil {
		a.imgLoader = newImageLoader()
	}
	thumbURL := fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", seg.VideoID)
	thumb := a.imgLoader.PeekAsync(thumbURL, a.invalidateWindow)
	title := strings.TrimSpace(seg.Title)
	if title == "" {
		title = a.t("reader.youtubeVideo")
	}
	shortLink := "youtu.be/" + seg.VideoID
	ariaLabel := title + " · " + shortLink
	card := ui.ButtonBase().Key(key+"-yt").Label(ariaLabel).
		Style(s.AlignSelf(s.Stretch), s.Justify(s.Start), s.Align(s.Stretch), s.Radius(10), s.Background(pal.prefsCard), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: pal.prefsCardShadow}), s.Overflow(s.Clip), s.Cursor(s.CursorPointer)).Tooltip(seg.WatchURL).Style(motionMicroTransition)
	highlight := highlighted(card)
	hover := s.BorderColor(pal.accent.Alpha(0.55))
	card.Style(s.Hover(hover), s.FocusVisible(hover), s.Pressed(s.BorderColor(pal.accent.Alpha(0.75))))
	card.Children(func() {
		ui.Dynamic(func() {
			hovered := highlight()
			ui.Column().Style(s.Grow(1), s.AlignSelf(s.Stretch)).Children(func() {
				// Non-interactive #YouTube video badge strip above the preview stage.
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(7, 12, 7, 12), s.Background(pal.prefsCard)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Hex("#ff3b30")), s.NoShrink(true))
						ui.Text("#YouTube").Style(s.Font(macPlanetFont), s.FontSize(11.5), s.FontWeight(600), s.TextColor(pal.prefsMuted), s.NoWrap(true))
					})
					ui.Text(a.t("reader.youtubeVideo")).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.prefsMuted), s.NoWrap(true))
				})
				prefsHairlineH(pal)
				// 16:9 widescreen preview stage with async thumbnail and centered play cue.
				ui.Box().Style(s.AlignSelf(s.Stretch), s.Height(248), s.Background(s.Hex("#141519")), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip)).Children(func() {
					if thumb != nil {
						ui.Image(func() ui.ImageSource { return thumb }).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
						// Subtle scrim so the play button remains legible over bright frames.
						scrimAlpha := float32(0.24)
						if hovered {
							scrimAlpha = 0.14
						}
						ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGBA(0, 0, 0, scrimAlpha)))
					}
					// Centered play button.
					playBg := s.RGBA(0, 0, 0, 0.62)
					if hovered {
						playBg = pal.accent.Alpha(0.92)
					}
					ui.Box().Style(s.Width(54), s.Height(54), s.Radius(27), s.Background(playBg), s.BorderWidth(0.5), s.BorderColor(s.RGBA(255, 255, 255, 0.28)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(lucide.Play()).Style(s.Width(22), s.Height(22), s.TextColor(s.Hex("#ffffff"))).Style(s.Translate(1.5, 0))
					})
				})
				// Footer strip with title, short link, and external playback cue.
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(10, 14, 10, 14), s.Gap(12), s.Background(pal.prefsCard)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(title).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(pal.prefsInk), s.MaxLines(1), s.Ellipsis("…"))
						ui.Text(shortLink).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.MaxLines(1), s.Ellipsis("…"))
					})
					openColor := pal.secondary
					if hovered {
						openColor = pal.accent
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
						ui.Text(a.t("reader.openVideo")).Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(500), s.TextColor(openColor), s.NoWrap(true))
						ui.Icon(lucide.ExternalLink()).Style(s.Width(13), s.Height(13), s.TextColor(openColor))
					})
				})
			})
		})
	})
	card.OnClick(a.action(func() {
		a.openSiteURL(seg.WatchURL)
	}))
}
