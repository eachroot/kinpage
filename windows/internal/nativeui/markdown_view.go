package nativeui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"windows/internal/lucide"
)

// Article sections, subscriptions and draft previews share typography. Options
// also holds the image cache, which must stay local to each keyed document.
var (
	lightMarkdown = readingTheme(&lightControls, s.RGB(0, 96, 204), s.RGB(227, 227, 227), s.RGB(238, 238, 238), s.RGB(34, 34, 34))
	darkMarkdown  = readingTheme(&darkControls, darkControls.info, s.RGB(32, 32, 32), s.RGB(26, 26, 26), s.RGB(238, 238, 238))
)

func renderMarkdown[V ui.StringValue](a *App, key string, src V, loadImage func(string) (ui.ImageSource, error)) {
	c := ui.Current()
	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	// Markdown may create its rows after the window has disposed the old
	// tree. Hold their state at the document boundary, scoped to this view.
	blocks := retain(&a.codeBlocks, key, func() map[int]*codeBlockState { return make(map[int]*codeBlockState) })
	opts := &markdown.Options{CodeBlock: func(b *markdown.CodeBlockView) {
		line := b.SourceLine()
		state := blocks[line]
		if state == nil {
			state = &codeBlockState{open: ui.NewSignal(true), copiedUntil: ui.NewSignal(time.Time{}), scroll: ui.NewScrollState()}
			blocks[line] = state
		}
		state.render(b)
	}}
	opts.Theme = lightMarkdown
	if ui.Untrack(c.Theme).Dark {
		opts.Theme = darkMarkdown
	}
	opts.LoadImage = loadImage
	var view *markdown.ViewElement
	opts.OnLink = func(dest string) bool {
		if strings.HasPrefix(dest, "#") {
			if !a.scrollReaderAnchor(dest, ui.Untrack(c.Preferences).ReduceMotion) {
				view.ScrollToAnchor(dest)
			}
		} else if a.NavigateInternalLink(dest) {
			a.Refresh()
		} else if ui.SafeToOpen(dest) {
			c.OpenURL(dest)
		}
		return true
	}
	root.Children(func() { view = markdown.View(src, opts) })
}

// MyGo 1.0 applies the paragraph line height to the heading font too.
// Remove the extra half-leading above and below each heading to preserve
// the previous single-line height and the gaps between reader sections.
func headingLeading(level int) float32 {
	size := headingScale(level)
	return 15 * (1.8*size - max(1.8, 1.28*size)) / 2
}

func headingScale(level int) float32 {
	return 1 + [6]float32{1.5, 1, .5, .25, 0, 0}[level-1]*.65
}

func readingTheme(p *controlStyle, link, rule, tableBorder, checkbox s.Color) *markdown.Theme {
	const margin float32 = 1.2

	th := &markdown.Theme{
		FontSize: 15, LineHeight: 1.8, Text: p.text, Muted: p.secondary, Link: link, Strong: p.text, StrongWeight: 600,
		CodeFont: "monospace", Code: p.text, CodeBackground: p.hover, CodeSize: .875,
		BlockSpacing: margin * .5, ItemSpacing: margin * .33,
		QuoteBar: rule, QuoteText: p.secondary, QuoteBarWidth: 4,
		Alerts: [5]s.Color{p.info, p.success, s.RGB(189, 84, 198), p.warning, p.danger},
		Rule:   rule, TableBorder: tableBorder, TableHeader: p.subtle, TableCellPadding: [2]float32{1, .75}, Checkbox: checkbox,
	}
	for i := range th.Headings {
		size := headingScale(i + 1)
		space := max(.65*margin*.4*size, 1) - headingLeading(i+1)/th.FontSize
		th.Headings[i] = markdown.HeadingStyle{Size: size, Weight: 700, Color: p.text, Top: space, Bottom: space}
	}
	return th
}

type codeBlockState struct {
	open        *ui.Signal[bool]
	copiedUntil *ui.Signal[time.Time]
	scroll      *ui.ScrollState
}

