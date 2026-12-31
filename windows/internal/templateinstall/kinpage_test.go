package templateinstall

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"windows/internal/publisher"
	"windows/internal/store"
	"windows/internal/templatecatalog"
)

func TestKinPageTemplatesStagePublicSite(t *testing.T) {
	for _, item := range templatecatalog.KinPage() {
		t.Run(item.ID, func(t *testing.T) {
			source, cleanup, err := ExtractBuiltin(item.ID)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(cleanup)
			created := time.Date(2026, time.January, 10, 12, 0, 0, 0, time.UTC)
			site := store.Site{
				ID: "site", Name: "Harbor & Coast", Created: created,
				Tags: map[string]string{"unused": "Unused tag"},
			}
			duration := 5
			articles := []store.Article{
				{
					ID: "first", SiteID: site.ID, Title: "Tide & Maps", Slug: "tide-and-maps",
					Content: "A **careful** look at the harbor & the tide.\n\n![Port at dawn](harbor.webp)",
					Created: created.AddDate(0, -1, 0), Pinned: &created,
					Tags:          map[string]string{"research": "Research & Notes"},
					Attachments:   []string{"harbor.webp", "harbor.ogg", "walk notes.txt"},
					AudioFilename: "harbor.ogg", AudioDuration: &duration,
				},
				{
					ID: "resource", SiteID: site.ID, Title: "Harbor reference",
					Content: "A useful reference for the shoreline.", Created: created,
					ExternalLink: "https://example.org/maps?q=harbor&view=1",
					Attachments:  []string{"library.webp"},
				},
				{
					ID: "about-page", SiteID: site.ID, Title: "About & Contact",
					Content: "About this site.", Created: created, Slug: "about", ArticleType: 1,
					IsIncludedInNavigation: true, Tags: map[string]string{"private-topic": "Page-only topic"},
				},
			}
			for i := 1; i <= 11; i++ {
				articles = append(articles, store.Article{
					ID: fmt.Sprintf("entry-%d", i), SiteID: site.ID, Title: fmt.Sprintf("Entry %02d", i),
					Created: created.AddDate(0, 0, -i), Content: "More field notes.",
				})
			}

			root := t.TempDir()
			for _, article := range articles {
				if len(article.Attachments) == 0 {
					continue
				}
				dir := filepath.Join(root, "attachments", site.ID, article.ID)
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				for _, name := range article.Attachments {
					data := []byte("A map of the walk.")
					if name != "walk notes.txt" {
						data, err = previewMedia.ReadFile("previewmedia/" + name)
						if err != nil {
							t.Fatal(err)
						}
					}
					if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}

			public := t.TempDir()
			if err := publisher.StagePublicSite(public, site, articles, source, root); err != nil {
				t.Fatal(err)
			}
			read := func(name string) string {
				t.Helper()
				data, err := os.ReadFile(filepath.Join(public, filepath.FromSlash(name)))
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			assertContains := func(page string, markers ...string) {
				t.Helper()
				body := read(page)
				for _, marker := range markers {
					if !strings.Contains(body, marker) {
						t.Errorf("%s is missing %q", page, marker)
					}
				}
			}

			assertContains("index.html", "Harbor &amp; Coast", "Tide &amp; Maps",
				`href="./tide-and-maps/"`, `href="./about/"`, "About &amp; Contact",
				`href="./podcast.xml"`, `href="./page2.html"`, "Pinned")
			if item.ID != "folio" {
				assertContains("index.html", "A careful look at the harbor &amp; the tide.")
			}
			index := read("index.html")
			lead, latest := strings.Index(index, "Tide &amp; Maps"), strings.Index(index, "Harbor reference")
			if lead < 0 || latest < 0 || lead > latest || strings.Contains(index, "Entry 11") {
				t.Error("homepage lost its pinned order or includes an article from page two")
			}
			assertContains("page2.html", "Entry 11", `rel="prev" href="./"`)
			assertContains("archive.html", "January 2026", "December 2025", "Entry 11")
			assertContains("tags.html", "Research &amp; Notes", `href="./research.html"`)
			if strings.Contains(read("tags.html"), "unused.html") || strings.Contains(read("tags.html"), "private-topic.html") {
				t.Error("tag index contains a link without a corresponding tag page")
			}
			assertContains("research.html", "Research &amp; Notes", "Tide &amp; Maps")
			assertContains("about/index.html", "About this site.", `href="../assets/base.css"`)
			assertContains("tide-and-maps/index.html", "Tide &amp; Maps", "<strong>careful</strong>",
				`src="./harbor.ogg"`, `href="./walk%20notes.txt"`, `href="../research.html"`)
			if strings.Count(read("tide-and-maps/index.html"), "<img ") != 1 {
				t.Error("article repeats its inline cover image")
			}
			assertContains("resource/index.html", `src="./library.webp"`)
			assertContains("tide-and-maps/walk notes.txt", "A map of the walk.")
			if read("assets/base.css") == "" || read("assets/style.css") == "" {
				t.Error("public CSS is empty")
			}
			switch item.ID {
			case "folio":
				assertContains("index.html", `src="./first/harbor.webp"`)
			case "notebook":
				assertContains("index.html", "Browse by topic")
			case "airwaves":
				assertContains("index.html", `src="./first/harbor.ogg"`, "00:00:05")
			case "linkshelf":
				assertContains("index.html", `href="https://example.org/maps?q=harbor&amp;view=1"`, `class="destination">example.org`)
			}
		})
	}
}

func TestKinPageTemplateVerificationChecksBothLayers(t *testing.T) {
	root, cleanup, err := ExtractBuiltin("gazette")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	for _, name := range []string{"template.json", "templates/base.html", "templates/home.html", "assets/base.css", "assets/style.css"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(root, filepath.FromSlash(name))
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Error(err)
				}
			})
			lineEndingVariant := bytes.ReplaceAll(normalizeTemplateText(data), []byte("\n"), []byte("\r\n"))
			if err := os.WriteFile(path, lineEndingVariant, 0600); err != nil {
				t.Fatal(err)
			}
			if err := Verify(root); err != nil {
				t.Fatalf("rejected the CRLF version: %v", err)
			}
			if err := os.WriteFile(path, append(data, ' '), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Verify(root); err == nil {
				t.Fatal("accepted modified template files")
			}
		})
	}
}

func kinPageInstallFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	dir := os.DirFS(root)
	files := make(map[string]string)
	err := fs.WalkDir(dir, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(dir, name)
		files[name] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestKinPageLegacyDigestsAreCompleteAndTreesRemoved(t *testing.T) {
	for _, retired := range []string{"builtins/kinpage/v1", "builtins/kinpage/v2"} {
		if _, err := fs.Stat(bundled, retired); err == nil {
			t.Fatalf("retired template tree %s should not be embedded", retired)
		}
	}
	if len(kinpageLegacyVersions) != 2 {
		t.Fatalf("expected 2 legacy KinPage versions (v2, v1), got %d", len(kinpageLegacyVersions))
	}
	checkDigest := func(label, d string) {
		t.Helper()
		if len(d) != 64 {
			t.Fatalf("%s digest has invalid length %d", label, len(d))
		}
		if _, err := hex.DecodeString(d); err != nil {
			t.Fatalf("%s digest is not hex: %v", label, err)
		}
	}
	for _, ver := range kinpageLegacyVersions {
		if len(ver.commonTemplates) == 0 || len(ver.commonAssets) == 0 {
			t.Fatalf("%s missing common digests", ver.name)
		}
		for rel, d := range ver.commonTemplates {
			checkDigest(ver.name+"/common/templates/"+rel, d)
		}
		for rel, d := range ver.commonAssets {
			checkDigest(ver.name+"/common/assets/"+rel, d)
		}
		for _, item := range templatecatalog.KinPage() {
			theme, ok := ver.themes[item.ID]
			if !ok {
				t.Fatalf("%s missing theme %s", ver.name, item.ID)
			}
			if len(theme.metaDigests) != 2 {
				t.Fatalf("%s/%s expected 2 metadata digests, got %d", ver.name, item.ID, len(theme.metaDigests))
			}
			for i, d := range theme.metaDigests {
				checkDigest(fmt.Sprintf("%s/%s/meta[%d]", ver.name, item.ID, i), d)
			}
			for rel, d := range theme.templates {
				checkDigest(ver.name+"/"+item.ID+"/templates/"+rel, d)
			}
			for rel, d := range theme.assets {
				checkDigest(ver.name+"/"+item.ID+"/assets/"+rel, d)
			}
		}
	}
}

func TestKinPageLegacyInstallUpgradesToV3OnRender(t *testing.T) {
	v3Root, v3Cleanup, err := ExtractBuiltin("gazette")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v3Cleanup)
	v3Files := kinPageInstallFiles(t, v3Root)

	// Construct a synthetic legacy install and register its digests to verify
	// Verify + PrepareForRender upgrade path without keeping v1/v2 trees embedded.
	legacyRoot := t.TempDir()
	meta := []byte(`{"name":"Gazette","author":"KinPage contributors","version":"2.0.0","buildNumber":2}`)
	tplBody := []byte("<!-- legacy v2 template -->\n")
	cssBody := []byte("/* legacy v2 css */\n")
	if err := os.MkdirAll(filepath.Join(legacyRoot, "templates"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(legacyRoot, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyRoot, "template.json"), meta, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyRoot, "templates", "home.html"), tplBody, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyRoot, "assets", "style.css"), cssBody, 0600); err != nil {
		t.Fatal(err)
	}
	original := kinPageInstallFiles(t, legacyRoot)

	saved := kinpageLegacyVersions
	kinpageLegacyVersions = append([]kinpageLegacyVersion{{
		name:            "v2-test",
		commonTemplates: map[string]string{},
		commonAssets:    map[string]string{},
		themes: map[string]kinpageLegacyTheme{
			"gazette": {
				metaDigests: []string{templateTextDigest(meta)},
				templates:   map[string]string{"home.html": templateTextDigest(tplBody)},
				assets:      map[string]string{"style.css": templateTextDigest(cssBody)},
			},
		},
	}}, saved...)
	t.Cleanup(func() { kinpageLegacyVersions = saved })

	if err := Verify(legacyRoot); err != nil {
		t.Fatalf("rejected verified legacy install: %v", err)
	}
	renderDir, cleanup, err := PrepareForRender(legacyRoot)
	if err != nil {
		t.Fatalf("PrepareForRender failed on legacy install: %v", err)
	}
	defer func() {
		cleanup()
		if _, err := os.Stat(renderDir); !os.IsNotExist(err) {
			t.Errorf("temporary render directory not cleaned up: %v", err)
		}
	}()
	if renderDir == legacyRoot || !maps.Equal(kinPageInstallFiles(t, renderDir), v3Files) {
		t.Fatal("expected PrepareForRender to return an isolated v3 copy for legacy installs")
	}
	if !maps.Equal(kinPageInstallFiles(t, legacyRoot), original) {
		t.Fatal("PrepareForRender modified the legacy install directory")
	}

	// Tampering with a legacy file must be rejected.
	if err := os.WriteFile(filepath.Join(legacyRoot, "assets", "style.css"), append(cssBody, ' '), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(legacyRoot); err == nil {
		t.Fatal("accepted tampered legacy install")
	}
}

