package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func (d *desktopFlow) storedSite(id string) store.Site {
	d.t.Helper()
	sites, err := (&Library{}).Sites()
	if err != nil {
		d.t.Fatal(err)
	}
	for _, s := range sites {
		if s.ID == id {
			return s
		}
	}
	d.t.Fatalf("missing site %s", id)
	return store.Site{}
}

func (d *desktopFlow) scrollSettings(y float32) {
	d.Scroll(ui.Point{X: 845, Y: 569}, 0, y)
	d.Advance(time.Second)
}

func TestDesktopENSBadgeReflectsSavedDomain(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("域名设置")
	d.mount()
	d.siteMenu(s.Name, "站点设置…")
	d.click("发布行为")
	prev := ""
	for _, name := range []string{"one.eth", "two.eth", ""} {
		if name == "" {
			d.click("清除绑定")
		} else {
			d.replaceText("ENS 名称", name)
		}
		if field, ok := d.AccessByRole(ui.RoleTextField, "ENS 名称"); !ok || field.Value != name {
			t.Fatalf("ENS input before save = %q, want %q", field.Value, name)
		}
		d.click("保存站点设置")
		if got := d.storedSite(s.ID).Domain; got != name {
			t.Fatalf("saved %q instead of %q", got, name)
		}
		if prev != "" && d.HasExactText(prev) {
			t.Errorf("old ENS badge %q still visible", prev)
		}
		if name != "" && !d.HasExactText(name) {
			t.Errorf("missing new ENS badge %q", name)
		}
		prev = name
	}
}

func TestDesktopSiteProfileAndPodcast(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("站点初稿")
	d.mount()
	d.siteMenu(s.Name, "站点设置…")
	d.click("Ink Bottle")
	if d.storedSite(s.ID).AvatarPNG == "" {
		t.Fatal("preset avatar was not saved")
	}
	d.click("移除头像")
	if d.storedSite(s.ID).AvatarPNG != "" {
		t.Fatal("preset avatar was not removed")
	}
	d.replaceText("站点名称", "山间日记")
	d.replaceText("站点简介", "记录每一天")
	d.scrollSettings(1050)
	d.replaceText("站点路径别名", "mountain-notes")
	d.replaceText("作者名", "山岚")
	d.click("保存站点设置")
	got := d.storedSite(s.ID)
	if got.Name != "山间日记" || got.About != "记录每一天" || got.Slug != "mountain-notes" || got.AuthorName != "山岚" {
		t.Fatalf("wrong profile: %q %q %q %q", got.Name, got.About, got.Slug, got.AuthorName)
	}
	d.click("自定义代码")
	d.click("启用 <head> 自定义代码")
	d.click("展开编辑")
	const head = "<meta name=\"author\" content=\"mountain\">"
	d.typeIn("Head 代码", head)
	d.click("保存站点设置")
	got = d.storedSite(s.ID)
	if !got.CustomCodeHeadEnabled || got.CustomCodeHead != head {
		t.Fatal("custom code was not persisted")
	}
	d.click("播客")
	d.replaceText("播客语言", "zh-cn")
	d.replaceText("播客分类", "Technology, News")
	d.click("包含成人/敏感内容 (Explicit)")
	d.click("保存站点设置")
	d.click("关闭")
	got = d.storedSite(s.ID)
	if got.PodcastLanguage != "zh-cn" || !slices.Equal(got.PodcastCategories, []string{"News", "Technology"}) || !got.PodcastExplicit || got.CustomCodeHead != head {
		t.Fatalf("podcast language=%q cats=%v explicit=%v head=%q", got.PodcastLanguage, got.PodcastCategories, got.PodcastExplicit, got.CustomCodeHead)
	}
	d.siteMenu(got.Name, "站点设置…")
	d.click("自定义代码")
	d.click("展开编辑")
	d.click("Head 代码")
	d.Key(ui.Ctrl, ui.KeyEnd)
	d.Type("<!-- note -->")
	d.click("保存站点设置")
	if d.storedSite(s.ID).CustomCodeHead != head+"<!-- note -->" {
		t.Fatal("reopened head code lost content")
	}
}

