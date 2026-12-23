package main

import (
	"context"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"windows/internal/feeds"
	"windows/internal/lucide"
	"windows/internal/store"
)

type fixture struct {
	*ui.Tester
	ctx         *ui.Context
	data        *ui.Signal[snapshot]
	ed          *editor.State
	db          *store.Store
	dir, siteID string
}

func start(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	site, err := db.CreateSite("星河", "")
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{ed: newEditor(), data: ui.NewSignal(snapshot{}), db: db, dir: dir, siteID: site.ID}
	f.Tester = ui.NewTester(func() {
		f.ctx = ui.Current()
		workspace(f.data, f.ed, func(body string) error {
			_, err := f.db.SaveDraft(f.siteID, "", "", "邻页", body)
			return err
		})
	}, 1000, 620)
	t.Cleanup(func() {
		defer f.Close()
		if u := f.Untracked(); len(u) > 0 {
			t.Error("untracked reads", u)
		}
		if u := f.StaticEffects(); len(u) > 0 {
			t.Error("static effects", u)
		}
	})
	if !f.HasText("正在加载资料库") {
		t.Fatal(f.Texts())
	}
	f.post(t, t.Context())
	f.Frame()
	if f.HasText("正在加载资料库") || !f.HasExactText("星河") {
		t.Fatal(f.Texts())
	}
	return f
}

// Wait for the worker to finish posting, without sending a key or a click.
// The caller pumps the next frame or cancels the operation before it runs.
func (f *fixture) post(t *testing.T, ctx context.Context) {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		next, err := readLibrary(f.db)
		if err == nil {
			f.ctx.Post(func() {
				if ctx.Err() == nil {
					f.data.Set(next)
				}
			})
		}
		done <- err
	}()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestBackgroundResultsKeepEditor(t *testing.T) {
	f := start(t)
	if err := f.Focus(f.ed.Label); err != nil {
		t.Fatal(err)
	}
	f.Type("草稿内容")
	f.Compose("zhong", 5)
	// The editor includes marked (uncommitted) text in the buffer. The
	// eventual commit must replace it, even across all four refreshes.
	const composing = "草稿内容zhong"
	if f.ed.Buffer.String() != composing {
		t.Fatal("expected marked text", f.ed.Buffer.String())
	}
	if _, err := f.db.SaveSubscription("https://example.invalid/rss", feeds.Feed{Title: "后台订阅"}); err != nil {
		t.Fatal(err)
	}
	task, err := f.db.AcceptDesktopPublication(f.siteID, "")
	if err != nil {
		t.Fatal(err)
	}
	job, ok := f.db.PublishJob(task.TaskID)
	if !ok {
		t.Fatal("missing local publication task")
	}
	for _, status := range []store.PublishStatus{store.PublishAccepted, store.PublishPublishing, store.PublishVerifying, store.PublishCompleted} {
		if status != task.Status {
			job.Task.Status = status
			if err := f.db.UpdatePublishJob(&job); err != nil {
				t.Fatal(err)
			}
		}
		f.post(t, t.Context())
		f.Frame()
		if !f.HasExactText(string(status)) || !f.HasExactText("后台订阅") || !f.Focused(f.ed.Label) || f.ed.Buffer.String() != composing {
			t.Fatalf("after %s: %q", status, f.Texts())
		}
	}
	f.Type("中")
	if got := f.ed.Buffer.String(); got != "草稿内容中" {
		t.Fatal(got)
	}
	f.Compose("discard", 7)
	f.Compose("", 0)
	if f.ed.Buffer.String() != "草稿内容中" || !f.Command("undo") || f.ed.Buffer.String() != "草稿内容" {
		t.Fatal("IME cancellation or undo corrupted the draft", f.ed.Buffer.String())
	}
}

