package nativeui

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/lucide"
)

var (
	toastMotion = ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)}
	toastFade   = ui.Animation{Duration: 200 * time.Millisecond, Ease: controlEaseOut}
	toastResize = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.25, .1, .25, 1)}
)

func (a *App) viewStatusToasts(c *ui.Context) {
	if a.statusSeq != a.shownStatusSeq && a.statusText != "" {
		a.shownStatusSeq = a.statusSeq
		msg := ui.Toast{Title: a.statusText, Type: "success", Timeout: 3 * time.Second}
		if a.statusIsErr {
			msg.Type, msg.Timeout = "error", 6*time.Second
		} else if a.statusIsInfo {
			msg.Type = "info"
		}
		c.AddToast(msg)
	}
	toastHost(c)
}

// MyGo owns the queue, timeouts, hover pause and dismissal. The stack shows
// the newest message in front, revealing older ones when hovered.
func toastHost(c *ui.Context) {
	const gap = 12
	ui.ToastViewportBase(c, func(viewport ui.Element, messages []ui.Toast) {
		viewport.Padding(16).AlignItems(ui.End).Justify(ui.End)
		stack := ui.Box(c).Width(360).MaxWidthPercent(100)
		heights := *ui.Local(stack, "heights", func() map[string]float32 { return make(map[string]float32) })
		// Only the three visible messages need remembered measurements.
		for id := range heights {
			if !slices.ContainsFunc(messages, func(msg ui.Toast) bool { return msg.ID == id }) {
				delete(heights, id)
			}
		}
		expanded := stack.Hovered()
		var front, total float32
		if n := len(messages); n > 0 {
			front = heights[messages[n-1].ID]
			total = gap * float32(n-1)
			if expanded {
				for _, msg := range messages {
					total += heights[msg.ID]
				}
			} else {
				total += front
			}
		}
		stack.Height(total).Children(func() {
			offset := total
			for i, msg := range messages {
				depth := float32(len(messages) - 1 - i)
				height := heights[msg.ID]
				scale := 1 - .05*depth
				y := depth*gap + (1-scale)*front
				if expanded {
					offset -= height
					y, scale = offset, 1
					offset -= gap
				} else if depth > 0 && front > 0 {
					height = front
				}
				h := drawToast(c, msg, height, y, scale, !expanded && depth > 0)
				if h > 0 && h != heights[msg.ID] {
					heights[msg.ID] = h
					c.Invalidate()
				}
			}
		})
	})
}

func drawToast(c *ui.Context, msg ui.Toast, height, y, scale float32, collapsed bool) float32 {
	colors := controlColors(c)
	parts := ui.ToastBase(c, msg)
	root := parts.Root.Absolute().Left(0).Right(0).Bottom(0).Radius(12).Clip().
		Background(colors.elevated).TextColor(colors.text).FontSize(14).TransformOrigin(.5, 1)
	floatShadow(root, c.Theme().Dark, false)
	root.Transition(ui.ElementTransition{
		Duration: toastMotion.Duration, Ease: toastMotion.Ease, Colors: true,
		Enter: &ui.Motion{YPercent: 150}, Exit: &ui.Motion{YPercent: 150},
	})
	if height > 0 {
		root.Height(root.AnimateTo("height", height, toastResize))
	}
	root.Translate(0, root.AnimateTo("y", -y, toastMotion))
	scale = root.AnimateTo("scale", scale, toastMotion)
	root.Scale(scale, scale)
	opacity := float32(1)
	if collapsed {
		opacity = 0
	}
	var body ui.Element
	root.Children(func() {
		body = ui.Row(c).Gap(12).Padding(12, 16).AlignItems(ui.Start).Shrink(0).
			Opacity(root.AnimateTo("content", opacity, toastFade))
		body.Children(func() {
			icon, color := lucide.Info, colors.info
			switch msg.Type {
			case "success":
				icon, color = lucide.CircleCheck, colors.success
			case "error":
				icon, color = lucide.CircleX, colors.danger
			}
			ui.Row(c).Height(21).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Icon(c, icon()).FontSize(18).TextColor(color)
			})
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Text(c, msg.Title).FontWeight(500).LineHeight(1.5).Grow(1)
					closeButton := parts.CloseButton().Label(controlLabel(c, "Close", "关闭")).Size(20, 20).Radius(6).
						Shrink(0).Margin(1, 0, 0, 0).Cursor(ui.CursorPointer).Transition(controlTransition)
					if closeButton.Hovered() {
						closeButton.Background(colors.hover).TextColor(colors.text)
					} else {
						closeButton.TextColor(colors.secondary)
					}
					closeButton.Children(func() { ui.Icon(c, lucide.X()).FontSize(14) })
				})
			})
		})
	})
	return body.Bounds().H
}
