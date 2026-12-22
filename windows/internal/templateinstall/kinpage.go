package templateinstall

import (
	"bytes"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"windows/internal/templatecatalog"
)

// Newest first. Keep shipped versions embedded so sites using earlier installs can still rebuild.
var kinpageVersions = []string{
	"builtins/kinpage/v2",
	"builtins/kinpage/v1",
}

func kinpageLatest() string { return kinpageVersions[0] }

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
	"builtins/kinpage/v1/common/templates/blog.html":    "e70fa528d8d3ddc6ac40a71730fa6224fea738c9be83c795daf54d112952c87c",
	"builtins/kinpage/v2/common/templates/blog.html":    "e70fa528d8d3ddc6ac40a71730fa6224fea738c9be83c795daf54d112952c87c",
	"builtins/kinpage/v1/linkshelf/templates/home.html": "44d7bda7ddbf61ab27c473fa07a07733aa18cf9e384312868d0dba7f0989a993",
	"builtins/kinpage/v2/linkshelf/templates/home.html": "823eb4874014a41952c7213948d3e744853dc46eae3bc58e96a28393f98e9c4c",
	"builtins/kinpage/v2/linkshelf/assets/style.css":    "6bab7f8575454da8829083ed1d3e37c526422bdc1a1fb40b9704431047776fd7",
}

func verifyKinPage(root string, metadata []byte) (string, error) {
	metadata = normalizeTemplateText(metadata)
	for _, version := range kinpageVersions {
		for _, item := range templatecatalog.KinPage() {
			source := version + "/" + item.ID
			expected, err := bundled.ReadFile(source + "/template.json")
			if err != nil {
				return "", err
			}
			expected = normalizeTemplateText(expected)
			if bytes.Equal(metadata, expected) {
				return "", verifyKinPageFiles(root, version, source, nil)
			}
			if version != "builtins/kinpage/v1" && version != "builtins/kinpage/v2" {
				continue
			}
			previous := bytes.Replace(expected, []byte(`"author": "KinPage contributors"`), []byte(`"author": "Kinpage contributors"`), 1)
			if !bytes.Equal(metadata, previous) {
				continue
			}
			// Some installs already have current files with the old author.
			if err := verifyKinPageFiles(root, version, source, nil); err == nil {
				return "", nil
			}
			if err := verifyKinPageFiles(root, version, source, kinpage020Digests); err != nil {
				return "", err
			}
			return source, nil
		}
	}
	return "", errors.New("模板信息与已验证版本不同")
}

func verifyKinPageFiles(root, version, source string, overrides map[string]string) error {
	for _, name := range []string{"templates", "assets"} {
		files := map[string]string{}
		for _, dir := range []string{version + "/common/" + name, source + "/" + name} {
			err := fs.WalkDir(bundled, dir, func(file string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				digest, ok := overrides[file]
				if !ok {
					data, err := bundled.ReadFile(file)
					if err != nil {
						return err
					}
					digest = templateTextDigest(data)
				}
				files[strings.TrimPrefix(file, dir+"/")] = digest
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
