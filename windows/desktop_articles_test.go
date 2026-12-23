package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/attachments"
)

func (d *desktopFlow) changeArticleLocation(title, op string) {
	d.t.Helper()
	if op == "move" {
		d.siteMenu(title, "移动到其他站点…")
		d.click("移动")
	} else {
		d.siteMenu(title, "删除文章")
		d.click("移入回收站")
	}
}

func TestDesktopChangeEditedArticleLocation(t *testing.T) {
	for _, op := range []string{"move", "trash"} {
		for _, choice := range []string{"clean", "取消", "放弃更改", "保存并继续", "saved draft"} {
			t.Run(op+"/"+choice, func(t *testing.T) {
				d := newDesktopFlow(t)
				s, dest := d.site("源站"), d.site("目标站")
				post, err := d.lib.SaveArticle(s.ID, "", "已发布原文", "原正文")
				if err != nil {
					t.Fatal(err)
				}
				post = d.addCover(post, "cover.png")
				d.mount()
				d.click(s.Name)
				d.Key(ui.Ctrl, ui.KeyE)
				if choice == "saved draft" {
					d.replaceText("文章标题", "修订稿")
					d.typeIn("Markdown 正文编辑器", "已保存段落")
					d.Key(ui.Ctrl, ui.KeyS)
					drafts, err := d.lib.Drafts(s.ID)
					if err != nil || len(drafts) != 1 {
						t.Fatal("missing draft", err)
					}
					path := filepath.Join(t.TempDir(), "appendix.txt")
					if err := os.WriteFile(path, []byte("appendix"), 0600); err != nil {
						t.Fatal(err)
					}
					body, ok := d.Find("Markdown 正文编辑器")
					if !ok || !d.DragFiles(body.Center()) || !d.DropFiles(body.Center(), path) {
						t.Fatal("could not attach draft file")
					}
					d.Frame()
				}
				if choice != "clean" {
					d.typeIn("Markdown 正文编辑器", "新段落")
				}
				d.changeArticleLocation(post.Title, op)
				if choice != "clean" {
					source, err := (&Library{}).Articles(s.ID)
					if err != nil || len(source) != 1 || !d.app.NavigationPending() {
						t.Fatal("changed article before resolving edits", err)
					}
					if choice == "saved draft" {
						d.click("放弃更改")
					} else {
						d.click(choice)
					}
				}
				_, editing := d.Find("Markdown 正文编辑器")
				if choice == "取消" {
					if !editing {
						t.Fatal("cancel closed editor")
					}
					d.Key(ui.Ctrl, ui.KeyS)
					drafts, err := (&Library{}).Drafts(s.ID)
					if err != nil || len(drafts) != 1 || drafts[0].ArticleID != post.ID || !strings.Contains(drafts[0].Content, "新段落") {
						t.Fatal("lost edits after cancellation", err)
					}
					return
				}
				if editing || d.app.NavigationPending() {
					t.Fatal("editor still targets the removed article")
				}
				exited := false
				d.app.RequestExit(func() { exited = true })
				d.Frame()
				if !exited {
					t.Fatal("stale editor blocked exit")
				}
				reopened := &Library{}
				source, err := reopened.Articles(s.ID)
				if err != nil || len(source) != 0 {
					t.Fatal("original still present", err)
				}
				site := s
				target, linked := s.ID, ""
				if op == "move" {
					site = dest
					target, linked = dest.ID, post.ID
					moved, err := reopened.Articles(target)
					if err != nil || len(moved) != 1 || moved[0].ID != post.ID {
						t.Fatal("missing moved article", err)
					}
					if old, err := reopened.Drafts(s.ID); err != nil || len(old) != 0 {
						t.Fatal("left a draft on the original site", err)
					}
				} else if trash, err := reopened.RemovedArticles(); err != nil || len(trash) != 1 || trash[0].ID != post.ID {
					t.Fatal("missing trashed article", err)
				}
				drafts, err := reopened.Drafts(target)
				if err != nil {
					t.Fatal(err)
				}
				if choice == "clean" || choice == "放弃更改" {
					if len(drafts) != 0 {
						t.Fatal("created an unwanted draft")
					}
					return
				}
				if len(drafts) != 1 || drafts[0].ArticleID != linked {
					t.Fatal("missing or stale draft link")
				}
				draft := drafts[0]
				if choice == "saved draft" {
					if !strings.Contains(draft.Content, "已保存段落") || strings.Contains(draft.Content, "新段落") {
						t.Fatal("discard did not preserve the last saved version")
					}
				} else if !strings.Contains(draft.Content, "新段落") {
					t.Fatal("missing saved edits")
				}
				published, err := reopened.PublishDraft(target, draft.ID, draft.Title, draft.Content)
				if err != nil || published.Content != draft.Content || (published.ID == post.ID) != (op == "move") {
					t.Fatal("draft cannot be published correctly", err)
				}
				names := []string{"cover.png"}
				if choice == "saved draft" {
					names = append(names, "appendix.txt")
				}
				for _, name := range names {
					if !slices.Contains(published.Attachments, name) {
						t.Fatalf("lost %s", name)
					}
					f, err := attachments.OpenRegistered(reopened.store.Directory(), site, published, name)
					if err != nil {
						t.Fatal(err)
					}
					f.Close()
				}
			})
		}
	}
}

