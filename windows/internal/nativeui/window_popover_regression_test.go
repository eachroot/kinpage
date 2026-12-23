package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func TestEditorRailPopovers(t *testing.T) {
	const title, body = "草稿标题", "正文内容"
	for _, tc := range []struct {
		name, trigger, panel string
		save                 bool
	}{
		{"ipfsTitleUndo", "ipfs.node", "ipfs.statusTitle", false},
		{"settingsTitleUndo", "nav.settings", "menu.moreSettings", false},
		{"ipfsSave", "ipfs.node", "ipfs.statusTitle", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}}
			app := New(backend)
			t.Cleanup(app.Close)
			app.startNewDraft("s")
			tt := ui.NewTester(app.View, 1350, 820)
			focus := func(key string) {
				t.Helper()
				if err := tt.Focus(app.t(key)); err != nil {
					t.Fatal(err)
				}
			}
			focus("editor.titleLabel")
			tt.Type(title)
			focus("editor.label")
			tt.Type(body)
			if err := tt.Click(app.t(tc.trigger)); err != nil {
				t.Fatal(err)
			}
			if !tt.HasExactText(app.t(tc.panel)) {
				t.Fatal("rail popover did not open")
			}
			if tc.save {
				tt.Key(ui.Ctrl, ui.KeyS)
				if len(backend.drafts) != 1 || backend.drafts[0].Title != title || backend.drafts[0].Content != body {
					t.Fatal("Ctrl+S did not save the draft while the IPFS popover was open")
				}
				return
			}
			app.MarkPublicationJobsDirty()
			app.Refresh()
			tt.Frame()
			if !tt.HasExactText(app.t(tc.panel)) {
				t.Fatal("refresh closed the rail popover")
			}
			tt.Key(0, ui.KeyEscape)
			if tt.HasExactText(app.t(tc.panel)) {
				t.Fatal("Escape did not close the rail popover")
			}
			focus("editor.titleLabel")
			if app.editorTitle != title {
				t.Fatal("title changed before undo")
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if app.editorTitle != "" || app.editorBuffer.String() != body {
				t.Fatalf("undo must only clear the title, got title=%q body=%q", app.editorTitle, app.editorBuffer.String())
			}
		})
	}
}
