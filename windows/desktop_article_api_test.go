package main

import (
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/attachments"
	"windows/internal/store"
)

// Exercise the same Library through its loopback service while the editor is live.
func (d *desktopFlow) changeArticleViaAPI(post store.Article, method, body string) {
	d.t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		d.t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		d.t.Fatal(err)
	}
	pass := rand.Text()
	d.t.Cleanup(d.lib.StopLocalAPIPlugin)
	if _, err := d.lib.ConfigureLocalAPI(port, true, "test", pass); err != nil {
		d.t.Fatal(err)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/v0/planets/my/%s/articles/%s", port, post.SiteID, post.ID)
	req, err := http.NewRequestWithContext(d.t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		d.t.Fatal(err)
	}
	req.SetBasicAuth("test", pass)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		d.t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		d.t.Fatalf("local API %s: %s", method, res.Status)
	}
}

func (d *desktopFlow) editArticleForAPIChange(saved bool) (store.Article, string) {
	d.t.Helper()
	site := d.site("两处编辑")
	post, err := d.lib.SaveArticle(site.ID, "", "原文", "初稿")
	if err != nil {
		d.t.Fatal(err)
	}
	post = d.addCover(post, "cover.png")
	d.mount()
	d.click(site.Name)
	d.Key(ui.Ctrl, ui.KeyE)
	d.replaceText("文章标题", "桌面修订")
	var draftID string
	if saved {
		d.Key(ui.Ctrl, ui.KeyS)
		drafts, err := (&Library{}).Drafts(site.ID)
		if err != nil || len(drafts) != 1 || drafts[0].ArticleID != post.ID {
			d.t.Fatal("missing linked draft before API change", err)
		}
		draftID = drafts[0].ID
	}
	d.typeIn("Markdown 正文编辑器", "新段落")
	return post, draftID
}

func TestDesktopLocalAPIDeleteWhileEditing(t *testing.T) {
	for _, saved := range []bool{false, true} {
		for _, action := range []string{"save", "exit", "publish", "remove attachment"} {
			t.Run(fmt.Sprintf("saved=%t/%s", saved, action), func(t *testing.T) {
				d := newDesktopFlow(t)
				post, draftID := d.editArticleForAPIChange(saved)
				d.changeArticleViaAPI(post, http.MethodDelete, "")
				wantFiles := post.Attachments
				switch action {
				case "exit":
					d.app.Reload()
					exited := false
					d.app.RequestExit(func() { exited = true })
					d.Frame()
					d.click("保存并继续")
					if !exited {
						t.Error("exit blocked after saving")
					}
				case "publish":
					d.click("发布")
				case "remove attachment":
					d.click("元数据")
					d.click("移除 cover.png")
					if d.HasExactText("cover.png") {
						t.Error("removed file remains in editor")
					}
					d.Key(0, ui.KeyEscape)
					d.Key(ui.Ctrl, ui.KeyS)
					wantFiles = nil
				case "save":
					d.Key(ui.Ctrl, ui.KeyS)
				}
				disk := &Library{}
				trash, err := disk.RemovedArticles()
				if err != nil || len(trash) != 1 || trash[0].ID != post.ID {
					t.Fatal("original not in trash", err)
				}
				if trash[0].Content != post.Content || trash[0].Title != post.Title || !slices.Equal(trash[0].Attachments, post.Attachments) {
					t.Fatal("editor modified the trashed article")
				}
				if action != "publish" {
					drafts, err := disk.Drafts(post.SiteID)
					if err != nil || len(drafts) != 1 {
						t.Fatal("expected one recovered draft", len(drafts), err)
					}
					got := drafts[0]
					if (draftID != "" && draftID != got.ID) || got.ArticleID != "" || got.BaseModified != nil {
						t.Fatal("replaced draft or preserved stale article association")
					}
					if got.Title != "桌面修订" || !strings.Contains(got.Content, "新段落") || !strings.Contains(got.Content, post.Content) {
						t.Fatalf("lost local changes: %s, %s", got.Title, got.Content)
					}
					if !slices.Equal(got.Attachments, wantFiles) || len(got.RemovedAttachments) != 0 {
						t.Fatalf("wrong draft attachments: %v, removed: %v", got.Attachments, got.RemovedAttachments)
					}
					if action != "save" {
						return
					}
					if err := d.lib.PermanentlyDeleteArticle(post.SiteID, post.ID); err != nil {
						t.Fatal(err)
					}
					d.typeIn("Markdown 正文编辑器", "继续编辑")
					d.click("发布")
					disk = &Library{}
				}
				posts, err := disk.Articles(post.SiteID)
				if err != nil || len(posts) != 1 || posts[0].ID == post.ID {
					t.Fatal("expected publication as a new article", len(posts), err)
				}
				published := posts[0]
				if published.Title != "桌面修订" || !strings.Contains(published.Content, "新段落") ||
					!strings.Contains(published.Content, post.Content) || (action == "save" && !strings.Contains(published.Content, "继续编辑")) {
					t.Fatalf("lost edits after publishing: %s, %s", published.Title, published.Content)
				}
				if !slices.Equal(published.Attachments, wantFiles) {
					t.Fatalf("wrong published attachments: %v", published.Attachments)
				}
				f, err := attachments.OpenRegistered(disk.store.Directory(), d.storedSite(post.SiteID), published, "cover.png")
				if err != nil {
					t.Fatal("new article lost image", err)
				}
				f.Close()
				if ds, err := disk.Drafts(post.SiteID); err != nil || len(ds) != 0 {
					t.Fatal("leftover draft after publishing", err)
				}
			})
		}
	}
}

