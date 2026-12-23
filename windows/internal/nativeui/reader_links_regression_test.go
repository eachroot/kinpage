package nativeui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

// Click the rendered link so that the Markdown binding, routing and UI update
// are all exercised. Capture both the platform opener and MyGo's test opener.
func TestReaderMarkdownLinks(t *testing.T) {
	const external = "https://example.test/path?q=go"
	for _, tc := range []struct {
		name, dest, site, article string
		opened                    []string
		draft                     bool
	}{
		{"slug", "/about/", "s1", "about-id", nil, false},
		{"id", "/about-id/?ref=reader", "s1", "about-id", nil, false},
		{"anchor", "#top", "s1", "source", nil, false},
		{"planet", "planet://k51beta", "s2", "second", nil, false},
		{"planet-article", "planet://k51beta/notes/", "s2", "other", nil, false},
		{"local-domain", "https://alpha.example/about/", "s1", "about-id", nil, false},
		{"unknown-path", "https://alpha.example/files/photo.png", "s1", "source", []string{"https://alpha.example/files/photo.png"}, false},
		{"web", external, "s1", "source", []string{external}, false},
		{"javascript", "javascript:x", "s1", "source", nil, false},
		{"file", "file:///example.txt", "s1", "source", nil, false},
		{"dirty-draft", "/about/", "s1", "", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const label = "查看详情"
			markdown := "[" + label + "](" + tc.dest + ")"
			a := New(&fakeBackend{
				sites: []store.Site{{ID: "s1", Name: "Alpha", Domain: "alpha.example"}, {ID: "s2", Name: "Beta", IPNS: "k51beta"}},
				articles: []store.Article{
					{SiteID: "s1", ID: "source", Title: "来源", Content: "阅读链接\n\n" + markdown},
					{SiteID: "s1", ID: "about-id", Title: "关于", Slug: "about", Content: "关于页面"},
					{SiteID: "s2", ID: "second", Title: "另一站点", Content: "另一个站点的文章"},
					{SiteID: "s2", ID: "other", Slug: "notes", Title: "手记", Content: "跨站跳转"},
				},
			})
			t.Cleanup(a.Close)
			var opened []string
			a.openExternal = func(url string) error { opened = append(opened, url); return nil }
			if tc.draft {
				a.startNewDraft("s1")
				a.editorPaneMode = editorPaneSplit
			} else {
				a.openArticleForRead("s1", "source")
			}
			tt := ui.NewTester(a.View, 1360, 860)
			if tc.draft {
				if err := tt.Focus(a.t("editor.label")); err != nil {
					t.Fatal(err)
				}
				tt.Type(markdown)
			}
			tt.Frame()
			r, ok := tt.Find(label)
			if !ok {
				t.Fatal("Markdown link missing")
			}
			tt.ClickAt(ui.Point{X: r.X + 14, Y: r.Y + r.H/2})
			tt.Frame()
			if got := append(opened, tt.OpenedURLs()...); !slices.Equal(got, tc.opened) {
				t.Errorf("opened %v, want %v", got, tc.opened)
			}
			if a.selectedSiteID != tc.site || a.selectedReadID != tc.article {
				t.Errorf("selected %s/%s, want %s/%s", a.selectedSiteID, a.selectedReadID, tc.site, tc.article)
			}
			if tc.draft {
				if !a.editing || !a.isEditorDirty() || a.editorBuffer.String() != markdown || !tt.HasExactText(a.t("dialog.unsaved.title")) {
					t.Fatal("internal link must prompt before leaving an unsaved draft")
				}
			}
		})
	}
}

func TestReaderMarkdownAnchorAcrossSections(t *testing.T) {
	content := "[跳到总结](#summary)\n\n## Intro\n\n" + strings.Repeat("前言段落\n\n", 40) + "## Summary\n\n" + strings.Repeat("总结段落\n\n", 40)
	a := New(&fakeBackend{sites: []store.Site{{ID: "s", Name: "Alpha"}}, articles: []store.Article{{ID: "a", SiteID: "s", Title: "笔记", Content: content}}})
	t.Cleanup(a.Close)
	a.openArticleForRead("s", "a")
	tt := ui.NewTester(a.View, 1360, 860)
	tt.Frame()
	r, ok := tt.Find("跳到总结")
	if !ok {
		t.Fatal("missing anchor link")
	}
	tt.ClickAt(ui.Point{X: r.X + 14, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if a.readerScroll.Y() <= 0 || a.activeOutlineHeadingIndex(a.readerDocument.headings) != 1 || len(tt.OpenedURLs()) > 0 {
		t.Fatalf("did not scroll to summary, y=%.2f", a.readerScroll.Y())
	}
}
