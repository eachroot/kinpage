package nativeui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

// smartFeedIcon renders a macOS-style 18px solid colored icon inside a 22px slot.
func smartFeedIcon(icon *ui.SVG, color s.Color) {
	ui.Box().Style(s.Width(22), s.Height(22), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		ui.Icon(icon).Style(s.Width(17), s.Height(17), s.TextColor(color))
	})
}

// toolbarIconBtn renders a 28px borderless icon button with a native tooltip.
func toolbarIconBtn(key string, icon *ui.SVG, tooltip string) ui.Element {
	b := ui.ButtonBase().Key(key).Label(tooltip).Tooltip(tooltip)
	return styleIconButton(b, icon, 28, 15, false)
}

// toolbarIconBtnColored renders a 28px borderless icon button with an explicit icon tint.
func toolbarIconBtnColored(key string, icon *ui.SVG, color s.Color, tooltip string, pal macPalette) ui.Element {
	b := ui.ButtonBase().Key(key).Label(tooltip).Style(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip(tooltip).Style(rowHoverTransition)
	b.Style(s.Hover(s.Background(pal.hover)), s.Pressed(s.Background(pal.active)))
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(color))
	})
	return b
}

type starTypeOption struct {
	id  int
	key string
}

var allStarTypes = []starTypeOption{
	{store.StarTypeDefault, "star.default"},
	{store.StarTypeTodo, "star.todo"},
	{store.StarTypeDone, "star.done"},
	{store.StarTypeSparkles, "star.sparkles"},
	{store.StarTypeHeart, "star.heart"},
	{store.StarTypePlan, "star.plan"},
}

func starTypeVisual(t int, pal macPalette) (*ui.SVG, s.Color) {
	switch t {
	case store.StarTypeTodo:
		return lucide.Circle(), pal.orange
	case store.StarTypeDone:
		return lucide.CircleCheck(), pal.green
	case store.StarTypeSparkles:
		return lucide.Sparkles(), s.Hex("#af52de")
	case store.StarTypeHeart:
		return lucide.Heart(), pal.danger
	case store.StarTypePlan:
		return lucide.Calendar(), pal.accent
	default:
		return iconStarSolid, pal.yellow
	}
}

type articleRowProps struct {
	key         string
	ariaLabel   string
	title       string
	summary     string
	dateText    string
	sourceLabel string
	selected    bool
	starred     bool
	starType    int
	unread      bool
	pinned      bool
	isDraft     bool
	isPage      bool
	navWeight   int // >0 when included in navigation
	attachments int
	statusBadge string
	statusTone  string
	locale      Locale
}

