package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"windows/internal/feeds"
	"windows/internal/nativeui"
	"windows/internal/store"
)

// Use the actual desktop backend and on-disk library. No worker consumes the
// publication queue, so tests can inspect its durable contents without Kubo.
type desktopFlow struct {
	t   *testing.T
	lib *Library
	app *nativeui.App
	*ui.Tester
}

func newDesktopFlow(t *testing.T) *desktopFlow {
	t.Helper()
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	mygo.App.SetPath(mygo.PathResources, t.TempDir())
	t.Cleanup(func() {
		mygo.App.SetPath(mygo.PathUserData, "")
		mygo.App.SetPath(mygo.PathResources, "")
	})
	return &desktopFlow{t: t, lib: &Library{}}
}

func (d *desktopFlow) site(name string) store.Site {
	d.t.Helper()
	site, err := d.lib.CreateSite(name, "")
	if err != nil {
		d.t.Fatal(err)
	}
	return site
}

func (d *desktopFlow) mount() {
	d.t.Helper()
	a := nativeui.NewDeferred(d.lib)
	d.t.Cleanup(a.Close)
	a.SetLocale(nativeui.LocaleZhCN)
	d.app = a
	d.Tester = ui.NewTester(a.View, 1450, 960)
	d.Frame()
	a.InitialLoad(d.t.Context(), func(f func()) { f(); a.Refresh() })()
	d.Frame()
}

func (d *desktopFlow) click(label string) {
	d.t.Helper()
	if err := d.Click(label); err != nil {
		d.t.Fatalf("click %q: %v", label, err)
	}
}

func (d *desktopFlow) typeIn(label, value string) {
	d.t.Helper()
	if err := d.Focus(label); err != nil {
		d.t.Fatalf("focus %q: %v", label, err)
	}
	d.Type(value)
}

func TestDesktopQuickPostPreservesEditorAndTargetsCurrentSite(t *testing.T) {
	for _, entry := range []string{"shortcut", "toolbar", "explicit target"} {
		t.Run(entry, func(t *testing.T) {
			d := newDesktopFlow(t)
			first, second := d.site("甲站"), d.site("乙站")
			d.mount()
			d.click(first.Name)
			d.Key(ui.Ctrl, ui.KeyD)
			d.Key(0, ui.KeyEscape)
			d.click(second.Name)
			d.Key(ui.Ctrl, ui.KeyN)
			d.typeIn("Markdown 正文编辑器", "正在编辑的正文")
			d.typeIn("文章标题", "尚未完成")
			if entry == "toolbar" {
				d.click("快捷发文")
			} else {
				d.Key(ui.Ctrl, ui.KeyD)
			}
			target := second
			if entry == "explicit target" {
				d.click(first.Name)
				target = first
			}
			d.typeIn("快捷发文标题", "站点快讯")
			d.typeIn("快捷发文正文", "单独发布")
			d.click("立即发布")
			exited := false
			d.app.RequestExit(func() { exited = true })
			d.Frame()
			if exited || !d.HasText("草稿有尚未保存的更改") {
				t.Error("quick post bypassed the original unsaved editor")
			} else {
				d.click("取消")
				d.Key(ui.Ctrl, ui.KeyS)
			}
			// Re-open the store to check both the selected destination and the original draft.
			disk := &Library{}
			articles, err := disk.Articles(target.ID)
			if err != nil || len(articles) != 1 || articles[0].Title != "站点快讯" {
				t.Errorf("wrong target article: %+v, %v", articles, err)
			}
			jobs, err := disk.PublicationJobs()
			if err != nil || len(jobs) != 1 || jobs[0].Task.SiteID != target.ID || len(articles) != 1 || jobs[0].Task.ArticleID != articles[0].ID {
				t.Errorf("expected one job for the new article on %s, got %d jobs, %v", target.Name, len(jobs), err)
			}
			drafts, err := disk.Drafts(second.ID)
			if err != nil || len(drafts) != 1 || drafts[0].Title != "尚未完成" || drafts[0].Content != "正在编辑的正文" {
				t.Fatalf("lost original draft: %+v, %v", drafts, err)
			}
		})
	}
}

func TestDesktopCreateSiteAfterValidation(t *testing.T) {
	d := newDesktopFlow(t)
	d.mount()
	d.Key(ui.Ctrl, ui.KeyN)
	d.typeIn("站点简介", "学习笔记")
	d.click("创建")
	if !d.HasExactText("请输入站点名称") {
		t.Fatal("empty site name accepted")
	}
	d.typeIn("站点名称", "书房")
	if err := d.Focus("站点简介"); err != nil {
		t.Fatal(err)
	}
	if !d.Command("undo") || !d.Command("redo") {
		t.Fatal("validation lost the description's history")
	}
	d.click("创建")
	d.Key(ui.Ctrl, ui.KeyN)
	d.typeIn("文章标题", "初稿")
	d.Key(ui.Ctrl, ui.KeyS)
	disk := &Library{}
	sites, err := disk.Sites()
	if err != nil || len(sites) != 1 || sites[0].Name != "书房" || sites[0].About != "学习笔记" {
		t.Fatalf("unexpected site: %+v %v", sites, err)
	}
	drafts, err := disk.Drafts(sites[0].ID)
	if err != nil || len(drafts) != 1 || drafts[0].Title != "初稿" {
		t.Fatalf("unexpected draft: %+v %v", drafts, err)
	}
}

