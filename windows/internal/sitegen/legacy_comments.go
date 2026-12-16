package sitegen

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"windows/internal/store"
)

// WithoutKinpinComments filters the rendering copy only. Imported sites do not
// use custom code. The flag lets site settings explain omitted legacy scripts.
func WithoutKinpinComments(site store.Site) (store.Site, bool) {
	if site.Imported {
		return site, false
	}
	removed := false
	filter := func(enabled bool, code *string) {
		if enabled && *code != "" {
			if clean := stripKinpinComments(*code); clean != *code {
				*code = clean
				removed = true
			}
		}
	}
	filter(site.CustomCodeHeadEnabled, &site.CustomCodeHead)
	filter(site.CustomCodeBodyStartEnabled, &site.CustomCodeBodyStart)
	filter(site.CustomCodeBodyEndEnabled, &site.CustomCodeBodyEnd)
	return site, removed
}

// Use token boundaries to preserve the original bytes of every other snippet,
// including HTML comments and strings inside inline scripts.
func stripKinpinComments(code string) string {
	tokens := html.NewTokenizer(strings.NewReader(code))
	var out strings.Builder
	offset, keep, pending := 0, 0, -1
	for {
		kind := tokens.Next()
		start := offset
		offset += len(tokens.Raw())
		switch kind {
		case html.ErrorToken:
			if keep == 0 {
				return code
			}
			out.WriteString(code[keep:])
			return out.String()
		case html.StartTagToken, html.SelfClosingTagToken:
			if !isKinpinCommentsScript(tokens.Token()) {
				continue
			}
			pending = start
			if kind == html.StartTagToken {
				continue
			}
			tokens.NextIsNotRawText()
		case html.EndTagToken:
			if pending < 0 || tokens.Token().Data != "script" {
				continue
			}
		default:
			continue
		}
		out.WriteString(code[keep:pending])
		keep, pending = offset, -1
	}
}

func isKinpinCommentsScript(token html.Token) bool {
	if token.Data != "script" {
		return false
	}
	for _, attr := range token.Attr {
		if attr.Key != "src" {
			continue
		}
		src, err := url.Parse(strings.TrimSpace(attr.Val))
		if err != nil || src.User != nil {
			return false
		}
		retired := (strings.EqualFold(src.Hostname(), "pin.ethna.me") && src.EscapedPath() == "/comments.js") ||
			(strings.EqualFold(src.Hostname(), "comments.ethna.me") && src.EscapedPath() == "/v1/comments.js")
		if !retired {
			return false
		}
		switch src.Scheme {
		case "https", "":
			return src.Port() == "" || src.Port() == "443"
		case "http":
			return src.Port() == "" || src.Port() == "80"
		}
		return false
	}
	return false
}