// articleRow renders a unified macOS Planet-style article list row (90px rhythm):
// - Left 20px indicator gutter (star > unread dot > empty)
// - Row 1: optional pin icon + single-line title + right-aligned date
// - Row 2: 2-line summary excerpt
// - Row 3: compact outlined badges / media indicators / source label
func articleRow(p articleRowProps, pal macPalette) ui.Element {
	restBg, hoverBg := s.Transparent, pal.hover
	titleColor := pal.ink
	excerptColor := pal.secondary
	metaColor := pal.muted
	badgeBorder := pal.line
	if p.selected {
		if pal.dark {
			restBg = s.RGBA(255, 255, 255, 0.08)
			hoverBg = s.RGBA(255, 255, 255, 0.10)
		} else {
			restBg = s.RGBA(15, 23, 42, 0.06)
			hoverBg = s.RGBA(15, 23, 42, 0.08)
		}
	}
	aria := p.ariaLabel
	if aria == "" {
		aria = p.title
	}
	row := interactiveRow(p.key, aria, restBg, hoverBg, pal.active).
		Style(s.MinHeight(78), s.Radius(7), s.Padding(9, 12, 9, 4)).
		Children(func() {
			ui.Row().Style(s.Align(s.Stretch), s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				// Fixed 2.5px left accent slot so titles stay vertically aligned across selected/unselected rows.
				barColor := s.Transparent
				if p.selected {
					barColor = pal.prefsInk
				}
				ui.Box().Style(s.Width(2.5), s.Radius(2), s.Background(barColor), s.Margin(2, 2, 2, 0), s.NoShrink(true))
				// Left 18px gutter for star / unread dot / draft pen so all titles stay vertically aligned.
				ui.Box().Style(s.Width(18), s.Padding(3, 0, 3, 0), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					switch {
					case p.starred:
						starIcon, starCol := starTypeVisual(p.starType, pal)
						ui.Icon(starIcon).Style(s.Width(12), s.Height(12), s.TextColor(starCol))
					case p.unread:
						ui.Box().Style(s.Width(7), s.Height(7), s.Radius(3.5), s.Background(pal.accent))
					case p.isDraft:
						ui.Icon(lucide.PenLine()).Style(s.Width(12), s.Height(12), s.TextColor(pal.muted))
					}
				})
				ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
					// Row 1: Pin icon + single-line Title + right-aligned Date.
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
						if p.pinned {
							ui.Icon(lucide.Pin()).Style(s.Width(12), s.Height(12), s.TextColor(pal.secondary), s.NoShrink(true))
						}
						ui.Text(p.title).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(600), s.TextColor(titleColor), s.MaxLines(1), s.Ellipsis("…"), s.Grow(1))
						if p.dateText != "" {
							ui.Text(p.dateText).Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(metaColor), s.NoWrap(true), s.NoShrink(true))
						}
					})
					// Row 2: Summary excerpt (up to 2 lines).
					if p.summary != "" {
						ui.Text(p.summary).Style(s.Font(macPlanetFont), s.FontSize(12.5), s.TextColor(excerptColor), s.MaxLines(2), s.Ellipsis("…"))
					}
					// Row 3: Compact metadata / media / source tags (no redundant "草稿" badge).
					hasFooter := p.statusBadge != "" || p.isPage || p.navWeight > 0 || p.attachments > 0 || p.sourceLabel != ""
					if hasFooter {
						ui.Row().Style(s.Align(s.Center), s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
							outlinedPill := func(text string) {
								ui.Box().Style(s.Padding(1, 5, 1, 5), s.Radius(4), s.BorderWidth(0.5), s.BorderColor(badgeBorder), s.NoShrink(true)).Children(func() {
									ui.Text(text).Style(s.Font(macPlanetFont), s.FontSize(10.5), s.TextColor(metaColor), s.NoWrap(true))
								})
							}
							if p.statusBadge != "" {
								fg, bg := pal.amber, pal.amber.Alpha(0.12)
								switch p.statusTone {
								case "publishing":
									fg, bg = pal.accent, pal.accent.Alpha(0.12)
								case "failed":
									fg, bg = pal.danger, pal.danger.Alpha(0.12)
								}
								ui.Box().Style(s.Padding(1, 6, 1, 6), s.Radius(4), s.Background(bg), s.BorderWidth(0.5), s.BorderColor(fg.Alpha(0.32)), s.NoShrink(true)).Children(func() {
									ui.Text(p.statusBadge).Style(s.Font(macPlanetFont), s.FontSize(10.5), s.FontWeight(600), s.TextColor(fg), s.NoWrap(true))
								})
							}
							loc := p.locale
							if loc == "" {
								loc = LocaleZhCN
							}
							if p.isPage {
								outlinedPill(translate(loc, "list.badgePage"))
							}
							if p.navWeight > 0 {
								outlinedPill(fmt.Sprintf(translate(loc, "list.badgeNav"), p.navWeight))
							}
							if p.attachments > 0 {
								ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
									ui.Icon(lucide.Paperclip()).Style(s.Width(11), s.Height(11), s.TextColor(metaColor))
									ui.Textf("%d", p.attachments).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(metaColor), s.NoWrap(true))
								})
							}
							if p.sourceLabel != "" {
								ui.Text(p.sourceLabel).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(metaColor), s.MaxLines(1), s.Ellipsis("…"), s.Grow(1))
							}
						})
					}
				})
			})
		})
	return row
}

