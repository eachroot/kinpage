package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func TestWindowMotionInspirationFinishesDuringRefresh(t *testing.T) {
	app := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "山野通信"}}})
	t.Cleanup(app.Close)
	app.startNewDraft("s")
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	for _, key := range []string{"editor.inspiration", "editor.inspirationPick"} {
		if err := tt.Click(app.t(key)); err != nil {
			t.Fatal(err)
		}
	}

	// Publication progress may update more frequently than the apple lands.
	prompt := app.t("editor.inspirationOpen1")
	for i := 0; i < 10; i++ {
		tt.Advance(100 * time.Millisecond)
		app.MarkPublicationJobsDirty()
		app.Refresh()
		tt.Frame()
		if i == 0 && tt.HasText(prompt) {
			t.Fatal("first refresh skipped the falling animation")
		}
	}
	if !tt.HasText(prompt) {
		t.Fatal("the prompt did not appear after one second of publication updates")
	}
}

func TestWindowMotionBadgeSpinContinuesDuringRefresh(t *testing.T) {
	app := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "山野通信"}}})
	t.Cleanup(app.Close)
	app.openBadgeShowcase(0)
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 480, Y: 430}, 0)
	tt.MoveTo(ui.Point{X: 520, Y: 430})
	tt.Frame()
	before := app.badgeSpinY
	if !app.badgeSpinDragging || before == 0 {
		t.Fatal("could not start spinning the medallion")
	}
	app.MarkPublicationJobsDirty()
	app.Refresh()
	tt.Frame()
	end := ui.Point{X: 560, Y: 430}
	tt.MoveTo(end)
	tt.Frame()
	if !app.badgeSpinDragging || app.badgeSpinY <= before {
		t.Errorf("refresh interrupted drag: %.1f -> %.1f, dragging=%v", before, app.badgeSpinY, app.badgeSpinDragging)
	}
	tt.Release(end)
	tt.Frame()
	if app.badgeSpinDragging {
		t.Error("release left the medallion dragging")
	}
}

func TestWindowMotionBadgeDragCommitsAfterRefresh(t *testing.T) {
	now := time.Now()
	app := New(&fakeBackend{
		sites:    []store.Site{{ID: "s", Name: "山野通信", Created: now, LastPublished: &now}},
		activity: []store.DailyActivity{{Date: now.Format("2006-01-02"), Articles: 2}},
	})
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1360, 900)
	tt.Frame()
	rect, ok := tt.Find("累计写作天数")
	if !ok {
		t.Fatal("active days badge missing")
	}
	from := rect.Center()
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: from.X + 40, Y: from.Y})
	if app.badgeDraggingID != "active_days" {
		t.Fatal("active days drag did not begin")
	}
	app.MarkPublicationJobsDirty()
	app.Refresh()
	tt.Frame()
	end := ui.Point{X: from.X + 90, Y: from.Y}
	tt.MoveTo(end)
	tt.Release(end)
	if app.badgeDraggingID != "" || app.badgePositions["active_days"].X < 60 {
		t.Fatalf("drag lost after refresh: active=%q positions=%v", app.badgeDraggingID, app.badgePositions)
	}
}

func TestWindowMotionSplitterContinuesDuringRefresh(t *testing.T) {
	app := New(&fakeBackend{})
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()
	rect, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("sidebar divider missing")
	}
	from := rect.Center()
	start := app.sidebarWidth
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: from.X + 40, Y: from.Y})
	before := app.sidebarWidth
	if before <= start {
		t.Fatal("divider did not move")
	}
	app.MarkPublicationJobsDirty()
	app.Refresh()
	tt.Frame()
	end := ui.Point{X: from.X + 90, Y: from.Y}
	tt.MoveTo(end)
	tt.Release(end)
	if app.sidebarWidth <= before {
		t.Fatalf("divider drag lost after refresh: %.1f -> %.1f", before, app.sidebarWidth)
	}
}

func TestWindowMotionReleaseOutside(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		a := New(&fakeBackend{})
		t.Cleanup(a.Close)
		tt := ui.NewTester(a.View, 1360, 860)
		tt.Frame()
		div, ok := tt.Find("Divider")
		if !ok {
			t.Fatal("no divider")
		}
		tt.Press(div.Center(), 0)
		outside := ui.Point{X: -30, Y: 400}
		tt.MoveTo(outside)
		a.createSiteOpen = true
		a.Refresh()
		tt.Frame()
		if cancel {
			tt.CancelPress()
		} else {
			tt.Release(outside)
		}
		tt.Frame()
		if _, ok := tt.Find(a.t("dialog.createSite.aboutLabel")); !ok {
			t.Errorf("pending refresh not delivered after pointer left the window (cancel=%v)", cancel)
		}
	}
}

func TestWindowMotionSpeechTitleKeepsProgress(t *testing.T) {
	const title = "这里是一篇足够长的文章标题，用来确认后台刷新不会让它一直停在开头"
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "山野通信"}}, articles: []store.Article{{ID: "a", SiteID: "s", Title: title, Content: "正文"}}})
	t.Cleanup(a.Close)
	a.openArticleForRead("s", "a")
	a.postsCollapsed = true
	a.speaker = &fakeSpeaker{}
	a.toggleSpeak(title, "正文")
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	start, ok := tt.Find(title)
	if !ok || start.Y > 55 {
		t.Fatalf("speech pill title not found, got %+v", start)
	}
	tt.Advance(1850 * time.Millisecond)
	scrolling, _ := tt.Find(title)
	if scrolling.X >= start.X {
		t.Fatalf("title is not moving %v -> %v", start, scrolling)
	}
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	after, _ := tt.Find(title)
	if after.X > scrolling.X+1 {
		t.Fatalf("speech restarted after refresh: x %.1f -> %.1f", scrolling.X, after.X)
	}
	tt.Advance(8 * time.Second)
	a.Refresh()
	tt.Frame()
	tt.Advance(1850 * time.Millisecond)
	after, _ = tt.Find(title)
	if after.X != start.X {
		t.Fatalf("finished speech title resumed: x %.1f -> %.1f", start.X, after.X)
	}
}

func TestWindowMotionCardKeepsProgress(t *testing.T) {
	const title = "这里是一篇足够长的文章标题，用来确认后台刷新不会让它一直停在开头，鼠标离开才应该重置标题"
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}, articles: []store.Article{{ID: "a", SiteID: "s", Title: title, Content: "正文"}, {ID: "b", SiteID: "s", Title: "再见"}, {ID: "c", SiteID: "s", Title: "旧时光"}}})
	t.Cleanup(a.Close)
	tt := ui.NewTester(a.View, 1360, 1100)
	tt.Frame()
	if err := tt.Hover(title + "  ·  主站"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	start, ok := tt.Find(title)
	if !ok {
		t.Fatal("missing title")
	}
	tt.Advance(410 * time.Millisecond)
	scrolling, _ := tt.Find(title)
	if scrolling.X >= start.X {
		t.Fatalf("title is not moving %v -> %v", start, scrolling)
	}
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	after, _ := tt.Find(title)
	if after.X > scrolling.X+1 {
		t.Fatalf("card title restarted after refresh: x %.1f -> %.1f", scrolling.X, after.X)
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if err := tt.Hover(title + "  ·  主站"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	after, _ = tt.Find(title)
	if after.X != start.X {
		t.Fatalf("new hover did not restart at the beginning: %.1f -> %.1f", start.X, after.X)
	}
}
