package nativeui

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func TestWindowFormUnfocusedUndoAfterBackgroundRefresh(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		setup       func(*App) *string
	}{
		{"preferences", "settings.searchPlaceholder", func(a *App) *string { a.openToolsModal(toolsTabGeneral); return &a.toolsModal.search }},
		{"key", "tools.keys.importPlaceholder", func(a *App) *string {
			a.openToolsModal(toolsTabKeys)
			a.toolsModal.keyModalOpen = true
			return &a.toolsModal.importKeyName
		}},
		{"pinnable", "Pinnable Endpoint", func(a *App) *string {
			a.openSiteSettings(a.sites[0])
			a.integrations.pinnableModalOpen = true
			return &a.integrations.pinnableEndpoint
		}},
		{"aggregation", "int.agg.sourcesField", func(a *App) *string {
			a.openSiteSettings(a.sites[0])
			a.integrations.aggModalOpen = true
			return &a.integrations.aggSources
		}},
		{"IPFS", "ipfs.openResourceLabel", func(a *App) *string { a.openIPFSResourceModal(); return &a.openIPFSResInput }},
		{"search", "dialog.search.label", func(a *App) *string { a.openGlobalSearch(); return &a.searchQuery }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := New(&fakeBackend{sites: []store.Site{{ID: "one", Name: "Alpha"}}})
			t.Cleanup(a.Close)
			value := tc.setup(a)
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			label := a.t(tc.label)
			if tc.name == "pinnable" {
				label = tc.label
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Type("test")
			tt.Key(0, ui.KeyTab)
			if tt.Focused(label) || *value != "test" {
				t.Fatalf("could not switch focus after input, value %q", *value)
			}
			a.MarkPublicationJobsDirty()
			a.Refresh()
			tt.Frame()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if *value != "" {
				t.Fatalf("lost undo history, value %q", *value)
			}
		})
	}
}

type rejectingDeployment struct{ *fakeBackend }

func (b *rejectingDeployment) ConfigureDeployment(_, _, _, _, _ string, _, _ bool) error {
	return errors.New("验证部署失败")
}

func TestWindowFormDeployHistory(t *testing.T) {
	for idx, kind := range deployKinds {
		t.Run(kind, func(t *testing.T) {
			a := New(&rejectingDeployment{&fakeBackend{sites: []store.Site{{ID: "one", Name: "Alpha"}}}})
			t.Cleanup(a.Close)
			a.openSiteSettings(a.sites[0])
			m := &a.integrations
			m.deployKindIdx = idx
			m.deployModalOpen = true
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			click := func(key string) {
				t.Helper()
				if err := tt.Click(a.t(key)); err != nil {
					t.Fatal(err)
				}
			}
			click("int.deploy.nameLabel")
			tt.Type("alpha")
			click("int.deploy.serverLabel")
			tt.Type("example")
			a.MarkPublicationJobsDirty()
			a.Refresh()
			tt.Frame()
			click("int.deploy.save")
			if !tt.HasText("验证部署失败") || m.deployName != "alpha" || m.deployServer != "example" {
				t.Fatal("failed deployment did not preserve the form or report the error")
			}
			click("int.deploy.nameLabel")
			tt.Key(ui.Ctrl, ui.KeyZ)
			if m.deployName != "" || m.deployServer != "example" {
				t.Fatal("deployment validation lost field history")
			}
		})
	}
}

func TestWindowFormArticleValidationHistory(t *testing.T) {
	for _, tc := range []struct{ field, err string }{{"weightLabel", "weightIntErr"}, {"dateField", "dateFormatErr"}} {
		t.Run(tc.field, func(t *testing.T) {
			a := New(&fakeBackend{sites: []store.Site{{ID: "one", Name: "Alpha"}}})
			t.Cleanup(a.Close)
			a.openArticleSettings(store.Article{ID: "a", SiteID: "one"})
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			click := func(key string) {
				t.Helper()
				if err := tt.Click(a.t("dialog.articleSettings." + key)); err != nil {
					t.Fatal(err)
				}
			}
			click("slugLabel")
			tt.Type("notes")
			click(tc.field)
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("bad")
			click("save")
			if !tt.HasText(a.t("dialog.articleSettings."+tc.err)) || a.articleSettingsSlug != "notes" {
				t.Fatal("expected validation with slug preserved")
			}
			click("slugLabel")
			tt.Key(ui.Ctrl, ui.KeyZ)
			if a.articleSettingsSlug != "" {
				t.Fatal("validation reset the other field's history")
			}
		})
	}
}