// formatRelativeDate formats a timestamp in concise macOS Planet list style.
func formatRelativeDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	now := time.Now().Local()
	lt := t.Local()
	ny, nm, nd := now.Date()
	ly, lm, ld := lt.Date()
	if ny == ly && nm == lm && nd == ld {
		return lt.Format("15:04")
	}
	yesterday := now.AddDate(0, 0, -1)
	yy, ym, yd := yesterday.Date()
	if yy == ly && ym == lm && yd == ld {
		return "昨天"
	}
	if ny == ly {
		return fmt.Sprintf("%d月%d日", int(lm), ld)
	}
	return lt.Format("2006/01/02")
}

// formatReaderDate formats a full date/time string for the article reader header.
func formatReaderDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006年1月2日 15:04")
}

// formatFeedDate converts a feed Published string to a short date when possible.
func formatFeedDate(raw string) string {
	if date, ok := parseFeedDate(raw, time.Local); ok {
		return formatRelativeDate(date)
	}
	return strings.TrimSpace(raw)
}

type macSheetProps struct {
	// Form lists the non-input values used by a static form. Leave it nil for live data.
	Form         []string
	Title        string
	Width        float32
	PrimaryText  string
	CancelText   string
	CloseTooltip string
	HideFooter   bool
	OnCancel     func()
	Danger       bool
}

// macPreferencesWindow renders a spacious, viewport-responsive macOS Sequoia
// Preferences window (centered, up to 960x680, adapting cleanly to smaller viewports).
func (a *App) macPreferencesWindow(open *bool, maxWidth, maxHeight float32, pal macPalette, form []string, content func()) {
	c := ui.Current()
	if open == nil || !*open {
		return
	}
	if maxWidth <= 0 {
		maxWidth = 960
	}
	if maxHeight <= 0 {
		maxHeight = 680
	}
	if winH := c.Size().Peek().Height; winH > 200 && maxHeight > winH-56 {
		maxHeight = winH - 56
	}
	dim := s.RGBA(0, 0, 0, 0.18)
	if pal.dark {
		dim = s.RGBA(0, 0, 0, 0.45)
	}
	a.dialogs.show(open, dialogView{
		backdrop: s.Of(s.Align(s.Center), s.Justify(s.Center), s.Padding(24), s.Background(dim)),
		panel: s.Of(s.Width(s.Percent(100)), s.MaxWidth(maxWidth), s.Height(s.Percent(100)), s.MaxHeight(maxHeight),
			s.Radius(14), s.Background(pal.prefsCanvas), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder),
			s.Shadow(s.BoxShadow{Y: 18, Blur: 44, Color: pal.shadowColor}), s.Overflow(s.Clip)),
		dismiss: a.Refresh, content: content, form: form,
	})
}

// macInsetCard renders an elevated macOS Sequoia Inset Grouped settings card
// (#ffffff floating on #f7f8fa canvas in light mode, #23252a on #18191c in dark mode).
func macInsetCard(pal macPalette, content func()) {
	ui.Column().Style(s.Padding(16, 18, 16, 18), s.Gap(12), s.AlignSelf(s.Stretch), s.Background(pal.prefsCard), s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder), s.Radius(10), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: pal.prefsCardShadow})).Children(content)
}

// settingsEmptyState renders a clean ChatGPT-style empty state card inside a
// settings pane (icon + concise description + primary pill action button),
// avoiding raw empty forms until the user explicitly chooses to add/configure.
func settingsEmptyState(key string, icon *ui.SVG, desc, actionLabel string, pal macPalette) ui.Element {
	var button ui.Element
	macInsetCard(pal, func() {
		ui.Column().Style(s.Padding(24, 0, 24, 0), s.Gap(10), s.Align(s.Center), s.AlignSelf(s.Stretch)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(pal.prefsSecondary))
			}
			ui.Text(desc).Style(s.Font(macPlanetFont), s.FontSize(12.5), s.TextColor(pal.prefsMuted))
			if actionLabel != "" {
				button = macPrimaryButton(key, actionLabel, pal)
			}
		})
	})
	return button
}

