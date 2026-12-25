package deskcalendar

import (
	"testing"
	"time"
)

func TestChineseLunarDateAndSolarTerm(t *testing.T) {
	cases := []struct {
		date      time.Time
		wantLunar string
		wantTerm  string
	}{
		{time.Date(2025, 1, 29, 12, 0, 0, 0, time.UTC), "农历正月初一", ""},
		{time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC), "农历正月初一", ""},
		{time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC), "农历四月初五", "小满"},
		{time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC), "农历十月廿九", "大雪"},
		{time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC), "农历十月三十", ""},
	}
	for _, tc := range cases {
		if got := formatChineseLunarDate(tc.date); got != tc.wantLunar {
			t.Errorf("formatChineseLunarDate(%s) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.wantLunar)
		}
		if got := chineseSolarTerm(tc.date); got != tc.wantTerm {
			t.Errorf("chineseSolarTerm(%s) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.wantTerm)
		}
	}
}
