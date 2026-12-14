package nostrcomments

import (
	"bytes"
	"cmp"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const AssetsPath = "kinpage-plugins/nostr-comments"

//go:embed web/comments.js web/LICENSE-noble-curves.txt web/LICENSE-noble-hashes.txt
var webAssets embed.FS

const widgetScript = `<script src="../` + AssetsPath + `/comments.js" defer></script>
`

var panel = template.Must(template.New("panel").Parse(`
<section class="kinpage-comments" id="nostr-comments" aria-labelledby="nostr-comments-title" data-kinpage-comments>
  <h2 id="nostr-comments-title">Nostr comments</h2>
  <ol data-comments>{{template "comments" .Threads}}</ol>
  <p data-no-comments {{if .Threads}}hidden{{end}}>No comments yet.</p>
  <p data-relay-status aria-live="polite"></p>
  <form hidden>
    <p data-reply-label></p>
    <button type="button" data-clear-reply hidden>Cancel reply</button>
    <label>Comment<textarea name="comment" rows="3" maxlength="4000" required></textarea></label>
    <button type="submit">Sign and send</button>
    <button type="button" data-discard hidden>Edit comment</button>
  </form>
  <p data-comment-status role="status"></p>
  {{if .Link}}<p data-comment-alternate><a href="{{.Link}}#nostr-comments">Open the HTTPS article to comment</a></p>{{end}}
  <script type="application/json" data-comment-config>{{.Config}}</script>
</section>
{{define "comments"}}{{range .}}
<li data-event-id="{{.ID}}"><span title="{{.Author}}">{{.ShortAuthor}}</span>
<time datetime="{{.Timestamp}}">{{.Date}}</time><p>{{.Content}}</p>
{{if .Replies}}<ol>{{template "comments" .Replies}}</ol>{{end}}</li>{{end}}{{end}}
`))

type publicConfig struct {
	Version int      `json:"version"`
	Topic   string   `json:"topic"`
	Relay   string   `json:"relay"`
	Archive []Event  `json:"archive"`
	Hidden  []string `json:"hidden"`
}

type displayedComment struct {
	ID, Author, ShortAuthor, Timestamp, Date, Content string
	Replies                                           []displayedComment
}

func Stage(dir string, config Config, articleBase string, articleIDs []string, records []Record) error {
	if len(articleIDs) == 0 {
		return nil
	}
	cfg, err := Normalize(config)
	if err != nil {
		return err
	}
	if cfg.Root == "" || cfg.Relay == "" {
		return errors.New("Nostr 评论需要固定标识和中继")
	}
	if articleBase == "" {
		articleBase = cfg.Root
	}
	// Verify archived signatures once before building each article's public data.
	grouped := map[string][]Record{}
	for _, record := range records {
		topic := record.Event.Tag("I")
		if (record.Decision == Approved || record.Decision == Hidden) &&
			record.Event.InThread(topic) && record.Event.ValidSignature() {
			grouped[topic] = append(grouped[topic], record)
		}
	}
	assets := filepath.Join(dir, AssetsPath)
	if err := os.MkdirAll(assets, 0755); err != nil {
		return err
	}
	files, err := webAssets.ReadDir("web")
	if err != nil {
		return err
	}
	for _, entry := range files {
		data, err := webAssets.ReadFile("web/" + entry.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(assets, entry.Name())
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return errors.New("Nostr 评论资源路径已被站点占用")
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
	}
	for _, id := range articleIDs {
		if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
			return errors.New("文章标识无效")
		}
		topic := cfg.Topic(id)
		article := filepath.Join(dir, id)
		link := articleBase + url.PathEscape(id) + "/"
		if err := stageArticle(article, topic, cfg.Relay, link, grouped[topic]); err != nil {
			return fmt.Errorf("生成文章评论区失败（%s）：%w", id, err)
		}
	}
	return nil
}

func stageArticle(dir, topic, relay, link string, records []Record) error {
	config := publicConfig{Version: 1, Topic: topic, Relay: relay, Archive: []Event{}, Hidden: []string{}}
	for _, record := range records {
		if record.Decision == Hidden {
			config.Hidden = append(config.Hidden, record.Event.ID)
		} else {
			config.Archive = append(config.Archive, record.Event)
		}
	}
	slices.Sort(config.Hidden)
	slices.SortFunc(config.Archive, func(a, b Event) int {
		if order := cmp.Compare(a.CreatedAt, b.CreatedAt); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}
	var section bytes.Buffer
	// encoding/json escapes HTML-sensitive characters in the JSON data block.
	err = panel.Execute(&section, struct {
		Config  template.JS
		Threads []displayedComment
		Link    string
	}{template.JS(configJSON), displayThreads(config.Archive), link})
	if err != nil {
		return err
	}
	page := filepath.Join(dir, "index.html")
	rendered, err := os.ReadFile(page)
	if err != nil {
		return err
	}
	articleEnd, bodyEnd, err := insertionPoints(rendered)
	if err != nil {
		return err
	}
	body := make([]byte, 0, len(rendered)+section.Len()+len(widgetScript))
	body = append(body, rendered[:articleEnd]...)
	body = append(body, section.Bytes()...)
	body = append(body, rendered[articleEnd:bodyEnd]...)
	body = append(body, widgetScript...)
	body = append(body, rendered[bodyEnd:]...)
	// Staged HTML may be a hard link to the build cache. Replace the entry.
	if err := replaceFile(page, body); err != nil {
		return err
	}
	archive, err := json.Marshal(config.Archive)
	if err != nil {
		return err
	}
	return replaceFile(filepath.Join(dir, "comments.json"), archive)
}

func displayThreads(events []Event) []displayedComment {
	byID := map[string]Event{}
	for _, event := range events {
		byID[event.ID] = event
	}
	children := map[string][]Event{}
	for _, event := range events {
		parent := event.Tag("e")
		if parent == "" || event.RepliesTo(byID[parent]) {
			children[parent] = append(children[parent], event)
		}
	}
	var build func(string, int) []displayedComment
	build = func(parent string, depth int) []displayedComment {
		if depth > 8 {
			return nil
		}
		var rows []displayedComment
		for _, event := range children[parent] {
			date := time.Unix(event.CreatedAt, 0).UTC()
			rows = append(rows, displayedComment{
				ID: event.ID, Author: event.PubKey, ShortAuthor: event.PubKey[:12], Content: event.Content,
				Timestamp: date.Format(time.RFC3339), Date: date.Format("2006-01-02"), Replies: build(event.ID, depth+1),
			})
		}
		return rows
	}
	return build("", 0)
}

// Match actual tags, not text such as "</body>" inside a template script.
func insertionPoints(page []byte) (int, int, error) {
	tokenizer := html.NewTokenizer(bytes.NewReader(page))
	offset, depth, articleEnd := 0, 0, 0
	inBody := false
	for {
		kind := tokenizer.Next()
		start := offset
		offset += len(tokenizer.Raw())
		if kind == html.ErrorToken {
			if err := tokenizer.Err(); err != io.EOF {
				return 0, 0, err
			}
			return 0, 0, errors.New("模板缺少可放置评论的文章区或 body 结束标签")
		}
		if kind != html.StartTagToken && kind != html.EndTagToken {
			continue
		}
		token := tokenizer.Token()
		if token.Data == "body" {
			inBody = kind == html.StartTagToken
			if !inBody && articleEnd != 0 {
				return articleEnd, start, nil
			}
		}
		if !inBody || articleEnd != 0 || token.Data != "article" {
			continue
		}
		if kind == html.EndTagToken {
			if depth > 0 {
				depth--
				if depth == 0 {
					articleEnd = offset
				}
			}
		} else if depth > 0 || slices.ContainsFunc(token.Attr, func(a html.Attribute) bool {
			return a.Key == "class" && slices.Contains(strings.Fields(a.Val), "reading")
		}) {
			depth++
		}
	}
}