func TestWindowFormUpdateHistory(t *testing.T) {
	for _, event := range []string{"publication", "validation"} {
		t.Run(event, func(t *testing.T) {
			a := New(&fakeBackend{})
			t.Cleanup(a.Close)
			a.openToolsModal(toolsTabGeneral)
			a.openUpdateConfig()
			tt := ui.NewTester(a.View, 1360, 860)
			tt.Frame()
			click := func(key string) {
				t.Helper()
				if err := tt.Click(a.t(key)); err != nil {
					t.Fatal(err)
				}
			}
			const feed, key = "https://updates.invalid/feed", "invalid"
			m := &a.updateSettings
			click("update.feed")
			tt.Type(feed)
			click("update.publicKey")
			tt.Type(key)
			if event == "validation" {
				click("update.save")
				if !m.configOpen || m.configErr == "" || !tt.HasText(m.configErr) {
					t.Fatal("invalid update source did not show a validation error")
				}
			} else {
				a.MarkPublicationJobsDirty()
				a.Refresh()
				tt.Frame()
			}
			if m.feedURL != feed || m.key != key {
				t.Fatalf("unexpected update form values %q, %q", m.feedURL, m.key)
			}
			click("update.feed")
			tt.Key(ui.Ctrl, ui.KeyZ)
			if m.feedURL != "" || m.key != key {
				t.Fatalf("undo in feed left feed=%q, key=%q", m.feedURL, m.key)
			}
			if !tt.Command("redo") || m.feedURL != feed {
				t.Fatal("redo did not restore the feed")
			}
		})
	}
}

func TestWindowFormAIProbeHistory(t *testing.T) {
	a := New(&fakeBackend{})
	t.Cleanup(a.Close)
	if err := a.setPluginEnabled(aiAssistantPluginID, true); err != nil {
		t.Fatal(err)
	}
	a.openToolsModal(toolsTabAI)
	a.openAIConfigSheet()
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	const address, model = "https://ai.invalid/v1", "example-model"
	urlField, ok := tt.Find("http://127.0.0.1:11434/v1")
	if !ok {
		t.Fatal("missing base URL input")
	}
	tt.ClickAt(urlField.Center())
	tt.Type(address)
	tt.Key(0, ui.KeyTab)
	tt.Type(model)
	if err := tt.Click(a.t("tools.ai.probeBtn")); err != nil {
		t.Fatal(err)
	}
	m := &a.toolsModal
	if m.aiProbeMsg == "" || !tt.HasText(m.aiProbeMsg) || m.aiBaseURL != address || m.aiModel != model {
		t.Fatalf("unexpected probe result %q, url=%q, model=%q", m.aiProbeMsg, m.aiBaseURL, m.aiModel)
	}
	tt.ClickAt(urlField.Center())
	tt.Key(ui.Ctrl, ui.KeyA)
	if !tt.Command("copy") || tt.Clipboard() != address {
		t.Fatal("probe moved the base URL field")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if m.aiBaseURL != "" || m.aiModel != model {
		t.Fatalf("undo after probe left url=%q, model=%q", m.aiBaseURL, m.aiModel)
	}
}

func TestWindowFormFolderNameHistory(t *testing.T) {
	a := New(&fakeBackend{})
	t.Cleanup(a.Close)
	a.openToolsModal(toolsTabFolders)
	a.toolsModal.folderModalOpen = true
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	label := a.t("dialog.folders.nameLabel")
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Type("春日")
	tt.Key(0, ui.KeyTab)
	if tt.Focused(label) || a.foldersModal.newName != "春日" {
		t.Fatal("could not move away from the edited folder name")
	}
	a.MarkPublicationJobsDirty()
	a.Refresh()
	tt.Frame()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.foldersModal.newName != "" {
		t.Fatalf("undo after refresh left folder name %q", a.foldersModal.newName)
	}
}