func TestDesktopFollowArticleLinkEditAndExit(t *testing.T) {
	d := newDesktopFlow(t)
	site := d.site("研读笔记")
	target, err := d.lib.SaveArticle(site.ID, "", "第二章", "章节原文")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.lib.UpdateArticleSettings(site.ID, target.ID, "chapter-two", 0, "", false, 1); err != nil {
		t.Fatal(err)
	}
	if _, err = d.lib.SaveArticle(site.ID, "", "第一章", "导读\n\n[继续阅读](/chapter-two/)"); err != nil {
		t.Fatal(err)
	}
	d.mount()
	d.click(site.Name)
	d.click("第一章")
	r, ok := d.Find("继续阅读")
	if !ok {
		t.Fatal("missing rendered link")
	}
	d.ClickAt(ui.Point{X: r.X + 14, Y: r.Y + r.H/2})
	d.Frame()
	if !d.HasExactText("章节原文") || len(d.OpenedURLs()) != 0 {
		t.Fatal("article did not open in the reader")
	}
	d.Key(ui.Ctrl, ui.KeyE)
	d.typeIn("Markdown 正文编辑器", "续写")
	d.SetDark(true)
	d.app.MarkDirtyExternal()
	d.app.Refresh()
	d.Frame()
	exited := false
	d.app.RequestExit(func() { exited = true })
	d.Frame()
	if exited {
		t.Fatal("exited before saving")
	}
	d.click("保存并继续")
	drafts, err := (&Library{}).Drafts(site.ID)
	if err != nil || !exited || len(drafts) != 1 || drafts[0].ArticleID != target.ID || drafts[0].Title != target.Title || !strings.Contains(drafts[0].Content, "续写") || !strings.Contains(drafts[0].Content, target.Content) {
		t.Fatalf("exit after editing link target: exited=%v drafts=%+v err=%v", exited, drafts, err)
	}
}

func TestDesktopShortcutSettingsValidationAndSave(t *testing.T) {
	d := newDesktopFlow(t)
	d.site("设置测试")
	d.mount()
	d.Key(ui.Ctrl, ui.KeyO)
	if !d.HasText("打开 IPFS 资源") || !d.Focused("IPFS 资源地址") {
		t.Fatal("resource shortcut did not focus the address")
	}
	d.Type("ipfs://example")
	d.Key(0, ui.KeyEscape)
	d.Key(ui.Ctrl, ui.KeyComma)
	if !d.HasText("全局设置") {
		t.Fatal("settings shortcut did not open preferences")
	}
	d.click("配置更新源")
	const feed = "https://updates.example.invalid/feed.json"
	d.click("HTTPS 清单地址")
	d.Type(feed)
	d.click("Ed25519 公钥（Base64）")
	d.Type("invalid")
	d.click("保存更新源")
	if !d.HasText("发布者公钥必须") {
		t.Fatal("missing public key validation")
	}
	if info, err := (&Library{}).UpdateSettings(); err != nil || info.Configured {
		t.Fatalf("invalid settings persisted: %+v %v", info, err)
	}
	d.app.MarkPublicationJobsDirty()
	d.app.Refresh()
	d.Frame()
	d.click("HTTPS 清单地址")
	if !d.Command("undo") || !d.Command("redo") {
		t.Fatal("validation lost update feed history")
	}
	d.click("Ed25519 公钥（Base64）")
	d.Key(ui.Ctrl, ui.KeyA)
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	d.Type(key)
	d.click("保存更新源")
	info, err := (&Library{}).UpdateSettings()
	if err != nil || !info.Configured || info.Settings.FeedURL != feed || info.Settings.PublicKey != key {
		t.Fatalf("update settings were not persisted: %+v %v", info, err)
	}
}

func TestDesktopDiscardBeforeOpeningSubscription(t *testing.T) {
	for _, field := range []string{"slug", "title"} {
		t.Run(field, func(t *testing.T) {
			d := newDesktopFlow(t)
			site := d.site("笔记")
			post, err := d.lib.SaveArticle(site.ID, "", "原文", "正文")
			if err != nil {
				t.Fatal(err)
			}
			_, err = d.lib.store.SaveSubscription("https://feed.example/rss", feeds.Feed{Title: "周刊", Items: []feeds.Item{{Key: "first", Title: "Other", Content: "Other"}, {Key: "second", Title: "Outside", Content: "Outside"}}})
			if err != nil {
				t.Fatal(err)
			}
			d.mount()
			d.click(site.Name)
			d.Key(ui.Ctrl, ui.KeyE)
			if field == "slug" {
				d.click("元数据")
				d.click("自定义路径（Slug）")
				d.Type("field-note")
				d.Key(0, ui.KeyEscape)
			} else {
				d.typeIn("文章标题", "修改")
			}
			d.Key(ui.Ctrl, ui.KeyK)
			d.typeIn("搜索关键词", "Outside")
			d.click("搜索")
			d.click("Outside  ·  周刊")
			d.click("放弃更改")
			if !d.HasText("Outside") {
				t.Fatal("did not open the subscription")
			}
			exited := false
			d.app.RequestExit(func() { exited = true })
			d.Frame()
			if !exited {
				t.Error("discarded edits prompted again on exit")
				d.click("取消")
			}
			d.Key(ui.Ctrl, ui.KeyS)
			d.click(site.Name)
			if d.HasText("草稿有尚未保存的更改") {
				t.Error("discarded edits prompted a second time")
			}
			disk := &Library{}
			drafts, err := disk.Drafts(site.ID)
			if err != nil || len(drafts) != 0 {
				t.Errorf("discarded changes saved from the reader: %+v %v", drafts, err)
			}
			posts, err := disk.Articles(site.ID)
			if err != nil || len(posts) != 1 || posts[0].Title != post.Title || posts[0].Slug != "" {
				t.Errorf("original changed: %+v %v", posts, err)
			}
		})
	}
}
