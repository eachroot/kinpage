package nostrcomments

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Decision string

const (
	Pending  Decision = ""
	Approved Decision = "approved"
	Hidden   Decision = "hidden"
)

type Record struct {
	Event    Event    `json:"event"`
	Decision Decision `json:"decision,omitempty"`
}

// Keep site archives bounded. On overflow preserve earlier moderation decisions.
const MaxRecords = 500
const maxArchiveBytes = 16 << 20

func archivePath(root, siteID string) (string, error) {
	if !filepath.IsLocal(siteID) || filepath.Base(siteID) != siteID || siteID == "." {
		return "", errors.New("评论归档的站点标识无效")
	}
	return filepath.Join(root, "integrations", "nostr-comments", siteID+".json"), nil
}

func LoadRecords(root, siteID string) ([]Record, error) {
	path, err := archivePath(root, siteID)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxArchiveBytes {
		return nil, errors.New("Nostr 评论归档文件无效")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var records []Record
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("读取 Nostr 评论归档失败：%w", err)
	}
	return records, nil
}

func SaveRecords(root, siteID string, records []Record) error {
	path, err := archivePath(root, siteID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(records)
	if err != nil {
		return err
	}
	if len(data) > maxArchiveBytes {
		return errors.New("评论归档已达到容量上限")
	}
	return replaceFile(path, data)
}

func replaceFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".nostr-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
