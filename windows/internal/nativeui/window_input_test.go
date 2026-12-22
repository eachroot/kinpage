package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func TestWindowInputRefresh(t *testing.T) {
	for _, tc := range []struct {
		label string
		setup func(*App) *string
	}{
		{"editor.addTagLabel", func(a *App) *string {
			a.startNewDraft("s")
			a.editorMetaOpen = true
			return &a.newTagInput
		}},
		{"settings.searchPlaceholder", func(a *App) *string {
			a.openToolsModal(toolsTabGeneral)
			return &a.toolsModal.search
		}},
		{"editor.titleLabel", func(a *App) *string {
			a.startNewDraft("s")
			return &a.editorTitle
		}},
		{"dialog.createSite.aboutLabel", func(a *App) *string {
			a.createSiteOpen = true
			return &a.newSiteAbout
		}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}})
			t.Cleanup(a.Close)
			value := tc.setup(a)
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			label := a.t(tc.label)
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
			refresh := func() {
				t.Helper()
				a.Refresh()
				tt.Frame()
				if !tt.Focused(label) || tt.TextInputState().Client == nil {
					t.Fatal("refresh lost input focus")
				}
			}
			tt.Type("星河")
			tt.Key(ui.Shift, ui.KeyLeft)
			selection := tt.TextInputState().Client.Selection()
			if !selection.Reversed {
				t.Fatal("expected a backwards selection")
			}
			refresh()
			if got := tt.TextInputState().Client.Selection(); got != selection {
				t.Errorf("selection changed from %+v to %+v", selection, got)
			}
			if !tt.Command("undo") || *value != "" {
				t.Errorf("undo after refresh left %q", *value)
			}
			refresh()
			if !tt.Command("redo") || *value != "星河" {
				t.Errorf("redo after refresh left %q", *value)
			}

			tt.Key(0, ui.KeyEnd)
			tt.Compose("wanli", 5)
			marked, ok := tt.TextInputState().Client.MarkedRange()
			if !ok {
				t.Fatal("no marked text before refresh")
			}
			refresh()
			if got, ok := tt.TextInputState().Client.MarkedRange(); !ok || got != marked {
				t.Fatalf("marked text changed from %v to %v (active=%t)", marked, got, ok)
			}
			tt.Type("万里")
			if *value != "星河万里" {
				t.Fatalf("committed text = %q", *value)
			}
		})
	}
}

func TestWindowInputHistoryAfterRefocus(t *testing.T) {
	a := New(&fakeBackend{})
	t.Cleanup(a.Close)
	a.createSiteOpen = true
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	focus := func(key string) {
		t.Helper()
		if err := tt.Focus(a.t(key)); err != nil {
			t.Fatal(err)
		}
	}
	focus("dialog.createSite.nameLabel")
	tt.Type("星河")
	focus("dialog.createSite.aboutLabel")
	tt.Type("山野")
	a.Refresh()
	tt.Frame()
	focus("dialog.createSite.nameLabel")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.newSiteName != "" || a.newSiteAbout != "山野" {
		t.Fatalf("undo in name field left name=%q, about=%q", a.newSiteName, a.newSiteAbout)
	}
}

func TestWindowQuickPostTitleAfterRefocus(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}})
	t.Cleanup(a.Close)
	a.openQuickPost()
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	title, body := a.t("dialog.quickPost.titleLabel"), a.t("dialog.quickPost.contentLabel")
	if err := tt.Focus(title); err != nil {
		t.Fatal(err)
	}
	tt.Type("日记")
	if err := tt.Focus(body); err != nil {
		t.Fatal(err)
	}
	tt.Type("第一天")
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	tt.Resize(1400, 880)
	tt.Frame()
	if err := tt.Focus(title); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.quickPostTitle != "" || a.quickPostContent != "第一天" {
		t.Fatalf("undo in title left title=%q, body=%q", a.quickPostTitle, a.quickPostContent)
	}
	a.quickPostTitle = "替换的标题"
	a.Refresh()
	tt.Frame()
	if err := tt.Focus(title); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Command("copy")
	if got := tt.Clipboard(); got != a.quickPostTitle {
		t.Fatalf("programmatic change not rendered: %q", got)
	}
}

func TestWindowMenuActionAfterRefresh(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	if err := tt.RightClick("主站"); err != nil {
		t.Fatal(err)
	}
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	if err := tt.ChooseMenuItem("站点设置…"); err != nil {
		t.Fatal(err)
	}
	if !a.siteSettings.open || a.siteSettings.siteID != "s" {
		t.Fatal("menu lost target")
	}
}