func TestDesktopLocalAPIUpdateWhileEditing(t *testing.T) {
	for _, saved := range []bool{false, true} {
		t.Run(fmt.Sprintf("saved=%t", saved), func(t *testing.T) {
			d := newDesktopFlow(t)
			post, _ := d.editArticleForAPIChange(saved)
			d.changeArticleViaAPI(post, http.MethodPost, `{"content":"另一入口的新版本"}`)
			d.app.Reload()
			d.app.Refresh()
			d.Frame()
			d.click("发布")
			posts, err := (&Library{}).Articles(post.SiteID)
			if err != nil || len(posts) != 1 || posts[0].ID != post.ID || posts[0].Content != "另一入口的新版本" {
				t.Fatalf("overwrote concurrent change: %+v %v", posts, err)
			}
			if !d.HasText("原文章已更改") {
				t.Fatal("missing conflict notice")
			}
			d.Key(ui.Ctrl, ui.KeyS)
			drafts, err := (&Library{}).Drafts(post.SiteID)
			if err != nil || len(drafts) != 1 || !strings.Contains(drafts[0].Content, "新段落") {
				t.Fatal("cannot save local edits after conflict", err)
			}
			if draft := drafts[0]; draft.ArticleID != post.ID || draft.BaseModified == nil || !draft.BaseModified.Equal(post.Modified) {
				t.Fatal("saving the draft accepted the other revision")
			}
		})
	}
}

func TestDesktopLocalAPIDeleteRecoveryRetriesMissingFile(t *testing.T) {
	d := newDesktopFlow(t)
	site := d.site("附件恢复")
	post, err := d.lib.SaveArticle(site.ID, "", "原文", "初稿")
	if err != nil {
		t.Fatal(err)
	}
	post = d.addCover(post, "first.png")
	post = d.addCover(post, "second.png")
	d.mount()
	d.click(site.Name)
	d.Key(ui.Ctrl, ui.KeyE)
	d.typeIn("Markdown 正文编辑器", "删除前")
	d.changeArticleViaAPI(post, http.MethodDelete, "")
	root := d.lib.store.Directory()
	path := filepath.Join(root, "attachments", site.ID, post.ID, "second.png")
	if err := os.Rename(path, path+".missing"); err != nil {
		t.Fatal(err)
	}
	d.Key(ui.Ctrl, ui.KeyS)
	if !d.HasText("保留文章附件 second.png 失败") {
		t.Fatal("missing actionable recovery error")
	}
	if drafts, err := (&Library{}).Drafts(site.ID); err != nil || len(drafts) != 0 {
		t.Fatal("partial draft after failed recovery", err)
	}
	if files, err := filepath.Glob(filepath.Join(root, "draft-attachments", site.ID, "*", "*")); err != nil || len(files) != 0 {
		t.Fatal("staged files left after failed recovery", files, err)
	}
	d.app.RequestExit(func() { t.Error("unpersisted edits lost their exit guard") })
	d.Frame()
	d.click("取消")
	if err := os.Rename(path+".missing", path); err != nil {
		t.Fatal(err)
	}
	d.typeIn("Markdown 正文编辑器", "重试后")
	d.Key(ui.Ctrl, ui.KeyS)
	drafts, err := (&Library{}).Drafts(site.ID)
	if err != nil || len(drafts) != 1 || !slices.Equal(drafts[0].Attachments, post.Attachments) ||
		!strings.Contains(drafts[0].Content, "删除前") || !strings.Contains(drafts[0].Content, "重试后") {
		t.Fatal("retry did not keep edits and both files", drafts, err)
	}
}

