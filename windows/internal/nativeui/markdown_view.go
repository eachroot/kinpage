package nativeui

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"windows/internal/lucide"
)

// Article sections, subscriptions and draft previews share typography. Options
// also holds the image cache, which must stay local to each keyed document.
var (
	lightMarkdown = readingTheme(&lightControls, ui.RGB(0, 96, 204), ui.RGB(227, 227, 227), ui.RGB(238, 238, 238), ui.RGB(34, 34, 34))
	darkMarkdown  = readingTheme(&darkControls, darkControls.info, ui.RGB(32, 32, 32), ui.RGB(26, 26, 26), ui.RGB(238, 238, 238))
)

func renderMarkdown(c *ui.Context, src string, loadImage func(string) (ui.ImageSource, error)) {
	root := ui.Column(c).AlignSelf(ui.Stretch)
	opts := ui.Local(root, "markdown", func() markdown.Options { return markdown.Options{CodeBlock: markdownCodeBlock} })
	opts.Theme = lightMarkdown
	if c.Theme().Dark {
		opts.Theme = darkMarkdown
	}
	opts.LoadImage = loadImage
	root.Children(func() { markdown.View(c, src, opts) })
}

func readingTheme(p *controlStyle, link, rule, tableBorder, checkbox ui.Color) *markdown.Theme {
	const margin float32 = 1.2
	const headingScale float32 = .65
	th := &markdown.Theme{
		FontSize: 15, LineHeight: 1.8, Text: p.text, Muted: p.secondary, Link: link, Strong: p.text, StrongWeight: 600,
		CodeFont: "monospace", Code: p.text, CodeBackground: p.hover, CodeSize: .875,
		BlockSpacing: margin * .5, ItemSpacing: margin * .33,
		QuoteBar: rule, QuoteText: p.secondary, QuoteBarWidth: 4,
		Alerts: [5]ui.Color{p.info, p.success, ui.RGB(189, 84, 198), p.warning, p.danger},
		Rule:   rule, TableBorder: tableBorder, TableHeader: p.subtle, TableCellPadding: [2]float32{1, .75}, Checkbox: checkbox,
	}
	for i, growth := range [...]float32{1.5, 1, .5, .25, 0, 0} {
		size := 1 + growth*headingScale
		space := max(headingScale*margin*.4*size, 1)
		th.Headings[i] = markdown.HeadingStyle{Size: size, Weight: 700, Color: p.text, Top: space, Bottom: space}
	}
	return th
}

type codeHighlight struct {
	source, language string
	colors           *controlStyle
	spans            []ui.Span
}

// The default Markdown code view has no fold control. Keep the language,
// copy feedback and disclosure button visible even when the body is hidden.
func markdownCodeBlock(c *ui.Context, block *markdown.CodeBlockView) {
	p := controlColors(c)
	src := strings.TrimRight(strings.TrimLeft(block.Code(), "\r\n"), " \t\r\n")
	language := editor.LanguageNamed(block.Language)
	name := "Plaintext"
	if language != nil {
		name = language.Name
	}
	label := controlLabel(c, "Code", "代码")
	if block.Language != "" {
		label += controlLabel(c, ", ", "，") + name
	}
	root := ui.Column(c).AlignSelf(ui.Stretch).Radius(8).Clip().Role(ui.RoleGroup).Label(label).Background(p.subtle)
	cache := ui.Local(root, "spans", func() codeHighlight { return codeHighlight{} })
	if cache.source != src || cache.language != block.Language || cache.colors != p {
		*cache = codeHighlight{source: src, language: block.Language, colors: p, spans: codeSpans(p, language, src)}
	}
	open := ui.Local(root, "open", func() bool { return true })
	root.Children(func() {
		var fold ui.CollapsibleParts
		ui.Row(c).AlignItems(ui.Center).Gap(4).Padding(4).AlignSelf(ui.Stretch).Children(func() {
			fold = ui.CollapsibleBase(c, open)
			fold.Trigger.Row().Grow(1).MinWidth(0).AlignSelf(ui.Stretch).AlignItems(ui.Center).PaddingX(8).
				Cursor(ui.CursorPointer).Label(name).Children(func() {
				ui.Text(c, name).FontSize(13).SingleLine().TextColor(p.text)
			})
			copyCodeButton(c, src)
			icon, verb := lucide.ChevronDown, controlLabel(c, "Collapse", "折叠")
			if !*open {
				icon, verb = lucide.ChevronRight, controlLabel(c, "Expand", "展开")
			}
			if styleIconButton(c, ui.ButtonBase(c), icon(), 24, 14, false).Radius(4).Label(verb).Clicked() {
				*open = !*open
			}
		})
		progress := fold.Progress()
		fold.Panel(func() {
			ui.Column(c).AlignSelf(ui.Stretch).Opacity(progress).BorderWidth(1, 0, 0, 0).BorderColor(p.subtle).Children(func() {
				ui.ScrollHorizontal(c).AlignSelf(ui.Stretch).Direction(ui.LeftToRight).Font("monospace").
					FontSize(15 * .85).LineHeight(1.8).TabSize(4).Children(func() {
					ui.Column(c).Padding(16).Shrink(0).Children(func() { ui.RichText(c, cache.spans...).NoWrap() })
				})
			})
		})
	})
}

func copyCodeButton(c *ui.Context, src string) {
	b := ui.ButtonBase(c)
	if b.Clicked() {
		c.WriteClipboard(src)
		b.Jump("copied", 1)
	}
	copied := b.AnimateTo("copied", 0, ui.Animation{Duration: 2 * time.Second}) > 0
	icon, title := lucide.Copy, controlLabel(c, "Copy", "复制")
	if copied {
		icon, title = lucide.Check, controlLabel(c, "Copied", "已复制")
	}
	b.Label(title)
	iconTooltip(c, b, title)
	styleIconButton(c, b, icon(), 24, 14, copied).Radius(4)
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
					spans = append(spans, ui.Span{Text: line[start:end], Color: codeColor(p, token.Kind), Italic: token.Kind == editor.TokenComment})
					start = end
				}
			}
		}
		if start < len(line) {
			spans = append(spans, ui.Span{Text: line[start:], Color: p.text})
		}
	}
	return spans
}

func codeColor(p *controlStyle, kind editor.TokenKind) ui.Color {
	switch kind {
	case editor.TokenKeyword, editor.TokenOperator, editor.TokenPunctuation, editor.TokenConstant, editor.TokenHeading:
		return p.info
	case editor.TokenString, editor.TokenRegexp, editor.TokenInserted, editor.TokenCode:
		return p.success
	case editor.TokenProperty, editor.TokenNumber, editor.TokenTag, editor.TokenLink, editor.TokenDeleted:
		return ui.RGB(236, 94, 65)
	case editor.TokenType:
		return p.warning
	case editor.TokenFunction:
		return ui.RGB(0, 114, 245)
	case editor.TokenAttribute:
		return ui.RGB(189, 84, 198)
	case editor.TokenMeta, editor.TokenComment:
		return p.placeholder
	case editor.TokenInvalid:
		return p.danger
	}
	return p.text
}
