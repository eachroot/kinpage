package deskcalendar

import (
	"strings"
	"testing"
	"time"
)

func TestDailyDeskCalendarCoverage(t *testing.T) {
	if got := len(entries()); got != 365 {
		t.Fatalf("calendar entries = %d", got)
	}
	zone := time.FixedZone("desktop", 8*60*60)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, zone)
	for d := start; d.Year() == 2026; d = d.AddDate(0, 0, 1) {
		entry := EntryFor(d)
		if entry.Date != d.Format("01-02") || entry.Quote == "" || entry.Almanac == "" {
			t.Fatalf("missing calendar entry for %s", d)
		}
		base := DailyFor(d, "", "")
		seen := make(map[string]bool)
		for i, style := range publicStyles {
			daily := DailyFor(d, "", style)
			if daily.Date != d.Format(time.DateOnly) || daily.Quote != entry.Quote ||
				daily.Images != base.Images || daily.ImageURL != daily.Images[i] || seen[daily.ImageURL] ||
				daily.ImageURL != "https://daily.eachroot.com/v1/"+style+"/"+entry.Date+".webp" {
				t.Fatalf("%s: %+v", style, daily)
			}
			seen[daily.ImageURL] = true
		}
		if len(seen) != 6 {
			t.Fatalf("%s: expected six distinct illustrations", entry.Date)
		}
	}
}

func TestDailyDeskLocalMidnightAndLeapDay(t *testing.T) {
	zone := time.FixedZone("desktop", 8*60*60)
	midnight := time.Date(2026, 12, 24, 0, 0, 0, 0, zone)
	today := DailyFor(midnight, "", publicStyles[0])
	if today.Date != "2026-12-24" || today.CalendarText != "12月24日 · 星期四 · 农历冬月十六" {
		t.Fatalf("unexpected local calendar: %+v", today)
	}
	yesterday := midnight.Add(-time.Second)
	id := StyleID(midnight, 6, "", 0)
	other := (id + 1) % 6
	if StyleID(yesterday, 6, "2026-12-23", other) != other || StyleID(midnight, 6, "2026-12-23", other) != id {
		t.Fatal("manual choice must expire at local midnight")
	}
	feb29 := time.Date(2024, 2, 29, 12, 0, 0, 0, zone)
	leap := DailyFor(feb29, "", publicStyles[1])
	if leap.Date != "2024-02-29" || !strings.HasPrefix(leap.CalendarText, "2月29日") ||
		leap.Images != DailyFor(feb29.AddDate(0, 0, -1), "", publicStyles[1]).Images ||
		leap.Quote != entries()["02-28"].Quote || !strings.HasSuffix(leap.ImageURL, "/02-28.webp") {
		t.Fatalf("wrong leap day: %+v", leap)
	}
}

func TestDailyDeskOmitsPrivateArtwork(t *testing.T) {
	now := time.Date(2026, 5, 21, 12, 0, 0, 0, time.Local)
	expected := DailyFor(now, "Thursday", publicStyles[StyleID(now, len(publicStyles), "", 0)])
	for _, style := range []string{"", "../private", "C:/photos", "default", "https://other.example"} {
		day := DailyFor(now, "Thursday", style)
		if day != expected || day.Quote == "" || day.CalendarText != "5月21日 · Thursday · 农历四月初五 · 小满" {
			t.Fatalf("unexpected fallback: %+v", day)
		}
	}
}
