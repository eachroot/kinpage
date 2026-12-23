package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func TestDeferredLibraryReplacesLoadingWithoutUserInput(t *testing.T) {
	app := NewDeferred(&fakeBackend{sites: []store.Site{{ID: "s1", Name: "验证站点"}}})
	t.Cleanup(app.Close)
	var window *ui.Context
	tt := ui.NewTester(func() { window = ui.Current(); app.View() }, 1280, 820)
	if !tt.HasText(app.t("workspace.loading")) {
		t.Fatal("loading view missing")
	}
	app.SetBackgroundContext(t.Context(), func() { window.Post(app.Refresh) })
	loaded := make(chan struct{})
	load := app.InitialLoad(t.Context(), window.Post)
	go func() {
		defer close(loaded)
		load()
	}()
	select {
	case <-loaded:
	case <-time.After(5 * time.Second):
		t.Fatal("library load timed out")
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText(app.t("workspace.loading")) || !tt.HasText("验证站点") {
		t.Fatal("library did not replace the loading view")
	}
}

func TestEditorDetachmentClearsRevisionWithoutLosingChanges(t *testing.T) {
	for _, action := range []string{"reload", "save"} {
		t.Run(action, func(t *testing.T) {
			base := time.Now()
			draft := store.Draft{ID: "d", SiteID: "s", ArticleID: "a", BaseModified: &base, Title: "修订", Content: "原稿"}
			backend := &fakeBackend{sites: []store.Site{{ID: "s"}}, drafts: []store.Draft{draft}}
			app := New(backend)
			t.Cleanup(app.Close)
			app.openDraft(draft)
			tt := ui.NewTester(app.View, 1280, 820)
			if err := tt.Focus(app.t("editor.label")); err != nil {
				t.Fatal(err)
			}
			tt.Type("续写")
			edited := app.editorBuffer.String()
			if edited == draft.Content || !app.editBaseModified.Equal(base) {
				t.Fatal("expected a pending edit to the original revision")
			}
			backend.drafts[0].ArticleID, backend.drafts[0].BaseModified = "", nil
			if action == "reload" {
				app.Reload()
				tt.Frame()
			} else {
				tt.Key(ui.Ctrl, ui.KeyS)
			}
			if app.activeArticleID != "" || !app.editBaseModified.IsZero() {
				t.Fatalf("detached draft kept article %q or revision %v", app.activeArticleID, app.editBaseModified)
			}
			if app.activeDraftID != draft.ID || app.editorBuffer.String() != edited || app.isEditorDirty() != (action == "reload") {
				t.Fatal("detachment changed the edit or its save state")
			}
		})
	}
}

func TestEditorPreviewAndFocusSurviveRefreshAndSave(t *testing.T) {
	backend := &fakeBackend{sites: []store.Site{{ID: "s1", Name: "验证站点"}}}
	app := New(backend)
	t.Cleanup(app.Close)
	app.startNewDraft("s1")
	app.editorPaneMode = editorPaneSplit
	tt := ui.NewTester(app.View, 1350, 820)
	focus := func(label string) {
		t.Helper()
		if err := tt.Focus(label); err != nil {
			t.Fatal(err)
		}
	}
	focus(app.t("editor.titleLabel"))
	tt.Type("草稿")
	if !tt.HasText(app.t("toolbar.unsaved")) {
		t.Fatal("title edit did not change save state")
	}
	focus(app.t("editor.label"))
	tt.Compose("linye", 5)
	tt.Type("邻页")
	if !tt.HasExactText("邻页") || !tt.Command("undo") || tt.HasExactText("邻页") || !tt.Command("redo") || !tt.HasExactText("邻页") {
		t.Fatal("split preview did not follow edit, undo and redo")
	}
	tt.Compose("zhong", 5)
	composing := app.editorBuffer.String()
	app.MarkPublicationJobsDirty()
	app.Refresh()
	tt.Frame()
	if !tt.Focused(app.t("editor.label")) || app.editorBuffer.String() != composing {
		t.Fatalf("refresh interrupted composition: %q -> %q, focused=%t", composing, app.editorBuffer.String(), tt.Focused(app.t("editor.label")))
	}
	tt.Type("中")
	tt.Key(ui.Ctrl, ui.KeyS)
	if len(backend.drafts) != 1 || backend.drafts[0].Content != "邻页中" || backend.drafts[0].Title != "草稿" || tt.HasText(app.t("toolbar.unsaved")) {
		t.Fatalf("draft not saved correctly: %q, %q", app.editorTitle, app.editorBuffer.String())
	}
	tt.Type("文")
	if app.editorBuffer.String() != "邻页中文" || !tt.HasText(app.t("toolbar.unsaved")) {
		t.Fatalf("could not keep writing after save: %q", app.editorBuffer.String())
	}
}

func TestSiteListSearchFollowsTypingAndClearing(t *testing.T) {
	app := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}, articles: []store.Article{
		{SiteID: "s", ID: "a", Title: "星河回声"}, {SiteID: "s", ID: "b", Title: "初夏来信"},
	}})
	t.Cleanup(app.Close)
	app.selectSite("s")
	tt := ui.NewTester(app.View, 1350, 820)
	tt.SetLocale("zh-CN")
	tt.Key(ui.Ctrl, ui.KeyF)
	tt.Type("星")
	tt.Type("河")
	if app.postSearchQuery != "星河" || tt.HasText("初夏来信") || !tt.HasText("星河回声") {
		t.Fatalf("filter not reflected in article list: %q", app.postSearchQuery)
	}
	if err := tt.Click("清除"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("初夏来信") {
		t.Fatal("clearing the filter did not restore the article list")
	}
	tt.Type("夏")
	if app.postSearchQuery != "夏" {
		t.Fatal("clearing the filter lost input focus")
	}
	tt.Key(0, ui.KeyEscape)
	if app.listSearchOpen || app.postSearchQuery != "" {
		t.Fatal("Escape did not clear list search")
	}
}

