// MyGo 1.0 migration experiment. This small view links KinPage's store and
// icons, but deliberately stays outside the shipping nativeui package.
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"windows/internal/lucide"
	"windows/internal/store"
)

type snapshot struct {
	site, feed string
	status     store.PublishStatus
}

// Read on a worker. No signal is accessed outside the window thread.
func readLibrary(db *store.Store) (snapshot, error) {
	sites, err := db.ListSites()
	if err != nil {
		return snapshot{}, err
	}
	if len(sites) != 1 {
		return snapshot{}, fmt.Errorf("expected one synthetic site, got %d", len(sites))
	}
	next := snapshot{site: sites[0].Name}
	subs, err := db.ListSubscriptions()
	if err != nil {
		return snapshot{}, err
	}
	if len(subs) != 0 {
		next.feed = subs[0].Feed.Title
	}
	if jobs := db.PublishJobs(); len(jobs) != 0 {
		next.status = jobs[0].Task.Status
	}
	return next, nil
}

func newEditor() *editor.State {
	buf := editor.NewBuffer("")
	buf.SetLanguage(editor.LanguageFor("post.md"))
	return &editor.State{
		Buffer: buf, Font: editor.Font{Family: "Segoe UI", Size: 15},
		LineHeight: 1.8, SoftWrap: true, LineNumbers: editor.LineNumbersOff,
		NoIndentGuides: true, NoFolding: true, NoActiveLine: true,
		Label: "Markdown 正文编辑器", Placeholder: "开始写点什么…",
	}
}

func workspace(data *ui.Signal[snapshot], ed *editor.State, save func(string) error) {
	ui.Show(func() bool { return data.Get().site != "" }, func() {
		c := ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
				ui.Text(func() string { return data.Get().site }).Style(s.FontWeight(600), s.FontSize(18))
				ui.Text(func() string { return data.Get().feed })
				ui.Text(func() string { return string(data.Get().status) })
				ui.Button("保存草稿").OnClick(func() {
					if err := save(ed.Buffer.String()); err != nil {
						c.Toast(err.Error())
						return
					}
					c.Toast("草稿已保存")
				})
			})
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Gap(16)).Children(func() {
				editor.View(ed).Style(s.Grow(1), s.Width(0), s.AlignSelf(s.Stretch))
				ui.ScrollView().Style(s.Grow(1), s.Width(0), s.AlignSelf(s.Stretch)).Children(func() {
					markdown.View(func() string {
						ed.Version() // Track edits without remounting the editor.
						return ed.Buffer.String()
					}, &markdown.Options{CodeBlock: codeBlock})
				})
			})
			ui.Text(func() string {
				pos := ed.CursorPos()
				ed.Version()
				return fmt.Sprintf("第 %d 行 · 第 %d 列 · %d 字", pos.Line+1, pos.Col+1, utf8.RuneCountInString(ed.Buffer.String()))
			})
		})
	}, func() { ui.Text("正在加载资料库") })
}

func codeBlock(block *markdown.CodeBlockView) {
	c := ui.Current()
	open := ui.NewSignal(true)
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Button(block.Language).OnClick(func() { open.Set(!open.Peek()) })
		ui.ButtonBase().Label("复制代码").Style(s.Padding(4)).OnClick(func() {
			// Read the current code even if the block kept its identity.
			c.WriteClipboard(strings.TrimRight(strings.TrimLeft(block.Code(), "\r\n"), " \t\r\n"))
		}).Children(func() { ui.Icon(lucide.Copy()).Style(s.FontSize(16)) })
	})
	ui.Show(open, func() { block.Body().Label("代码正文") })
}