func TestKinPageMixedVersionsRejected(t *testing.T) {
	root, cleanup, err := ExtractBuiltin("gazette")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)

	v3Meta, err := os.ReadFile(filepath.Join(root, "template.json"))
	if err != nil {
		t.Fatal(err)
	}
	v2Meta := bytes.Replace(bytes.Replace(v3Meta, []byte(`"3.0.0"`), []byte(`"2.0.0"`), 1), []byte(`"buildNumber": 3`), []byte(`"buildNumber": 2`), 1)
	if err := os.WriteFile(filepath.Join(root, "template.json"), v2Meta, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(root); err == nil {
		t.Fatal("accepted v2 template.json with v3 files")
	}
}

func TestGridStagePublicSiteGeneratesThumbnails(t *testing.T) {
	source, cleanup, err := ExtractBuiltin("grid")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	now := time.Date(2026, time.January, 10, 12, 0, 0, 0, time.UTC)
	site := store.Site{ID: "grid-site", Name: "Harbor Grid", Created: now}
	articles := []store.Article{{
		ID: "photo-1", SiteID: site.ID, Title: "Dawn Pier",
		Content:     "![Harbor](harbor.webp)",
		Created:     now,
		Attachments: []string{"harbor.webp"},
	}}
	root := t.TempDir()
	dir := filepath.Join(root, "attachments", site.ID, "photo-1")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := previewMedia.ReadFile("previewmedia/harbor.webp")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "harbor.webp"), data, 0600); err != nil {
		t.Fatal(err)
	}
	public := t.TempDir()
	if err := publisher.StagePublicSite(public, site, articles, source, root); err != nil {
		t.Fatal(err)
	}
	thumb := filepath.Join(public, "photo-1", "_grid.jpg")
	info, err := os.Stat(thumb)
	if err != nil || info.Size() == 0 {
		t.Fatalf("expected non-empty _grid.jpg at %s, err=%v", thumb, err)
	}
}