// The default Markdown code view has no fold control. Keep the language,
// copy feedback and disclosure button visible even when the body is hidden.
func (state *codeBlockState) render(block *markdown.CodeBlockView) {
	p := controlColors()
	src := func() string { return strings.TrimRight(strings.TrimLeft(block.Code(), "\r\n"), " \t\r\n") }
	language := editor.LanguageNamed(block.Language)
	name := "Plaintext"
	if language != nil {
		name = language.Name
	}
	label := controlLabel("Code", "代码")
	if block.Language != "" {
		label += controlLabel(", ", "，") + name
	}
	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Radius(8), s.Overflow(s.Clip), s.Background(p.subtle)).Role(ui.RoleGroup).Label(label)
	open := state.open
	root.Children(func() {
		var fold *ui.CollapsibleParts
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Padding(4), s.AlignSelf(s.Stretch)).Children(func() {
			fold = ui.CollapsibleBase(open)
			fold.Trigger.Style(s.Grow(1)).Style(s.MinWidth(0)).Style(s.AlignSelf(s.Stretch)).Style(s.Align(s.Center)).Style(s.Padding(0, 8, 0, 8)).Style(s.Cursor(s.CursorPointer)).Label(name).Children(func() {
				ui.Text(name).Style(s.FontSize(13), s.SingleLine(true), s.TextColor(p.text))
			})
			state.copyCodeButton(src)
			ui.Dynamic(func() {
				icon, verb := lucide.ChevronDown, controlLabel("Collapse", "折叠")
				if !open.Get() {
					icon, verb = lucide.ChevronRight, controlLabel("Expand", "展开")
				}
				styleIconButton(ui.ButtonBase(), icon(), 24, 14, false).Style(s.Radius(4)).Label(verb).OnClick(func() {
					open.Set(!open.Peek())
				})
			})
		})
		fold.Panel(func(panel ui.Element) {
			panel.Style(s.AlignSelf(s.Stretch))
			ui.Column().Style(s.AlignSelf(s.Stretch), s.BorderColor(p.subtle), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.ScrollView().TrackScroll(state.scroll).Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.AlignSelf(s.Stretch), s.Font("monospace"), s.FontSize(15*.85), s.LineHeight(1.8), s.TabSize(4)).Direction(ui.LeftToRight).
					Children(func() {
						ui.Column().Style(s.Padding(16), s.NoShrink(true)).Children(func() { ui.Spans(func() []ui.Span { return codeSpans(p, language, src()) }).Style(s.NoWrap(true)) })
					})
			})
		})
	})
}

func (state *codeBlockState) copyCodeButton(src func() string) {
	c := ui.Current()
	copied := state.copiedUntil
	ui.Watch(copied.Get, func(until, _ time.Time) {
		if !until.IsZero() {
			ui.OnCleanup(c.After(max(0, until.Sub(c.Now())), func() { copied.Set(time.Time{}) }))
		}
	})
	ui.Dynamic(func() {
		icon, title := lucide.Copy, controlLabel("Copy", "复制")
		if !copied.Get().IsZero() {
			icon, title = lucide.Check, controlLabel("Copied", "已复制")
		}
		b := ui.ButtonBase().Label(title).OnClick(func() { c.WriteClipboard(src()); copied.Set(c.Now().Add(2 * time.Second)) })
		iconTooltip(b, title)
		styleIconButton(b, icon(), 24, 14, !copied.Get().IsZero()).Style(s.Radius(4))
	})
}

// Preserve tokenizer state across lines (e.g. multiline strings and comments).
func codeSpans(p *controlStyle, language *editor.Language, src string) []ui.Span {
	var spans []ui.Span
	var state uint64
	var tokens []editor.Token
	for i, line := range strings.Split(src, "\n") {
		if i > 0 {
			spans = append(spans, ui.Span{Text: "\n"})
		}
		start := 0
		if language != nil && language.Tokenizer != nil {
			tokens, state = language.Tokenizer.Tokenize(line, state, tokens[:0])
			for _, token := range tokens {
				end := min(token.End, len(line))
				if end > start {
					spans = append(spans, ui.Span{Text: line[start:end], Style: s.Of(s.TextColor(codeColor(p, token.Kind)), s.Italic(token.Kind == editor.TokenComment))})
					start = end
				}
			}
		}
		if start < len(line) {
			spans = append(spans, ui.Span{Text: line[start:], Style: s.TextColor(p.text)})
		}
	}
	return spans
}

func codeColor(p *controlStyle, kind editor.TokenKind) s.Color {
	switch kind {
	case editor.TokenKeyword, editor.TokenOperator, editor.TokenPunctuation, editor.TokenConstant, editor.TokenHeading:
		return p.info
	case editor.TokenString, editor.TokenRegexp, editor.TokenInserted, editor.TokenCode:
		return p.success
	case editor.TokenProperty, editor.TokenNumber, editor.TokenTag, editor.TokenLink, editor.TokenDeleted:
		return s.RGB(236, 94, 65)
	case editor.TokenType:
		return p.warning
	case editor.TokenFunction:
		return s.RGB(0, 114, 245)
	case editor.TokenAttribute:
		return s.RGB(189, 84, 198)
	case editor.TokenMeta, editor.TokenComment:
		return p.placeholder
	case editor.TokenInvalid:
		return p.danger
	}
	return p.text
}