// macField renders a top-aligned settings field with clear label and optional hint.
func macField(label, hint string, pal macPalette, input func()) {
	ui.Column().Style(s.Gap(6), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(12.5), s.FontWeight(500), s.TextColor(pal.prefsInk))
			if hint != "" {
				ui.Text(hint).Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(pal.prefsMuted))
			}
		})
		input()
	})
}

// prefsNavRow renders a macOS System Settings sidebar item with a neutral
// monochrome 20x20 rounded-square badge icon and an elevated active pill.
func prefsNavRow(key, label string, selected bool, icon *ui.SVG, _ s.Color, pal macPalette) ui.Element {
	rest := s.Transparent
	hover := pal.hover
	active := pal.active
	if selected {
		rest = pal.prefsNavActiveBg
		hover = pal.prefsNavActiveBg
	}
	badgeBg := s.RGBA(15, 23, 42, 0.06)
	if pal.dark {
		badgeBg = s.RGBA(255, 255, 255, 0.08)
	}
	iconFg := pal.prefsSecondary
	if selected {
		iconFg = pal.prefsInk
	}
	b := interactiveRow(key, label, rest, hover, active).
		Style(s.MinHeight(32), s.Radius(7), s.Padding(5, 8, 5, 8))
	if selected {
		b.Style(s.BorderWidth(0.5), s.BorderColor(pal.prefsCardBorder)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: pal.prefsNavActiveShadow}))
	}
	b.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(9), s.Grow(1), s.MinWidth(0)).Children(func() {
			if icon != nil {
				ui.Box().Style(s.Width(20), s.Height(20), s.Radius(5), s.Background(badgeBg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Icon(icon).Style(s.Width(12), s.Height(12), s.TextColor(iconFg))
				})
			}
			txt := ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.prefsInk), s.Grow(1), s.NoWrap(true))
			if selected {
				txt.Style(s.FontWeight(600))
			}
		})
	})
	return b
}

// prefsHairlineH renders a subtle 0.5px separator matching the Preferences palette.
func prefsHairlineH(pal macPalette) {
	ui.Box().Style(s.Height(0.5), s.AlignSelf(s.Stretch), s.Background(pal.prefsCardBorder))
}

// macSheetFrame renders a bare macOS-style top-attached sheet frame (no inner
// padding or footer), ideal for two-column Preferences sheets.
func (a *App) macSheetFrame(open *bool, width float32, form []string, pal macPalette, dismiss, content func()) {
	if open == nil || !*open {
		return
	}
	if width <= 0 {
		width = 520
	}
	dim := s.RGBA(0, 0, 0, 0.18)
	if pal.dark {
		dim = s.RGBA(0, 0, 0, 0.45)
	}
	a.dialogs.show(open, dialogView{
		backdrop: s.Of(s.Justify(s.Start), s.Align(s.Center), s.Padding(44, 16, 24, 16), s.Background(dim)),
		panel: s.Of(s.Width(width), s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)), s.Radius(10),
			s.Background(pal.canvas), s.BorderWidth(0.5), s.BorderColor(pal.line),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: pal.shadowColor}), s.Overflow(s.Clip)),
		dismiss: dismiss, content: content, form: form,
	})
}

// macConfirmSheet renders a compact macOS-style confirmation sheet.
func (a *App) macConfirmSheet(open *bool, title, message, cancelText, confirmText string, danger bool, pal macPalette, confirm func()) {
	a.macSheet(open, macSheetProps{
		Title:       title,
		Width:       380,
		PrimaryText: confirmText,
		CancelText:  cancelText,
		Danger:      danger,
	}, pal, func() {
		if message != "" {
			ui.Text(message).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.secondary))
		}
	}, func() { *open = false; confirm() })
}

