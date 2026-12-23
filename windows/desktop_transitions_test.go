package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"windows/internal/attachments"
)

func (d *desktopFlow) siteMenu(name, item string) {
	d.t.Helper()
	d.SetSystemMenus(true)
	if err := d.RightClick(name); err != nil {
		d.t.Fatal(err)
	}
	if err := d.ChooseMenuItem(item); err != nil {
		d.t.Fatal(err)
	}
	d.Frame()
}

func (d *desktopFlow) editSavedDraft(name string) {
	d.t.Helper()
	d.click(name)
	d.Key(ui.Ctrl, ui.KeyN)
	d.typeIn("文章标题", "保留的初稿")
	d.Key(ui.Ctrl, ui.KeyS)
	d.typeIn("Markdown 正文编辑器", "继续输入的正文")
}

func (d *desktopFlow) checkDraft(siteID, want string) {
	d.t.Helper()
	drafts, err := (&Library{}).Drafts(siteID)
	if err != nil || len(drafts) != 1 || drafts[0].Content != want || drafts[0].Title != "保留的初稿" {
		d.t.Fatalf("reopened drafts=%+v, error=%v, want body %q", drafts, err, want)
	}
}

func TestDesktopGuardSiteChanges(t *testing.T) {
	for _, op := range []string{"import", "create", "trash"} {
		for _, choice := range []string{"取消", "放弃更改", "保存并继续"} {
			t.Run(op+"/"+choice, func(t *testing.T) {
				d := newDesktopFlow(t)
				s := d.site("写作站点")
				if op == "import" {
					from := d.site("数据来源")
					post, err := d.lib.SaveArticle(from.ID, "", "导入的文章", "新内容")
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(t.TempDir(), "sample.article.zip")
					if err := attachments.ExportArticleZip(d.lib.store.Directory(), d.lib.store, from.ID, post.ID, path); err != nil {
						t.Fatal(err)
					}
					d.lib.pickPaths = func(opts mygo.OpenDialogOptions) ([]string, error) { return []string{path}, nil }
				}
				d.mount()
				d.editSavedDraft(s.Name)
				switch op {
				case "import":
					d.siteMenu(s.Name, "导入文章…")
					arts, err := d.lib.Articles(s.ID)
					if err != nil || len(arts) != 1 || arts[0].Title != "导入的文章" {
						t.Fatalf("import: %+v %v", arts, err)
					}
				case "create":
					d.click("新建站点…")
					d.typeIn("站点名称", "另一站")
					d.click("创建")
				case "trash":
					d.siteMenu(s.Name, "站点设置…")
					d.Scroll(ui.Point{X: 845, Y: 569}, 0, 1450)
					d.Advance(time.Second)
					d.click("移入回收站")
					d.click("移入回收站")
					if removed, err := d.lib.RemovedSites(); err != nil || len(removed) != 0 {
						t.Fatal("moved site before handling pending edits")
					}
				}
				if !d.HasText("草稿有尚未保存的更改") {
					t.Fatal("transition skipped dirty editor")
				}
				d.click(choice)
				if op == "trash" {
					removed, err := d.lib.RemovedSites()
					if err != nil || (len(removed) == 1) != (choice != "取消") {
						t.Fatalf("trash after %s: %+v %v", choice, removed, err)
					}
					if choice == "取消" {
						d.click("关闭")
					} else {
						d.Key(ui.Ctrl, ui.KeyComma)
						d.click("回收站")
						d.click("恢复")
						d.click("关闭")
					}
				}
				if choice == "取消" {
					d.Key(ui.Ctrl, ui.KeyS)
				}
				body := "继续输入的正文"
				if choice == "放弃更改" {
					body = ""
				}
				d.checkDraft(s.ID, body)
				exited := false
				d.app.RequestExit(func() { exited = true })
				d.Frame()
				if !exited || d.HasText("草稿有尚未保存的更改") {
					t.Fatal("stale editor after transition")
				}
			})
		}
	}
}