func TestDesktopTemplateSettings(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("模板站")
	d.mount()
	d.siteMenu(s.Name, "站点设置…")
	d.click("模板")
	d.click("应用 Sepia")
	if got := d.storedSite(s.ID); got.TemplateName != "Sepia" || got.TemplateID == "" {
		t.Fatal("wrong template after apply", got.TemplateName)
	}
	d.scrollSettings(900)
	d.replaceText("背景色", "invalid")
	d.scrollSettings(2000)
	d.click("保存模板设置")
	if !d.HasText("模板颜色必须使用六位十六进制格式") {
		t.Fatal("missing color validation")
	}
	if v, err := (&Library{}).TemplateSettings(s.ID); err != nil || v["backgroundColor"] == "invalid" {
		t.Fatal("bad color accepted", err)
	}
	d.scrollSettings(-750)
	d.replaceText("背景色", "#654321")
	d.scrollSettings(2000)
	d.click("保存模板设置")
	d.click("关闭")
	if v, err := (&Library{}).TemplateSettings(s.ID); err != nil || v["backgroundColor"] != "#654321" {
		t.Fatal("template settings missing", err)
	}
	d.siteMenu(s.Name, "站点设置…")
	d.click("模板")
	d.click("应用 Plain")
	if got := d.storedSite(s.ID); got.TemplateName != "Plain" || d.HasText("保存模板设置") {
		t.Fatal("previous template still active", got.TemplateName)
	}
}

func TestDesktopTelegramAndAggregation(t *testing.T) {
	d := newDesktopFlow(t)
	api := &appTelegramAPI{}
	d.lib.telegramAPI = api
	s := d.site("扩展站")
	d.mount()
	d.siteMenu(s.Name, "站点设置…")
	d.click("Telegram")
	d.click("添加")
	d.replaceText("频道 / Chat ID", "@example")
	d.replaceText("Bot Token", appTelegramToken)
	d.click("保存 Telegram 设置")
	check := func(configured, paused bool) {
		t.Helper()
		info, err := (&Library{}).TelegramSummary(s.ID)
		if err != nil || info.Configured != configured || info.Paused != paused || configured && info.ChatID != "-100123456789" {
			t.Fatalf("Telegram configured=%v paused=%v err=%v", info.Configured, info.Paused, err)
		}
	}
	check(true, false)
	if api.resolves != 1 || api.sends != 0 {
		t.Fatal("unexpected Telegram requests")
	}
	d.click("编辑")
	d.replaceText("频道 / Chat ID", "@changed")
	d.replaceText("Bot Token", "canceled-token")
	d.Key(0, ui.KeyEscape)
	if d.HasText("@changed") || !d.HasExactText("-100123456789") {
		t.Error("canceled chat appears on card")
	}
	d.click("编辑")
	d.click("保存 Telegram 设置")
	check(true, false)
	if api.resolves != 2 {
		t.Fatal("did not reuse the saved token after cancel")
	}
	d.click("停用同步")
	check(true, true)
	d.click("关闭")
	d.siteMenu(s.Name, "站点设置…")
	d.click("Telegram")
	d.click("启用同步")
	check(true, false)
	d.click("移除配置")
	check(false, false)
	d.click("聚合")
	d.click("添加")
	sources := []string{"https://one.example/feed", "https://two.example/feed"}
	d.replaceText("聚合源列表", sources[0]+"\n"+sources[1])
	d.click("保存聚合源")
	if got := d.storedSite(s.ID); !slices.Equal(got.Aggregation, sources) {
		t.Fatalf("wrong sources %v", got.Aggregation)
	}
	d.click("关闭")
	d.siteMenu(s.Name, "站点设置…")
	d.click("聚合")
	if !d.HasText("已配置 2 个聚合源") {
		t.Fatal("missing reopened aggregation summary")
	}
}

func TestDesktopRecoverUnreadableIntegrations(t *testing.T) {
	for _, tc := range []struct{ kind, tab, button string }{
		{"filebase", "服务", "停用 Filebase"}, {"pinnable", "服务", "停用 Pinnable"}, {"x", "X 同步", "停用 X 同步"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			d := newDesktopFlow(t)
			s := d.site("受损配置")
			dir := filepath.Join(d.lib.store.Directory(), "integrations", tc.kind)
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, s.ID+".dat")
			if err := os.WriteFile(path, []byte("invalid-test-configuration"), 0600); err != nil {
				t.Fatal(err)
			}
			d.mount()
			d.siteMenu(s.Name, "站点设置…")
			d.click(tc.tab)
			if !d.HasText("无法读取") || !d.lib.SiteIntegrations(s.ID).ReadErrors[tc.kind] {
				t.Fatal("unreadable settings treated as unconfigured")
			}
			if tc.kind == "pinnable" {
				d.scrollSettings(1300)
			}
			d.click(tc.button)
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("broken config remains", err)
			}
			if d.HasText("无法读取") || (&Library{}).SiteIntegrations(s.ID).ReadErrors[tc.kind] {
				t.Fatal("disable did not clear error")
			}
			d.click("关闭")
			d.siteMenu(s.Name, "站点设置…")
			d.click(tc.tab)
			if d.HasText("无法读取") || d.HasExactText(tc.button) {
				t.Fatal("broken service reappeared after reopening")
			}
		})
	}
}

