package nativeui

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"windows/internal/store"
)

const macPlanetFont = "Segoe UI"

// Motion duration tokens (micro feedback / overlay / enter).
const (
	motionMicroDuration   = 120 * time.Millisecond
	motionOverlayDuration = 160 * time.Millisecond
	motionEnterDuration   = 220 * time.Millisecond
)

var (
	motionEaseOut         = ui.CubicBezier(0.2, 0, 0, 1)
	motionMicroTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionMicroDuration, Ease: motionEaseOut}, Colors: true})
	rowHoverTransition    = motionMicroTransition
)

type macPalette struct {
	dark            bool
	sidebar         style.Color
	canvas          style.Color
	subtle          style.Color
	footer          style.Color
	hover           style.Color
	active          style.Color
	sidebarSelected style.Color
	searchBg        style.Color
	line            style.Color
	controlLine     style.Color
	ink             style.Color
	secondary       style.Color
	muted           style.Color
	accent          style.Color
	accentHover     style.Color
	accentActive    style.Color
	selection       style.Color
	orange          style.Color
	yellow          style.Color
	green           style.Color
	amber           style.Color
	danger          style.Color
	pillBg          style.Color
	bottomBg        style.Color
	shadowColor     style.Color
	popoverShadow   style.Color

	// Plan A (macOS Sequoia) Settings / Preferences layered tokens.
	prefsSidebar         style.Color
	prefsCanvas          style.Color
	prefsCard            style.Color
	prefsCardBorder      style.Color
	prefsCardShadow      style.Color
	prefsFooter          style.Color
	prefsNavActiveBg     style.Color
	prefsNavActiveShadow style.Color
	prefsInk             style.Color
	prefsSecondary       style.Color
	prefsMuted           style.Color
}

