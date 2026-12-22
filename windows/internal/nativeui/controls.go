package nativeui

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"windows/internal/lucide"
)

// These controls historically used their own neutrals, distinct from the
// window's canvas and ink. Keep those exact colors in both appearances.
// Styles and motion adapted from LobeHub (see docs/licenses/lobehub-LICENSE.txt).
type controlStyle struct {
	text, secondary, muted, placeholder ui.Color
	elevated, hover, input, subtle      ui.Color
	info, success, warning, danger      ui.Color
}

var (
	lightControls = controlStyle{
		text: ui.RGB(31, 31, 31), secondary: ui.RGB(102, 102, 102), muted: ui.RGB(138, 138, 138), placeholder: ui.RGB(176, 176, 176),
		elevated: ui.RGB(255, 255, 255), hover: ui.RGBA(0, 0, 0, .06), input: ui.RGBA(0, 0, 0, .03), subtle: ui.RGBA(0, 0, 0, .015),
		info: ui.RGB(0, 118, 227), success: ui.RGB(0, 160, 63), warning: ui.RGB(254, 180, 0), danger: ui.RGB(243, 88, 55),
	}
	darkControls = controlStyle{
		text: ui.RGB(230, 230, 230), secondary: ui.RGB(180, 180, 180), muted: ui.RGB(143, 143, 143), placeholder: ui.RGB(107, 107, 107),
		elevated: ui.RGB(26, 26, 26), hover: ui.RGBA(255, 255, 255, .1), input: ui.RGBA(255, 255, 255, .06), subtle: ui.RGBA(255, 255, 255, .02),
		info: ui.RGB(76, 179, 255), success: ui.RGB(128, 201, 51), warning: ui.RGB(255, 190, 69), danger: ui.RGB(233, 83, 80),
	}
	controlEaseOut    = ui.CubicBezier(.215, .61, .355, 1)
	controlTransition = ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(.32, .72, 0, 1), Colors: true}
)

func controlColors(c *ui.Context) *controlStyle {
	if c.Theme().Dark {
		return &darkControls
	}
	return &lightControls
}

// Built-in action labels follow the window locale, just like MyGo's controls.
func controlLabel(c *ui.Context, en, zh string) string {
	if i18n.Match([]string{c.Locale()}, []string{"en", "zh-Hans"}) == "zh-Hans" {
		return zh
	}
	return en
}

func styleIconButton(c *ui.Context, b ui.Element, icon *ui.SVG, box, size float32, active bool) ui.Element {
	colors := controlColors(c)
	fg, bg := colors.muted, ui.Transparent
	switch {
	case b.Pressed():
		fg, bg = colors.text, colors.hover
	case b.Hovered():
		fg, bg = colors.secondary, colors.hover
	case active:
		bg = colors.hover
	}
	b.Size(box, box).Radius(6).Cursor(ui.CursorPointer).Transition(controlTransition).
		Background(bg).Border(1, ui.Transparent).TextColor(fg)
	return b.Children(func() { ui.Icon(c, icon).FontSize(size) })
}

func iconTooltip(c *ui.Context, b ui.Element, label string) {
	if label == "" {
		return
	}
	b.Description(label)
	ui.TooltipBase(c, b, func(tip ui.Element) {
		colors := controlColors(c)
		tip.AttachTo(b, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 6, 0).AttachedOrigin()
		tip.Padding(4, 8).Radius(6).MaxWidth(320).Background(colors.elevated).TextColor(colors.secondary).FontSize(12).
			Transition(ui.ElementTransition{
				Animation:    &ui.Animation{Spring: ui.SpringOptions{Stiffness: 662.8785841834386, Damping: 36.045, Mass: 1}},
				ExitDuration: 100 * time.Millisecond, ExitEase: ui.CubicBezier(.4, 0, 1, 1), Colors: true,
				Enter: &ui.Motion{Scale: .97, Y: 3, Flip: true}, Exit: &ui.Motion{Scale: .97, Y: 3, Flip: true},
			})
		floatShadow(tip, c.Theme().Dark, true)
		tip.Children(func() {
			ui.Row(c.Key(label)).Gap(6).Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Ease: controlEaseOut, Enter: &ui.Motion{}}).
				Children(func() { ui.Text(c, label) })
		})
	})
}

