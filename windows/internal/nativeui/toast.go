package nativeui

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
)

var (
	toastMotion = ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)}
	toastFade   = ui.Animation{Duration: 200 * time.Millisecond, Ease: controlEaseOut}
)

func (a *App) viewStatusToasts() {
	add := toastHost()
	a.statusUpdates = ui.NewSignal(a.statusSeq)
	ui.OnCleanup(func() { a.statusUpdates = nil })
	ui.Watch(a.statusUpdates.Get, func(_, _ int) { a.showPendingToast(add) })
}
func (a *App) showPendingToast(add func(ui.Toast)) {
	if a.statusSeq != a.shownStatusSeq && a.statusText != "" {
		a.shownStatusSeq = a.statusSeq
		msg := ui.Toast{Title: a.statusText, Type: "success", Timeout: 3 * time.Second}
		if a.statusIsErr {
			msg.Type, msg.Timeout = "error", 6*time.Second
		} else if a.statusIsInfo {
			msg.Type = "info"
		}
		add(msg)
	}
}

// MyGo owns the queue, timeouts, hover pause and dismissal. The stack shows
// the newest message in front, revealing older ones when hovered.
func toastHost() func(ui.Toast) {
	c := ui.Current()
	stack := ui.NewSignalFunc[[]string](nil, nil)
	ui.DynamicOn(func() bool { return c.Theme().Dark }, func(_ bool) {
		ui.ToastViewportBase(func(viewport ui.Element) {
			viewport.Group().Style(s.Position(s.Absolute), s.Right(16), s.Bottom(16), s.Width(360), s.MaxWidth(s.Percent(100)))
		}, func(parts ui.ToastParts) {
			id := parts.ID
			depth := func() int {
				ids := stack.Get()
				return max(0, len(ids)-1-slices.Index(ids, id))
			}
			drawToast(parts, depth)
		})
	})
	return func(msg ui.Toast) {
		var id string
		msg.OnClose = func() {
			ids := stack.Peek()
			if i := slices.Index(ids, id); i >= 0 {
				stack.Set(slices.Delete(ids, i, i+1))
			}
		}
		id = c.AddToast(msg)
		stack.Set(append(stack.Peek(), id))
	}
}

func drawToast(parts ui.ToastParts, depth func() int) {
	c := ui.Current()
	colors := controlColors()
	msg := parts.Toast
	root := parts.Root.Style(s.AlignSelf(s.Stretch), s.Radius(12), s.Overflow(s.Clip), s.Background(colors.elevated), s.TextColor(colors.text), s.FontSize(14), s.Origin(.5, 0))
	floatShadow(root, ui.Untrack(c.Theme).Dark, false)
	root.Style(ui.Animate(&ui.Transition{Animation: toastMotion, Colors: true, Pose: true, Position: true, Height: true}), s.Enter(s.TranslatePercent(0, 150)), s.Exit(s.TranslatePercent(0, 150)))
	body := ui.Row().Style(s.Gap(12), s.Padding(12, 16), s.Align(s.Start), s.NoShrink(true), s.AlignSelf(s.Stretch))
	size := body.Size()
	root.Style(s.Dynamic(func() s.Attr {
		d := depth()
		if d == 0 {
			return s.Attr{}
		}
		h := size.Get().Height
		if h == 0 {
			return s.Attr{}
		}
		return s.Of(s.Height(h), s.Margin(0, 0, 12-h, 0), s.Scale(1-.05*float32(d)), s.GroupHover(s.Margin(0, 0, 12, 0), s.Scale(1)))
	}))
	body.Style(ui.Animate(&ui.Transition{Animation: toastFade, Opacity: true}), s.When(func() bool { return depth() > 0 }, s.Opacity(0), s.GroupHover(s.Opacity(1))))
	body.Children(func() {
		icon, color := lucide.Info, colors.info
		switch msg.Type {
		case "success":
			icon, color = lucide.CircleCheck, colors.success
		case "error":
			icon, color = lucide.CircleX, colors.danger
		}
		ui.Row().Style(s.Height(21), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Icon(icon()).Style(s.FontSize(18), s.TextColor(color))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Text(msg.Title).Style(s.FontWeight(500), s.LineHeight(1.5), s.Grow(1))
				closeButton := parts.CloseButton().Label(controlLabel("Close", "关闭")).Style(s.Width(20), s.Height(20)).Style(s.Radius(6)).
					Style(s.NoShrink(true)).Style(s.Margin(1, 0, 0, 0)).Style(s.Cursor(s.CursorPointer)).Style(controlTransition)
				closeButton.Style(s.TextColor(colors.secondary), s.Hover(s.Background(colors.hover), s.TextColor(colors.text)))
				closeButton.Children(func() { ui.Icon(lucide.X()).Style(s.FontSize(14)) })
			})
		})
	})
}