func TestDesktopTransferCancelAndFailure(t *testing.T) {
	for _, fail := range []bool{false, true} {
		d := newDesktopFlow(t)
		s := d.site("移交站点")
		calls := 0
		d.lib.pickPaths = func(mygo.OpenDialogOptions) ([]string, error) {
			calls++
			if fail {
				return nil, errors.New("选择路径失败")
			}
			return nil, nil
		}
		d.mount()
		d.editSavedDraft(s.Name)
		d.siteMenu(s.Name, "导入文章…")
		d.click("导入站点备份…")
		d.siteMenu(s.Name, "导出静态网站…")
		d.siteMenu(s.Name, "导出站点备份…")
		if calls != 3 || !d.HasText("IPNS 私钥") {
			t.Fatal("backup was not protected by a private key warning")
		}
		d.Key(0, ui.KeyEscape)
		d.siteMenu(s.Name, "导出站点备份…")
		d.click("导出")
		if calls != 4 || d.app.NavigationPending() {
			t.Fatal("canceling a picker must not start navigation")
		}
		d.Key(ui.Ctrl, ui.KeyS)
		d.checkDraft(s.ID, "继续输入的正文")
	}
}

// The optional Kubo round trip uses two independent repositories. All sites,
// keys and the exported backup are generated inside the test's temp directories.
func TestDesktopPlanetBackupRoundTrip(t *testing.T) {
	exe := os.Getenv("PLANET_TEST_KUBO")
	if exe == "" {
		t.Skip("set PLANET_TEST_KUBO for offline .planet transfer")
	}
	parent := t.TempDir()
	var backup, siteID, identity string
	if !t.Run("export", func(t *testing.T) {
		d := newDesktopFlow(t)
		t.Cleanup(d.lib.closeNode)
		mygo.App.SetPath(mygo.PathResources, filepath.Dir(exe))
		s := d.site("备份往返")
		if _, err := d.lib.SaveArticle(s.ID, "", "仅本地文章", "临时内容"); err != nil {
			t.Fatal(err)
		}
		d.lib.pickPaths = func(opts mygo.OpenDialogOptions) ([]string, error) {
			if !opts.Directory {
				t.Fatal("expected backup directory dialog")
			}
			return []string{parent}, nil
		}
		d.mount()
		d.siteMenu(s.Name, "导出站点备份…")
		d.click("导出")
		entries, err := os.ReadDir(parent)
		if err != nil || len(entries) != 1 || filepath.Ext(entries[0].Name()) != ".planet" {
			t.Fatalf("backup missing: %v", err)
		}
		backup = filepath.Join(parent, entries[0].Name())
		sites, err := (&Library{}).Sites()
		if err != nil || len(sites) != 1 || sites[0].IPNS == "" {
			t.Fatal("backup has no identity", err)
		}
		siteID, identity = s.ID, sites[0].IPNS
		d.Key(ui.Ctrl, ui.KeyComma)
		d.click("密钥管理")
		d.click("导出")
		info, err := os.Stat(filepath.Join(parent, siteID+".key"))
		if err != nil || info.Size() == 0 {
			t.Fatal("test key export failed", err)
		}
	}) {
		return
	}
	t.Run("import", func(t *testing.T) {
		d := newDesktopFlow(t)
		t.Cleanup(d.lib.closeNode)
		mygo.App.SetPath(mygo.PathResources, filepath.Dir(exe))
		s := d.site("尚在编辑")
		d.lib.pickPaths = func(mygo.OpenDialogOptions) ([]string, error) { return []string{backup}, nil }
		d.mount()
		d.editSavedDraft(s.Name)
		d.click("导入站点备份…")
		if !d.HasText("草稿有尚未保存的更改") {
			t.Fatal("import did not protect editor")
		}
		d.click("保存并继续")
		d.checkDraft(s.ID, "继续输入的正文")
		if !d.HasText("仅本地文章") {
			t.Fatal("imported site did not open")
		}
		sites, err := (&Library{}).Sites()
		if err != nil || len(sites) != 2 {
			t.Fatal("reopen imported site", err)
		}
		for _, site := range sites {
			if site.ID == siteID && site.IPNS == identity {
				match, err := d.lib.node.KeyMatches(siteID, identity)
				if err != nil || !match {
					t.Fatal("restored identity mismatch", err)
				}
				return
			}
		}
		t.Fatal("import lost site identity")
	})
}