func paletteFor(dark bool) macPalette {
	if dark {
		return macPalette{
			dark:                 true,
			sidebar:              style.Hex("#202126"),
			canvas:               style.Hex("#1c1c1e"),
			subtle:               style.Hex("#2c2c2e"),
			footer:               style.Hex("#242426"),
			hover:                style.RGBA(255, 255, 255, 0.06),
			active:               style.RGBA(255, 255, 255, 0.11),
			sidebarSelected:      style.RGBA(255, 255, 255, 0.10),
			searchBg:             style.RGBA(255, 255, 255, 0.06),
			line:                 style.Hex("#32343a"),
			controlLine:          style.Hex("#48484a"),
			ink:                  style.Hex("#f5f5f7"),
			secondary:            style.Hex("#c7c7cc"),
			muted:                style.Hex("#9ca3af"),
			accent:               style.Hex("#0a84ff"),
			accentHover:          style.Hex("#3399ff"),
			accentActive:         style.Hex("#0070e0"),
			selection:            style.RGBA(10, 132, 255, 0.20),
			orange:               style.Hex("#ff9500"),
			yellow:               style.Hex("#f5b800"),
			green:                style.Hex("#34c759"),
			amber:                style.Hex("#f0b159"),
			danger:               style.Hex("#ff5c5c"),
			pillBg:               style.RGBA(255, 255, 255, 0.10),
			bottomBg:             style.RGBA(255, 255, 255, 0.025),
			shadowColor:          style.RGBA(0, 0, 0, 0.55),
			popoverShadow:        style.RGBA(0, 0, 0, 0.45),
			prefsSidebar:         style.Hex("#1e1f22"),
			prefsCanvas:          style.Hex("#18191c"),
			prefsCard:            style.Hex("#23252a"),
			prefsCardBorder:      style.RGBA(255, 255, 255, 0.08),
			prefsCardShadow:      style.RGBA(0, 0, 0, 0.28),
			prefsFooter:          style.Hex("#1e1f22"),
			prefsNavActiveBg:     style.RGBA(255, 255, 255, 0.09),
			prefsNavActiveShadow: style.RGBA(0, 0, 0, 0.22),
			prefsInk:             style.Hex("#f3f4f6"),
			prefsSecondary:       style.Hex("#d1d5db"),
			prefsMuted:           style.Hex("#9ca3af"),
		}
	}
	return macPalette{
		dark:                 false,
		sidebar:              style.Hex("#f4f5f8"),
		canvas:               style.Hex("#ffffff"),
		subtle:               style.Hex("#f5f6f9"),
		footer:               style.Hex("#f7f8fa"),
		hover:                style.RGBA(15, 23, 42, 0.045),
		active:               style.RGBA(15, 23, 42, 0.08),
		sidebarSelected:      style.Hex("#ffffff"),
		searchBg:             style.RGBA(15, 23, 42, 0.045),
		line:                 style.Hex("#e5e7ec"),
		controlLine:          style.Hex("#c7c7cc"),
		ink:                  style.Hex("#1d1d1f"),
		secondary:            style.Hex("#515154"),
		muted:                style.Hex("#616166"),
		accent:               style.Hex("#007aff"),
		accentHover:          style.Hex("#0066d6"),
		accentActive:         style.Hex("#0055b3"),
		selection:            style.Hex("#e8f2ff"),
		orange:               style.Hex("#ff9500"),
		yellow:               style.Hex("#f5b800"),
		green:                style.Hex("#34c759"),
		amber:                style.Hex("#b25000"),
		danger:               style.Hex("#e5484d"),
		pillBg:               style.RGBA(0, 0, 0, 0.065),
		bottomBg:             style.RGBA(0, 0, 0, 0.025),
		shadowColor:          style.RGBA(0, 0, 0, 0.14),
		popoverShadow:        style.RGBA(0, 0, 0, 0.12),
		prefsSidebar:         style.Hex("#eff1f5"),
		prefsCanvas:          style.Hex("#f7f8fa"),
		prefsCard:            style.Hex("#ffffff"),
		prefsCardBorder:      style.RGBA(15, 23, 42, 0.08),
		prefsCardShadow:      style.RGBA(15, 23, 42, 0.045),
		prefsFooter:          style.Hex("#f1f2f5"),
		prefsNavActiveBg:     style.Hex("#ffffff"),
		prefsNavActiveShadow: style.RGBA(15, 23, 42, 0.07),
		prefsInk:             style.Hex("#111827"),
		prefsSecondary:       style.Hex("#4b5563"),
		prefsMuted:           style.Hex("#6b7280"),
	}
}

func applyMacPlanetTheme() macPalette {
	c := ui.Current()
	pal := paletteFor(ui.Untrack(c.Theme).Dark)
	c.SetTheme(macTheme(pal.dark))
	return pal
}
func macTheme(dark bool) *ui.Theme {
	pal := paletteFor(dark)
	return &ui.Theme{
		Dark: pal.dark, Background: pal.canvas, Surface: pal.canvas,
		SurfaceHover: pal.subtle, SurfacePressed: pal.sidebarSelected, Border: pal.line,
		Text: pal.ink, TextMuted: pal.secondary, FontSize: 13,
		Accent: pal.accent, AccentHover: pal.accentHover, AccentPressed: pal.accentActive,
		AccentText: style.RGB(255, 255, 255), Danger: pal.danger, Warning: pal.amber, Success: pal.green,
		Selection: pal.selection, Focus: pal.accent, FocusRingWidth: 2, FocusRingOffset: 2,
		Scrollbar: pal.muted, ScrollbarWidth: 6, Radius: 6, Spacing: 4,
	}
}

func paperEditorTheme(pal macPalette) *editor.Theme {
	c := ui.Current()
	ct := editor.DefaultTheme(ui.Untrack(c.Theme))
	ct.Background = pal.canvas
	ct.Text = pal.ink
	ct.Cursor = pal.accent
	ct.Selection = pal.selection
	ct.ActiveLine = style.Color{}
	return ct
}

