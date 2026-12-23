package nativeui

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"windows/internal/lucide"
	"windows/internal/store"
)

const (
	readerOutlineWidth float32 = 244
	readerMonoFont             = "Consolas"
)

var (
	readerArticleTransition     = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionEnterDuration, Ease: motionEaseOut}, Position: true})
	readerOutlineCardTransition = style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionOverlayDuration, Ease: motionEaseOut}, ExitDuration: motionMicroDuration}), style.Enter(style.Translate(14, 0), style.Opacity(0)), style.Exit(style.Translate(10, 0), style.Opacity(0)))
)

type readerHeading struct {
	Level      int
	Title      string
	Line       int
	TotalLines int
}

type readerSection struct {
	HeadingIndex int // -1 for intro content before the first heading
	Content      string
}

var (
	mdLinkPattern   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdInlineMarkers = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "")
)

func cleanHeadingTitle(raw string) string {
	s := strings.TrimSpace(raw)
	// Strip optional trailing ATX closing hashes (e.g. "## Title ##").
	s = strings.TrimRight(s, " \t")
	if strings.HasSuffix(s, "#") {
		trimmed := strings.TrimRight(s, "#")
		if trimmed == "" || strings.HasSuffix(trimmed, " ") || strings.HasSuffix(trimmed, "\t") {
			s = strings.TrimSpace(trimmed)
		}
	}
	s = mdLinkPattern.ReplaceAllString(s, "$1")
	s = mdInlineMarkers.Replace(s)
	return strings.TrimSpace(s)
}

func parseATXHeading(line string) (level int, title string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return 0, "", false
	}
	n := 0
	for n < len(trimmed) && n < 6 && trimmed[n] == '#' {
		n++
	}
	if n == 0 || n >= len(trimmed) || (trimmed[n] != ' ' && trimmed[n] != '\t') {
		return 0, "", false
	}
	title = cleanHeadingTitle(trimmed[n+1:])
	if title == "" {
		return 0, "", false
	}
	return n, title, true
}

// extractMarkdownOutline parses ATX headings (#..######) outside fenced code
// blocks and splits the markdown into heading-anchored sections so each heading
// can be measured and jumped to inside the native reader scroll container.
func extractMarkdownOutline(md string) ([]readerHeading, []readerSection) {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	totalLines := len(lines)
	if totalLines == 0 {
		return nil, nil
	}
	var headings []readerHeading
	var sections []readerSection
	var curBuf []string
	curHeadingIdx := -1
	inFence := false
	var fenceChar byte
	fenceLen := 0
	flush := func() {
		if len(curBuf) == 0 {
			return
		}
		sections = append(sections, readerSection{
			HeadingIndex: curHeadingIdx,
			Content:      strings.Join(curBuf, "\n"),
		})
		curBuf = nil
	}
	for i, line := range lines {
		trimLeft := strings.TrimLeft(line, " ")
		if !inFence {
			if len(line)-len(trimLeft) <= 3 && len(trimLeft) >= 3 && (trimLeft[0] == '`' || trimLeft[0] == '~') {
				ch := trimLeft[0]
				cnt := 0
				for cnt < len(trimLeft) && trimLeft[cnt] == ch {
					cnt++
				}
				if cnt >= 3 {
					inFence = true
					fenceChar = ch
					fenceLen = cnt
					curBuf = append(curBuf, line)
					continue
				}
			}
			if level, title, ok := parseATXHeading(line); ok {
				flush()
				curHeadingIdx = len(headings)
				headings = append(headings, readerHeading{
					Level:      level,
					Title:      title,
					Line:       i,
					TotalLines: totalLines,
				})
				curBuf = append(curBuf, line)
				continue
			}
		} else {
			if len(line)-len(trimLeft) <= 3 && len(trimLeft) >= fenceLen && trimLeft[0] == fenceChar {
				cnt := 0
				for cnt < len(trimLeft) && trimLeft[cnt] == fenceChar {
					cnt++
				}
				if cnt >= fenceLen && strings.TrimSpace(trimLeft[cnt:]) == "" {
					inFence = false
				}
			}
		}
		curBuf = append(curBuf, line)
	}
	flush()
	return headings, sections
}

