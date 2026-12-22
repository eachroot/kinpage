package templateinstall

import (
	"bytes"
	"encoding/json"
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

// The metadata and four distinct changed files come from v0.2.0 (d80e4a8).
// Both versions shipped identical common/templates/blog.html. Join the fixture
// lines without adding a newline so the final bytes also match the tag.
func TestReleasedKinPageInstallsStillVerify(t *testing.T) {
	data, err := os.ReadFile("testdata/kinpage-v0.2.0.json")
	if err != nil {
		t.Fatal(err)
	}
	var released map[string]string
	if err := json.Unmarshal(data, &released); err != nil || len(released) != 16 {
		t.Fatalf("incomplete release fixtures: %d, %v", len(released), err)
	}
	data, err = os.ReadFile("testdata/kinpage-v0.2.0-files.json")
	if err != nil {
		t.Fatal(err)
	}
	var changed map[string][]string
	if err := json.Unmarshal(data, &changed); err != nil || len(changed) != 4 {
		t.Fatalf("incomplete released files: %d, %v", len(changed), err)
	}
	for key, metadata := range released {
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			version, _, _ := strings.Cut(key, "/")
			for _, source := range []string{version + "/common", key} {
				if err := extractBundled(root, "builtins/kinpage/"+source); err != nil {
					t.Fatal(err)
				}
			}
			current := kinPageInstallFiles(t, root)
			write := func(name, s string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, name), []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			// The previous test covered old metadata with current files only.
			write("template.json", metadata)
			if err := Verify(root); err != nil {
				t.Fatal(err)
			}
			write("template.json", strings.ReplaceAll(metadata, "\n", "\r\n"))
			if err := Verify(root); err != nil {
				t.Fatal(err)
			}
			write("template.json", strings.Replace(metadata, "Kinpage contributors", "Someone else", 1))
			if err := Verify(root); err == nil {
				t.Fatal("accepted modified author")
			}
			write("template.json", metadata)
			write("assets/style.css", "edited")
			if err := Verify(root); err == nil {
				t.Fatal("accepted modified assets")
			}
			write("assets/style.css", current["assets/style.css"])

			// Reconstruct the complete release, including LinkShelf's overrides.
			write("templates/blog.html", strings.Join(changed["common/templates/blog.html"], "\n"))
			for path, lines := range changed {
				if name, ok := strings.CutPrefix(path, key+"/"); ok {
					write(name, strings.Join(lines, "\n"))
				}
			}
			original := kinPageInstallFiles(t, root)
			if err := Verify(root); err != nil {
				t.Fatalf("rejected the released install: %v", err)
			}
			func() {
				dir, cleanup, err := PrepareForRender(root)
				if err != nil {
					t.Fatal(err)
				}
				defer func() {
					cleanup()
					if _, err := os.Stat(dir); !os.IsNotExist(err) {
						t.Errorf("render directory not removed: %v", err)
					}
				}()
				if dir == root || !maps.Equal(kinPageInstallFiles(t, dir), current) {
					t.Fatalf("expected an isolated copy of current %s, including its own version and assets", key)
				}
			}()
			if !maps.Equal(kinPageInstallFiles(t, root), original) {
				t.Fatal("render preparation or cleanup modified the released install")
			}

			reject := func(name, contents string) {
				t.Helper()
				write(name, contents)
				if err := Verify(root); err == nil {
					t.Errorf("verified invalid release with changed %s", name)
				}
				if _, cleanup, err := PrepareForRender(root); err == nil {
					cleanup()
					t.Errorf("prepared invalid release with changed %s", name)
				}
				if old, ok := original[name]; ok {
					write(name, old)
				} else if err := os.Remove(filepath.Join(root, name)); err != nil {
					t.Fatal(err)
				}
			}
			reject("template.json", current["template.json"])
			reject("templates/blog.html", original["templates/blog.html"]+" ")
			reject("assets/style.css", original["assets/style.css"]+" ")
			reject("templates/extra.html", "unexpected")
			if strings.HasSuffix(key, "/linkshelf") {
				reject("templates/blog.html", current["templates/blog.html"])
				reject("templates/home.html", current["templates/home.html"])
				if version == "v2" {
					reject("assets/style.css", current["assets/style.css"])
				}
			}
			for name, contents := range original {
				write(name, strings.ReplaceAll(strings.ReplaceAll(contents, "\r\n", "\n"), "\n", "\r\n"))
			}
			if err := Verify(root); err != nil {
				t.Fatalf("rejected the released install with Windows line endings: %v", err)
			}
		})
	}
}

func TestKinPageV1InstallsStillVerify(t *testing.T) {
	for _, item := range templatecatalog.KinPage() {
		t.Run(item.ID, func(t *testing.T) {
			root := t.TempDir()
			for _, source := range []string{"builtins/kinpage/v1/common", "builtins/kinpage/v1/" + item.ID} {
				if err := extractBundled(root, source); err != nil {
					t.Fatal(err)
				}
			}
			if err := Verify(root); err != nil {
				t.Fatalf("v1 template %s failed verification: %v", item.ID, err)
			}
		})
	}
}

func TestKinPageMixedVersionsRejected(t *testing.T) {
	root, cleanup, err := ExtractBuiltin("gazette")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	v1CSS, err := bundled.ReadFile("builtins/kinpage/v1/gazette/assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	// Modify v1CSS check only works once v2 differs from v1; also test v1 template.json + v2 style.css after redesign.
	// For now, verify swapping template.json with mismatched file is rejected when bytes differ.
	v1Meta, err := bundled.ReadFile("builtins/kinpage/v1/gazette/template.json")
	if err != nil {
		t.Fatal(err)
	}
	v2CSS, err := os.ReadFile(filepath.Join(root, "assets", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(normalizeTemplateText(v1CSS), normalizeTemplateText(v2CSS)) {
		if err := os.WriteFile(filepath.Join(root, "assets", "style.css"), v1CSS, 0600); err != nil {
			t.Fatal(err)
		}
		if err := Verify(root); err == nil {
			t.Fatal("accepted v2 template.json with v1 style.css")
		}
		_ = os.WriteFile(filepath.Join(root, "assets", "style.css"), v2CSS, 0600)
	}
	if err := os.WriteFile(filepath.Join(root, "template.json"), v1Meta, 0600); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(normalizeTemplateText(v1CSS), normalizeTemplateText(v2CSS)) {
		if err := Verify(root); err == nil {
			t.Fatal("accepted v1 template.json with v2 style.css")
		}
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