// Exact 6-color Mac Planet site avatar cycle from mac-planet.css:350-356.
var macSiteAvatarColors = []style.Color{
	style.Hex("#6b7de0"),
	style.Hex("#e26d5a"),
	style.Hex("#4da89b"),
	style.Hex("#e09f3e"),
	style.Hex("#9a72c8"),
	style.Hex("#4aa3b5"),
}

func firstRuneLabel(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "P"
	}
	for _, r := range trimmed {
		return strings.ToUpper(string(r))
	}
	return "P"
}

func avatarCircleIndexed(name string, index int, size float32) {
	col := macSiteAvatarColors[index%len(macSiteAvatarColors)]
	fontSize := size * 0.5
	if fontSize < 10 {
		fontSize = 10
	}
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.Background(col), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
		ui.Text(firstRuneLabel(name)).Style(style.Font(macPlanetFont), style.FontSize(fontSize), style.FontWeight(600), style.TextColor(style.Hex("#ffffff")), style.NoWrap(true))
	})
}

func (a *App) siteAvatar(site store.Site, index int, size float32) {
	if bmp := a.bitmapForDataURL(site.AvatarPNG, siteAvatarBitmapMaxSide); bmp != nil {
		ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.Overflow(style.Clip), style.NoShrink(true)).Children(func() {
			ui.Image(bmp).Style(style.Width(size), style.Height(size))
		})
		return
	}
	avatarCircleIndexed(site.Name, index, size)
}

func (a *App) siteAvatarSquare(site store.Site, index int, size float32) {
	if bmp := a.bitmapForDataURL(site.AvatarPNG, siteAvatarBitmapMaxSide); bmp != nil {
		ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Children(func() {
			ui.Image(bmp).Style(style.Width(size), style.Height(size))
		})
		return
	}
	avatarCircleIndexed(site.Name, index, size)
}

func (a *App) subAvatar(sub store.Subscription, size float32, pal macPalette) {
	if bmp := a.bitmapForDataURL(sub.Feed.IconPNG, 64); bmp != nil {
		ui.Box().Style(style.Width(size), style.Height(size), style.Radius(5), style.Overflow(style.Clip), style.NoShrink(true)).Children(func() {
			ui.Image(bmp).Style(style.Width(size), style.Height(size))
		})
		return
	}
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(5), style.Background(pal.pillBg), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
		ui.Icon(iconGlobe).Style(style.Width(size*0.64), style.Height(size*0.64), style.TextColor(pal.secondary))
	})
}

// interactiveRow creates a truly borderless, left-aligned full-width clickable row
// using ui.ButtonBase (zero unwanted default button chrome or centering).
func interactiveRow(key, ariaLabel string, restBg, hoverBg, activeBg style.Color) ui.Element {
	b := ui.ButtonBase().Key(key).Label(ariaLabel).Style(style.AlignSelf(style.Stretch), style.Justify(style.Start), style.Align(style.Center), style.Cursor(style.CursorPointer)).Style(motionMicroTransition)
	b.Style(style.Background(restBg), style.Hover(style.Background(hoverBg)), style.Pressed(style.Background(activeBg)))
	return b
}

func sidebarNavRowElem(key, label string, selected bool, badge int, leading func(), pal macPalette) ui.Element {
	return sidebarNavRowWithStatusElem(key, label, selected, badge, "", false, leading, pal)
}

