package main

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/attachments"
	"windows/internal/mediainfo"
	"windows/internal/store"
)

func TestDesktopCompressPublishedVideo(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg required to generate a test video")
	}
	path := filepath.Join(t.TempDir(), "clip.mp4")
	cmd := exec.CommandContext(t.Context(), ffmpeg, "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=160x90:d=1", "-c:v", "mpeg4", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate video: %s %v", out, err)
	}
	d := newDesktopFlow(t)
	site := d.site("视频站")
	post, err := d.lib.SaveArticle(site.ID, "", "影片", "[播放](clip.mp4)")
	if err != nil {
		t.Fatal(err)
	}
	root := d.lib.store.Directory()
	post, err = attachments.Add(root, d.lib.store, site.ID, post.ID, path)
	if err != nil {
		t.Fatal(err)
	}
	readVideo := func(article store.Article) []byte {
		t.Helper()
		f, err := attachments.OpenRegistered(root, site, article, article.VideoFilename)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		b, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := readVideo(post)
	d.mount()
	redraw := make(chan struct{}, 1)
	d.app.SetBackgroundContext(t.Context(), func() {
		select {
		case redraw <- struct{}{}:
		default:
		}
	})
	d.SetSystemMenus(true)
	d.click(site.Name)
	d.Key(ui.Ctrl, ui.KeyE)
	d.click("元数据")
	d.click("压缩视频")
	if err := d.ChooseMenuItem("H.264 720p"); err != nil {
		t.Fatal(err)
	}
	d.Key(0, ui.KeyEscape)
	d.typeIn("Markdown 正文编辑器", "新增文字")
	select {
	case <-redraw:
		d.app.Refresh()
		d.Frame()
	case <-time.After(15 * time.Second):
		t.Fatal("compression did not finish")
	}
	d.click("元数据")
	drafts, err := d.lib.Drafts(site.ID)
	if err != nil || len(drafts) != 1 || len(drafts[0].Attachments) != 1 || !slices.Equal(drafts[0].RemovedAttachments, []string{"clip.mp4"}) {
		t.Fatalf("compressed draft: %+v %v", drafts, err)
	}
	draft := drafts[0]
	name := draft.Attachments[0]
	if name == "clip.mp4" || !d.HasExactText(name) || d.HasExactText("clip.mp4") || !bytes.Equal(readVideo(post), before) || draft.Content != "[播放]("+name+")" {
		t.Fatalf("staged video and editor disagree or original changed: %+v", draft)
	}
	if _, err := d.lib.CompressDraftVideoContext(t.Context(), site.ID, draft.ID, "clip.mp4", mediainfo.VideoPresetH264720p); err == nil {
		t.Fatal("stale transcode succeeded")
	}
	d.Key(0, ui.KeyEscape)
	d.click("发布")
	after, err := (&Library{}).Articles(site.ID)
	if err != nil || len(after) != 1 || after[0].VideoFilename != name || !strings.Contains(after[0].Content, "新增文字") || !strings.Contains(after[0].Content, "[播放]("+name+")") || bytes.Equal(readVideo(after[0]), before) {
		t.Fatalf("published video: %+v %v", after, err)
	}
}