func TestDesktopArticleSettingsAndActions(t *testing.T) {
	d := newDesktopFlow(t)
	s, dest := d.site("文章站"), d.site("搬入站")
	post, err := d.lib.SaveArticle(s.ID, "", "周末笔记", "摘要")
	if err != nil {
		t.Fatal(err)
	}
	d.mount()
	d.click(s.Name)
	d.siteMenu(post.Title, "文章设置…")
	d.replaceText("发布日期", "2024-02-30")
	d.typeIn("自定义路径", "weekend")
	d.click("独立页面")
	d.click("显示在站点导航栏")
	d.replaceText("导航权重", "1.3")
	d.click("保存设置")
	if !d.HasText("导航权重必须为整数") {
		t.Fatal("invalid weight accepted")
	}
	d.replaceText("导航权重", "7")
	d.click("保存设置")
	if !d.HasText("发布日期格式应为 YYYY-MM-DD HH:MM") {
		t.Fatal("invalid date accepted")
	}
	if got, err := (&Library{}).Articles(s.ID); err != nil || len(got) != 1 || got[0].Slug != "" || !got[0].Created.Equal(post.Created) {
		t.Fatal("invalid form wrote changes", err)
	}
	d.replaceText("发布日期", "2024-02-29 16:23")
	d.click("保存设置")
	d.siteMenu(post.Title, "置顶文章")
	d.siteMenu(post.Title, "添加星标")
	d.changeArticleLocation(post.Title, "move")
	got, err := (&Library{}).Articles(dest.ID)
	if err != nil || len(got) != 1 {
		t.Fatal("missing moved post", err)
	}
	a := got[0]
	if a.Slug != "weekend" || a.ArticleType != 1 || !a.IsIncludedInNavigation || a.NavigationWeight != 7 || !a.Created.Equal(time.Date(2024, 2, 29, 16, 23, 0, 0, time.Local)) || a.Pinned == nil || !a.Starred {
		t.Fatalf("article settings were lost: %+v", a)
	}
}

