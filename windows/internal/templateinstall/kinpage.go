package templateinstall

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"windows/internal/templatecatalog"
)

const kinpageCurrentVersion = "builtins/kinpage/v3"

func kinpageLatest() string { return kinpageCurrentVersion }

func kinpageSource(id string) string {
	for _, item := range templatecatalog.KinPage() {
		if item.ID == id {
			return kinpageLatest() + "/" + id
		}
	}
	return ""
}

// LF-normalized files that changed after v0.2.0 (d80e4a8). Apply all
// overrides together so mixed revisions cannot pass file by file.
var kinpage020Digests = map[string]string{
	"v1/common/templates/blog.html":    "e70fa528d8d3ddc6ac40a71730fa6224fea738c9be83c795daf54d112952c87c",
	"v2/common/templates/blog.html":    "e70fa528d8d3ddc6ac40a71730fa6224fea738c9be83c795daf54d112952c87c",
	"v1/linkshelf/templates/home.html": "44d7bda7ddbf61ab27c473fa07a07733aa18cf9e384312868d0dba7f0989a993",
	"v2/linkshelf/templates/home.html": "823eb4874014a41952c7213948d3e744853dc46eae3bc58e96a28393f98e9c4c",
	"v2/linkshelf/assets/style.css":    "6bab7f8575454da8829083ed1d3e37c526422bdc1a1fb40b9704431047776fd7",
}

func verifyKinPage(root string, metadata []byte) (string, error) {
	metadata = normalizeTemplateText(metadata)
	for _, item := range templatecatalog.KinPage() {
		source := kinpageCurrentVersion + "/" + item.ID
		expected, err := bundled.ReadFile(source + "/template.json")
		if err != nil {
			return "", err
		}
		if bytes.Equal(metadata, normalizeTemplateText(expected)) {
			return "", verifyKinPageFiles(root, kinpageCurrentVersion, source)
		}
	}
	return verifyKinPageLegacy(root, templateTextDigest(metadata))
}

func verifyKinPageLegacy(root, metaDigest string) (string, error) {
	for _, ver := range kinpageLegacyVersions {
		for _, item := range templatecatalog.KinPage() {
			theme, ok := ver.themes[item.ID]
			if !ok || !slices.Contains(theme.metaDigests, metaDigest) {
				continue
			}
			// Match exact v1/v2 files first, then the v0.2.0 file-override revision
			// when using the historical v0.2.0 metadata digest (metaDigests[1]).
			if err := verifyKinPageDigestLayer(root, ver, item.ID, theme, false); err == nil {
				return kinpageCurrentVersion + "/" + item.ID, nil
			}
			if len(theme.metaDigests) > 1 && metaDigest == theme.metaDigests[1] {
				if err := verifyKinPageDigestLayer(root, ver, item.ID, theme, true); err == nil {
					return kinpageCurrentVersion + "/" + item.ID, nil
				}
			}
			return "", errors.New("模板文件与已验证版本不同")
		}
	}
	return "", errors.New("模板信息与已验证版本不同")
}

func verifyKinPageDigestLayer(root string, ver kinpageLegacyVersion, id string, theme kinpageLegacyTheme, use020 bool) error {
	templates := maps.Clone(ver.commonTemplates)
	maps.Copy(templates, theme.templates)
	assets := maps.Clone(ver.commonAssets)
	maps.Copy(assets, theme.assets)
	if use020 {
		applyKinPage020Overrides(templates, ver.name, id, "templates")
		applyKinPage020Overrides(assets, ver.name, id, "assets")
	}
	if err := verifyFiles(filepath.Join(root, "templates"), templates); err != nil {
		return err
	}
	return verifyFiles(filepath.Join(root, "assets"), assets)
}

func applyKinPage020Overrides(files map[string]string, ver, id, kind string) {
	for rel := range files {
		if d, ok := kinpage020Digests[ver+"/common/"+kind+"/"+rel]; ok {
			files[rel] = d
		}
		if d, ok := kinpage020Digests[ver+"/"+id+"/"+kind+"/"+rel]; ok {
			files[rel] = d
		}
	}
}

func verifyKinPageFiles(root, version, source string) error {
	for _, name := range []string{"templates", "assets"} {
		files := map[string]string{}
		for _, dir := range []string{version + "/common/" + name, source + "/" + name} {
			err := fs.WalkDir(bundled, dir, func(file string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				data, err := bundled.ReadFile(file)
				if err != nil {
					return err
				}
				files[strings.TrimPrefix(file, dir+"/")] = templateTextDigest(data)
				return nil
			})
			if err != nil {
				return err
			}
		}
		if err := verifyFiles(filepath.Join(root, name), files); err != nil {
			return err
		}
	}
	return nil
}