func sidebarNavRowWithStatusElem(key, label string, selected bool, badge int, statusLabel string, statusAccent bool, leading func(), pal macPalette) ui.Element {
	rest := style.Transparent
	hover := pal.hover
	active := pal.active
	if selected {
		rest = pal.sidebarSelected
		hover = pal.sidebarSelected
	}
	row := interactiveRow(key, label, rest, hover, active).
		Style(style.MinHeight(30), style.Radius(7), style.Padding(5, 8, 5, 8))
	if selected {
		if pal.dark {
			row.Style(style.BorderWidth(0.5), style.BorderColor(style.RGBA(255, 255, 255, 0.09)))
		} else {
			row.Style(style.BorderWidth(0.5), style.BorderColor(style.RGBA(15, 23, 42, 0.06))).Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.RGBA(15, 23, 42, 0.05)}))
		}
	}
	return row.
		Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Grow(1), style.MinWidth(0)).Children(func() {
				if leading != nil {
					leading()
				}
				txt := ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(13), style.TextColor(pal.ink), style.Grow(1), style.NoWrap(true))
				if selected {
					txt.Style(style.FontWeight(500))
				}
				if statusLabel != "" {
					pillBg := pal.pillBg
					pillFg := pal.muted
					if statusAccent {
						pillBg = pal.accent.Alpha(0.14)
						pillFg = pal.accent
					}
					ui.Box().Style(style.Padding(1.5, 6, 1.5, 6), style.Radius(9), style.Background(pillBg), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
						ui.Text(statusLabel).Style(style.Font(macPlanetFont), style.FontSize(10.5), style.FontWeight(500), style.TextColor(pillFg), style.NoWrap(true))
					})
				} else if badge > 0 {
					ui.Box().Style(style.MinWidth(20), style.Padding(1, 6, 1, 6), style.Radius(10), style.Background(pal.pillBg), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
						ui.Textf("%d", badge).Style(style.Font(macPlanetFont), style.FontSize(11), style.FontWeight(500), style.TextColor(pal.secondary), style.NoWrap(true))
					})
				}
			})
		})
}

func sidebarNavRow(key, label string, selected bool, badge int, leading func(), pal macPalette) ui.Element {
	return sidebarNavRowElem(key, label, selected, badge, leading, pal)
}

func macIconButton(key string, icon *ui.SVG, boxSize, iconSize float32, _ style.Color, ariaLabel string) ui.Element {
	b := ui.ButtonBase().Key(key).Label(ariaLabel)
	iconTooltip(b, ariaLabel)
	return styleIconButton(b, icon, boxSize, iconSize, false)
}

func ghostIconButton(key, text, ariaLabel string, _ macPalette) ui.Element {
	colors := controlColors()
	b := ui.ButtonBase().Key(key).Label(ariaLabel).Style(style.Height(24), style.Padding(0, 8, 0, 8), style.Gap(6), style.Radius(6), style.FontSize(12), style.FontWeight(500), style.Cursor(style.CursorPointer), style.BorderWidth(1), style.BorderColor(style.Transparent), style.TextColor(colors.text)).Style(controlTransition)
	b.Style(style.Hover(style.Background(colors.hover)), style.Pressed(style.Background(colors.hover)))
	b.Children(func() { ui.Text(text).Style(style.SingleLine(true)) })
	return b
}

func macPrimaryButton(key, label string, pal macPalette) ui.Element {
	return macPrimaryButtonSized(key, label, 32, 14, 13, pal)
}

func macPrimaryButtonSmall(key, label string, pal macPalette) ui.Element {
	return macPrimaryButtonSized(key, label, 28, 12, 12, pal)
}

func macPrimaryButtonSized(key, label string, height, padX, fontSize float32, pal macPalette) ui.Element {
	b := ui.ButtonBase().Key(key).Label(label).Style(style.Height(height), style.Padding(0, padX, 0, padX), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Style(motionMicroTransition)
	b.Style(style.Background(pal.prefsInk), style.Hover(style.Background(pal.prefsInk.Alpha(0.86))), style.Pressed(style.Background(pal.prefsInk.Alpha(0.76)))).Children(func() {
		ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(fontSize), style.FontWeight(500), style.TextColor(pal.prefsCanvas), style.NoWrap(true))
	})
	return b
}