// macThreeActionSheet renders a macOS-style 3-action sheet (cancel, secondary, primary).
// Calls action with 0 (cancel), 1 (secondary) or 2 (primary).
func (a *App) macThreeActionSheet(open *bool, title, message, cancelText, secondaryText, primaryText string, pal macPalette, action func(int)) {

	a.macSheet(open, macSheetProps{
		Title:      title,
		Width:      420,
		HideFooter: true,
		OnCancel:   func() { action(0) },
	}, pal, func() {
		if message != "" {
			ui.Text(message).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.secondary))
		}
		ui.Row().Style(s.Padding(8, 0, 0, 0), s.Gap(8), s.Align(s.Center), s.Justify(s.End), s.AlignSelf(s.Stretch)).Children(func() {
			macSecondaryButton("sheet3-cancel-"+title, cancelText, pal).AutoFocus().OnClick(a.action(func() {
				*open = false
				action(0)
			}))
			macSecondaryButton("sheet3-sec-"+title, secondaryText, pal).OnClick(a.action(func() {
				*open = false
				action(1)
			}))
			macPrimaryButtonSized("sheet3-pri-"+title, primaryText, 30, 14, 13, pal).OnClick(a.action(func() {
				*open = false
				action(2)
			}))
		})
	})

}

// macSheet renders a macOS-style top-attached sheet hanging directly beneath
// the 44px unified titlebar.
func (a *App) macSheet(open *bool, p macSheetProps, pal macPalette, body func(), submit ...func()) {
	if open == nil || !*open {
		return
	}
	width := p.Width
	if width <= 0 {
		width = 480
	}

	dismiss := a.action(func() {
		*open = false
		if p.OnCancel != nil {
			p.OnCancel()
		}
	})
	a.macSheetFrame(open, width, p.Form, pal, dismiss, func() {
		ui.Column().Style(s.AlignSelf(s.Stretch)).Children(func() {
			if p.Title != "" {
				ui.Row().Style(s.MinHeight(44), s.Padding(10, 16, 10, 16), s.Align(s.Center), s.Justify(s.SpaceBetween), s.AlignSelf(s.Stretch)).Children(func() {
					ui.Text(p.Title).Style(s.Font(macPlanetFont), s.FontSize(14), s.FontWeight(600), s.TextColor(pal.ink))
					closeTip := p.CloseTooltip
					if closeTip == "" {
						closeTip = translate(LocaleZhCN, "common.close")
					}
					toolbarIconBtn("sheet-close-"+p.Title, lucide.X(), closeTip).OnClick(dismiss)
				})
				hairlineH(pal)
			}
			a.scrollView(scrollKey{sheet: open}).Style(s.Shrink(1), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Column().Style(s.Padding(16), s.Gap(12), s.AlignSelf(s.Stretch)).Children(body)
			})
			if !p.HideFooter {
				hairlineH(pal)
				ui.Row().Style(s.Padding(12, 16, 12, 16), s.Gap(8), s.Align(s.Center), s.Justify(s.End), s.Background(pal.footer), s.AlignSelf(s.Stretch)).Children(func() {
					if p.CancelText != "" {
						macSecondaryButton("sheet-cancel-"+p.Title, p.CancelText, pal).OnClick(dismiss)
					}
					if p.PrimaryText != "" {
						if p.Danger {
							b := ui.ButtonBase().Key("sheet-ok-"+p.Title).Label(p.PrimaryText).Style(s.Height(30), s.Padding(0, 14, 0, 14), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(pal.danger)).Children(func() {
								ui.Text(p.PrimaryText).Style(s.Font(macPlanetFont), s.FontSize(13), s.FontWeight(500), s.TextColor(s.Hex("#ffffff")), s.NoWrap(true))
							})
							b.OnClick(a.action(func() {
								if len(submit) > 0 {
									submit[0]()
								}
							}))
						} else {
							macPrimaryButtonSized("sheet-ok-"+p.Title, p.PrimaryText, 30, 14, 13, pal).OnClick(a.action(func() {
								if len(submit) > 0 {
									submit[0]()
								}
							}))
						}
					}
				})
			}
		})
	})

}
