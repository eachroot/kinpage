package nativeui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/nostrcomments"
	"windows/internal/services"
	"windows/internal/store"
)

func selectFormInput(t *testing.T, a *App, tt *ui.Tester, f *string) int {
	t.Helper()
	w := a.textFields[f]
	if w == nil || w.control == nil {
		t.Fatal("no input")
	}
	tt.ClickAt(w.control.(*ui.TextInputElement).LayoutBounds().Center())
	tt.Key(ui.Ctrl, ui.KeyA)
	if !w.control.Focused() {
		t.Fatal("no focus")
	}
	i, j := w.control.TextSelection()
	return max(i, j) - min(i, j)
}

type commentFeedbackBackend struct {
	nostrUIBackend
	saveErr, syncErr error
	reviewed         []string
	records          []nostrcomments.Record
}

func (b *commentFeedbackBackend) ConfigureNostrComments(site string, c nostrcomments.Config) (store.Site, error) {
	if b.saveErr != nil {
		return store.Site{}, b.saveErr
	}
	return b.nostrUIBackend.ConfigureNostrComments(site, c)
}

func (b *commentFeedbackBackend) SyncNostrComments(ctx context.Context, site string) ([]nostrcomments.Record, error) {
	return b.records, b.syncErr
}

func (b *commentFeedbackBackend) ReviewNostrComment(site, id string, dec nostrcomments.Decision) ([]nostrcomments.Record, error) {
	b.reviewed = append(b.reviewed, id)
	for i := range b.records {
		if b.records[i].Event.ID == id {
			b.records[i].Decision = dec
		}
	}
	return b.records, nil
}

func TestCommentFeedbackAndReviewTargets(t *testing.T) {
	for _, op := range []string{"saveError", "syncError", "syncAndReview", "saveSuccess"} {
		t.Run(op, func(t *testing.T) {
			b := &commentFeedbackBackend{}
			b.sites = []store.Site{{ID: "s1", Name: "name"}}
			b.config = nostrcomments.Config{Enabled: true, Relay: "wss://example.invalid", Root: "https://example.invalid/"}
			b.records = []nostrcomments.Record{{Event: nostrcomments.Event{ID: "A", Content: "First comment", CreatedAt: 100}}, {Event: nostrcomments.Event{ID: "B", Content: "Last comment", CreatedAt: 99}}}
			if op == "saveError" {
				b.saveErr = errors.New("test-error-save")
			}
			if op == "syncError" {
				b.syncErr = errors.New("test-error-sync")
			}
			a := New(b)
			defer a.Close()
			if err := a.setPluginEnabled(nostrCommentsPluginID, true); err != nil {
				t.Fatal(err)
			}
			a.openSiteSettings(b.sites[0])
			a.siteSettings.tab = siteSettingsTabNostrComments
			tt := ui.NewTester(a.View, 1440, 900)
			tt.Frame()
			st := &a.siteSettings.nostrComments
			if strings.HasPrefix(op, "save") {
				clickControl(t, tt, a.t("nostr.save"))
			} else {
				clickControl(t, tt, a.t("nostr.sync"))
				for stop := time.Now().Add(2 * time.Second); st.sync != nil && time.Now().Before(stop); {
					a.Refresh()
					tt.Frame()
					time.Sleep(time.Millisecond)
				}
			}
			a.Refresh()
			tt.Frame()
			msg := a.t("nostr.republish")
			switch op {
			case "saveError":
				msg = b.saveErr.Error()
			case "syncError":
				msg = b.syncErr.Error()
			case "syncAndReview":
				msg = a.tf("nostr.synced", 2)
				if !tt.HasText("First comment") || !tt.HasText("Last comment") {
					t.Fatal("missing inbox records")
				}
			}

			if msg == "" || !tt.HasText(msg) {
				t.Error("feedback missing")
			}
			if op == "syncAndReview" {
				tt.Scroll(ui.Point{X: 845, Y: 560}, 0, 1450)
				tt.Advance(time.Second)
				var actions []ui.Rect
				for _, control := range tt.AccessAll() {
					if control.Role == ui.RoleButton && control.Name == a.t("nostr.archive") {
						actions = append(actions, control.Bounds)
					}
				}
				if len(actions) != 2 {
					t.Fatalf("archive actions = %d, want 2", len(actions))
				}
				tt.ClickAt(actions[1].Center())
				if len(b.reviewed) != 1 || b.reviewed[0] != "B" {
					t.Fatal("second row did not moderate B", b.reviewed)
				}
				clickControl(t, tt, a.t("nostr.restore"))
				clickControl(t, tt, a.t("nostr.hide"))
				clickControl(t, tt, a.t("nostr.archive"))
				if !tt.HasText(a.t("nostr.republish")) {
					t.Error("moderation feedback missing")
				}
				if strings.Join(b.reviewed, ",") != "B,B,A,A" {
					t.Error("wrong review targets", b.reviewed)
				}
			}
		})
	}
}