func (d *desktopFlow) addCover(post store.Article, name string) store.Article {
	d.t.Helper()
	path := filepath.Join(d.t.TempDir(), name)
	file, err := os.Create(path)
	if err != nil {
		d.t.Fatal(err)
	}
	err = png.Encode(file, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	if closeErr := file.Close(); err != nil || closeErr != nil {
		d.t.Fatal(err, closeErr)
	}
	result, err := attachments.Add(d.lib.store.Directory(), d.lib.store, post.SiteID, post.ID, path)
	if err != nil {
		d.t.Fatal(err)
	}
	return result
}

func TestDesktopComposeAndDropMixedFiles(t *testing.T) {
	d := newDesktopFlow(t)
	other, site := d.site("第一站"), d.site("目标站")
	dir := t.TempDir()
	first, last := filepath.Join(dir, "first.txt"), filepath.Join(dir, "last.txt")
	for _, path := range []string{first, last} {
		if err := os.WriteFile(path, []byte("test attachment"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d.mount()
	d.click("写作台")
	d.click("写文章")
	if !d.HasText("选择要在哪个站点写文章") {
		t.Fatal("missing site picker")
	}
	d.click(site.Name)
	d.typeIn("文章标题", "新稿件")
	body, ok := d.Find("Markdown 正文编辑器")
	if !ok || !d.DragFiles(body.Center()) || !d.DropFiles(body.Center(), first, filepath.Join(dir, "missing.txt"), dir, first, last) {
		t.Fatal("drop not handled")
	}
	d.Frame()
	d.Key(ui.Ctrl, ui.KeyS)
	d.click("元数据")
	if !d.HasExactText("first.txt") || !d.HasExactText("last.txt") {
		t.Fatal("partial drop not reflected in editor")
	}
	disk := &Library{}
	if drafts, err := disk.Drafts(other.ID); err != nil || len(drafts) != 0 {
		t.Fatal("draft in wrong site", err)
	}
	drafts, err := disk.Drafts(site.ID)
	if err != nil || len(drafts) != 1 || !slices.Equal(drafts[0].Attachments, []string{"first.txt", "last.txt"}) {
		t.Fatalf("dropped files on disk: %+v %v", drafts, err)
	}
	if body := drafts[0].Content; strings.Count(body, "[first.txt](first.txt)") != 1 || strings.Count(body, "[last.txt](last.txt)") != 1 || strings.Contains(body, "missing.txt") {
		t.Fatalf("invalid links %q", body)
	}
}

func TestDesktopDropAttachmentIntoPublishedArticle(t *testing.T) {
	d := newDesktopFlow(t)
	site := d.site("资料站")
	post, err := d.lib.SaveArticle(site.ID, "", "资料", "正文")
	if err != nil {
		t.Fatal(err)
	}
	post = d.addCover(post, "cover.png")
	path := filepath.Join(t.TempDir(), "note.txt")
	if err = os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	d.mount()
	d.click(site.Name)
	d.Key(ui.Ctrl, ui.KeyE)
	body, ok := d.Find("Markdown 正文编辑器")
	if !ok || !d.DragFiles(body.Center()) || !d.DropFiles(body.Center(), path) {
		t.Fatal("editor rejected dropped file")
	}
	d.Frame()
	d.Key(ui.Ctrl, ui.KeyS)
	d.app.MarkDirtyExternal()
	d.app.Refresh()
	d.Frame()
	d.click("元数据")
	if !d.HasExactText("cover.png") || !d.HasExactText("note.txt") {
		t.Fatal("mixed attachments missing after save")
	}
	drafts, err := (&Library{}).Drafts(site.ID)
	if err != nil || len(drafts) != 1 || drafts[0].ArticleID != post.ID || !slices.Equal(drafts[0].Attachments, []string{"note.txt"}) || len(drafts[0].RemovedAttachments) != 0 || !strings.Contains(drafts[0].Content, "[note.txt](note.txt)") {
		t.Fatalf("unexpected draft: %+v %v", drafts, err)
	}
	d.click("×")
	d.Key(0, ui.KeyEscape)
	d.click("发布")
	after, err := (&Library{}).Articles(site.ID)
	if err != nil || len(after) != 1 || !slices.Equal(after[0].Attachments, []string{"note.txt"}) || after[0].HeroImage != "" {
		t.Fatalf("expected only the new attachment after publishing: %+v %v", after, err)
	}
}

func TestDesktopEditPublishedAttachments(t *testing.T) {
	for _, step := range []string{"set", "clear", "remove", "saved", "invalid slug"} {
		t.Run(step, func(t *testing.T) {
			d := newDesktopFlow(t)
			site := d.site("图集")
			post, err := d.lib.SaveArticle(site.ID, "", "相册", "春日")
			if err != nil {
				t.Fatal(err)
			}
			post = d.addCover(post, "spring.png")
			if step == "set" || step == "saved" {
				post = d.addCover(post, "summer.png")
			} else {
				post, err = d.lib.store.SetHeroImage(site.ID, post.ID, "spring.png")
				if err != nil {
					t.Fatal(err)
				}
			}
			d.mount()
			d.click(site.Name)
			d.Key(ui.Ctrl, ui.KeyE)
			if step == "saved" {
				d.Key(ui.Ctrl, ui.KeyS)
			}
			d.click("元数据")
			if !d.HasExactText("spring.png") {
				t.Fatal("original attachment missing in editor")
			}
			wantHero := ""
			wantFiles := post.Attachments
			var removed []string
			switch step {
			case "set", "saved":
				d.click("设为封面")
				wantHero = "summer.png"
			case "clear":
				d.click("取消封面")
			case "invalid slug":
				d.click("自定义路径（Slug）")
				d.Type("bad slug!")
				d.click("×")
				drafts, err := d.lib.Drafts(site.ID)
				if err != nil || len(drafts) != 0 || !d.HasExactText("spring.png") || !d.HasText("保存草稿失败") {
					t.Fatalf("no feedback or attachment changed after invalid save: %+v %v", drafts, err)
				}
				return
			case "remove":
				d.click("×")
				removed = []string{"spring.png"}
				wantFiles = nil
			}
			d.Frame()
			disk := &Library{}
			drafts, err := disk.Drafts(site.ID)
			if err != nil || len(drafts) != 1 || drafts[0].ArticleID != post.ID || drafts[0].HeroImage != wantHero || !slices.Equal(drafts[0].RemovedAttachments, removed) || len(drafts[0].Attachments) != 0 {
				t.Fatalf("draft after %s: %+v %v", step, drafts, err)
			}
			before, err := disk.Articles(site.ID)
			if err != nil || len(before) != 1 || !slices.Equal(before[0].Attachments, post.Attachments) || before[0].HeroImage != post.HeroImage {
				t.Fatalf("changed original before publish: %+v %v", before, err)
			}
			d.Key(0, ui.KeyEscape)
			d.Key(ui.Ctrl, ui.KeyS)
			d.click(site.Name)
			d.Key(ui.Ctrl, ui.KeyE)
			d.click("元数据")
			if d.HasExactText("spring.png") != (step != "remove") || d.HasExactText("取消封面") != (wantHero != "") {
				t.Fatal("incorrect attachment or cover on reopening draft")
			}
			d.Key(0, ui.KeyEscape)
			d.click("发布")
			disk = &Library{}
			after, err := disk.Articles(site.ID)
			if err != nil || len(after) != 1 || after[0].ID != post.ID || !slices.Equal(after[0].Attachments, wantFiles) || after[0].HeroImage != wantHero {
				t.Fatalf("published article after %s: %+v %v", step, after, err)
			}
			jobs, err := disk.PublicationJobs()
			if err != nil || len(jobs) != 1 || jobs[0].Task.ArticleID != post.ID {
				t.Fatalf("expected a queued update of original article, jobs=%d, %v", len(jobs), err)
			}
		})
	}
}
