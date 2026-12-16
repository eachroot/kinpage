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

func verifyKinPage(root string, metadata []byte) error {
	metadata = normalizeTemplateText(metadata)
	for _, version := range kinpageVersions {
		for _, item := range templatecatalog.KinPage() {
			source := version + "/" + item.ID
			expected, err := bundled.ReadFile(source + "/template.json")
			if err != nil {
				return err
			}
			expected = normalizeTemplateText(expected)
			// The two shipped revisions also exist with the pre-EachRoot author
			// spelling. Match only that exact variant, never arbitrary JSON edits.
			if !bytes.Equal(metadata, expected) {
				if version != "builtins/kinpage/v1" && version != "builtins/kinpage/v2" {
					continue
				}
				expected = bytes.Replace(expected, []byte(`"author": "KinPage contributors"`), []byte(`"author": "Kinpage contributors"`), 1)
			}
			if bytes.Equal(metadata, expected) {
				return verifyKinPageFiles(root, version, source)
			}
		}
	}
	return errors.New("模板信息与已验证版本不同")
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
