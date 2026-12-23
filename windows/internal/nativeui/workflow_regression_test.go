package nativeui

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/nostrcomments"
	"windows/internal/publisher"
	"windows/internal/remoteworkspace"
	"windows/internal/store"
)

func clickControl(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

type canceledPickers struct {
	*fakeBackend
	calls int
}

func (b *canceledPickers) ImportIPNSKey(context.Context, string) (string, error) {
	b.calls++
	return "", nil
}
func (b *canceledPickers) AddPublishedFolder(context.Context, string, bool) (store.PublishedFolder, error) {
	b.calls++
	return store.PublishedFolder{}, nil
}

func TestPickerCancelPreservesForm(t *testing.T) {
	for _, kind := range []string{"key", "folder", "folders sheet"} {
		t.Run(kind, func(t *testing.T) {
			b := &canceledPickers{fakeBackend: &fakeBackend{}}
			a := New(b)
			t.Cleanup(a.Close)
			var open *bool
			var field *string
			var label, button string
			switch kind {
			case "key":
				a.openToolsModal(toolsTabKeys)
				open, field = &a.toolsModal.keyModalOpen, &a.toolsModal.importKeyName
				label, button = "tools.keys.importPlaceholder", "tools.keys.importBtn"
			case "folder":
				a.openToolsModal(toolsTabFolders)
				open, field = &a.toolsModal.folderModalOpen, &a.foldersModal.newName
				label, button = "dialog.folders.nameLabel", "common.add"
			case "folders sheet":
				a.openFoldersModal()
				open, field = &a.foldersModal.open, &a.foldersModal.newName
				label, button = "dialog.folders.nameLabel", "dialog.folders.addBtn"
			}
			*open = true
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			if kind == "key" {
				clickControl(t, tt, a.t(button))
				if b.calls != 0 || !tt.HasText(a.t("tools.keys.nameRequired")) {
					t.Fatal("empty key name opened a picker")
				}
			}
			clickControl(t, tt, a.t(label))
			tt.Type("试用")
			clickControl(t, tt, a.t(button))
			if b.calls != 1 || !*open || *field != "试用" || a.toolsModal.msg != "" {
				t.Fatalf("cancelled picker calls=%d open=%t value=%q msg=%q", b.calls, *open, *field, a.toolsModal.msg)
			}
			a.MarkPublicationJobsDirty()
			a.Refresh()
			tt.Frame()
			clickControl(t, tt, a.t(label))
			tt.Key(ui.Ctrl, ui.KeyZ)
			if *field != "" {
				t.Fatal("cancel lost undo history")
			}
		})
	}
}

func TestConfirmPermanentDeletion(t *testing.T) {
	for _, panel := range []string{"settings", "standalone"} {
		for _, kind := range []string{"site", "article"} {
			t.Run(panel+"/"+kind, func(t *testing.T) {
				b := &fakeBackend{}
				if kind == "site" {
					b.removedSites = []store.Site{{ID: "s", Name: "临时站点"}}
				} else {
					b.removedArticles = []store.Article{{ID: "a", SiteID: "s", Title: "临时文章"}}
				}
				a := New(b)
				t.Cleanup(a.Close)
				if panel == "settings" {
					a.openToolsModal(toolsTabTrash)
				} else {
					a.openRemovedSitesModal()
				}
				tt := ui.NewTester(a.View, 1360, 860)
				tt.Frame()
				purge := func() { clickControl(t, tt, a.t("dialog.removedSites.purgeBtn")) }
				count := func() int { return len(b.removedSites) + len(b.removedArticles) }
				purge()
				if count() != 1 || !tt.HasText("无法撤销") {
					t.Fatal("one click must not purge")
				}
				if kind == "site" && !tt.HasText("IPNS") {
					t.Error("missing key warning")
				}
				tt.Key(0, ui.KeyEscape)
				if count() != 1 || a.confirmation.open {
					t.Fatal("dismissal should preserve all data")
				}
				purge()
				a.MarkPublicationJobsDirty()
				a.Refresh()
				tt.Frame()
				purge()
				if count() != 0 || a.confirmation.open {
					t.Fatal("confirmation did not purge exactly the selected item")
				}
			})
		}
	}
}

func TestReadingToolsWhileSpeaking(t *testing.T) {
	now := time.Now()
	b := &fakeBackend{sites: []store.Site{{ID: "s1", Name: "朗读站", Created: now}}, articles: []store.Article{
		{ID: "a1", SiteID: "s1", Title: "甲文章", Content: "甲正文", Created: now, Modified: now},
		{ID: "a2", SiteID: "s1", Title: "乙文章", Content: "乙正文", Created: now.Add(-time.Hour), Modified: now.Add(-time.Hour)}}}
	a := New(b)
	t.Cleanup(a.Close)
	sp := &fakeSpeaker{}
	a.speaker = sp
	tt := ui.NewTester(a.View, 1280, 900)
	tt.Frame()
	clickControl(t, tt, "朗读站")
	choose := func(label, item string) {
		t.Helper()
		clickControl(t, tt, a.t(label))
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	choose("reader.side.more", "朗读")
	choose("reader.side.tabs", "乙文章")
	if a.selectedReadID != "a2" {
		t.Fatal("article switch failed")
	}
	check := func() {
		t.Helper()
		if _, ok := tt.Find("停止朗读"); !ok || a.ttsTitle != "甲文章" || !sp.speaking || !tt.HasText("甲文章") {
			t.Fatalf("speech control lost: stop=%v title=%q", ok, a.ttsTitle)
		}
	}
	check()
	tt.Key(ui.Ctrl, ui.KeyN)
	check()
	clickControl(t, tt, a.t("nav.overview"))
	check()
	clickControl(t, tt, "停止朗读")
	if sp.speaking || a.ttsTitle != "" {
		t.Fatal("stop failed on dashboard")
	}
}

func TestUnfocusedFormHistory(t *testing.T) {
	for _, kind := range []string{"X checkbox", "idea refresh", "idea validation", "template search", "template setting", "site error", "KinTalk", "publish"} {
		t.Run(kind, func(t *testing.T) {
			site := store.Site{ID: "test", Name: "测试站点"}
			b := &nostrUIBackend{fakeBackend: fakeBackend{sites: []store.Site{site}}, config: nostrcomments.Config{Enabled: true, Relay: "wss://example.org", Root: "https://example.org/"}}
			a := New(b)
			t.Cleanup(a.Close)
			var field *string
			switch kind {
			case "idea refresh", "idea validation":
				a.RegisterIdeaInbox(&testIdeaClient{})
				a.openIdeaCapture()
				a.ideaInbox.captureMode = 1
				field = &a.ideaInbox.captureURL
			default:
				a.openSiteSettings(site)
				st := &a.siteSettings
				switch kind {
				case "template search", "template setting":
					st.tab = siteSettingsTabTemplates
					a.integrations.templateValues = map[string]string{"subtitle": ""}
					field = &st.search
				case "publish":
					st.tab = siteSettingsTabPublish
					field = &st.ensName
				case "KinTalk":
					if err := a.setPluginEnabled(nostrCommentsPluginID, true); err != nil {
						t.Fatal(err)
					}
					st.tab = siteSettingsTabNostrComments
					field = &st.nostrComments.draft.Relay
				case "site error":
					field = &st.name
				case "X checkbox":
					a.integrations.xModalOpen = true
					field = &a.integrations.xAPIKey
				}
			}
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			if kind == "template setting" {
				tt.Scroll(ui.Point{X: 845, Y: 569}, 0, 2500)
				tt.Advance(time.Second)
				field = a.integrations.templateFields["subtitle"].value
			}
			focus := func() {
				t.Helper()
				input := a.textFields[field]
				if input == nil || input.control == nil {
					t.Fatalf("field missing: %s", kind)
				}
				tt.ClickAt(input.control.(*ui.TextInputElement).LayoutBounds().Center())
			}
			focus()
			original := *field
			tt.Key(ui.Ctrl, ui.KeyA)
			if kind == "site error" {
				tt.Key(0, ui.KeyBackspace)
			} else {
				tt.Type("sample")
			}
			if *field == original {
				t.Fatal("typing did not change the field")
			}
			tt.Key(0, ui.KeyTab)
			if a.textFields[field].control.Focused() {
				t.Fatal("field still focused")
			}
			switch kind {
			case "X checkbox":
				clickControl(t, tt, a.t("int.x.autoSync"))
				if !a.integrations.xAutoSync {
					t.Fatal("not toggled")
				}
			case "idea validation":
				clickControl(t, tt, a.t("idea.fetch"))
				if !tt.HasText(a.t("idea.invalidURL")) {
					t.Fatal("missing validation")
				}
			case "site error":
				clickControl(t, tt, "保存站点设置")
				if !tt.HasText("站点名称不能为空") {
					t.Fatal("missing validation")
				}
			default:
				a.MarkPublicationJobsDirty()
				a.Refresh()
				tt.Frame()
			}
			focus()
			tt.Key(ui.Ctrl, ui.KeyZ)
			if *field != original {
				t.Fatalf("lost undo, got %q, want %q", *field, original)
			}
		})
	}
}

type testRemovalFailure struct{ *fakeBackend }

func (b testRemovalFailure) RemoveSite(string) error {
	return errors.New("正在发布，无法移除")
}

func TestFailedRemovalKeepsDirtyEditor(t *testing.T) {
	site := store.Site{ID: "s", Name: "写作"}
	a := New(testRemovalFailure{&fakeBackend{sites: []store.Site{site}}})
	t.Cleanup(a.Close)
	a.startNewDraft(site.ID)
	a.editorTitle = "新内容"
	a.openSiteSettings(site)
	a.siteSettings.removeConfirm = true
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	clickControl(t, tt, "移入回收站")
	clickControl(t, tt, "放弃更改")
	if !a.isEditorDirty() || a.editorTitle != "新内容" || !tt.HasText("无法移除") {
		t.Fatal("a failed removal should keep pending edits and present an error")
	}
}

func TestServiceCardSnapshots(t *testing.T) {
	dir := os.Getenv("PLANET_SNAPSHOT_DIR")
	if dir == "" {
		t.Skip("requires snapshot output directory")
	}
	site := store.Site{ID: "s", Name: "我的站点"}
	a := New(&fakeBackend{sites: []store.Site{site}})
	t.Cleanup(a.Close)
	a.openSiteSettings(site)
	a.siteSettings.tab = siteSettingsTabServices
	a.integrations.saved = SiteIntegrations{Filebase: true, Plausible: true, Pinnable: true, FilebaseBucket: "studio", PlausibleDomain: "example.org"}
	tt := ui.NewTester(a.View, 1280, 820)
	tt.Frame()
	savePNG(t, dir, "site-services.png", tt)
	a.confirmPurgeSite(site.ID, site.Name)
	a.Refresh()
	tt.Frame()
	savePNG(t, dir, "warning.png", tt)
}

type pairingUIBackend struct {
	servicePluginTestBackend
	revoked string
}

func (b *pairingUIBackend) NewRemotePairing() (remoteworkspace.Pairing, error) {
	b.remote.PairingEnd = time.Now().Add(time.Minute)
	return remoteworkspace.Pairing{Link: "https://example.invalid/pair?test=1", ExpiresAt: b.remote.PairingEnd}, nil
}

func (b *pairingUIBackend) RevokeRemoteDevice(id string) error {
	b.revoked = id
	b.remote.Devices = nil
	return nil
}

func TestKinLinkPairCopyAndRevoke(t *testing.T) {
	b := &pairingUIBackend{}
	b.remote.Relay = "https://example.invalid"
	b.remote.Devices = []remoteworkspace.Device{{ID: "phone", Name: "测试手机", PairedAt: time.Now()}}
	a := New(b)
	defer a.Close()
	var copied string
	a.copyClipboard = func(s string) { copied = s }
	if err := a.setPluginEnabled(remoteWorkspacePluginID, true); err != nil {
		t.Fatal(err)
	}
	a.openToolsModal(toolsTabRemote)
	tt := ui.NewTester(a.View, 1360, 960)
	tt.Frame()
	clickControl(t, tt, "生成配对二维码")
	if a.toolsModal.remote.bitmap == nil {
		t.Fatal("no QR code")
	}
	tt.Scroll(ui.Point{X: 800, Y: 520}, 0, 520)
	tt.Advance(time.Second)
	clickControl(t, tt, "复制配对链接")
	if copied != "https://example.invalid/pair?test=1" {
		t.Fatal("wrong pairing link")
	}
	clickControl(t, tt, "撤销访问")
	if b.revoked != "" || !tt.HasText("该手机需要重新扫码配对") {
		t.Fatal("missing confirmation")
	}
	tt.Key(0, ui.KeyEscape)
	if b.revoked != "" || !tt.HasText("测试手机") {
		t.Fatal("escape revoked device")
	}
	clickControl(t, tt, "撤销访问")
	clickControl(t, tt, "撤销访问")
	if b.revoked != "phone" || tt.HasText("测试手机") {
		t.Fatal("device not revoked")
	}
}

func TestKeyImportAndExportActions(t *testing.T) {
	a := New(&fakeBackend{})
	defer a.Close()
	a.openToolsModal(toolsTabKeys)
	tt := ui.NewTester(a.View, 1350, 900)
	tt.Frame()
	clickControl(t, tt, "导入密钥")
	clickControl(t, tt, "导入后的密钥名称")
	tt.Type("testkey")
	clickControl(t, tt, "导入密钥")
	if !tt.HasText("k51-testkey") {
		t.Fatal("key list not refreshed")
	}
	clickControl(t, tt, "导出")
	if !tt.HasText("testkey.key") {
		t.Fatal("missing exported path")
	}
}

type deployErrorBackend struct{ fakeBackend }

func (*deployErrorBackend) DeploySite(siteID, kind string) (string, error) {
	return "", errors.New("无法部署 " + siteID + "/" + kind)
}

func TestManualDeployFailureAndPublishResults(t *testing.T) {
	b := &deployErrorBackend{}
	site := store.Site{ID: "site", Name: "部署站点"}
	b.sites = []store.Site{site}
	b.deployInfos = map[string]DeploymentSummary{"site:cloudflare": {Configured: true, Name: "test"}}
	a := New(b)
	defer a.Close()
	tt := ui.NewTester(a.View, 1440, 940)
	tt.SetSystemMenus(true)
	tt.Frame()
	menu := func(action string) {
		t.Helper()
		if err := tt.RightClick(site.Name); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(action); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	menu("站点设置…")
	clickControl(t, tt, "部署")
	clickControl(t, tt, "立即部署")
	if !tt.HasText("无法部署 site/cloudflare") {
		t.Fatal("missing deployment error")
	}
	tt.Key(0, ui.KeyEscape)
	result := publisher.Result{CID: "test-cid", Pending: true, PinnableWarning: "pin failure", TelegramWarning: "chat failure",
		Deployments: []publisher.DeploymentResult{{Target: "SSH", Error: "offline"}, {Target: "Cloudflare", URL: "https://example.invalid"}}}
	a.publicationResults = map[string]publishModalState{site.ID: {siteName: site.Name, result: result}}
	menu("查看上次发布结果")
	for _, msg := range []string{"有更新的内容待发布", "pin failure", "chat failure", "SSH 发布未完成 · offline", "Cloudflare 发布完成"} {
		if !tt.HasText(msg) {
			t.Errorf("missing result %q", msg)
		}
	}
	tt.Key(0, ui.KeyEscape)
	a.publicationResults[site.ID] = publishModalState{siteName: site.Name, err: "test failure"}
	menu("查看上次发布结果")
	if !tt.HasText("发布失败：test failure") || tt.HasText("pin failure") {
		t.Fatal("failure should replace prior receipt")
	}
}

type backupUIBackend struct {
	fakeBackend
	exported string
}

func (b *backupUIBackend) ImportPlanet(context.Context) (store.Site, error) {
	return b.CreateSite("备份站点", "")
}
func (b *backupUIBackend) ExportPlanet(_ context.Context, id string) (string, error) {
	b.exported = id
	return "backup.planet", nil
}

func TestSiteBackupCommands(t *testing.T) {
	b := &backupUIBackend{}
	a := New(b)
	defer a.Close()
	tt := ui.NewTester(a.View, 1380, 900)
	tt.SetSystemMenus(true)
	tt.Frame()
	clickControl(t, tt, "导入站点备份…")
	if len(b.sites) != 1 || a.selectedSiteID != b.sites[0].ID {
		t.Fatal("new site not selected after import")
	}
	if err := tt.RightClick("备份站点"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("导出站点备份…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if b.exported != "" || !tt.HasText("IPNS 私钥") {
		t.Fatal("unconfirmed backup")
	}
	clickControl(t, tt, "导出")
	if b.exported != b.sites[0].ID || !tt.HasText("backup.planet") {
		t.Fatal("missing backup destination")
	}
}