func macSecondaryButton(key, label string, pal macPalette) ui.Element {
	bg := style.Hex("#ffffff")
	hoverBg := style.Hex("#f4f4f5")
	activeBg := style.Hex("#e5e7eb")
	border := style.RGBA(15, 23, 42, 0.12)
	if pal.dark {
		bg = style.RGBA(255, 255, 255, 0.08)
		hoverBg = style.RGBA(255, 255, 255, 0.13)
		activeBg = style.RGBA(255, 255, 255, 0.18)
		border = style.RGBA(255, 255, 255, 0.11)
	}
	b := ui.ButtonBase().Key(key).Label(label).Style(style.Height(28), style.Padding(0, 12, 0, 12), style.Radius(6), style.BorderWidth(0.5), style.BorderColor(border), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Style(motionMicroTransition)
	b.Style(style.Background(bg), style.Hover(style.Background(hoverBg)), style.Pressed(style.Background(activeBg)))
	b.Children(func() {
		ui.Text(label).Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(500), style.TextColor(pal.prefsInk), style.NoWrap(true))
	})
	return b
}

// macSegmented renders a crisp pill segmented control with balanced light & dark tokens.
func (a *App) macSegmented(key string, selected *int, options []string, pal macPalette, changed ...func()) {
	trackBg := style.RGBA(15, 23, 42, 0.055)
	pillBg := style.Hex("#ffffff")
	pillShadow := style.RGBA(15, 23, 42, 0.08)
	if pal.dark {
		trackBg = style.RGBA(255, 255, 255, 0.06)
		pillBg = style.RGBA(255, 255, 255, 0.14)
		pillShadow = style.RGBA(0, 0, 0, 0.24)
	}
	ui.Row().Key(key).Style(style.Padding(2.5), style.Radius(7), style.Background(trackBg), style.Gap(2), style.Align(style.Center)).Children(func() {
		for i, opt := range options {
			idx := i
			active := selected != nil && *selected == idx
			fg := pal.prefsSecondary
			if active {
				fg = pal.prefsInk
			}
			btn := ui.ButtonBase().Key(fmt.Sprintf("%s-%d", key, idx)).Label(opt).
				Style(style.Padding(4, 11, 4, 11), style.Radius(5), style.Cursor(style.CursorPointer))
			if active {
				btn.Style(style.Background(pillBg)).Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: pillShadow}))
			} else {
				btn.Style(style.Hover(style.Background(pal.hover)))
			}
			btn.Children(func() {
				t := ui.Text(opt).Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(fg), style.NoWrap(true))
				if active {
					t.Style(style.FontWeight(500))
				}
			})
			btn.OnClick(a.action(func() {
				if selected != nil && !active {
					*selected = idx
					for _, fn := range changed {
						fn()
					}
				}
			}))
		}
	})
}

func hairlineH(pal macPalette) {
	ui.Box().Style(style.Height(0.5), style.AlignSelf(style.Stretch), style.Background(pal.line))
}

func excerptText(md string, maxRunes int) string {
	var lines []string
	for _, raw := range strings.Split(md, "\n") {
		s := strings.TrimSpace(raw)
		s = strings.TrimLeft(s, "#>-* ")
		s = strings.ReplaceAll(s, "**", "")
		s = strings.ReplaceAll(s, "`", "")
		if s != "" {
			lines = append(lines, s)
		}
		if len(lines) >= 2 {
			break
		}
	}
	joined := strings.Join(lines, " ")
	runes := []rune(joined)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "…"
	}
	return joined
}

func formatShortDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	lt := t.Local()
	return fmt.Sprintf("%d月%d日", int(lt.Month()), lt.Day())
}

func formatSlashDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006/01/02")
}

func interactiveBackground(pal macPalette) style.Attr {
	hover := style.Background(pal.hover)
	return style.Of(style.Hover(hover), style.FocusVisible(hover), style.Pressed(style.Background(pal.active)))
}
