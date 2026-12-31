package remoteworkspace

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"windows/internal/attachments"
	"windows/internal/localapi"
	"windows/internal/publisher"
	"windows/internal/store"
)

func startTestRelay(t *testing.T, ctx context.Context, binary string) *url.URL {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	target := &url.URL{Scheme: "http", Host: listener.Addr().String()}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, binary, "-listen", target.Host)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() {
		exited <- cmd.Wait()
		close(exited)
	}()
	t.Cleanup(func() {
		cancel()
		<-exited
	})
	probe := &http.Client{Timeout: time.Second}
	waitUntil(t, func() bool {
		select {
		case err := <-exited:
			t.Fatalf("standalone relay exited before becoming ready: %v", err)
		default:
		}
		res, err := probe.Get(target.String() + "/healthz")
		if err != nil {
			return false
		}
		_ = res.Body.Close()
		return res.StatusCode == http.StatusNoContent
	})
	return target
}

func TestPairedMobileClientRecoversSharedPublication(t *testing.T) {
	binary := os.Getenv("KINPAGE_RELAY_BINARY")
	if binary == "" {
		t.Skip("set KINPAGE_RELAY_BINARY to the compiled standalone KinLink relay executable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	dir := t.TempDir()
	root := filepath.Join(dir, "desktop")
	library, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	site, err := library.CreateSite("Field Notes", "")
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(startTestRelay(t, ctx, binary))
	var droppedPair, droppedTask atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dropPair := r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/pair") && droppedPair.CompareAndSwap(false, true)
		dropTask := r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/mobile/publish-tasks") && droppedTask.CompareAndSwap(false, true)
		if dropPair || dropTask {
			committed := httptest.NewRecorder()
			proxy.ServeHTTP(committed, r)
			if (dropPair && committed.Code != http.StatusCreated) || (dropTask && committed.Code != http.StatusAccepted) {
				t.Errorf("expected a committed operation before dropping its receipt, got %d", committed.Code)
			}
			panic(http.ErrAbortHandler)
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	openDesktop := func(lib *store.Store) (*Host, string, func()) {
		t.Helper()
		open := func() (*store.Store, error) { return lib, nil }
		api := localapi.NewServer(localapi.Backend{OpenStore: open, WakePublications: func() {}})
		return runTestHost(t, server, root, "Windows for test", func() (string, error) {
			id, _, err := lib.PublishWorkspace()
			return id, err
		}, http.HandlerFunc(api.ServePairedMobile))
	}
	host, hostID, stopDesktop := openDesktop(library)
	link, code := newTestPairing(t, host)
	q := link.Query()
	if q.Get("v") != "1" || q.Get("relay") != server.URL || q.Get("host") != hostID || !keyPattern.MatchString(code) {
		t.Fatal("invalid kinlink://pair offer")
	}
	token, err := newKey()
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the Android wire format through the real relay. Keep the pairing
	// code and device token in memory and use only the test server's TLS trust.
	const lostReceipt = 0
	const tasksPath = "mobile/publish-tasks"
	const operationID = "f6e595ad-286c-48f6-a1d9-1e8ec0d3c9d3"
	const articleID = "ef62d160-8da1-41fb-b397-8b19c246086d"
	send := func(path, desktopID string, body any, want int, result any) {
		t.Helper()
		method := http.MethodGet
		var buf bytes.Buffer
		if body != nil {
			method = http.MethodPost
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, server.URL+desktopPath+hostID+"/"+path, &buf)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		if desktopID != "" {
			req.Header.Set("X-KinLink-Desktop-Id", desktopID)
			req.Header.Set("X-Kinpage-Desktop-Id", desktopID)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
			req.GetBody = nil // Explicitly retry lost receipts instead of letting Transport replay the POST.
			if path == tasksPath {
				req.Header.Set("Idempotency-Key", operationID)
			}
		}
		res, err := server.Client().Do(req)
		if err != nil {
			if want == lostReceipt {
				return
			}
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d, want %d", method, path, res.StatusCode, want)
		}
		if res.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("cacheable mobile response for %s", path)
		}
		if result != nil {
			if err := json.NewDecoder(res.Body).Decode(result); err != nil {
				t.Fatal(err)
			}
		}
	}
	pair := map[string]string{"code": code, "name": "Test Android"}
	var paired struct{ HostID, DesktopID, Name string }
	send("pair", "", pair, lostReceipt, nil)
	send("pair", "", pair, http.StatusOK, &paired)
	if !droppedPair.Load() || paired.HostID != hostID || paired.DesktopID == "" || paired.Name != "Windows for test" {
		t.Fatal("failed to recover the pairing receipt")
	}
	var workspace struct {
		DesktopID            string
		PublishTasksVersion  int
		PublishImagesVersion int
		ArticlesVersion      int
		WritingStats         store.WritingStats
		Badges               []store.WritingBadge
		Daily                struct {
			Date, CalendarText, Quote, ImageURL string
			Images                              []string
		}
		Sites []store.PublishSite
	}
	send("mobile/workspace", "", nil, http.StatusOK, &workspace)
	if workspace.DesktopID != paired.DesktopID || workspace.PublishTasksVersion != 1 || workspace.PublishImagesVersion != 1 || workspace.ArticlesVersion != 1 ||
		workspace.WritingStats.ActiveDates == nil || len(workspace.Badges) != 4 || workspace.Badges[2].Unlocked ||
		workspace.Daily.Date == "" || workspace.Daily.CalendarText == "" || workspace.Daily.Quote == "" ||
		len(workspace.Daily.Images) != 6 || !slices.Contains(workspace.Daily.Images, workspace.Daily.ImageURL) ||
		len(workspace.Sites) != 1 || !strings.EqualFold(workspace.Sites[0].ID, site.ID) || !workspace.Sites[0].CanPublish {
		t.Fatal("paired desktop returned an unexpected workspace")
	}
	checkMismatch := func(id string, body any) {
		t.Helper()
		var failure struct{ Error string }
		send(tasksPath, id, body, http.StatusPreconditionFailed, &failure)
		if failure.Error != "desktop_mismatch" {
			t.Fatal("expected the desktop to reject a mismatched workspace")
		}
	}
	checkMismatch("", nil)
	checkMismatch(testDesktopID, nil)
	const articlesPath = "mobile/articles"
	send(articlesPath, "", nil, http.StatusPreconditionFailed, nil)
	send(articlesPath, testDesktopID, nil, http.StatusPreconditionFailed, nil)
	send(articlesPath, paired.DesktopID, map[string]string{}, http.StatusNotFound, nil)

	photo := image.NewRGBA(image.Rect(0, 0, 24, 16))
	photo.Set(8, 8, color.RGBA{R: 104, G: 192, B: 216, A: 255})
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, photo, nil); err != nil {
		t.Fatal(err)
	}
	draft := map[string]any{
		"siteId": site.ID, "articleId": articleID, "title": "Field notes",
		"content": map[string]any{"markdown": "Original confirmed body.\n", "jpeg": jpegBytes.Bytes()},
	}
	send(tasksPath, paired.DesktopID, draft, lostReceipt, nil)
	checkMismatch(testDesktopID, draft)
	jobs := library.PublishJobs()
	if !droppedTask.Load() || len(jobs) != 1 || jobs[0].Task.Status != store.PublishAccepted || len(host.Status().Devices) != 1 {
		t.Fatal("expected one persisted pairing and one accepted publish task")
	}
	taskID := jobs[0].Task.TaskID
	stopDesktop()
	waitUntil(t, func() bool {
		return relayDesktopStatus(t.Context(), server, hostID) == http.StatusServiceUnavailable
	})
	send("mobile/workspace", "", nil, http.StatusServiceUnavailable, nil)
	send(articlesPath, paired.DesktopID, nil, http.StatusServiceUnavailable, nil)
	library, err = store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	host, restartedID, _ := openDesktop(library)
	if hostID != restartedID {
		t.Fatal("desktop relay ID changed on restart")
	}
	setStatus := func(id string, status store.PublishStatus) {
		t.Helper()
		job, ok := library.PublishJob(id)
		if !ok {
			t.Fatal("missing publish job", id)
		}
		job.Task.Status = status
		if err := library.UpdatePublishJob(&job); err != nil {
			t.Fatal(err)
		}
	}
	setStatus(taskID, store.PublishPublishing)
	var receipt store.PublishTask
	send(tasksPath, paired.DesktopID, draft, http.StatusOK, &receipt)
	if receipt.TaskID != taskID || receipt.DesktopID != paired.DesktopID || receipt.Status != store.PublishPublishing ||
		receipt.Source != store.PublishMobile || !strings.EqualFold(receipt.ArticleID, articleID) {
		t.Fatal("replay did not return the original publication")
	}
	articles, err := library.ListArticles(site.ID)
	if err != nil || len(articles) != 1 || len(library.PublishJobs()) != 1 {
		t.Fatalf("after relay receipt loss and restart: %d articles, %d tasks, %v", len(articles), len(library.PublishJobs()), err)
	}
	imageName := store.MobileImageName(jpegBytes.Bytes())
	if len(articles[0].Attachments) != 1 || articles[0].Attachments[0] != imageName {
		t.Fatal("confirmed image missing from the saved article")
	}
	stage := filepath.Join(dir, "site")
	if err := publisher.StagePublicSite(stage, site, articles, "", root); err != nil {
		t.Fatal(err)
	}
	if !attachments.MatchesMobileImage(filepath.Join(stage, articles[0].ID, imageName), imageName) {
		t.Fatal("confirmed JPEG missing from the site snapshot")
	}
	page, err := os.ReadFile(filepath.Join(stage, articles[0].ID, "index.html"))
	if err != nil || !bytes.Contains(page, []byte(`src="`+imageName+`"`)) {
		t.Fatal("published HTML does not use the staged attachment", err)
	}
	desktopTask, err := library.AcceptDesktopPublication(site.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	setStatus(taskID, store.PublishCompleted)
	setStatus(desktopTask.TaskID, store.PublishCompleted)
	expected := map[string]string{taskID: store.PublishMobile, desktopTask.TaskID: store.PublishDesktop}
	for id, source := range expected {
		var task store.PublishTask
		send(tasksPath+"/"+id, paired.DesktopID, nil, http.StatusOK, &task)
		if task.TaskID != id || task.Source != source || task.Status != store.PublishCompleted {
			t.Fatal("wrong task details after completion")
		}
	}
	var recent struct{ Tasks []store.PublishTask }
	send(tasksPath+"?limit=50", paired.DesktopID, nil, http.StatusOK, &recent)
	for _, task := range recent.Tasks {
		delete(expected, task.TaskID)
	}
	if len(recent.Tasks) != 2 || len(expected) != 0 {
		t.Fatal("expected both mobile and desktop publications in the shared queue")
	}
	edit, err := library.SaveDraft(site.ID, "", articles[0].ID, "Desktop edit", "Saved locally")
	if err != nil {
		t.Fatal(err)
	}
	send("mobile/workspace", "", nil, http.StatusOK, &workspace)
	if workspace.WritingStats.TotalChars != library.Dashboard().TotalChars || workspace.WritingStats.TotalDrafts != 1 ||
		workspace.WritingStats.PublishedCount != 1 || !slices.Equal(workspace.Badges, store.ComputeWritingBadges(library.WritingActivity(), library.Dashboard())) {
		t.Fatal("relay returned different writing totals or badges than the desktop")
	}
	var mirror struct {
		Articles []struct{ ArticleID, Status, Title string }
	}
	send(articlesPath, paired.DesktopID, nil, http.StatusOK, &mirror)
	if len(mirror.Articles) != 2 || mirror.Articles[0].ArticleID != edit.ID || mirror.Articles[0].Status != "draft" ||
		mirror.Articles[0].Title != edit.Title || !strings.EqualFold(mirror.Articles[1].ArticleID, articleID) || mirror.Articles[1].Status != "published" {
		t.Fatalf("unexpected paired mirror: %+v", mirror)
	}
	if err := library.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	send("mobile/workspace", "", nil, http.StatusOK, &workspace)
	if workspace.WritingStats.TotalChars != 0 || len(workspace.WritingStats.ActiveDates) != 0 || workspace.Badges[2].Unlocked {
		t.Fatal("relay retained writing activity from removed site")
	}
	send(articlesPath, paired.DesktopID, nil, http.StatusOK, &mirror)
	if mirror.Articles == nil || len(mirror.Articles) != 0 {
		t.Fatalf("removed site remained in paired mirror: %+v", mirror)
	}
	if err := host.Revoke(deviceID(server.URL, token)); err != nil {
		t.Fatal(err)
	}
	send("mobile/workspace", "", nil, http.StatusUnauthorized, nil)
	send(articlesPath, paired.DesktopID, nil, http.StatusUnauthorized, nil)
}
