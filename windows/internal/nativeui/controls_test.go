package nativeui

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/lucide"
	"windows/internal/store"
)

func TestEmptyDashboardCanCreateFirstSite(t *testing.T) {
	app := New(&fakeBackend{})
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1280, 800)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(app.t("dashboard.emptyTitle")) || !tt.HasText(app.t("dashboard.emptyDesc")) {
		t.Fatal("missing first-run guidance")
	}
	if err := tt.Click(app.t("dashboard.createFirstSite")); err != nil {
		t.Fatal(err)
	}
	if !app.createSiteOpen {
		t.Fatal("empty state action did not open the create-site sheet")
	}
}

func TestEditorMetadataTriggerAndDismissal(t *testing.T) {
	app := New(&fakeBackend{sites: []store.Site{{ID: "s1", Name: "Notes", Created: time.Now()}}})
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1360, 860)
	tt.Frame()
	app.startNewDraft("s1")
	app.Refresh()
	tt.Frame()
	toggle := func() {
		t.Helper()
		if err := tt.Click(app.t("editor.metaLabel")); err != nil {
			t.Fatal(err)
		}
		tt.Advance(200 * time.Millisecond)
	}
	toggle()
	if !app.editorMetaOpen || !tt.HasText(app.t("editor.slugHeading")) {
		t.Fatal("metadata button did not open the slug editor")
	}
	toggle()
	if app.editorMetaOpen {
		t.Fatal("second click did not close the panel")
	}
	toggle()
	if !app.editorMetaOpen {
		t.Fatal("could not reopen metadata before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if app.editorMetaOpen {
		t.Fatal("Escape did not close metadata")
	}
	toggle()
	if !app.editorMetaOpen {
		t.Fatal("could not reopen metadata after Escape")
	}
	tt.ClickAt(ui.Point{X: 900, Y: 720})
	if app.editorMetaOpen {
		t.Fatal("outside click did not close metadata")
	}
}

func TestSearchClearReturnsFocus(t *testing.T) {
	query := "draft"
	app := &App{}
	tt := ui.NewTester(func() {
		applyMacPlanetTheme()

		searchBar(app.bindText(&query), "Search")
	}, 320, 60)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if err := tt.Click("清除"); err != nil {
		t.Fatal(err)
	}
	if query != "" {
		t.Fatalf("query after clear = %q", query)
	}
	tt.Type("新文章")
	tt.Frame()
	if query != "新文章" {
		t.Fatalf("typing after clear = %q", query)
	}
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if query != "" {
		t.Fatal("English clear button did not reset filter")
	}
}

func TestToolbarIconHoverAndClick(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		applyMacPlanetTheme()

		toolbarIconBtn("settings", lucide.Settings(), "Settings").OnClick(func() {
			clicks++
		})
	}, 250, 110)
	tt.Frame()
	b, ok := tt.Find("Settings")
	if !ok || b.W != 28 || b.H != 28 {
		t.Fatalf("unexpected toolbar target: %+v", b)
	}
	tt.MoveTo(ui.Point{X: b.X + 10, Y: b.Y + 10})
	// Wait past the tooltip delay. Two tips on one anchor would share a key.
	tt.Advance(time.Second)
	if got := tt.Texts(); !slices.Equal(got, []string{"Settings", "Settings"}) {
		t.Fatalf("expected button label and one tooltip, got %v", got)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("got %d clicks", clicks)
	}
}

func TestMarkdownCodeCopyAndDisclosure(t *testing.T) {
	const src = "package main\n\n// 示例\nfunc main() {}"
	tt := ui.NewTester(func() {
		applyMacPlanetTheme()

		renderMarkdown(&App{}, "test", "```go\n"+src+"\n```", nil)
	}, 600, 400)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.Clipboard() != src || !tt.HasText("Copied") {
		t.Fatalf("unexpected code copy: %q, %v", tt.Clipboard(), tt.Texts())
	}
	if err := tt.Click("Collapse"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Expand") || tt.HasText("package main") || tt.HasText("Copied") {
		t.Fatalf("collapsed block: %v", tt.Texts())
	}
	tt.SetDark(true)
	tt.Frame()
	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Collapse") || !tt.HasText("package main") {
		t.Fatalf("language header did not expand block: %v", tt.Texts())
	}
}

func TestStatusToastTimersHoverAndDismissal(t *testing.T) {
	app := &App{}
	tt := ui.NewTester(app.viewStatusToasts, 640, 480)
	tt.SetLocale("en")
	tt.Frame()
	app.setInfoStatus("Refreshing")
	tt.Frame()
	app.setStatus("Saved")
	tt.Frame()
	app.setError("Publish failed")
	tt.Frame()
	tt.Advance(time.Second)
	tt.MoveTo(ui.Point{X: 560, Y: 440})
	tt.Advance(7 * time.Second)
	for _, label := range []string{"Refreshing", "Saved", "Publish failed"} {
		if !tt.HasText(label) {
			t.Fatalf("hover did not keep %q visible: %v", label, tt.Texts())
		}
	}
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(3 * time.Second)
	if tt.HasText("Refreshing") || tt.HasText("Saved") || !tt.HasText("Publish failed") {
		t.Fatalf("unexpected timeout order: %v", tt.Texts())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if tt.HasText("Publish failed") {
		t.Fatal("dismissed error reappeared")
	}
}
