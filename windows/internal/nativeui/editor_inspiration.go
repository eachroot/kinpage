package nativeui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"windows/internal/lucide"
)

type inspirationPhase uint8

const (
	inspirationClosed inspirationPhase = iota
	inspirationTree
	inspirationFalling
	inspirationPrompt
)

const (
	inspirationInset    = 10
	inspirationMinWidth = 148
)

type editorInspiration struct {
	phase *ui.Signal[inspirationPhase]
	picks uint64

	bufferVersion uint64
	promptKey     *ui.Signal[string]
	body          ui.Element
	pick          ui.Element
	art           ui.Element
	drop          inspirationDrop
	animation     *appleAnimation
}

type inspirationDrop struct {
	apple      ui.Rect
	landing    ui.Point
	paneWidth  float32
	paneHeight float32
}

func (a *App) viewInspirationToggle(compact bool) {
	inspiration := &a.editorInspiration
	label := a.t("editor.inspiration")
	open := inspiration.phase.Get() != inspirationClosed
	pal := a.pal
	button := ui.ButtonBase().Key("editor-inspiration-toggle").Label(label).Tooltip(label).
		Expanded(open).Style(s.Height(28), s.Padding(0, 7, 0, 7), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer))
	button.Style(s.When(open, s.Background(pal.hover)), s.Hover(s.Background(pal.hover)))
	button.Children(func() {
		ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
			ui.Icon(lucide.Apple()).Style(s.Width(15), s.Height(15), s.TextColor(pal.secondary), s.NoShrink(true))
			if !compact {
				ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.secondary), s.NoWrap(true))
			}
		})
	})
	button.OnClick(func() {
		if inspiration.phase.Peek() != inspirationClosed {
			a.resumeInspiredWriting()
			return
		}
		inspiration.phase.Set(inspirationTree)
		inspiration.bufferVersion = a.editorBuffer.Version()
	})
	if open {
		button.OnShortcut(0, ui.KeyEscape, func() { a.resumeInspiredWriting() })
	}
}

func (a *App) viewEditorBody() {
	inspiration := &a.editorInspiration
	ui.Box().Key("editor-body").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		editor.View(a.editorState).Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&inspiration.body).FocusBind(a.editorFocus, "body")
		size := inspiration.body.Size()
		ui.Dynamic(func() {
			if phase := inspiration.phase.Get(); phase != inspirationClosed {
				sz := size.Get()
				a.viewInspiration(ui.Rect{W: sz.Width, H: sz.Height}, phase)
			}
		})
		ui.Watch(size.Get, func(sz, _ ui.Size) {
			drop := inspiration.drop
			if inspiration.phase.Peek() == inspirationFalling && sz.Width > 0 && sz.Height > 0 &&
				(sz.Width != drop.paneWidth || sz.Height != drop.paneHeight) {
				a.revealInspiration()
			}
		})
		ui.Watch(a.editorState.Version, func(version, _ uint64) {
			if version != inspiration.bufferVersion {
				inspiration.phase.Set(inspirationClosed)
			}
		})
	})
}

func (a *App) viewInspiration(body ui.Rect, phase inspirationPhase) {
	width := min(270, body.W-2*inspirationInset)
	if width <= 0 || body.H <= 0 {
		return
	}
	inspiration := &a.editorInspiration
	pal := a.pal
	if phase == inspirationFalling {
		a.viewAppleDrop(body)
	}
	controls := ui.Column().Key("editor-inspiration").Style(s.Position(s.Absolute), s.Right(inspirationInset), s.Top(inspirationInset), s.ZIndex(2), s.Width(width), s.Align(s.End), s.Gap(7)).PassThrough(true)
	controls.OnShortcut(0, ui.KeyEscape, func() { a.resumeInspiredWriting() })
	controls.Children(func() {
		label := a.t("editor.inspirationPick")
		if phase == inspirationPrompt {
			label = a.t("editor.inspirationAgain")
		}
		treeWidth := min(112, width)
		tree := ui.ButtonBase().Key("editor-inspiration-pick").Ref(&inspiration.pick).AutoFocus().
			Label(label).Style(s.Width(treeWidth), s.Padding(4, 0, 4, 0), s.Radius(8), s.Background(pal.canvas), s.BorderWidth(0.5), s.BorderColor(pal.line), s.Cursor(s.CursorPointer))
		tree.Style(s.Hover(s.Background(pal.subtle)), s.Pressed(s.Background(pal.subtle)))
		tree.Children(func() {
			ui.Column().Style(s.Width(treeWidth-1), s.Align(s.Center), s.Gap(2)).Children(func() {
				ui.Box().Key("editor-inspiration-art").Style(s.AlignSelf(s.Stretch), s.Height(76)).Ref(&inspiration.art).Draw(func(p *ui.Painter, r ui.Rect) {
					drawInspirationTree(p, r, pal.dark, phase != inspirationFalling)
				})
				ui.Text(label).Style(s.Font(macPlanetFont), s.FontSize(12), s.TextColor(pal.secondary), s.TextAlign(s.Center))
			})
		})
		tree.OnClick(a.pickInspiration)
		if phase == inspirationPrompt {
			ui.Column().Key("editor-inspiration-note").Style(s.Width(width), s.Padding(12), s.Gap(8), s.Radius(8), s.Background(pal.subtle), s.BorderWidth(0.5), s.BorderColor(pal.line)).Children(func() {
				ui.Text(func() string { return a.t(inspiration.promptKey.Get()) }).Style(s.Font(macPlanetFont), s.FontSize(13), s.TextColor(pal.ink))
				ui.Row().Style(s.Justify(s.End), s.AlignSelf(s.Stretch)).Children(func() {
					macSecondaryButton("editor-inspiration-resume", a.t("editor.inspirationResume"), pal).OnClick(a.resumeInspiredWriting)
				})
			})
		}
	})
}

