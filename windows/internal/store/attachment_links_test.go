package store

import "testing"

func TestRenameAttachmentLinks(t *testing.T) {
	const content = "[播放](<clip 1.mp4>) [clip](./clip%201.mp4 \"title\")\n\n[clip][p] [again][p]\n\n[p]: clip%201.mp4"
	const unchanged = "\n\n[external](https://example.test/clip%201.mp4) `[example](clip%201.mp4)`\n\n~~~\n[another](<clip 1.mp4>)\n~~~"
	const want = "[播放](<compressed.mp4>) [clip](compressed.mp4 \"title\")\n\n[clip][p] [again][p]\n\n[p]: compressed.mp4"
	if got := renameAttachmentLinks(content+unchanged, "clip 1.mp4", "compressed.mp4"); got != want+unchanged {
		t.Fatalf("unexpected rewrite: %q", got)
	}
}