func TestListSearchKeyboardFocus(t *testing.T) {
	for _, mode := range []viewMode{viewSite, viewToday} {
		a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "主站"}}})
		t.Cleanup(a.Close)
		if mode == viewSite {
			a.startNewDraft("s")
		} else {
			a.openSubscriptionView(mode, "")
		}
		tt := ui.NewTester(a.View, 1350, 820)
		if mode == viewSite {
			if err := tt.Focus(a.t("editor.titleLabel")); err != nil {
				t.Fatal(err)
			}
			tt.Type("原标题")
		}
		tt.Key(ui.Ctrl, ui.KeyF)
		tt.Type("关键词")
		if mode == viewSite && (a.editorTitle != "原标题" || a.postSearchQuery != "关键词") {
			t.Errorf("title=%q filter=%q", a.editorTitle, a.postSearchQuery)
		}
		if mode == viewToday && a.subSearchQuery != "关键词" {
			t.Errorf("subscription query=%q", a.subSearchQuery)
		}
	}
}

func TestFieldsKeepFocusAndCaretDuringBackgroundRefresh(t *testing.T) {
	for _, tc := range []struct {
		label string
		setup func(*App) *string
	}{
		{"list.searchSitePlaceholder", func(a *App) *string {
			a.selectSite("s")
			a.listSearchOpen = true
			return &a.postSearchQuery
		}},
		{"dialog.quickPost.contentLabel", func(a *App) *string {
			a.openQuickPost()
			return &a.quickPostContent
		}},
		{"editor.titleLabel", func(a *App) *string {
			a.startNewDraft("s")
			return &a.editorTitle
		}},
		{"editor.addTagLabel", func(a *App) *string {
			a.startNewDraft("s")
			a.editorMetaOpen = true
			return &a.newTagInput
		}},
		{"settings.searchPlaceholder", func(a *App) *string {
			a.openToolsModal(toolsTabGeneral)
			return &a.toolsModal.search
		}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			app := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "验证站点"}}})
			t.Cleanup(app.Close)
			value := tc.setup(app)
			tt := ui.NewTester(app.View, 1350, 820)
			tt.SetLocale("zh-CN")
			label := app.t(tc.label)
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
			tt.Type("星声")
			tt.Key(0, ui.KeyLeft)
			app.MarkPublicationJobsDirty()
			app.Refresh()
			tt.Frame()
			if !tt.Focused(label) {
				t.Errorf("background refresh lost focus on %q", label)
			}
			tt.Type("河")
			if *value != "星河声" {
				t.Errorf("input after background refresh = %q", *value)
			}
		})
	}
}
