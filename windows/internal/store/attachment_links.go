package store

import (
	"net/url"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// AttachmentLinkRanges returns byte ranges in source order for the editor and
// the on-disk draft. Link labels, example code and external URLs are untouched.
func AttachmentLinkRanges(content, name string) []text.Segment {
	if name == "" || !strings.Contains(content, "[") {
		return nil
	}
	source := []byte(content)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	// Goldmark destinations are slices of source. Index by their first byte to
	// handle repeated links and references to a shared definition only once.
	targets := make(map[*byte]int)
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if link, ok := node.(*ast.Link); ok && entering && len(link.Destination) > 0 {
			raw := strings.TrimPrefix(string(link.Destination), "./")
			decoded, _ := url.PathUnescape(raw)
			if raw == name || decoded == name {
				targets[&link.Destination[0]] = len(link.Destination)
			}
		}
		return ast.WalkContinue, nil
	})
	if len(targets) == 0 {
		return nil
	}
	var ranges []text.Segment
	for i := range source {
		if n := targets[&source[i]]; n != 0 {
			ranges = append(ranges, text.NewSegment(i, i+n))
		}
	}
	return ranges
}

func renameAttachmentLinks(content, original, replacement string) string {
	ranges := AttachmentLinkRanges(content, original)
	if len(ranges) == 0 {
		return content
	}
	var out strings.Builder
	start := 0
	for _, r := range ranges {
		out.WriteString(content[start:r.Start])
		out.WriteString(replacement)
		start = r.Stop
	}
	out.WriteString(content[start:])
	return out.String()
}