func floatShadow(panel ui.Element, dark, tooltip bool) {
	shadow := func(y, blur, spread, lightAlpha, darkAlpha float32) {
		alpha := lightAlpha
		if dark {
			alpha = darkAlpha
		}
		panel.Shadow(0, y, blur, spread, ui.RGBA(0, 0, 0, alpha))
	}
	if tooltip {
		shadow(1, 2, 0, .04, .06)
		shadow(2, 4, 0, .02, .03)
	} else {
		shadow(17.5, 23.4, 0, .04, .06)
		shadow(9.4, 12.5, 0, .03, .05)
		shadow(5.25, 7, 0, .02, .03)
		shadow(2.8, 3.7, -2, .01, .02)
		shadow(1.2, 1.5, 0, .01, .02)
	}
	if dark {
		panel.Shadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, .18))
	} else {
		panel.Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, .05))
	}
}

func metadataPopover(c *ui.Context, anchor ui.Element, open *bool, content func()) {
	if anchor.Clicked() {
		*open = !*open
	}
	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		colors := controlColors(c)
		panel.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(6, 0, 0, 0).AttachedOrigin()
		panel.Padding(12).Radius(8).MinWidth(120).Background(colors.elevated).TextColor(colors.text).FontSize(14).
			Transition(ui.ElementTransition{
				Duration: 150 * time.Millisecond, Ease: controlEaseOut,
				ExitDuration: 75 * time.Millisecond, ExitEase: ui.CubicBezier(.42, 0, 1, 1),
				Enter: &ui.Motion{Scale: .96, Y: -6, Flip: true}, Exit: &ui.Motion{Scale: .96, Y: -6, Flip: true},
			})
		floatShadow(panel, c.Theme().Dark, false)
		panel.Children(content)
	})
}

type emptyStateProps struct {
	Icon               *ui.SVG
	Title, Description string
	Action             func()
}

func emptyState(c *ui.Context, p emptyStateProps) {
	colors := controlColors(c)
	ui.Column(c).Gap(4).Padding(16, 8).AlignItems(ui.Center).FillWidth().Children(func() {
		ui.Icon(c, p.Icon).FontSize(32).TextColor(colors.placeholder)
		ui.Text(c, p.Title).FontWeight(500).TextColor(colors.text).TextAlign(ui.Center).Margin(8, 0, 0, 0)
		if p.Description != "" {
			ui.Text(c, p.Description).FontSize(13).TextColor(colors.muted).TextAlign(ui.Center).MaxWidth(13 * .55 * 34)
		}
		if p.Action != nil {
			ui.Row(c).Margin(8, 0, 0, 0).Children(p.Action)
		}
	})
}

func searchBar(c *ui.Context, query *string, placeholder string) {
	colors := controlColors(c)
	row := ui.Row(c).MinHeight(24).PaddingX(8).Radius(6).AlignItems(ui.Center).Gap(4).
		FontSize(12).TextColor(colors.text).Cursor(ui.CursorText).
		Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Ease: controlEaseOut, Colors: true, Shadows: true})
	var input ui.Element
	row.Children(func() {
		ui.Icon(c, lucide.Search()).TextColor(colors.placeholder).Shrink(0).Margin(0, 4, 0, 0)
		input = ui.TextInputBase(c, query).Grow(1).FocusRing(false).Placeholder(placeholder).PlaceholderColor(colors.placeholder)
		if *query == "" {
			return
		}
		clearButton := ui.ButtonBase(c).Label(controlLabel(c, "Clear", "清除")).Size(16, 16).Radius(8).Center().Shrink(0).
			Cursor(ui.CursorPointer).TextColor(colors.muted)
		if clearButton.Hovered() {
			clearButton.TextColor(colors.secondary)
		}
		if clearButton.Clicked() {
			*query = ""
			input.Focus()
		}
		clearButton.Children(func() { ui.Icon(c, lucide.CircleX()).FontSize(14) })
	})
	bg := colors.input
	if row.Hovered() && !input.Focused() && !row.IsDisabled() {
		bg = colors.hover
	}
	row.Background(bg).Border(1, ui.Transparent)
}
