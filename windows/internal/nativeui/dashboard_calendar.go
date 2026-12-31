package nativeui

import (
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"windows/internal/deskcalendar"
	"windows/internal/lucide"
)

const (
	writingCalendarPluginID = "kinpage.writing-calendar"
	calendarLayoutCount     = 16
	calendarDisplayFont     = "Georgia"
	calendarSerifCNFont     = "SimSun"
	calendarBrushCNFont     = "KaiTi"
	calendarEnglishMonth    = "JANUARY,FEBRUARY,MARCH,APRIL,MAY,JUNE,JULY,AUGUST,SEPTEMBER,OCTOBER,NOVEMBER,DECEMBER"
)

func (a *App) registerWritingCalendarPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: writingCalendarPluginID, title: "plugins.writingCalendar", description: "plugins.writingCalendarDesc",
		icon: lucide.CalendarDays, enabledByDefault: true,
	})
}

var (
	calendarMonthNames = strings.Split(calendarEnglishMonth, ",")

	// Delicate organic hand-drawn horizon curves swept behind the open desk canvas.
	svgCalendarCurveLight = [4]*ui.SVG{
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 64 C210 38, 390 82, 600 44 C790 12, 950 58, 1108 36" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 34 C230 64, 440 16, 660 48 C840 74, 980 28, 1108 54" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 48 C240 20, 410 74, 560 56 C710 38, 890 16, 1108 52" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 42 C280 22, 520 68, 760 36 C910 18, 1020 50, 1108 34" stroke="rgba(17,24,39,0.10)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
	}
	svgCalendarCurveDark = [4]*ui.SVG{
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 64 C210 38, 390 82, 600 44 C790 12, 950 58, 1108 36" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 34 C230 64, 440 16, 660 48 C840 74, 980 28, 1108 54" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 48 C240 20, 410 74, 560 56 C710 38, 890 16, 1108 52" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
		ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="84" viewBox="0 0 1120 84" fill="none"><path d="M12 42 C280 22, 520 68, 760 36 C910 18, 1020 50, 1108 34" stroke="rgba(243,244,246,0.11)" stroke-width="1.1" stroke-linecap="round"/></svg>`)),
	}
)

func defaultCalendarLayoutID(t time.Time) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(t.Format("2006-01-02")))
	return int(h.Sum32() % calendarLayoutCount)
}

func (a *App) activeCalendarLayoutID(now time.Time) int {
	today := now.Format("2006-01-02")
	if a.calendarLayoutDate == today && a.calendarLayoutID >= 0 && a.calendarLayoutID < calendarLayoutCount {
		return a.calendarLayoutID
	}
	return defaultCalendarLayoutID(now)
}

func (a *App) activeCalendarStyleID(now time.Time) int {
	return deskcalendar.StyleID(now, calendarStyleCount(), a.calendarLayoutDate, a.calendarStyleID)
}

type mobileCalendarPrefs struct {
	locale Locale
	date   string
	style  int
}

func (a *App) syncMobileCalendar() {
	a.mobileCalendar.Store(&mobileCalendarPrefs{locale: a.Locale(), date: a.calendarLayoutDate, style: a.calendarStyleID})
}

// MobileCalendar runs on API goroutines, including when the desk is not mounted.
// Read an immutable selection, never MyGo state or the bitmap cache.
func (a *App) MobileCalendar(now time.Time) (weekday, style string) {
	p := a.mobileCalendar.Load()
	if p == nil {
		p = &mobileCalendarPrefs{locale: LocaleZhCN}
	}
	weekday = calendarWeekday(p.locale, now)
	names := calendarStyleNames()
	if len(names) != 0 {
		style = names[deskcalendar.StyleID(now, len(names), p.date, p.style)]
	}
	return weekday, style
}

func (a *App) cycleCalendarLayout(now time.Time) {
	nextLayout := (a.activeCalendarLayoutID(now) + 1) % calendarLayoutCount
	nextStyle := 0
	if count := calendarStyleCount(); count > 1 {
		nextStyle = (a.activeCalendarStyleID(now) + 1) % count
	}
	a.calendarLayoutDate = now.Format("2006-01-02")
	a.calendarLayoutID = nextLayout
	a.calendarStyleID = nextStyle
	a.syncMobileCalendar()
	a.scheduleLayoutPrefsSave()
}

func calendarEnglishMonthName(m time.Month) string {
	idx := int(m) - 1
	if idx < 0 || idx >= len(calendarMonthNames) {
		return "JANUARY"
	}
	return calendarMonthNames[idx]
}

func (a *App) calendarWeekdayText(t time.Time) string {
	return calendarWeekday(a.Locale(), t)
}

func calendarWeekday(locale Locale, t time.Time) string {
	return translate(locale, fmt.Sprintf("dashboard.weekday%d", int(t.Weekday())))
}

// viewDashboardCalendar renders the borderless, fluid Writing Desk daily
// calendar stage with 16 hidden style×position combinations behind a single
// quiet shuffle button, while preserving the original draggable medal badges
// and heatmap utility rail.
func (a *App) viewDashboardCalendar(containerW float32) {
	c := ui.Current()
	now := time.Now()
	entry := deskcalendar.EntryFor(now)
	artBmp := calendarArtworkForStyle(now, a.activeCalendarStyleID(now))
	layoutID := a.activeCalendarLayoutID(now)
	style := layoutID / 4 // 0=OpenDesk, 1=FreeformScatter, 2=WatercolorBackdrop, 3=EssayMasthead
	pos := layoutID % 4
	counts := a.writingActivityCounts()

	// Subtle vertical parallax on scroll (honoring ReduceMotion).
	stage := ui.Column().Key("dash-masthead").Style(s.AlignSelf(s.Stretch))
	if !ui.Untrack(c.Preferences).ReduceMotion {
		stage.Style(s.Dynamic(func() s.Attr {
			y := max(0, a.dashboardScroll.Y())
			return s.Of(s.Opacity(max(.78, 1-y/360)), s.Translate(0, min(14, y*.22)))
		}))
	}
	stageHovered := highlighted(stage)
	stage.Children(func() {
		if containerW < 760 {
			a.viewCalendarCompactStack(now, entry, artBmp, counts, containerW, stageHovered)
			return
		}
		switch style {
		case 1:
			a.viewCalendarStyleScatter(now, entry, artBmp, counts, containerW, pos, stageHovered)
		case 2:
			a.viewCalendarStyleBackdrop(now, entry, artBmp, counts, containerW, pos, stageHovered)
		case 3:
			a.viewCalendarStyleEssay(now, entry, artBmp, counts, containerW, pos, stageHovered)
		default:
			a.viewCalendarStyleOpenDesk(now, entry, artBmp, counts, containerW, pos, stageHovered)
		}
	})
}

func (a *App) viewCalendarShuffleButton(now time.Time, parentHovered func() bool) {
	pal := a.pal
	btn := ui.ButtonBase().Key("dash-cal-shuffle").
		Label(a.t("dashboard.calendar.shuffle")).
		Style(s.Width(24), s.Height(24), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
		Tooltip(a.t("dashboard.calendar.shuffleTooltip")).Style(motionMicroTransition)
	btn.Style(interactiveBackground(pal))
	active := highlighted(btn)
	fg := func() s.Color {
		if parentHovered() || active() {
			return pal.prefsInk
		}
		return pal.prefsMuted.Alpha(0.48)
	}
	btn.Children(func() {
		ui.Icon(lucide.Shuffle()).Style(s.Width(12.5), s.Height(12.5), s.TextColor(fg))
	})
	btn.OnClick(a.action(func() {
		a.cycleCalendarLayout(now)
	}))
}

func (a *App) viewCalendarDateBlock(now time.Time, alignEnd bool, daySize float32) {
	pal := a.pal
	align := s.Start
	if alignEnd {
		align = s.End
	}
	monthText := calendarEnglishMonthName(now.Month())
	dayText := fmt.Sprintf("%d", now.Day())
	weekdayText := a.calendarWeekdayText(now)
	lunarText := deskcalendar.LunarLine(now)
	ui.Column().Style(s.Align(align), s.Gap(1), s.NoShrink(true)).Children(func() {
		ui.Text(monthText).
			Style(s.Font(calendarDisplayFont), s.FontSize(13), s.FontWeight(500), s.LetterSpacing(0.16), s.TextColor(pal.prefsInk), s.NoWrap(true))
		ui.Text(dayText).
			Style(s.Font(calendarDisplayFont), s.FontSize(daySize), s.FontWeight(400), s.LineHeight(0.92), s.FontFeatures("lnum"), s.LetterSpacing(-0.04), s.TextColor(pal.prefsInk), s.NoWrap(true))
		ui.Box().Style(s.Height(2))
		ui.Box().Style(s.Width(74), s.Height(1.5), s.Background(pal.prefsInk))
		ui.Box().Style(s.Height(5))
		ui.Text(weekdayText).
			Style(s.Font(macPlanetFont), s.FontSize(12.5), s.FontWeight(600), s.LetterSpacing(0.05), s.TextColor(pal.prefsInk), s.NoWrap(true))
		if lunarText != "" {
			ui.Text(lunarText).
				Style(s.Font(macPlanetFont), s.FontSize(11), s.LetterSpacing(0.03), s.TextColor(pal.prefsMuted), s.NoWrap(true))
		}
	})
}

func (a *App) viewCalendarAlmanacVertical(almanac string, fontSize float32) {
	if almanac == "" {
		return
	}
	pal := a.pal
	ui.Column().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true), s.Padding(6, 2, 0, 2)).Children(func() {
		for _, r := range []rune(almanac) {
			ui.Text(string(r)).
				Style(s.Font(calendarBrushCNFont), s.FontSize(fontSize), s.FontWeight(600), s.TextColor(pal.prefsInk), s.NoWrap(true))
		}
	})
}

func (a *App) viewCalendarQuoteBlock(entry deskcalendar.Entry, maxW float32, quoteSize float32, showHorizontalAlmanac bool) {
	pal := a.pal
	citation := entry.Source
	if entry.Creator != "" {
		if citation != "" {
			citation += " · " + entry.Creator
		} else {
			citation = entry.Creator
		}
	}
	col := ui.Column().Style(s.Gap(9), s.MinWidth(0))
	if maxW > 0 {
		col.Style(s.MaxWidth(maxW))
	}
	col.Children(func() {
		if showHorizontalAlmanac && entry.Almanac != "" {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
				ui.Text(entry.Almanac).
					Style(s.Font(calendarBrushCNFont), s.FontSize(20), s.FontWeight(600), s.LetterSpacing(0.14), s.TextColor(pal.prefsInk), s.NoWrap(true))
				if citation != "" {
					ui.Text(citation).
						Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.NoWrap(true), s.Ellipsis("…"))
				}
			})
		} else if citation != "" {
			ui.Text(citation).
				Style(s.Font(macPlanetFont), s.FontSize(11.5), s.TextColor(pal.prefsMuted), s.NoWrap(true), s.Ellipsis("…"))
		}
		if entry.Quote != "" {
			ui.Text(entry.Quote).
				Style(s.Font(calendarSerifCNFont), s.FontSize(quoteSize), s.LineHeight(1.82), s.TextColor(pal.prefsInk.Alpha(0.84)), s.MaxLines(4), s.Ellipsis("…"))
		}
	})
}

func (a *App) viewCalendarArt(bmp *ui.Bitmap, w, h float32, opacity float32) {
	if bmp == nil {
		return
	}
	ui.Box().Style(s.Width(w), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		img := ui.Image(bmp).Fit(ui.Contain).Style(s.Width(w), s.Height(h))
		if opacity < 1 {
			img.Style(ui.LiveOpacity(opacity))
		}
	})
}

func (a *App) viewCalendarStatsRow(now time.Time, counts map[string]int, availW float32, stageHovered func() bool, reverse bool) {
	const rightRailW = float32(276) // utility rail (with shuffle) + 164px heatmap + gaps
	availBadgeW := availW - rightRailW
	if availBadgeW < 220 {
		availBadgeW = 220
	}
	ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(14)).Children(func() {
		if !reverse {
			badgesVisible := a.viewDashboardBadgeTray(availBadgeW)
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.NoShrink(true)).Children(func() {
				a.viewMastheadUtilityRail(badgesVisible)
				a.viewMiniHeatmap(counts)
			})
		} else {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.NoShrink(true)).Children(func() {
				a.viewMiniHeatmap(counts)
				a.viewMastheadUtilityRail(!a.badgesHidden)
			})
			a.viewDashboardBadgeTray(availBadgeW)
		}
	})
}

// Style 0 (IDs 0..3): 无框桌案 — Open borderless desk where full-height artwork
// shares the canvas directly beside both the quote/date and the badges/heatmap,
// woven together by a delicate hand-drawn horizon ink curve.
func (a *App) viewCalendarStyleOpenDesk(now time.Time, entry deskcalendar.Entry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered func() bool) {
	curve := svgCalendarCurveLight[pos]
	if a.pal.dark {
		curve = svgCalendarCurveDark[pos]
	}
	ui.Box().Style(s.AlignSelf(s.Stretch)).Children(func() {
		// Delicate organic horizon curve drifting in the breathing space between editorial & stats.
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(56), s.Height(68), s.ZIndex(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(curve).Style(s.Width(min(containerW, float32(1120))), s.Height(68))
		})
		ui.Box().Style(s.AlignSelf(s.Stretch), s.ZIndex(1)).Children(func() {
			switch pos {
			case 1: // 左字右画 — Right tall watercolor spanning both editorial & stats rows
				leftW := containerW - 310 - 28
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(28)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
						ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(24)).Children(func() {
							ui.Row().Style(s.Align(s.Start), s.Gap(18), s.NoShrink(true)).Children(func() {
								a.viewCalendarDateBlock(now, false, 84)
								a.viewCalendarAlmanacVertical(entry.Almanac, 22)
							})
							ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(24, 0, 0, 0)).Children(func() {
								a.viewCalendarQuoteBlock(entry, 420, 16, false)
							})
						})
						a.viewCalendarStatsRow(now, counts, leftW, stageHovered, false)
					})
					ui.Box().Style(s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
						a.viewCalendarArt(bmp, 310, 326, 1)
					})
				})
			case 2: // 居中水彩 · 四隅散落
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(22)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
						ui.Box().Style(s.Padding(18, 0, 0, 0)).Children(func() {
							a.viewCalendarQuoteBlock(entry, 330, 15.5, false)
						})
						a.viewDashboardBadgeTray(max((containerW-300)/2-14, 240))
					})
					ui.Box().Style(s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
						a.viewCalendarArt(bmp, 300, 316, 1)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
						ui.Row().Style(s.Align(s.Start), s.Gap(18), s.NoShrink(true)).Children(func() {
							a.viewCalendarAlmanacVertical(entry.Almanac, 22)
							a.viewCalendarDateBlock(now, true, 82)
						})
						ui.Row().Style(s.Align(s.Center), s.Gap(12), s.NoShrink(true)).Children(func() {
							a.viewMastheadUtilityRail(!a.badgesHidden)
							a.viewMiniHeatmap(counts)
						})
					})
				})
			case 3: // 散文首行舒展 · 大图居中压底
				ui.Column().Style(s.AlignSelf(s.Stretch), s.Gap(6)).Children(func() {
					ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(24)).Children(func() {
						ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(8, 0, 0, 0)).Children(func() {
							a.viewCalendarQuoteBlock(entry, 540, 16.5, true)
						})
						a.viewCalendarDateBlock(now, true, 84)
					})
					ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
						badgesVisible := a.viewDashboardBadgeTray(max(containerW-540, 240))
						a.viewCalendarArt(bmp, 236, 244, 1)
						ui.Row().Style(s.Align(s.Center), s.Gap(12), s.NoShrink(true)).Children(func() {
							a.viewMastheadUtilityRail(badgesVisible)
							a.viewMiniHeatmap(counts)
						})
					})
				})
			default: // pos 0: 左画右字（左高画幅贯穿上下，右上引言与大日期，右下徽章与热力图）
				rightW := containerW - 310 - 28
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(28)).Children(func() {
					ui.Box().Style(s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
						a.viewCalendarArt(bmp, 310, 326, 1)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
						ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(24)).Children(func() {
							ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(22, 0, 0, 0)).Children(func() {
								a.viewCalendarQuoteBlock(entry, 420, 16, false)
							})
							ui.Row().Style(s.Align(s.Start), s.Gap(18), s.NoShrink(true)).Children(func() {
								a.viewCalendarAlmanacVertical(entry.Almanac, 22)
								a.viewCalendarDateBlock(now, true, 84)
							})
						})
						a.viewCalendarStatsRow(now, counts, rightW, stageHovered, false)
					})
				})
			}
		})
	})
}

// Style 1 (IDs 4..7): 自由散落 — Asymmetric studio-desk rhythm with staggered vertical offsets.
func (a *App) viewCalendarStyleScatter(now time.Time, entry deskcalendar.Entry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered func() bool) {
	switch pos {
	case 1: // 左上大日期 · 中下引言 · 右上大水彩 · 左下热力图与徽章
		leftW := containerW - 300 - 26
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(26)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
					ui.Row().Style(s.Align(s.Start), s.Gap(16), s.NoShrink(true)).Children(func() {
						a.viewCalendarDateBlock(now, false, 86)
						ui.Box().Style(s.Padding(20, 0, 0, 0)).Children(func() {
							a.viewCalendarAlmanacVertical(entry.Almanac, 22)
						})
					})
					ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(42, 0, 0, 0)).Children(func() {
						a.viewCalendarQuoteBlock(entry, 390, 15.5, false)
					})
				})
				a.viewCalendarStatsRow(now, counts, leftW, stageHovered, true)
			})
			ui.Box().Style(s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
				a.viewCalendarArt(bmp, 300, 316, 1)
			})
		})
	case 2: // 左下沉引言 · 中央大水彩 · 右上日期
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(22)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
				ui.Box().Style(s.Padding(36, 0, 0, 0)).Children(func() {
					a.viewCalendarQuoteBlock(entry, 320, 15.5, false)
				})
				a.viewDashboardBadgeTray(max((containerW-306)/2-14, 240))
			})
			ui.Box().Style(s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
				a.viewCalendarArt(bmp, 306, 322, 1)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
				ui.Row().Style(s.Align(s.Start), s.Gap(16), s.NoShrink(true)).Children(func() {
					ui.Box().Style(s.Padding(16, 0, 0, 0)).Children(func() {
						a.viewCalendarAlmanacVertical(entry.Almanac, 22)
					})
					a.viewCalendarDateBlock(now, true, 84)
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
					a.viewCalendarShuffleButton(now, stageHovered)
					a.viewMastheadUtilityRail(!a.badgesHidden)
					a.viewMiniHeatmap(counts)
				})
			})
		})
	case 3: // 顶部引言 + 左下热力图 + 右侧大水彩与日期
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(26)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
				a.viewCalendarQuoteBlock(entry, 520, 16, true)
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
					badgesVisible := a.viewDashboardBadgeTray(max(containerW-560, 240))
					ui.Row().Style(s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
						a.viewCalendarShuffleButton(now, stageHovered)
						a.viewMastheadUtilityRail(badgesVisible)
						a.viewMiniHeatmap(counts)
					})
				})
			})
			ui.Column().Style(s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(8), s.NoShrink(true)).Children(func() {
				a.viewCalendarDateBlock(now, true, 78)
				a.viewCalendarArt(bmp, 210, 220, 1)
			})
		})
	default: // pos 0: 左上大水彩 · 中下沉引言 · 右上大日期 · 右下徽章热力图
		rightW := containerW - 304 - 26
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch), s.Gap(26)).Children(func() {
			ui.Box().Style(s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
				a.viewCalendarArt(bmp, 304, 320, 1)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
				ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(34, 0, 0, 0)).Children(func() {
						a.viewCalendarQuoteBlock(entry, 400, 15.5, false)
					})
					ui.Row().Style(s.Align(s.Start), s.Gap(16), s.NoShrink(true)).Children(func() {
						ui.Box().Style(s.Padding(16, 0, 0, 0)).Children(func() {
							a.viewCalendarAlmanacVertical(entry.Almanac, 22)
						})
						a.viewCalendarDateBlock(now, true, 86)
					})
				})
				a.viewCalendarStatsRow(now, counts, rightW, stageHovered, false)
			})
		})
	}
}

// Style 2 (IDs 8..11): 水彩衬底手账 — Translucent watercolor wash drifting behind crisp foreground typography.
func (a *App) viewCalendarStyleBackdrop(now time.Time, entry deskcalendar.Entry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered func() bool) {
	artOpacity := float32(0.46)
	if a.pal.dark {
		artOpacity = 0.36
	}
	ui.Box().Style(s.AlignSelf(s.Stretch), s.MinHeight(318)).Children(func() {
		if bmp != nil {
			bg := ui.Box().Style(s.Position(s.Absolute), s.Width(380), s.Height(390), s.ZIndex(0))
			switch pos {
			case 1:
				bg.Style(s.Top(-26)).Style(s.Left(110))
			case 2:
				bg.Style(s.Top(-24)).Style(s.Left(max((containerW-380)/2, 40)))
			case 3:
				bg.Style(s.Top(-12)).Style(s.Right(230))
			default:
				bg.Style(s.Top(-26)).Style(s.Right(210))
			}
			bg.Children(func() {
				ui.Image(bmp).Fit(ui.Contain).Style(s.Width(380), s.Height(390), s.Opacity(artOpacity))
			})
		}
		ui.Column().Style(s.AlignSelf(s.Stretch), s.MinHeight(318), s.Justify(s.SpaceBetween), s.Gap(22), s.Padding(10, 6, 4, 6), s.ZIndex(1)).Children(func() {
			reversed := pos == 1 || pos == 3
			ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(28)).Children(func() {
				if !reversed {
					ui.Box().Style(s.Padding(10, 0, 0, 0), s.Grow(1), s.MinWidth(0)).Children(func() {
						a.viewCalendarQuoteBlock(entry, 520, 16.5, true)
					})
					a.viewCalendarDateBlock(now, true, 88)
				} else {
					a.viewCalendarDateBlock(now, false, 88)
					ui.Box().Style(s.Padding(10, 0, 0, 0), s.Grow(1), s.MinWidth(0)).Children(func() {
						a.viewCalendarQuoteBlock(entry, 520, 16.5, true)
					})
				}
			})
			a.viewCalendarStatsRow(now, counts, containerW, stageHovered, false)
		})
	})
}

// Style 3 (IDs 12..15): 随笔留白抬头 — Whisper-quiet compact essay masthead.
func (a *App) viewCalendarStyleEssay(now time.Time, entry deskcalendar.Entry, bmp *ui.Bitmap, counts map[string]int, containerW float32, pos int, stageHovered func() bool) {
	flipOuter := pos == 1 || pos == 3
	flipInner := pos == 2 || pos == 3
	renderDateMini := func() {
		ui.Row().Style(s.Align(s.End), s.Gap(12), s.NoShrink(true)).Children(func() {
			ui.Textf("%d", now.Day()).
				Style(s.Font(calendarDisplayFont), s.FontSize(76), s.FontWeight(400), s.LineHeight(0.88), s.FontFeatures("lnum"), s.LetterSpacing(-0.04), s.TextColor(a.pal.prefsInk), s.NoWrap(true))
			ui.Column().Style(s.Gap(2), s.Padding(0, 0, 6, 0)).Children(func() {
				ui.Text(calendarEnglishMonthName(now.Month())).
					Style(s.Font(calendarDisplayFont), s.FontSize(12), s.LetterSpacing(0.14), s.TextColor(a.pal.prefsInk), s.NoWrap(true))
				ui.Text(a.calendarWeekdayText(now)).
					Style(s.Font(macPlanetFont), s.FontSize(12), s.FontWeight(600), s.TextColor(a.pal.prefsInk), s.NoWrap(true))
				if lunar := deskcalendar.LunarLine(now); lunar != "" {
					ui.Text(lunar).
						Style(s.Font(macPlanetFont), s.FontSize(11), s.TextColor(a.pal.prefsMuted), s.NoWrap(true))
				}
			})
		})
	}
	renderLeftCluster := func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(20), s.Grow(1), s.MinWidth(0)).Children(func() {
			if !flipInner {
				renderDateMini()
				a.viewCalendarArt(bmp, 164, 172, 1)
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					a.viewCalendarQuoteBlock(entry, 330, 14.5, true)
				})
			} else {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					a.viewCalendarQuoteBlock(entry, 330, 14.5, true)
				})
				a.viewCalendarArt(bmp, 164, 172, 1)
				renderDateMini()
			}
		})
	}
	ui.Column().Style(s.AlignSelf(s.Stretch), s.Gap(10)).Children(func() {
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(18)).Children(func() {
			if !flipOuter {
				renderLeftCluster()
				ui.Row().Style(s.Align(s.Center), s.Gap(12), s.NoShrink(true)).Children(func() {
					a.viewMastheadUtilityRail(!a.badgesHidden)
					a.viewMiniHeatmap(counts)
				})
			} else {
				ui.Row().Style(s.Align(s.Center), s.Gap(12), s.NoShrink(true)).Children(func() {
					a.viewMiniHeatmap(counts)
					a.viewMastheadUtilityRail(!a.badgesHidden)
				})
				renderLeftCluster()
			}
		})
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center)).Children(func() {
			a.viewDashboardBadgeTray(min(containerW, float32(520)))
		})
	})
}

// Compact vertical fallback for narrow window widths (< 760px).
func (a *App) viewCalendarCompactStack(now time.Time, entry deskcalendar.Entry, bmp *ui.Bitmap, counts map[string]int, containerW float32, stageHovered func() bool) {
	ui.Column().Style(s.AlignSelf(s.Stretch), s.Gap(14)).Children(func() {
		ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
			a.viewCalendarArt(bmp, 140, 148, 1)
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.viewCalendarQuoteBlock(entry, 320, 14, true)
			})
			a.viewCalendarDateBlock(now, true, 64)
		})
		a.viewCalendarStatsRow(now, counts, containerW, stageHovered, false)
	})
}