func TestCancelBeforeDispatch(t *testing.T) {
	f := start(t)
	if _, err := f.db.SaveSubscription("https://example.invalid/rss", feeds.Feed{Title: "过期结果"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	f.post(t, ctx)
	cancel()
	f.Frame()
	if f.HasText("过期结果") {
		t.Fatal("cancelled operation updated the window")
	}
	f.post(t, t.Context())
	f.Frame()
	if !f.HasText("过期结果") {
		t.Fatal("next refresh was lost")
	}
}

func TestDraftPreviewAndSave(t *testing.T) {
	f := start(t)
	if err := f.Focus(f.ed.Label); err != nil {
		t.Fatal(err)
	}
	if active, disabled := f.TextInputActive(); !active || disabled {
		t.Fatal("IME inactive")
	}
	f.Compose("linye", 5)
	f.Type("邻页")
	if !f.HasText("2 字") || !f.HasExactText("邻页") {
		t.Fatal("preview or count stale", f.Texts())
	}
	if handled := f.Command("undo"); !handled || f.ed.Buffer.String() != "" || f.HasExactText("邻页") {
		t.Fatalf("undo handled=%t, buffer=%q, window=%q", handled, f.ed.Buffer.String(), f.Texts())
	}
	if !f.Command("redo") || f.ed.Buffer.String() != "邻页" {
		t.Fatal("redo failed")
	}
	f.SetDark(true)
	f.SetZoom(1.25)
	f.Resize(860, 600)
	if !f.Focused(f.ed.Label) {
		t.Fatal("editor lost focus")
	}
	f.Type("草稿")
	if err := f.Click("保存草稿"); err != nil {
		t.Fatal(err)
	}
	f.Advance(300 * time.Millisecond)
	if !f.HasText("草稿已保存") {
		t.Fatal(f.Texts())
	}
	db, err := store.Open(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	drafts, err := db.ListDrafts(f.siteID)
	if err != nil || len(drafts) != 1 || drafts[0].Content != "邻页草稿" {
		t.Fatalf("reopen: %+v, %v", drafts, err)
	}
	f.Advance(10 * time.Second)
	if f.HasText("草稿已保存") {
		t.Fatal("toast did not expire")
	}
}

func TestCodeBlockFollowsEdit(t *testing.T) {
	f := start(t)
	if err := f.Focus(f.ed.Label); err != nil {
		t.Fatal(err)
	}
	f.Type("```go\nfirst()\n```")
	if !f.HasExactText("代码正文") {
		t.Fatal(f.Texts())
	}
	if err := f.Click("go"); err != nil {
		t.Fatal(err)
	}
	if f.HasExactText("代码正文") {
		t.Fatal("code did not collapse")
	}
	if err := f.Click("go"); err != nil {
		t.Fatal(err)
	}
	if !f.HasExactText("代码正文") {
		t.Fatal("code did not expand")
	}
	for _, want := range []string{"first()", "second()"} {
		if want == "second()" {
			f.ed.Buffer.Set("```go\nsecond()\n```")
			f.Frame()
		}
		if err := f.Click("复制代码"); err != nil {
			t.Fatal(err)
		}
		if got := f.Clipboard(); got != want {
			t.Fatalf("clipboard %q, want %q", got, want)
		}
	}
}

func TestSearchSelectionAndPopover(t *testing.T) {
	query, selected := ui.NewSignal(""), ui.NewSignal("")
	open := ui.NewSignal(false)
	items := []feeds.Item{{Title: "邻页"}, {Title: "星河"}}
	filter := func() []feeds.Item {
		q := query.Get()
		var matches []feeds.Item
		for _, item := range items {
			if strings.Contains(item.Title, q) {
				matches = append(matches, item)
			}
		}
		return matches
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Padding(8), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Icon(lucide.Search())
				input := ui.TextInputBase(query).Label("搜索").Style(s.Grow(1))
				ui.Show(func() bool { return query.Get() != "" }, func() {
					ui.ButtonBase().Label("清除").Style(s.Padding(4)).OnClick(func() {
						query.Set("")
						input.Focus()
					}).Children(func() { ui.Icon(lucide.CircleX()) })
				})
				anchor := ui.Button("元数据").OnClick(func() { open.Set(!open.Peek()) })
				ui.Popover(anchor, open, func(panel ui.Element) {
					panel.Children(func() { ui.Text("文章标签") })
				})
			})
			title := func(item feeds.Item) string { return item.Title }
			ui.List(filter, title, func(item feeds.Item, row ui.ListRow) {
				ui.Text(item.Title)
			}).Select(selected).RowLabel(title).Style(s.Grow(1))
		})
	}, 400, 300)
	defer tt.Close()
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("星")
	if tt.HasText("邻页") || !tt.HasText("星河") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("星河"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("清除"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("搜索") || !tt.HasText("邻页") || tt.HasText("清除") || selected.Peek() != "星河" {
		t.Fatal("failed to restore list, focus or selection", tt.Texts(), selected.Peek())
	}
	if err := tt.Click("元数据"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("文章标签") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || tt.HasText("文章标签") || len(tt.Untracked()) != 0 {
		t.Fatal(tt.Texts(), tt.Untracked())
	}
}