func TestDesktopExportStaticWebsite(t *testing.T) {
	d := newDesktopFlow(t)
	site := d.site("静态网站")
	if _, err := d.lib.SaveArticle(site.ID, "", "静态文章", "用于测试的正文"); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	d.lib.pickPaths = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if !opts.Directory {
			t.Fatal("expected directory picker")
		}
		return []string{dest}, nil
	}
	d.mount()
	d.click(site.Name)
	d.siteMenu(site.Name, "导出静态网站…")
	files, err := filepath.Glob(filepath.Join(dest, "Planet-website-*", "index.html"))
	if err != nil || len(files) != 1 {
		t.Fatalf("missing exported index: %v %v", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || !strings.Contains(string(data), "静态文章") {
		t.Fatalf("export has no saved article: %v", err)
	}
}

func TestDesktopSavedServices(t *testing.T) {
	d := newDesktopFlow(t)
	site := d.site("集成站点")
	d.mount()
	d.click(site.Name)
	d.siteMenu(site.Name, "站点设置…")
	d.click("服务")
	d.click("配置 Plausible 统计")
	d.typeIn("Plausible 域名", "example.org")
	d.typeIn("Plausible API Key", "test-credential")
	d.click("保存 Plausible 设置")
	if !d.HasText("已保存 Plausible 配置") {
		t.Fatal("Plausible save failed")
	}
	d.click("编辑")
	d.replaceText("Plausible 域名", "cancel.example.org")
	d.Key(0, ui.KeyEscape)
	if !d.HasExactText("example.org") || d.HasText("cancel.example.org") {
		t.Fatal("cancel changed the Plausible domain")
	}
	d.click("配置 Filebase")
	d.replaceText("Filebase Pin 名", "test-bucket")
	d.replaceText("Filebase Token", "test-credential")
	d.click("保存 Filebase 设置")
	if !d.HasText("已保存 Filebase 配置") {
		t.Fatal("Filebase save failed")
	}
	scroll := func(delta float32) {
		d.Scroll(ui.Point{X: 845, Y: 569}, 0, delta)
		d.Advance(time.Second)
	}
	scroll(1350)
	d.click("配置 Pinnable")
	d.replaceText("Pinnable Endpoint", "https://pinnable.xyz/pin/test-credential")
	d.click("保存 Pinnable 设置")
	if !d.HasText("已保存 Pinnable 配置") {
		t.Fatal("Pinnable save failed")
	}
	d.click("关闭")
	saved := (&Library{}).SiteIntegrations(site.ID)
	if !saved.Plausible || !saved.Pinnable || !saved.Filebase || saved.PlausibleDomain != "example.org" || saved.FilebaseBucket != "test-bucket" {
		t.Fatal("saved settings not restored")
	}
	d.siteMenu(site.Name, "站点设置…")
	d.click("服务")
	for _, label := range []string{"example.org", "test-bucket", "用 Filebase 固定内容", "用 Pinnable 固定内容"} {
		if !d.HasText(label) {
			t.Errorf("missing %s", label)
		}
	}
	if d.HasText("test-credential") {
		t.Fatal("service card leaked credentials")
	}
	d.click("用 Filebase 固定内容")
	if !d.HasText("请先发布站点") {
		t.Fatal("Filebase command did not reach the library")
	}
	d.click("关闭")
	d.siteMenu(site.Name, "站点设置…")
	d.click("服务")
	scroll(1350)
	d.click("用 Pinnable 固定内容")
	if !d.HasText("请先发布站点") {
		t.Fatal("Pinnable command did not reach the library")
	}
	d.click("X 同步")
	d.click("添加")
	for _, field := range []string{"API Key", "API Secret", "Access Token", "Access Secret"} {
		d.typeIn("X "+field, "test-value")
	}
	d.click("发布文章时自动同步到 X")
	d.click("保存 X 配置")
	d.click("关闭")
	d.siteMenu(site.Name, "站点设置…")
	d.click("X 同步")
	if !d.HasText("发布时自动同步") || !d.HasText("停用 X 同步") {
		t.Fatal("saved X controls did not survive reopening")
	}
	d.click("编辑")
	d.click("发布文章时自动同步到 X")
	d.Key(0, ui.KeyEscape)
	if !d.HasText("发布时自动同步") {
		t.Fatal("cancel changed the active X configuration")
	}
	d.click("停用 X 同步")
	d.click("服务")
	for _, service := range []string{"Pinnable", "Filebase", "Plausible"} {
		if service == "Pinnable" {
			scroll(1350)
		} else {
			scroll(-1350)
		}
		d.click("停用 " + service)
	}
	saved = (&Library{}).SiteIntegrations(site.ID)
	for k, failed := range saved.ReadErrors {
		if failed {
			t.Errorf("read %s failed", k)
		}
	}
	if saved.X || saved.XAutoSync || saved.Plausible || saved.Filebase || saved.Pinnable {
		t.Errorf("disabled services still configured: %+v", saved)
	}
}

type testDesktopWindow struct {
	hidden, minimized, destroyed bool
	focused                      int
}

func (w *testDesktopWindow) IsDestroyed() bool { return w.destroyed }
func (w *testDesktopWindow) IsMinimized() bool { return w.minimized }
func (w *testDesktopWindow) Restore()          { w.minimized = false }
func (w *testDesktopWindow) Show()             { w.hidden = false }
func (w *testDesktopWindow) Hide()             { w.hidden = true }
func (w *testDesktopWindow) Focus()            { w.focused++ }
func (w *testDesktopWindow) Update(fn func())  { fn() }

func TestDesktopSecondLaunchAndQuit(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("退出测试")
	d.mount()
	d.editSavedDraft(s.Name)
	w := &testDesktopWindow{minimized: true}
	var answer func(bool)
	prompts, exits := 0, 0
	life := desktopLifecycle{win: w, app: d.app, publishing: func() bool { return true },
		confirmPublishExit: func(cb func(bool)) { answer = cb; prompts++ }, finishQuit: func() { exits++ }}
	life.closeWindow(true)
	if !w.hidden || exits != 0 {
		t.Fatal("close did not hide to tray")
	}
	life.secondInstance(nil, "")
	if w.hidden || w.minimized || w.focused != 1 {
		t.Fatal("second launch did not restore window")
	}
	life.requestQuit()
	life.closeWindow(true)
	life.requestQuit()
	if w.hidden || prompts != 1 || exits != 0 {
		t.Fatal("publish prompt did not block reentry")
	}
	answer(false)
	if life.confirming || d.app.NavigationPending() {
		t.Fatal("publication cancellation left a prompt open")
	}
	life.closeWindow(false)
	answer(true)
	d.Frame()
	life.closeWindow(true)
	if w.hidden || !d.app.NavigationPending() {
		t.Fatal("hidden with save prompt open")
	}
	d.Key(0, ui.KeyEscape)
	life.requestQuit()
	answer(true)
	d.Frame()
	d.click("保存并继续")
	d.checkDraft(s.ID, "继续输入的正文")
	life.requestQuit()
	if !life.quitting || exits != 1 || prompts != 3 {
		t.Fatalf("prompts=%d exits=%d", prompts, exits)
	}
}