func (a *App) pickInspiration() {
	c := ui.Current()
	inspiration := &a.editorInspiration
	if phase := inspiration.phase.Peek(); phase == inspirationFalling || phase == inspirationClosed {
		return
	}
	prompts := [...]string{"editor.inspirationContinue1", "editor.inspirationContinue2", "editor.inspirationContinue3"}
	if strings.TrimSpace(a.editorBuffer.String()) == "" {
		prompts = [...]string{"editor.inspirationOpen1", "editor.inspirationOpen2", "editor.inspirationOpen3"}
	}
	inspiration.promptKey.Set(prompts[inspiration.picks%uint64(len(prompts))])
	inspiration.picks++

	pane, art := inspiration.body.Bounds(), inspiration.art.Bounds()
	if ui.Untrack(c.Preferences).ReduceMotion || art.W == 0 || pane.H == 0 {
		a.revealInspiration()
		return
	}
	apple := inspirationAppleBounds(art)
	apple.X -= pane.X
	apple.Y -= pane.Y
	inspiration.drop = inspirationDrop{
		apple:      apple,
		landing:    a.appleLanding(pane, apple),
		paneWidth:  pane.W,
		paneHeight: pane.H,
	}
	inspiration.phase.Set(inspirationFalling)
}

func (a *App) appleLanding(pane, apple ui.Rect) ui.Point {
	// LineTop refers to the Markdown line even when the editor wraps it.
	state := a.editorState
	line := state.CursorPos().Line
	lineY := float32(state.LineTop(line) - state.ScrollY())
	lineHeight := min(float32(state.LineTop(line+1)-state.LineTop(line)), state.Font.Size*state.LineHeight)
	bottom := pane.H - apple.H/2 - 14
	top := min(apple.Y+apple.H/2+56, bottom)
	y := min(top+25, bottom)
	if lineY >= 0 && lineY < float32(state.ViewportHeight()) {
		y = min(max(lineY+lineHeight/2, top), bottom)
	}
	x := max(inspirationInset+apple.W/2, apple.X+apple.W/2-min(90, pane.W*0.3))
	return ui.Point{X: x, Y: y}
}

func (a *App) viewAppleDrop(pane ui.Rect) {
	inspiration := &a.editorInspiration
	drop := inspiration.drop
	// The captured trajectory is in the editing pane's coordinates.
	if pane.W != drop.paneWidth || pane.H != drop.paneHeight {
		return
	}
	anim := inspiration.animation
	if anim == nil {
		return
	}
	apple := ui.Box().Key("editor-inspiration-drop").Style(s.Position(s.Absolute), s.Left(drop.apple.X), s.Top(drop.apple.Y), s.Width(drop.apple.W), s.Height(drop.apple.H), s.ZIndex(3)).PassThrough(true).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		drawInspirationApple(p, r, a.pal.dark)
	})
	apple.Style(s.Dynamic(func() s.Attr { return s.Translate(anim.x.Get(), anim.y.Get()+anim.bounce.Get()+anim.settleY.Get()) }))
	ui.Show(func() bool { return anim.timeline.Time() >= appleFall }, func() {
		ui.Box().Key("editor-inspiration-impact").Style(s.Position(s.Absolute), s.Left(drop.landing.X-13), s.Top(drop.landing.Y+3), s.Width(26), s.Height(9), s.Radius(5), s.BorderWidth(0.5), s.BorderColor(a.pal.danger), s.Opacity(anim.impact), s.ZIndex(3)).PassThrough(true).AccessHidden(true)
	})
}

const appleFall = 320 * time.Millisecond

type appleAnimation struct {
	timeline                      *ui.Timeline
	x, y, bounce, settleY, impact *ui.Memo[float32]
}