// estimateReadingMinutes returns the estimated reading time in minutes (min 1)
// for mixed CJK and Latin Markdown content.
func estimateReadingMinutes(md string) int {
	cjk := 0
	latinWords := 0
	inWord := false
	for _, r := range md {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			cjk++
			inWord = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				latinWords++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	mins := float64(cjk)/350.0 + float64(latinWords)/220.0
	if mins < 1 {
		return 1
	}
	return int(math.Ceil(mins))
}

func (a *App) readerHeadingTargetY(idx int, headings []readerHeading) float32 {
	// Both boxes move with the same scroll container. Subtracting their
	// layout positions avoids mixing a new frame with the previous scroll offset.
	if idx >= 0 && idx < len(a.readerHeadingAnchors) {
		anchor, content := a.readerHeadingAnchors[idx].LayoutBounds(), a.readerContent.LayoutBounds()
		if anchor.W > 0 && content.H > 0 {
			return anchor.Y - content.Y
		}
	}
	if idx >= 0 && idx < len(headings) && headings[idx].TotalLines > 0 && a.readerScroll.MaxY() > 0 {
		ratio := float32(headings[idx].Line) / float32(headings[idx].TotalLines)
		return ratio * a.readerScroll.MaxY()
	}
	return 0
}

// activeOutlineHeadingIndex returns the heading index currently in view based
// on readerScroll.Y and measured heading Y offsets (with line-ratio fallback).
func (a *App) activeOutlineHeadingIndex(headings []readerHeading) int {
	if len(headings) == 0 {
		return -1
	}
	if a.readerScroll.MaxY() > 0 && a.readerScroll.Y() >= a.readerScroll.MaxY()-8 {
		return len(headings) - 1
	}
	const lead float32 = 56
	active := 0
	for i := range headings {
		y := a.readerHeadingTargetY(i, headings)
		if y <= a.readerScroll.Y()+lead {
			active = i
		} else {
			break
		}
	}
	return active
}

func (a *App) readerProgressFraction(content string) float32 {
	if a.readerScroll.MaxY() > 0 {
		p := a.readerScroll.Y() / a.readerScroll.MaxY()
		if p < 0 {
			return 0
		}
		if p > 1 {
			return 1
		}
		return p
	}
	if strings.TrimSpace(content) != "" {
		return 1
	}
	return 0
}

func (a *App) viewReaderSideButtons(pal macPalette) {
	ui.Row().Key("reader-side-actions").Style(style.Gap(6), style.Align(style.Center), style.Padding(3, 5, 3, 5), style.Radius(8), style.Background(pal.canvas.Alpha(0.92))).Children(func() {
		if art := a.currentArticle(); art != nil {
			toolbarIconBtnColored("reader-side-more", lucide.Ellipsis(), pal.secondary, a.t("reader.side.more"), pal).Menu(a.readerArticleMenu(art))
		}
		// 2. Outline / Summary (摘要) — toggles the TOC + reading progress panel.
		outlineBtn := ui.ButtonBase().Key("reader-side-outline").
			Label(a.t("reader.side.outline")).Style(style.Width(28), style.Height(28), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Tooltip(a.t("reader.side.outline")).Style(rowHoverTransition)
		iconColor := pal.secondary
		if a.readerOutlineOpen {
			outlineBtn.Style(style.Background(pal.hover))
			iconColor = pal.ink
		}
		outlineBtn.Style(style.TextColor(iconColor), style.Hover(style.Background(pal.hover), style.TextColor(pal.ink)), style.Pressed(style.Background(pal.active)))
		outlineBtn.Children(func() {
			ui.Icon(lucide.List()).Style(style.Width(15), style.Height(15))
		})
		outlineBtn.OnClick(a.action(func() {
			a.readerOutlineOpen = !a.readerOutlineOpen
		}))
		// Keep the article switcher accessible even when the list pane is collapsed.
		toolbarIconBtnColored("reader-side-tabs", lucide.PanelRight(), pal.secondary, a.t("reader.side.tabs"), pal).Menu(func(m *ui.Menu) {
			for _, art := range a.articles {
				selected := art.ID == a.selectedReadID
				m.Item(a.fallbackTitle(art.Title)).Radio(selected).OnClick(a.action(func() {
					if !selected {
						a.guardUnsaved(func() { a.openArticleForRead(art.SiteID, art.ID) })
					}
				}))
			}
		})
	})
}

// Each section has its own Markdown view. Use the reader's measured outline
// when a link names a heading in another section.
func (a *App) scrollReaderAnchor(fragment string, reduceMotion bool) bool {
	if a.mode != viewSite || a.editing || a.readerDocument == nil {
		return false
	}
	name, err := url.PathUnescape(strings.TrimPrefix(fragment, "#"))
	if err != nil || name == "" {
		return false
	}
	seen := make(map[string]int)
	for i, h := range a.readerDocument.headings {
		base := markdown.Slug(h.Title)
		anchor := base
		for _, used := seen[anchor]; used; _, used = seen[anchor] {
			seen[base]++
			anchor = fmt.Sprintf("%s-%d", base, seen[base])
		}
		seen[anchor] = 0
		if strings.EqualFold(anchor, name) {
			a.scrollToReaderHeading(i, a.readerDocument.headings, reduceMotion)
			return true
		}
	}
	return false
}

func (a *App) scrollToReaderHeading(idx int, headings []readerHeading, reduceMotion bool) {
	targetY := max(0, a.readerHeadingTargetY(idx, headings)-16)
	if reduceMotion {
		a.readerScroll.ScrollTo(0, targetY)
	} else {
		a.readerScroll.ScrollTo(0, targetY, ui.Animation{Duration: motionEnterDuration, Ease: motionEaseOut})
	}
}

func (a *App) viewReaderOutlinePanel(art *store.Article, headings []readerHeading, pal macPalette) {
	c := ui.Current()
	activeIdx := ui.NewMemo(func() int { return a.activeOutlineHeadingIndex(headings) })
	progress := func() float32 { return a.readerProgressFraction(art.Content) }
	readMins := estimateReadingMinutes(art.Content)
	minLevel := 6
	for _, h := range headings {
		if h.Level < minLevel {
			minLevel = h.Level
		}
	}
	if minLevel > 6 {
		minLevel = 1
	}
	panelBg := pal.prefsCard
	if !pal.dark {
		panelBg = style.Hex("#ffffff").Alpha(0.96)
	} else {
		panelBg = pal.prefsCard.Alpha(0.96)
	}
	ui.Column().Key("reader-outline-panel").
		Style(style.Width(244), style.Radius(10), style.Background(panelBg), style.BorderWidth(0.5), style.BorderColor(pal.prefsCardBorder), style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: pal.prefsCardShadow}), style.Padding(16, 16, 16, 16), style.Gap(12)).Children(func() {
		// Article title at top of outline (editorial style).
		ui.Text(a.fallbackTitle(art.Title)).
			Style(style.Font(macPlanetFont), style.FontSize(13.5), style.FontWeight(600), style.LineHeight(1.35), style.TextColor(pal.ink), style.MaxLines(2), style.Ellipsis("…"))
		// Section header ("TREE" / "目录").
		ui.Text(a.t("reader.outline.tree")).
			Style(style.Font(macPlanetFont), style.FontSize(10.5), style.FontWeight(600), style.LetterSpacing(0.08), style.TextColor(pal.muted))
		// Heading tree (natural height, scrolls only when exceeding max height).
		ui.ScrollView().Key("reader-outline-scroll").TrackScroll(a.readerOutlineScroll).
			Style(style.MaxHeight(340), style.AlignSelf(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(3), style.AlignSelf(style.Stretch)).Children(func() {
				if len(headings) == 0 {
					ui.Text(a.t("reader.outline.empty")).
						Style(style.Font(macPlanetFont), style.FontSize(12), style.TextColor(pal.muted))
					return
				}
				for i, h := range headings {
					idx := i
					item := h
					isActive := func() bool { return idx == activeIdx.Get() }
					indent := float32(item.Level-minLevel) * 12
					if indent < 0 {
						indent = 0
					}
					if indent > 36 {
						indent = 36
					}
					row := ui.ButtonBase().Key(fmt.Sprintf("reader-toc-%d", idx)).
						Label(a.tf("reader.outline.jumpTo", item.Title)).Style(style.AlignSelf(style.Stretch), style.Justify(style.Start), style.Align(style.Center), style.Padding(4, 6, 4, 4+indent), style.Radius(5), style.Cursor(style.CursorPointer)).Tooltip(item.Title).Style(rowHoverTransition)
					row.Style(style.Hover(style.Background(pal.hover)), style.Pressed(style.Background(pal.active)))
					row.Children(func() {
						ui.Row().Style(style.Gap(5), style.Align(style.Center), style.AlignSelf(style.Stretch)).Children(func() {
							ui.Text("└").Style(style.Font(readerMonoFont), style.FontSize(11), style.TextColor(pal.muted.Alpha(.55)), style.When(isActive, style.TextColor(pal.ink)), style.NoWrap(true))
							ui.Text(item.Title).
								Style(style.Font(macPlanetFont), style.FontSize(12.5), style.FontWeight(400), style.TextColor(pal.muted), style.When(isActive, style.FontWeight(600), style.TextColor(pal.ink)), style.MaxLines(1), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
						})
					})
					row.OnClick(func() {
						a.scrollToReaderHeading(idx, headings, ui.Untrack(c.Preferences).ReduceMotion)
					})
				}
			})
		})
		// Reading progress bar + percentage + estimated read time directly below the directory.
		ui.Column().Style(style.Gap(8), style.Padding(4, 0, 0, 0), style.AlignSelf(style.Stretch), style.NoShrink(true)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(10), style.AlignSelf(style.Stretch)).Children(func() {
				trackColor := pal.line
				fillColor := pal.ink
				ui.Box().Key("reader-outline-progress").Style(style.Grow(1), style.Height(12)).Draw(func(p *ui.Painter, bounds ui.Rect) {
					barY := bounds.Y + 2
					barH := bounds.H - 4
					// Subtle hatched track background.
					p.Fill(ui.Rect{X: bounds.X, Y: barY, W: bounds.W, H: barH}, trackColor.Alpha(0.35), 2)
					hatchCol := pal.muted.Alpha(0.28)
					for x := bounds.X + 4; x < bounds.X+bounds.W-2; x += 6 {
						var line ui.Path
						line.MoveTo(x, barY+barH)
						line.LineTo(x+3, barY)
						p.StrokePath(&line, 0.75, hatchCol)
					}
					// Filled progress bar + leading marker.
					fillW := bounds.W * progress()
					if fillW < 3 {
						fillW = 3
					}
					if fillW > bounds.W {
						fillW = bounds.W
					}
					p.Fill(ui.Rect{X: bounds.X, Y: barY, W: fillW, H: barH}, fillColor, 1.5)
				})
				ui.Text(func() string { return fmt.Sprintf("%02d%%", int(math.Round(float64(progress()*100)))) }).
					Style(style.Font(readerMonoFont), style.FontSize(11.5), style.FontWeight(500), style.TextColor(pal.secondary), style.NoWrap(true))
			})
			ui.Text(a.tf("reader.outline.minRead", readMins)).
				Style(style.Font(readerMonoFont), style.FontSize(11), style.LetterSpacing(0.06), style.TextColor(pal.muted))
		})
	})
}
