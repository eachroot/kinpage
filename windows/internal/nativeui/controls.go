package nativeui

import (
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
)

// These controls historically used their own neutrals, distinct from the
// window's canvas and ink. Keep those exact colors in both appearances.
// Styles and motion adapted from LobeHub (see docs/licenses/lobehub-LICENSE.txt).
type controlStyle struct {
	text, secondary, muted, placeholder s.Color
	elevated, hover, input, subtle      s.Color
	info, success, warning, danger      s.Color
}

var (
	lightControls = controlStyle{
		text: s.RGB(31, 31, 31), secondary: s.RGB(102, 102, 102), muted: s.RGB(138, 138, 138), placeholder: s.RGB(176, 176, 176),
		elevated: s.RGB(255, 255, 255), hover: s.RGBA(0, 0, 0, .06), input: s.RGBA(0, 0, 0, .03), subtle: s.RGBA(0, 0, 0, .015),
		info: s.RGB(0, 118, 227), success: s.RGB(0, 160, 63), warning: s.RGB(254, 180, 0), danger: s.RGB(243, 88, 55),
	}
	darkControls = controlStyle{
		text: s.RGB(230, 230, 230), secondary: s.RGB(180, 180, 180), muted: s.RGB(143, 143, 143), placeholder: s.RGB(107, 107, 107),
		elevated: s.RGB(26, 26, 26), hover: s.RGBA(255, 255, 255, .1), input: s.RGBA(255, 255, 255, .06), subtle: s.RGBA(255, 255, 255, .02),
		info: s.RGB(76, 179, 255), success: s.RGB(128, 201, 51), warning: s.RGB(255, 190, 69), danger: s.RGB(233, 83, 80),
	}
	controlEaseOut    = ui.CubicBezier(.215, .61, .355, 1)
	controlTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(.32, .72, 0, 1)}, Colors: true})
)

func controlColors() *controlStyle {
	c := ui.Current()
	if ui.Untrack(c.Theme).Dark {
		return &darkControls
	}
	return &lightControls
}

// Built-in action labels follow the window locale, just like MyGo's controls.
func controlLabel(en, zh string) string {
	c := ui.Current()
	if i18n.Match([]string{c.Locale()}, []string{"en", "zh-Hans"}) == "zh-Hans" {
		return zh
	}
	return en
}

func styleIconButton(b ui.Element, icon *ui.SVG, box, size float32, active bool) ui.Element {
	colors := controlColors()
	b.Style(s.Width(box), s.Height(box), s.Radius(6), s.Cursor(s.CursorPointer), controlTransition,
		s.BorderWidth(1), s.BorderColor(s.Transparent), s.TextColor(colors.muted), s.When(active, s.Background(colors.hover)),
		s.Hover(s.TextColor(colors.secondary), s.Background(colors.hover)), s.Pressed(s.TextColor(colors.text), s.Background(colors.hover)))
	return b.Children(func() { ui.Icon(icon).Style(s.FontSize(size)) })
}

func iconTooltip(b ui.Element, label string) {
	c := ui.Current()
	if label == "" {
		return
	}
	b.Description(label)
	ui.TooltipBase(b, label, func(tip ui.Element) {
		colors := controlColors()
		tip.Style(s.Margin(0, 0, 6, 0), s.Origin(.5, 1))
		tip.Style(s.Padding(4, 8, 4, 8)).Style(s.Radius(6)).Style(s.MaxWidth(320)).Style(s.Background(colors.elevated)).Style(s.TextColor(colors.secondary)).Style(s.FontSize(12)).Style(s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Stiffness: 662.8785841834386, Damping: 36.045, Mass: 1}}, ExitDuration: 100 * time.Millisecond, ExitEase: ui.CubicBezier(.4, 0, 1, 1), Colors: true, Flip: true}), s.Enter(s.Translate(0, 3), s.Scale(.97)), s.Exit(s.Translate(0, 3), s.Scale(.97))))
		floatShadow(tip, ui.Untrack(c.Theme).Dark, true)
		tip.Children(func() {
			ui.Row().Key(label).Style(s.Gap(6)).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: controlEaseOut}})).
				Children(func() { ui.Text(label) })
		})
	})
}

