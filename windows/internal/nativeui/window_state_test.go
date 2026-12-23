package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/feeds"
	"windows/internal/store"
)

// Match the publication callback in main and the other window changes that
// used to discard local control state, without navigating to another view.
func exerciseWindowChanges(t *testing.T, test func(*testing.T, func(*App, *ui.Tester))) {
	t.Helper()
	for _, tc := range []struct {
		name   string
		change func(*App, *ui.Tester)
	}{
		{"publication", func(a *App, tt *ui.Tester) { a.MarkPublicationJobsDirty(); a.Refresh() }},
		{"resize", func(a *App, tt *ui.Tester) { tt.Resize(1400, 880) }},
		{"theme", func(a *App, tt *ui.Tester) { tt.SetDark(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test(t, func(a *App, tt *ui.Tester) {
				tc.change(a, tt)
				tt.Frame()
				tt.Advance(500 * time.Millisecond)
			})
		})
	}
}

func TestQuickPostUndoAcrossWindowChanges(t *testing.T) {
	exerciseWindowChanges(t, func(t *testing.T, change func(*App, *ui.Tester)) {
		a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}})
		t.Cleanup(a.Close)
		a.openQuickPost()
		tt := ui.NewTester(a.View, 1360, 860)
		tt.Frame()
		label := a.t("dialog.quickPost.contentLabel")
		if err := tt.Focus(label); err != nil {
			t.Fatal(err)
		}
		const text = "快捷发文第一段"
		tt.Type(text)
		change(a, tt)
		if !tt.Focused(label) || a.quickPostContent != text {
			t.Fatal("refresh lost focus or content")
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		if a.quickPostContent != "" {
			t.Fatalf("undo after refresh left %q", a.quickPostContent)
		}
		if !tt.Command("redo") || a.quickPostContent != text {
			t.Fatal("redo did not restore the edit")
		}
	})
}

func TestReaderCodeFoldAcrossWindowChanges(t *testing.T) {
	exerciseWindowChanges(t, func(t *testing.T, change func(*App, *ui.Tester)) {
		const code = "package foldedexample"
		const body = "```go\n" + code + "\n```"
		a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}, articles: []store.Article{
			{SiteID: "s", ID: "one", Title: "第一篇", Content: body},
			{SiteID: "s", ID: "two", Title: "第二篇", Content: body},
		}})
		t.Cleanup(a.Close)
		a.openArticleForRead("s", "one")
		tt := ui.NewTester(a.View, 1360, 860)
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("Copy"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Collapse"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		// Article list excerpts also contain the source, so match the entire span.
		collapsed := func() bool { return tt.HasExactText("Expand") && !tt.HasExactText(code) }
		if !collapsed() {
			t.Fatal("code block did not collapse")
		}
		change(a, tt)
		if !collapsed() {
			t.Fatal("refresh reopened the collapsed code block")
		}
		if !tt.HasExactText("Copied") {
			t.Error("refresh lost the copy confirmation")
		}
		tt.Advance(time.Second)
		if !tt.HasExactText("Copy") {
			t.Error("refresh restarted the copy timer")
		}
		a.openArticleForRead("s", "two")
		a.Refresh()
		tt.Frame()
		if !tt.HasExactText("Collapse") || !tt.HasExactText(code) {
			t.Fatal("another article inherited the fold")
		}
	})
}

func TestWindowFeedCodeFoldScopedToFeed(t *testing.T) {
	const code = "package feedexample"
	feed := func(url string) store.Subscription {
		return store.Subscription{URL: url, Feed: feeds.Feed{Items: []feeds.Item{{ID: "1", Read: true, Title: "示例", Content: "~~~go\n" + code + "\n~~~"}}}}
	}
	const left, right = "https://one.example/rss", "https://two.example/rss"
	a := New(&fakeBackend{subscriptions: []store.Subscription{feed(left), feed(right)}})
	t.Cleanup(a.Close)
	a.openSubscriptionView(viewSubscription, left)
	tt := ui.NewTester(a.View, 1360, 860)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Collapse"); err != nil {
		t.Fatal(err)
	}
	a.Refresh()
	tt.Frame()
	if !tt.HasExactText("Expand") {
		t.Fatal("lost fold in same feed item")
	}
	a.openSubscriptionView(viewSubscription, right)
	a.Refresh()
	tt.Frame()
	if !tt.HasExactText("Collapse") || !tt.HasExactText(code) {
		t.Fatal("two feeds with item ID 1 shared a fold")
	}
}

func TestWindowClosedFormDropsEditingState(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.openQuickPost()
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	label := a.t("dialog.quickPost.contentLabel")
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Type("旧内容")
	a.quickPostOpen = false
	a.Refresh()
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := a.textFields[&a.quickPostContent]; ok || len(a.dialogs.current) != 0 || len(a.panelScrolls) != 0 {
		t.Fatal("closed form retained input or scroll state")
	}
	a.openQuickPost()
	a.quickPostContent = "旧内容"
	a.Refresh()
	tt.Frame()
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.quickPostContent != "旧内容" {
		t.Fatal("undo history leaked across form sessions")
	}
}