func TestDesktopCancelSiteIntegration(t *testing.T) {
	for _, tab := range []string{"聚合", "Web3"} {
		for _, cancel := range []string{"取消", "Escape"} {
			t.Run(tab+"/"+cancel, func(t *testing.T) {
				d := newDesktopFlow(t)
				s := d.site("设置取消")
				d.mount()
				d.siteMenu(s.Name, "站点设置…")
				d.click(tab)
				dismiss := func() {
					if cancel == "Escape" {
						d.Key(0, ui.KeyEscape)
					} else {
						d.click("取消")
					}
					d.app.Refresh()
					d.Frame()
				}
				if tab == "聚合" {
					d.click("添加")
					d.replaceText("聚合源列表", "https://unsaved.invalid/feed")
				} else {
					d.click("配置")
					d.click("接受以太坊捐赠")
				}
				dismiss()
				if got := d.storedSite(s.ID); len(got.Aggregation) != 0 || got.AcceptsDonation {
					t.Fatal("canceled settings were persisted")
				}
				if tab == "聚合" {
					if !d.HasText("尚未添加用于聚合的订阅源") || d.HasText("立即抓取并同步") {
						t.Fatal("unsaved aggregation was offered for sync")
					}
					d.click("添加")
					d.click("保存聚合源")
				} else {
					if !d.HasText("尚未配置以太坊捐赠") {
						t.Fatal("canceled donation was shown as enabled")
					}
					d.click("配置")
					d.click("保存 Web3 设置")
				}
				if got := d.storedSite(s.ID); len(got.Aggregation) != 0 || got.AcceptsDonation {
					t.Fatal("reopened form reused canceled input")
				}
			})
		}
	}
}

func TestDesktopSiteIntegrationCancelAfterExternalChange(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("跨入口设置")
	d.mount()
	d.siteMenu(s.Name, "站点设置…")
	d.click("聚合")
	d.click("添加")
	d.replaceText("聚合源列表", "https://one.invalid/rss\n  https://one.invalid/rss")
	d.click("保存聚合源")
	if !d.HasText("已配置 1 个聚合源") {
		t.Fatal("summary did not use the deduplicated sources")
	}
	d.click("编辑")
	d.replaceText("聚合源列表", "https://discard.invalid/rss")
	const updated = "https://other.invalid/rss"
	if _, err := d.lib.UpdateSiteAggregation(s.ID, updated); err != nil {
		t.Fatal(err)
	}
	d.app.Reload()
	d.app.Refresh()
	d.Frame()
	d.Key(0, ui.KeyEscape)
	if !d.HasExactText(updated) || d.HasText("discard.invalid") {
		t.Fatal("cancel did not restore latest aggregation")
	}
	d.click("编辑")
	d.click("保存聚合源")
	if got := d.storedSite(s.ID); !slices.Equal(got.Aggregation, []string{updated}) {
		t.Fatal("reopened form overwrote latest sources", got.Aggregation)
	}

	d.click("Web3")
	d.click("配置")
	d.click("接受以太坊捐赠")
	if _, err := d.lib.UpdateSiteWeb3(s.ID, `{"acceptsDonation":true,"acceptsDonationETHAddress":"latest.eth","juiceboxEnabled":true,"juiceboxProjectID":42}`); err != nil {
		t.Fatal(err)
	}
	d.app.Reload()
	d.app.Refresh()
	d.Frame()
	d.click("取消")
	if !d.HasText("已开启以太坊捐赠 · latest.eth") || !d.HasText("Juicebox 项目 #42") {
		t.Fatal("canceled form hid newer Web3 settings")
	}
	d.click("编辑")
	d.click("保存 Web3 设置")
	if got := d.storedSite(s.ID); !got.AcceptsDonation || got.AcceptsDonationETHAddress != "latest.eth" || !got.JuiceboxEnabled || got.JuiceboxProjectID != 42 {
		t.Fatal("reopened form overwrote latest Web3 settings")
	}
}
