package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"windows/internal/deskcalendar"
	"windows/internal/nativeui"
)

func TestDesktopDailyDeskMatchesMobileWorkspace(t *testing.T) {
	d := newDesktopFlow(t)
	d.site("Journal")
	d.mount()
	api := d.lib.ensureAPIServer()
	read := func() deskcalendar.Daily {
		t.Helper()
		res := httptest.NewRecorder()
		api.ServePairedMobile(res, httptest.NewRequest(http.MethodGet, "/v0/mobile/workspace", nil))
		var body struct{ Daily deskcalendar.Daily }
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &body) != nil || body.Daily.Quote == "" {
			t.Fatalf("workspace: %d %s", res.Code, res.Body)
		}
		if !d.HasText(body.Daily.Quote) {
			t.Fatalf("workspace quote differs from desk: %q", body.Daily.Quote)
		}
		return body.Daily
	}
	before := read()
	d.click("换一版")
	d.Frame()
	after := read()
	weekday, style := d.app.MobileCalendar(time.Now())
	if before.Quote != after.Quote || before.CalendarText != after.CalendarText || before.Images != after.Images ||
		after.ImageURL == "" ||
		after != deskcalendar.DailyFor(time.Now(), weekday, style) {
		t.Fatalf("shuffle: %+v -> %+v", before, after)
	}
	d.app.SetLocale(nativeui.LocaleEn)
	d.Frame()
	if localized := read(); !strings.Contains(localized.CalendarText, time.Now().Weekday().String()) || localized.ImageURL != after.ImageURL {
		t.Fatalf("locale change lost the current illustration or weekday: %+v", localized)
	}
}
