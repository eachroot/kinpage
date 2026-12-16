package sitegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"windows/internal/store"
)

func TestStripKinpinCommentsOnlyRemovesLegacyScripts(t *testing.T) {
	const old = `<script defer src="https://pin.ethna.me/comments.js?v=2#comment" data-slug="blog" data-site="demo"></script>`
	const keep = `<!--` + old + `-->
<script>const sample = "<script src='https://pin.ethna.me/comments.js'>"</script>
<script src="https://pin.ethna.me/app.js"></script>
<script src="https://pin.ethna.me.example/comments.js"></script>
<script src="https://other.example/comments.js"></script>
<script src="https://pin.ethna.me:9443/comments.js"></script>
<script src="https://pin.ethna.me/comments.js.map"></script>
<script src="https://cdn.eachroot.com/kintalk/v1/comments.js"></script>
<script src="https://comments.ethna.me.example/v1/comments.js"></script>
<a href="https://pin.ethna.me/comments.js">link</a>`
	for _, tag := range []string{
		`<script src="https://comments.ethna.me/v1/comments.js?version=1"></script>`,
		old, `<SCRIPT SRC='//PIN.ETHNA.ME/comments.js'>fallback</SCRIPT>`,
		`<script src=https://pin.ethna.me:443/comments.js></script>`,
		`<script src="http://pin.ethna.me/comments.js"></script>`,
		`<script src="//pin.ethna.me/comments.js" />`,
	} {
		input := "原样\r\n" + tag + keep + old
		if got := stripKinpinComments(input); got != "原样\r\n"+keep {
			t.Errorf("unexpected change for %s: %s", tag, got)
		}
	}
	if got := stripKinpinComments(`<script src="https://pin.ethna.me/comments.js">incomplete`); got == "" {
		t.Fatal("discarded an incomplete snippet")
	}
}

func TestKinpinFilterBeforeRenderingCustomCode(t *testing.T) {
	const old = `<script src="https://pin.ethna.me/comments.js"></script>`
	site := store.Site{
		ID: "site", Name: "Example",
		CustomCodeHeadEnabled: true, CustomCodeHead: old + "<!--head-->",
		CustomCodeBodyStartEnabled: true, CustomCodeBodyStart: old + "<!--start-->",
		CustomCodeBodyEndEnabled: true, CustomCodeBodyEnd: "<!--end-->" + old,
	}
	// HTML comments may be stripped by html/template, so assert the exact
	// snippets on the render copy as well as the absence of live scripts.
	clean, changed := WithoutKinpinComments(site)
	if !changed || clean.CustomCodeHead != "<!--head-->" || clean.CustomCodeBodyStart != "<!--start-->" || clean.CustomCodeBodyEnd != "<!--end-->" {
		t.Fatal("expected all three enabled custom code slots to be filtered")
	}
	for _, render := range []func(string) error{
		func(dir string) error { return Render(dir, site, nil) },
		func(dir string) error { return RenderIndexOnly(dir, site, nil, "") },
	} {
		dir := t.TempDir()
		if err := render(dir); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil || strings.Contains(string(data), "pin.ethna.me/comments.js") {
			t.Fatalf("legacy script was rendered: %v", err)
		}
	}
	site.Imported = true
	if _, changed := WithoutKinpinComments(site); changed {
		t.Fatal("imported custom code is not published")
	}
	site.Imported = false
	site.CustomCodeHeadEnabled, site.CustomCodeBodyStartEnabled, site.CustomCodeBodyEndEnabled = false, false, false
	if _, changed := WithoutKinpinComments(site); changed {
		t.Fatal("disabled custom code is not published")
	}
}
