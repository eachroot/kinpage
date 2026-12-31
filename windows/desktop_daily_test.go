package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"windows/internal/deskcalendar"
	"windows/internal/nativeui"
	"windows/internal/store"
)

func TestDesktopWritingReviewMatchesMobileWorkspace(t *testing.T) {
	d := newDesktopFlow(t)
	site := d.site("Journal")
	if _, err := d.lib.SaveArticle(site.ID, "", "第一篇", "一 二 三 四 五"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if _, err := d.lib.SaveArticle(site.ID, "", fmt.Sprintf("短文 %d", i), "字"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.lib.SaveDraft(site.ID, "", "", "草稿", "文\n字"); err != nil {
		t.Fatal(err)
	}
	d.mount()
	res := httptest.NewRecorder()
	d.lib.ensureAPIServer().ServePairedMobile(res, httptest.NewRequest(http.MethodGet, "/v0/mobile/workspace", nil))
	var body struct {
		WritingStats store.WritingStats
		Badges       []store.WritingBadge
	}
	if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &body) != nil ||
		body.WritingStats.TotalChars != 13 || body.WritingStats.TotalDrafts != 1 || body.WritingStats.PublishedCount != 7 ||
		len(body.Badges) != 4 || body.Badges[2].Value != 7 || body.Badges[2].Tier != 2 {
		t.Fatalf("unexpected writing workspace: %s", res.Body)
	}
	for _, label := range []string{"写作荣誉墙", "年度回顾", "沉淀"} {
		d.click(label)
		d.Frame()
		d.Advance(400 * time.Millisecond)
		d.Frame()
	}
	if !d.HasText(fmt.Sprintf("累计写下 %d 字", body.WritingStats.TotalChars)) ||
		!d.HasText("你写得最长的一篇是《第一篇》（5 字）。") {
		t.Fatal("desktop review and mobile workspace should cover more than the six recent articles")
	}
}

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
