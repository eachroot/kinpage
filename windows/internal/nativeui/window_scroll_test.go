package nativeui

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"windows/internal/ideainbox"
	"windows/internal/store"
)

// Short windows let us exercise both settings panes independently. Resize only
// the width so a change in the viewport height cannot clamp the scroll offset.
func TestWindowScrollAcrossRefresh(t *testing.T) {
	openIdeaDraft := func(a *App) {
		a.RegisterIdeaInbox(&testIdeaClient{})
		a.ideaInbox.data.Selected = &ideainbox.Entry{ID: "draft", Title: "示例想法", Text: strings.Repeat("长段落。\n", 24)}
		a.ideaInbox.draftOpen = true
		a.ideaInbox.draftSiteID = "s"
	}
	for _, tc := range []struct {
		name  string
		setup func(*App) string
	}{
		{"tools/sidebar", func(a *App) string { a.openToolsModal(toolsTabPlugins); return a.t("menu.offlineStorage") }},
		{"tools/content", func(a *App) string { a.openToolsModal(toolsTabPlugins); return a.t(a.plugins[1].description) }},
		{"site/sidebar", func(a *App) string { a.openSiteSettings(a.sites[0]); return a.t("siteSettings.navCustomCode") }},
		{"site/content", func(a *App) string { a.openSiteSettings(a.sites[0]); return a.t("siteSettings.nameField") }},
		{"search", func(a *App) string {
			a.openGlobalSearch()
			a.searchQuery = "测试"
			a.runGlobalSearch()
			return a.searchResults[3].Snippet
		}},
		{"related", func(a *App) string {
			a.openRelatedArticles("s", "p0", "", "", "测试文章")
			r := a.relatedResults[3]
			return r.Title + "  ·  " + r.SourceName
		}},
		{"folders", func(a *App) string { a.openFoldersModal(); return a.foldersModal.folders[2].Name }},
		{"trash", func(a *App) string { a.openRemovedSitesModal(); return a.removedSites.sites[2].Name }},
		{"publish", func(a *App) string {
			a.openPlugin(publishTasksPluginID)
			return a.publicationJobs[len(a.publicationJobs)-3].Task.Title
		}},
		{"idea/sites", func(a *App) string { openIdeaDraft(a); return a.sites[2].Name }},
		{"idea/preview", func(a *App) string { openIdeaDraft(a); return a.ideaInbox.data.Selected.Text }},
		{"main/articles", func(a *App) string { a.selectSite("s"); return a.articles[2].Title }},
		{"main/sidebar", func(a *App) string { a.selectSite("s"); return a.sites[3].Name }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fb := &fakeBackend{sites: []store.Site{{ID: "s", Name: "示例站点"}}}
			for i := range 18 {
				id := fmt.Sprintf("p%d", i)
				fb.articles = append(fb.articles, store.Article{ID: id, SiteID: "s", Title: "测试文章 " + id, Content: "摘要 " + id})
				fb.sites = append(fb.sites, store.Site{ID: id, Name: "站点 " + id})
				fb.removedSites = append(fb.removedSites, store.Site{ID: "deleted" + id, Name: "已删除 " + id})
				fb.folders = append(fb.folders, store.PublishedFolder{ID: id, Name: "目录 " + id})
				fb.publishJobs = append(fb.publishJobs, store.PublishJob{Task: store.PublishTask{
					TaskID: id, Title: "发布 " + id, SiteID: "s", Status: store.PublishCompleted, UpdatedAt: int64(i + 1),
				}})
			}
			a := New(fb)
			t.Cleanup(a.Close)
			label := tc.setup(a)
			tt := ui.NewTester(a.View, 1360, 500)
			tt.Frame()
			row := func() ui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing row %q", label)
				}
				return r
			}
			before := row()
			tt.Scroll(ui.Point{X: before.X + before.W/2, Y: before.Y + min(before.H/2, 16)}, 0, 64)
			tt.Advance(time.Second)
			after := row()
			if after.Y >= before.Y {
				t.Fatalf("could not scroll %q at %+v: %+v", label, before, after)
			}
			check := func(change string) {
				t.Helper()
				tt.Frame()
				tt.Advance(time.Second)
				if y := row().Y; math.Abs(float64(y-after.Y)) > 0.5 {
					t.Fatalf("%.24q moved after %s: scroll %.1f -> %.1f, now %.1f", label, change, before.Y, after.Y, y)
				}
			}
			a.MarkPublicationJobsDirty()
			a.Refresh()
			check("publication update")
			tt.SetDark(true)
			check("theme change")
			tt.Resize(1400, 500)
			check("width change")
		})
	}
}