func TestDesktopLocalAPIDeleteThenPurgeUnsavedArticle(t *testing.T) {
	for _, choice := range []string{"取消", "保存并继续", "放弃更改"} {
		t.Run(choice, func(t *testing.T) {
			d := newDesktopFlow(t)
			post, _ := d.editArticleForAPIChange(false)
			d.changeArticleViaAPI(post, http.MethodDelete, "")
			d.Key(ui.Ctrl, ui.KeyComma)
			d.click("回收站")
			d.click("永久删除")
			d.click("永久删除")
			if !d.app.NavigationPending() {
				t.Fatal("permanent deletion bypassed unsaved editor")
			}
			d.click(choice)
			d.click("关闭")
			disk := &Library{}
			trash, err := disk.RemovedArticles()
			wantTrash := 0
			if choice == "取消" {
				wantTrash = 1
			}
			if err != nil || len(trash) != wantTrash {
				t.Fatal("unexpected trash contents", trash, err)
			}
			if choice == "取消" {
				d.typeIn("Markdown 正文编辑器", "取消后")
				d.Key(ui.Ctrl, ui.KeyS)
				disk = &Library{}
			}
			drafts, err := disk.Drafts(post.SiteID)
			if err != nil {
				t.Fatal(err)
			}
			if choice == "放弃更改" {
				if _, editing := d.Find("Markdown 正文编辑器"); editing || len(drafts) != 0 {
					t.Fatal("discard left a ghost editor or draft")
				}
				return
			}
			if len(drafts) != 1 || drafts[0].ArticleID != "" || !strings.Contains(drafts[0].Content, "新段落") ||
				(choice == "取消" && !strings.Contains(drafts[0].Content, "取消后")) {
				t.Fatal("lost changes during purge", drafts)
			}
			f, err := attachments.OpenDraftAttachment(disk.store.Directory(), drafts[0], "cover.png")
			if err != nil {
				t.Fatal("lost cover during purge", err)
			}
			f.Close()
		})
	}
}

func TestDesktopLocalAPIDeleteThenRestoreDoesNotReattachDraft(t *testing.T) {
	d := newDesktopFlow(t)
	post, draftID := d.editArticleForAPIChange(true)
	d.changeArticleViaAPI(post, http.MethodDelete, "")
	if _, err := d.lib.RestoreArticle(post.SiteID, post.ID); err != nil {
		t.Fatal(err)
	}
	// Both operations completed between frames. Seeing the original again
	// must not turn the now independent draft into an edit of it.
	d.Key(ui.Ctrl, ui.KeyS)
	saved, err := (&Library{}).Drafts(post.SiteID)
	if err != nil || len(saved) != 1 || saved[0].ID != draftID || saved[0].ArticleID != "" || !strings.Contains(saved[0].Content, "新段落") {
		t.Fatal("lost or rebound draft", saved, err)
	}
	d.click("发布")
	posts, err := (&Library{}).Articles(post.SiteID)
	if err != nil || len(posts) != 2 {
		t.Fatal("expected both restored article and new publication", posts, err)
	}
	for _, p := range posts {
		if p.ID == post.ID && (p.Title != post.Title || p.Content != post.Content) {
			t.Fatal("overwrote restored version")
		}
	}
}

func TestEditorDraftAndArticleDeletionShareAttachmentOwnership(t *testing.T) {
	for _, operation := range []string{"first save", "remove before delete", "remove during delete"} {
		t.Run(operation, func(t *testing.T) {
			d := newDesktopFlow(t)
			site := d.site("附件归属")
			post, err := d.lib.SaveArticle(site.ID, "", "原文", "初稿")
			if err != nil {
				t.Fatal(err)
			}
			post = d.addCover(post, "keep.png")
			edit := store.EditorDraft{SiteID: site.ID, ArticleID: post.ID, BaseModified: post.Modified, Title: "修订", Content: "修改", TagsJSON: "{}"}
			change := func() error {
				_, err := d.lib.SaveEditorDraft(edit)
				return err
			}
			if operation != "first save" {
				draft, err := d.lib.SaveEditorDraft(edit)
				if err != nil {
					t.Fatal(err)
				}
				change = func() error {
					_, err := d.lib.RemoveDraftAttachment(site.ID, draft.ID, "keep.png")
					return err
				}
			}
			// Use the same deletion path as Local API, outside the desktop lock.
			remove := func() error {
				return attachments.DeleteArticle(d.lib.store.Directory(), d.lib.store, site.ID, post.ID)
			}
			if operation == "remove before delete" {
				if err := change(); err != nil {
					t.Fatal(err)
				}
				if err := remove(); err != nil {
					t.Fatal(err)
				}
			} else {
				start := make(chan struct{})
				done := make(chan error, 2)
				for _, fn := range []func() error{change, remove} {
					go func() { <-start; done <- fn() }()
				}
				close(start)
				first, second := <-done, <-done
				if first != nil || second != nil {
					t.Fatal(first, second)
				}
			}
			disk := &Library{}
			drafts, err := disk.Drafts(site.ID)
			if err != nil || len(drafts) != 1 {
				t.Fatal("expected one draft", err)
			}
			got := drafts[0]
			if got.ArticleID != "" || got.BaseModified != nil || got.Content != edit.Content || len(got.RemovedAttachments) != 0 {
				t.Fatal("wrong draft after concurrent operations", got)
			}
			if operation == "first save" {
				f, err := attachments.OpenDraftAttachment(disk.store.Directory(), got, "keep.png")
				if err != nil {
					t.Fatal(err)
				}
				f.Close()
			} else if len(got.Attachments) != 0 || got.HeroImage != "" {
				t.Fatal("removed cover reappeared", got)
			}
			if trash, err := disk.RemovedArticles(); err != nil || len(trash) != 1 || !slices.Equal(trash[0].Attachments, post.Attachments) {
				t.Fatal("draft operation changed the trash", err)
			}
		})
	}
}