// Attach the timeline to one pick, independently of the editor's layout.
func (a *App) watchInspirationDrop() {
	inspiration := &a.editorInspiration
	ui.Watch(inspiration.phase.Get, func(phase, _ inspirationPhase) {
		if phase != inspirationFalling {
			inspiration.animation = nil
			return
		}
		drop := inspiration.drop
		const fall = appleFall
		const rise = 70 * time.Millisecond
		const settle = 100 * time.Millisecond
		timeline := ui.NewTimeline(ui.TimelineOptions{})
		dx := drop.landing.X - drop.apple.X - drop.apple.W/2
		dy := drop.landing.Y - drop.apple.Y - drop.apple.H/2
		x := timeline.Tween(ui.Tween{From: 0, To: dx, Duration: fall, Ease: ui.EaseInOut}, ui.AtTime(0))
		y := timeline.Tween(ui.Tween{From: 0, To: dy, Duration: fall, Ease: ui.EaseIn}, ui.AtTime(0))
		bounce := timeline.Tween(ui.Tween{From: 0, To: -8, Duration: rise}, ui.AtTime(fall))
		settleY := timeline.Tween(ui.Tween{From: 0, To: 8, Duration: settle, Ease: ui.EaseIn}, ui.AtTime(fall+rise))
		impact := timeline.Tween(ui.Tween{From: 0.56, To: 0, Duration: rise + settle}, ui.AtTime(fall))
		inspiration.animation = &appleAnimation{timeline, x, y, bounce, settleY, impact}
		ui.Watch(timeline.Settled, func(done, _ bool) {
			if done && inspiration.phase.Peek() == inspirationFalling {
				a.revealInspiration()
			}
		})
	})
}

func (a *App) revealInspiration() {
	c := ui.Current()
	a.editorInspiration.phase.Set(inspirationPrompt)
	c.Announce(a.t(a.editorInspiration.promptKey.Peek()))
}

func (a *App) resumeInspiredWriting() {
	a.editorInspiration.phase.Set(inspirationClosed)
	a.editorInspiration.body.Focus()

}

func inspirationTreeLayout(r ui.Rect) (x, y, scale float32) {
	scale = min(r.W/96, r.H/76)
	return r.X + (r.W-96*scale)/2, r.Y + (r.H-76*scale)/2, scale
}

func inspirationAppleBounds(tree ui.Rect) ui.Rect {
	x, y, scale := inspirationTreeLayout(tree)
	return ui.Rect{X: x + 55*scale, Y: y + 27*scale, W: 16 * scale, H: 20 * scale}
}

func drawInspirationTree(p *ui.Painter, r ui.Rect, dark, showApple bool) {
	x, y, scale := inspirationTreeLayout(r)
	leaf, leafTop, leafShade := s.Hex("#7f926e"), s.Hex("#a1b28b"), s.Hex("#607655")
	bark := s.Hex("#79664f")
	if dark {
		leaf, leafTop, leafShade = s.Hex("#6f865e"), s.Hex("#94a879"), s.Hex("#526c48")
		bark = s.Hex("#a28565")
	}
	fill := func(left, top, width, height, radius float32, color s.Color) {
		p.Fill(ui.Rect{X: x + left*scale, Y: y + top*scale, W: width * scale, H: height * scale}, color, radius*scale)
	}
	fill(12, 71, 72, 2, 1, leafShade.Alpha(0.42))
	trunk := (&ui.Path{}).MoveTo(x+44*scale, y+71*scale).
		LineTo(x+46*scale, y+49*scale).LineTo(x+34*scale, y+38*scale).
		LineTo(x+40*scale, y+39*scale).LineTo(x+50*scale, y+46*scale).
		LineTo(x+56*scale, y+40*scale).LineTo(x+63*scale, y+38*scale).
		LineTo(x+53*scale, y+51*scale).LineTo(x+55*scale, y+71*scale).Close()
	p.FillPath(trunk, bark)
	fill(4, 21, 54, 36, 18, leafShade)
	fill(40, 22, 52, 34, 17, leaf)
	fill(22, 6, 56, 45, 22, leafTop)
	if showApple {
		drawInspirationApple(p, inspirationAppleBounds(r), dark)
	}
}

func drawInspirationApple(p *ui.Painter, r ui.Rect, dark bool) {
	bark, leaf, fruit := s.Hex("#79664f"), s.Hex("#607655"), s.Hex("#b84233")
	if dark {
		bark, leaf, fruit = s.Hex("#a28565"), s.Hex("#526c48"), s.Hex("#e56d5d")
	}
	scale := r.W / 16
	p.Fill(ui.Rect{X: r.X + 7*scale, Y: r.Y + scale, W: 2 * scale, H: 7 * scale}, bark, scale)
	p.Fill(ui.Rect{X: r.X + 8*scale, Y: r.Y, W: 6 * scale, H: 3 * scale}, leaf, 1.5*scale)
	p.Fill(ui.Rect{X: r.X, Y: r.Y + 5*scale, W: r.W, H: 15 * scale}, fruit, 7.5*scale)
	p.Fill(ui.Rect{X: r.X + 3*scale, Y: r.Y + 7*scale, W: 4 * scale, H: 3 * scale}, s.RGBA(255, 255, 255, 0.23), 1.5*scale)
}