type configuredServicesBackend struct{ fakeBackend }

func (b *configuredServicesBackend) TelegramSummary(string) (TelegramSummary, error) {
	return TelegramSummary{ChatID: "old-channel", Configured: true}, nil
}

func (b *configuredServicesBackend) KinPinConfig(string) (services.KinPinConfigInfo, error) {
	return services.KinPinConfigInfo{Server: "https://example.invalid", Slug: "old-slug", Configured: true}, nil
}

func TestCancelServiceEditsRestoresSavedFields(t *testing.T) {
	for _, service := range []string{"Telegram", "KinPin"} {
		for _, via := range []string{"button", "escape"} {
			t.Run(service+"/"+via, func(t *testing.T) {
				b := &configuredServicesBackend{}
				b.sites = []store.Site{{ID: "s1", Name: "note"}}
				a := New(b)
				defer a.Close()
				a.openSiteSettings(b.sites[0])
				m := &a.integrations
				a.siteSettings.tab = siteSettingsTabTelegram
				field, token, open := &m.tgChatID, &m.tgToken, &m.tgModalOpen
				want := "old-channel"
				if service == "KinPin" {
					field, token, open = &m.kinpinSlug, &m.kinpinToken, &m.kinpinModalOpen
					want = "old-slug"
					a.siteSettings.tab = siteSettingsTabServices
				}
				tt := ui.NewTester(a.View, 1440, 960)
				tt.Frame()
				clickControl(t, tt, a.t("common.edit"))
				if !*open {
					t.Fatal("not open")
				}
				selectFormInput(t, a, tt, field)
				tt.Type("canceled-edit")
				selectFormInput(t, a, tt, token)
				tt.Type("test-only-dummy-token")
				if *field != "canceled-edit" || *token == "" {
					t.Fatal("input did not reach the form")
				}
				if via == "button" {
					clickControl(t, tt, a.t("common.cancel"))
				} else {
					tt.Key(0, ui.KeyEscape)
				}
				a.Refresh()
				tt.Frame()
				if *open {
					t.Fatal("not canceled")
				}
				shown := false
				for _, x := range tt.Texts() {
					if strings.Contains(x, "canceled-edit") {
						shown = true
					}
				}
				if *token != "" || *field != want || shown {
					t.Error("cancel retained unsaved edits")
				}
				clickControl(t, tt, a.t("common.edit"))
				if !*open {
					t.Fatal("not reopened")
				}
				if selectFormInput(t, a, tt, token) != 0 || selectFormInput(t, a, tt, field) != len(want) || *field != want {
					t.Error("reopened wrong credentials")
				}
			})
		}
	}
}

func TestFolderAddedClearsDisplayedInput(t *testing.T) {
	b := &fakeBackend{}
	a := New(b)
	t.Cleanup(a.Close)
	a.openFoldersModal()
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	field := &a.foldersModal.newName
	selectFormInput(t, a, tt, field)
	tt.Type("首个文件夹")
	clickControl(t, tt, a.t("dialog.folders.addBtn"))
	if len(b.folders) != 1 || selectFormInput(t, a, tt, field) != 0 {
		t.Fatal("folder name remained in the input after adding")
	}
	tt.Type("第二个")
	if *field != "第二个" {
		t.Fatal("second folder inherited old name")
	}
}

func TestMoveArticleRetryClearsFailure(t *testing.T) {
	post := store.Article{ID: "post", SiteID: "from", Title: "原文"}
	b := &fakeBackend{sites: []store.Site{{ID: "from", Name: "原站"}, {ID: "to", Name: "目标"}}}
	a := New(b)
	t.Cleanup(a.Close)
	a.selectSite(post.SiteID)
	a.openMoveArticleSheet(post)
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	clickControl(t, tt, a.t("common.move"))
	if !a.moveArticleOpen || !tt.HasText("article not found") {
		t.Fatal("missing move failure")
	}
	b.articles = []store.Article{post}
	clickControl(t, tt, a.t("common.move"))
	if a.moveArticleOpen || a.moveArticleErr != "" || b.articles[0].SiteID != "to" {
		t.Fatal("successful retry did not clear move failure")
	}
}
