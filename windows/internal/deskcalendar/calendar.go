// Package deskcalendar shares the writing desk's local date, words and artwork selection.
package deskcalendar

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"slices"
	"sync"
	"time"
)

// Only the text is embedded. The six illustration sets live outside the binary.
//
//go:embed calendar_365.json
var calendarJSON []byte

type Entry struct {
	Date    string `json:"date"`
	Almanac string `json:"almanac"`
	Quote   string `json:"quote"`
	Source  string `json:"source"`
	Creator string `json:"creator"`
	MotifCN string `json:"motif_cn"`
}

var entries = sync.OnceValue(func() map[string]Entry {
	var days []Entry
	if err := json.Unmarshal(calendarJSON, &days); err != nil {
		return nil
	}
	index := make(map[string]Entry, len(days))
	for _, d := range days {
		index[d.Date] = d
	}
	return index
})

// EntryFor uses February 28's illustration and text on leap day.
func EntryFor(t time.Time) Entry {
	key := t.Format("01-02")
	if key == "02-29" {
		key = "02-28"
	}
	if e, ok := entries()[key]; ok {
		return e
	}
	return Entry{
		Date: key, Almanac: "宜灵光闪现", Quote: "写作不需要宏大的开场，只需要一盏安静的灯、一张干净的桌面。",
		Source: "《写作台笔记》", Creator: "每日摘录",
	}
}

// StyleID follows today's manual choice until the desktop's next local midnight.
func StyleID(t time.Time, count int, chosenDate string, chosenID int) int {
	if count <= 1 {
		return 0
	}
	if chosenDate == t.Format(time.DateOnly) && chosenID >= 0 {
		return chosenID % count
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(t.Format("2006-01-02") + ":style"))
	return int(h.Sum32() % uint32(count))
}

// The order is shared by all clients, independent of the desktop's choice.
var publicStyles = [...]string{
	"00-classic-watercolor", "01-picture-book-wash", "02-ink-line-white",
	"03-atmospheric-wash", "04-dramatic-pigment", "05-porcelain-pattern",
}

type Daily struct {
	Date         string                    `json:"date"`
	CalendarText string                    `json:"calendarText"`
	Quote        string                    `json:"quote"`
	ImageURL     string                    `json:"imageUrl"`
	Images       [len(publicStyles)]string `json:"images"`
}

// DailyFor takes one instant for all fields, including the leap-day fallback.
// Only built-in styles have public objects. Never expose a custom directory.
func DailyFor(t time.Time, weekday, style string) Daily {
	entry := EntryFor(t)
	if weekday == "" {
		weekday = [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[t.Weekday()]
	}
	label := fmt.Sprintf("%d月%d日 · %s", t.Month(), t.Day(), weekday)
	if lunar := LunarLine(t); lunar != "" {
		label += " · " + lunar
	}
	day := Daily{Date: t.Format(time.DateOnly), CalendarText: label, Quote: entry.Quote}
	for i, name := range publicStyles {
		day.Images[i] = "https://daily.eachroot.com/v1/" + name + "/" + entry.Date + ".webp"
	}
	selected := slices.Index(publicStyles[:], style)
	if selected < 0 {
		selected = StyleID(t, len(publicStyles), "", 0)
	}
	day.ImageURL = day.Images[selected]
	return day
}