func TestWindowMetadataAppliesDeferredChange(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.startNewDraft("s")
	a.editorMetaOpen = true
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	label := a.t("editor.addTagLabel")
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Type("晴天")
	tt.SetDark(true)
	tt.Resize(1380, 840)
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.newTagInput != "" {
		t.Fatalf("lost undo in popover %q", a.newTagInput)
	}
	tt.Type("山野")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(a.editorTags) != 1 || a.newTagInput != "" || !tt.HasText("山野 ×") {
		t.Fatalf("lost tag submit: %v", a.editorTags)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.editorMetaOpen || !a.pal.dark {
		t.Fatalf("metadata left the window stale: open=%v, dark=%v", a.editorMetaOpen, a.pal.dark)
	}
}

func TestWindowTemplateFieldHistory(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.openIntegrationsModal(a.sites[0])
	a.integrations.templateValues = map[string]string{"accentColor": "", "headerLinkColor": "blue"}
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	label := a.templateSettingDisplayLabel("accentColor")
	for i := 0; i < 90 && !tt.Focused(label); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused(label) {
		t.Fatal("template field unreachable")
	}
	tt.Type("red")
	if got := a.integrations.templateValues["accentColor"]; got != "red" {
		t.Fatalf("template edit not applied %q", got)
	}
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	if !tt.Focused(label) {
		t.Fatal("lost template field focus")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if got := a.integrations.templateValues; got["accentColor"] != "" || got["headerLinkColor"] != "blue" {
		t.Fatalf("undo lost or changed a neighboring setting %v", got)
	}
}

func TestWindowSiteSettingsRefocus(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.openSiteSettings(a.sites[0])
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	label := a.t("siteSettings.nameField")
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Type("日报")
	if err := tt.Focus(a.t("siteSettings.aboutLabel")); err != nil {
		t.Fatal(err)
	}
	tt.Type("山野")
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.siteSettings.name != "主站" || a.siteSettings.about != "山野" {
		t.Fatalf("site settings undo left name=%q about=%q", a.siteSettings.name, a.siteSettings.about)
	}
}

func TestWindowMetadataFocusRelease(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.startNewDraft("s")
	a.editorMetaOpen = true
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	if err := tt.Focus(a.t("editor.addTagLabel")); err != nil {
		t.Fatal(err)
	}
	tt.Type("星河")
	tt.SetDark(true)
	a.Refresh()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.editorMetaOpen || !a.pal.dark {
		t.Fatalf("closing popover left the window stale: open=%v, dark=%v", a.editorMetaOpen, a.pal.dark)
	}
	a.openQuickPost()
	a.Refresh()
	tt.Frame()
	if err := tt.Focus(a.t("dialog.quickPost.contentLabel")); err != nil {
		t.Fatal(err)
	}
	tt.Compose("ping", 4)
	a.Refresh()
	tt.Frame()
	tt.Compose("", 0)
	tt.Frame()
	a.quickPostOpen = false
	a.Refresh()
	tt.Frame()
	if tt.HasText(a.t("dialog.quickPost.contentLabel")) || a.composing.Peek() != nil {
		t.Fatal("cancelled input kept the form mounted")
	}
}

func TestWindowDraftTitleAfterRefocus(t *testing.T) {
	backend := &fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}}
	a := New(backend)
	t.Cleanup(a.Close)
	a.startNewDraft("s")
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	label := a.t("editor.titleLabel")
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Type("日记")
	if err := tt.Focus(a.t("editor.label")); err != nil {
		t.Fatal(err)
	}
	tt.Type("天气晴朗")
	job := store.PublishJob{Task: store.PublishTask{TaskID: "posting", SiteID: "s", SiteName: "主站", Status: store.PublishVerifying}}
	backend.publishJobs = []store.PublishJob{job}
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	if _, ok := tt.Find(a.tf("publish.pill.tooltip", "主站", a.publishJobLabel(job))); !ok {
		t.Fatal("editor did not update publication status")
	}
	tt.Resize(1400, 880)
	tt.Frame()
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.editorTitle != "" || a.editorBuffer.String() != "天气晴朗" {
		t.Fatalf("title=%q body=%q", a.editorTitle, a.editorBuffer.String())
	}
}

func TestWindowDismissPopoverWhileComposing(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.startNewDraft("s")
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	if err := tt.Click(a.t("editor.metaLabel")); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus(a.t("editor.addTagLabel")); err != nil {
		t.Fatal(err)
	}
	tt.Compose("ping", 4)
	a.Refresh()
	tt.Frame()
	tt.ClickAt(ui.Point{X: 1000, Y: 715})
	tt.Frame()
	a.openQuickPost()
	a.Refresh()
	tt.Frame()
	if _, ok := tt.Find(a.t("dialog.quickPost.contentLabel")); !ok || a.composing.Peek() != nil {
		t.Fatal("cannot open quick post after clicking outside while composing")
	}
}

func TestWindowReflectsMetadataOpen(t *testing.T) {
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
	t.Cleanup(a.Close)
	a.startNewDraft("s")
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	a.editorMetaOpen = true
	a.Refresh()
	tt.Frame()
	if _, ok := tt.Find(a.t("editor.addTagLabel")); !ok {
		t.Fatal("did not reflect metadata opening")
	}
}