func floatShadow(panel ui.Element, dark, tooltip bool) {
	// MyGo sets the entire shadow stack in one style attribute.
	shadows := make([]s.BoxShadow, 0, 6)
	shadow := func(y, blur, spread, lightAlpha, darkAlpha float32) {
		alpha := lightAlpha
		if dark {
			alpha = darkAlpha
		}
		shadows = append(shadows, s.BoxShadow{Y: y, Blur: blur, Spread: spread, Color: s.RGBA(0, 0, 0, alpha)})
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
	outline := s.RGBA(0, 0, 0, .05)
	if dark {
		outline = s.RGBA(255, 255, 255, .18)
	}
	shadows = append(shadows, s.BoxShadow{Spread: 1, Color: outline})
	panel.Style(s.Shadow(shadows))
}

func metadataPopover(anchor ui.Element, shown *ui.Signal[bool], content func()) {
	c := ui.Current()
	anchor.OnClick(func() { shown.Set(!shown.Peek()) })
	ui.PopoverBase(anchor, shown, func(panel ui.Element) {
		colors := controlColors()
		panel.Style(
			s.Origin(.5, 0), s.Padding(12), s.Radius(8), s.MinWidth(120),
			s.Background(colors.elevated), s.TextColor(colors.text), s.FontSize(14),
			ui.Animate(&ui.Transition{
				Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: controlEaseOut},
				ExitDuration: 75 * time.Millisecond, ExitEase: ui.CubicBezier(.42, 0, 1, 1), Flip: true,
			}),
			s.Enter(s.Translate(0, -6), s.Scale(.96)),
			s.Exit(s.Translate(0, -6), s.Scale(.96)),
		)
		floatShadow(panel, ui.Untrack(c.Theme).Dark, false)
		panel.Children(content)
	}, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 6})
}

type emptyStateProps struct {
	Icon               *ui.SVG
	Title, Description string
	Action             func()
}

func emptyState(p emptyStateProps) {
	colors := controlColors()
	ui.Column().Style(s.Gap(4), s.Padding(16, 8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Icon(p.Icon).Style(s.FontSize(32), s.TextColor(colors.placeholder))
		ui.Text(p.Title).Style(s.FontWeight(500), s.TextColor(colors.text), s.TextAlign(s.Center), s.Margin(8, 0, 0, 0))
		if p.Description != "" {
			ui.Text(p.Description).Style(s.FontSize(13), s.TextColor(colors.muted), s.TextAlign(s.Center), s.MaxWidth(13*.55*34))
		}
		if p.Action != nil {
			ui.Row().Style(s.Margin(8, 0, 0, 0)).Children(p.Action)
		}
	})
}

func searchBar(value *textField, placeholder string) {
	searchInput(value, placeholder, false)
}

func searchInput(value *textField, placeholder string, focus bool) {
	colors := controlColors()
	row := ui.Row().Style(s.MinHeight(24), s.Padding(0, 8, 0, 8), s.Radius(6), s.Align(s.Center), s.Gap(4), s.FontSize(12), s.TextColor(colors.text), s.Cursor(s.CursorText), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: controlEaseOut}, Colors: true, Shadow: true}))

	row.Children(func() {
		ui.Icon(lucide.Search()).Style(s.TextColor(colors.placeholder), s.NoShrink(true), s.Margin(0, 4, 0, 0))
		input := value.attach(ui.TextInputBase(value.Signal)).Placeholder(placeholder).Style(s.Grow(1), s.PlaceholderColor(colors.placeholder)).FocusRing(false)
		if focus {
			input.AutoFocus()
		}
		ui.Show(func() bool { return value.Get() != "" }, func() {
			clearButton := ui.ButtonBase().Label(controlLabel("Clear", "清除")).Style(s.Width(16), s.Height(16), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), s.TextColor(colors.muted))
			clearButton.Style(s.Hover(s.TextColor(colors.secondary)))
			clearButton.OnClick(func() {
				value.Set("")
				input.Focus()
			})
			clearButton.Children(func() { ui.Icon(lucide.CircleX()).Style(s.FontSize(14)) })
		})
	})
	row.Style(s.Background(colors.input), s.BorderWidth(1), s.BorderColor(s.Transparent),
		s.Hover(s.Background(colors.hover)), s.FocusWithin(s.Background(colors.input)), s.Disabled(s.Background(colors.input)))
}
