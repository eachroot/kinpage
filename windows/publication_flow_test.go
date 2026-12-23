package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/html"

	"windows/internal/store"
)

// Capture exactly the directory handed to Kubo, before the worker cleans it up.
type snapshotNode struct {
	dir       string
	publishes int
}

func (*snapshotNode) EnsureKey(string) (string, error) { return queueTestIPNS, nil }
func (*snapshotNode) LookupKey(string) (string, error) { return queueTestIPNS, nil }

func (n *snapshotNode) Add(dir string) (string, error) {
	return queueTestCID, os.CopyFS(n.dir, os.DirFS(dir))
}

func (n *snapshotNode) PublishOnline(_, cid string) (string, error) {
	n.publishes++
	if cid != queueTestCID {
		return "", fmt.Errorf("publishing unexpected root %q", cid)
	}
	return queueTestIPNS, nil
}

func publishTestArticle(t *testing.T, lib *Library, article store.Article) (store.PublishJob, string) {
	t.Helper()
	node := &snapshotNode{dir: t.TempDir()}
	lib.publishNode = node
	task, err := lib.EnqueueSitePublication(article.SiteID, article.ID)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	lib.publicationChanged = func() {
		if job, ok := lib.store.PublishJob(task.TaskID); ok && job.Task.Status.Done() {
			cancel()
		}
	}
	lib.runPublicationQueue(ctx)
	job, ok := lib.store.PublishJob(task.TaskID)
	if !ok || !job.Task.Status.Done() || node.publishes != 1 || job.Task.Result == nil || job.Task.Result.CID != queueTestCID {
		t.Fatalf("expected a terminal task with one IPNS receipt, got %d publishes, status %q, failure %+v", node.publishes, job.Task.Status, job.Task.Failure)
	}
	return job, node.dir
}

func TestPublicationQueueHandlesKinPinHTTPResponses(t *testing.T) {
	for _, tc := range []struct {
		name         string
		syncStatus   int
		queryStatus  int
		wantQueries  int32
		wantVerified bool
	}{
		{"retired during sync", http.StatusGone, http.StatusGone, 0, false},
		{"retired during verification", http.StatusAccepted, http.StatusGone, 1, false},
		{"uncertain sync then verified", http.StatusServiceUnavailable, http.StatusOK, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lib, _, site, article := nostrTrialSite(t, "https://journal.example", "")
			var syncs, queries atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "POST /api/v1/sites/journal/sync":
					syncs.Add(1)
					w.WriteHeader(tc.syncStatus)
					fmt.Fprint(w, `{"status":"syncing"}`)
				case "GET /api/v1/sites/journal":
					queries.Add(1)
					w.WriteHeader(tc.queryStatus)
					fmt.Fprintf(w, `{"status":"ready","current":{"path":"/ipfs/%s","verifiedAt":"2026-01-01T00:00:00Z"}}`, queueTestCID)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			if err := lib.ConfigureKinPin(site.ID, server.URL, "journal", "", "test-token"); err != nil {
				t.Fatal(err)
			}
			job, _ := publishTestArticle(t, lib, article)
			if tc.syncStatus == http.StatusGone && job.VerifyUntil != 0 {
				t.Fatal("started a verification window for an already retired endpoint")
			}
			if syncs.Load() != 1 || queries.Load() != tc.wantQueries {
				t.Fatalf("syncs=%d queries=%d, want 1 and %d", syncs.Load(), queries.Load(), tc.wantQueries)
			}
			if tc.wantVerified {
				if job.Task.Status != store.PublishCompleted || job.Task.Result.Hosted == nil || job.Task.Result.Hosted.CID != queueTestCID {
					t.Fatalf("lost verified snapshot: %+v", job.Task)
				}
			} else if job.Task.Status != store.PublishFailed || job.Task.Failure == nil ||
				job.Task.Failure.Code != store.PublishKinPinEndpointGone || job.Task.Result.Hosted != nil {
				t.Fatalf("expected a permanent hosting failure, got %+v", job.Task)
			}
		})
	}
}

func TestPublishedCommentPanelReachableFromIndex(t *testing.T) {
	t.Run("article ID", func(t *testing.T) { checkPublishedCommentPanel(t, "") })
	t.Run("custom URL", func(t *testing.T) { checkPublishedCommentPanel(t, "field-note") })
}

func checkPublishedCommentPanel(t *testing.T, slug string) {
	t.Helper()
	lib, _, site, article := nostrTrialSite(t, "https://journal.example", "")
	path := article.ID
	if slug != "" {
		if _, err := lib.store.UpdateArticleSettings(site.ID, article.ID, slug, 0, "", false, 0); err != nil {
			t.Fatal(err)
		}
		path = slug
	}
	job, dir := publishTestArticle(t, lib, article)
	if job.Task.Status != store.PublishCompleted {
		t.Fatalf("publish failed: %+v", job.Task.Failure)
	}
	// Follow the links as a reader would, including the gateway path prefix.
	prefix := "/ipns/" + queueTestIPNS
	gateway := http.StripPrefix(prefix, http.FileServer(http.Dir(dir)))
	read := func(address *url.URL) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		gateway.ServeHTTP(w, httptest.NewRequest(http.MethodGet, address.String(), nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", address, w.Code)
		}
		return w.Body.Bytes()
	}
	index, _ := url.Parse("https://ethna.me" + prefix + "/")
	link := publishedLink(t, index, read(index), "a", "href", "/"+path+"/")
	if link.String() != job.Task.Result.ArticleURL {
		t.Fatalf("index links to %s but receipt points to %s", link, job.Task.Result.ArticleURL)
	}
	page := read(link)
	if bytes.Count(page, []byte("data-kintalk-comments")) != 1 || !bytes.Contains(page, []byte(site.NostrComments.Topic(article.ID))) {
		t.Fatal("the linked article must include one panel with its stable thread ID")
	}
	script := publishedLink(t, link, page, "script", "src", "/comments.js")
	if !bytes.Contains(read(script), []byte("[data-kintalk-comments]")) {
		t.Fatal("the linked script cannot mount the panel")
	}
	archive, _ := link.Parse("comments.json")
	if string(read(archive)) != "[]" {
		t.Fatal("expected an empty comment archive")
	}
}

func publishedLink(t *testing.T, base *url.URL, page []byte, tag, attribute, suffix string) *url.URL {
	t.Helper()
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode || node.Data != tag {
			continue
		}
		for _, attr := range node.Attr {
			if attr.Key != attribute {
				continue
			}
			link, err := base.Parse(attr.Val)
			if err == nil && link.Host == base.Host && link.Scheme == base.Scheme && strings.HasSuffix(link.Path, suffix) {
				return link
			}
		}
	}
	t.Fatalf("no %s with %s ending in %q at %s", tag, attribute, suffix, base)
	return nil
}
