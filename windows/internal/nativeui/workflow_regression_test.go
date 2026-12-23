package nativeui

import (
	"context"
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func clickControl(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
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