func TestDesktopArticleChangePreservesEditorOnFailure(t *testing.T) {
	for _, op := range []string{"move", "trash"} {
		for _, reason := range []string{"missing file", "invalid slug", "other article"} {
			t.Run(op+"/"+reason, func(t *testing.T) {
				d := newDesktopFlow(t)
				site, dest := d.site("源站"), d.site("目标站")
				post, err := d.lib.SaveArticle(site.ID, "", "正在修改", "原文")
				if err != nil {
					t.Fatal(err)
				}
				target := post
				if reason == "other article" {
					target, err = d.lib.SaveArticle(site.ID, "", "另一篇文章", "内容")
					if err != nil {
						t.Fatal(err)
					}
				}
				if reason == "missing file" {
					post = d.addCover(post, "first.png")
					post = d.addCover(post, "second.png")
					file, err := attachments.OpenRegistered(d.lib.store.Directory(), site, post, "second.png")
					if err != nil {
						t.Fatal(err)
					}
					file.Close()
					if err := os.Rename(file.Name(), file.Name()+".missing"); err != nil {
						t.Fatal(err)
					}
				}
				d.mount()
				d.click(site.Name)
				d.click(post.Title)
				d.Key(ui.Ctrl, ui.KeyE)
				if reason == "missing file" {
					d.replaceText("文章标题", "正在修改的草稿")
					d.Key(ui.Ctrl, ui.KeyS)
				}
				d.typeIn("Markdown 正文编辑器", "保留这段")
				if reason == "invalid slug" {
					d.click("元数据")
					d.click("自定义路径（Slug）")
					d.Type("invalid/path")
					d.Key(0, ui.KeyEscape)
				}
				d.changeArticleLocation(target.Title, op)
				switch reason {
				case "other article":
					if d.app.NavigationPending() {
						t.Fatal("an unrelated article triggered a prompt")
					}
				case "invalid slug":
					d.click("保存并继续")
					if !d.HasText("文章路径") {
						t.Fatal("missing save error")
					}
				case "missing file":
					d.click("放弃更改")
					if op == "move" {
						if !d.HasText("移动文章附件 second.png 失败") {
							t.Fatal("move dialog did not identify the missing file")
						}
						d.click("取消")
					}
					drafts, err := (&Library{}).Drafts(site.ID)
					if err != nil || len(drafts) != 1 || drafts[0].ArticleID != post.ID {
						t.Fatal("failed copy changed draft", err)
					}
					staged := filepath.Join(d.lib.store.Directory(), "draft-attachments", site.ID, drafts[0].ID, "first.png")
					if op == "move" {
						staged = filepath.Join(d.lib.store.Directory(), "attachments", dest.ID, post.ID, "first.png")
					}
					if _, err := os.Stat(staged); !os.IsNotExist(err) {
						t.Fatal("copy rollback left a file", err)
					}
				}
				persisted, err := (&Library{}).Articles(site.ID)
				if err != nil || len(persisted) != 1 || persisted[0].ID != post.ID {
					t.Fatal("unexpected source article change", err)
				}
				if _, ok := d.Find("Markdown 正文编辑器"); !ok {
					t.Fatal("editor was closed")
				}
				d.app.RequestExit(func() { t.Error("lost unsaved changes") })
				d.Frame()
				if !d.app.NavigationPending() {
					t.Fatal("unsaved editor no longer protected")
				}
				d.click("取消")
				if reason != "invalid slug" {
					d.Key(ui.Ctrl, ui.KeyS)
					saved, err := (&Library{}).Drafts(site.ID)
					if err != nil || len(saved) != 1 || !strings.Contains(saved[0].Content, "保留这段") {
						t.Fatal("editor text was lost", err)
					}
				}
			})
		}
	}
}

func TestDesktopDetachedDraftSurvivesPurge(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("清理站")
	post, err := d.lib.SaveArticle(s.ID, "", "图册", "图片")
	if err != nil {
		t.Fatal(err)
	}
	post = d.addCover(post, "keep.png")
	post = d.addCover(post, "remove.png")
	d.mount()
	d.click(s.Name)
	d.Key(ui.Ctrl, ui.KeyE)
	d.replaceText("文章标题", "保留的图册草稿")
	d.click("元数据")
	d.click("移除 remove.png")
	if !d.HasExactText("keep.png") || d.HasExactText("remove.png") {
		t.Fatal("wrong file removed from editor")
	}
	d.Key(0, ui.KeyEscape)
	d.changeArticleLocation(post.Title, "trash")
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("回收站")
	d.click("永久删除")
	d.click("永久删除")
	d.click("关闭")
	disk := &Library{}
	if trash, err := disk.RemovedArticles(); err != nil || len(trash) != 0 {
		t.Fatal("original not purged", err)
	}
	drafts, err := disk.Drafts(s.ID)
	if err != nil || len(drafts) != 1 {
		t.Fatal("missing detached draft", err)
	}
	draft := drafts[0]
	if draft.ArticleID != "" || draft.BaseModified != nil || len(draft.RemovedAttachments) != 0 || !slices.Equal(draft.Attachments, []string{"keep.png"}) {
		t.Fatalf("detached draft files=%v removed=%v", draft.Attachments, draft.RemovedAttachments)
	}
	published, err := disk.PublishDraft(s.ID, draft.ID, draft.Title, draft.Content)
	if err != nil || !slices.Equal(published.Attachments, draft.Attachments) {
		t.Fatal("draft lost retained file after purge", err)
	}
}
