package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"windows/internal/services"
	"windows/internal/store"
	"windows/internal/updates"
)

func (d *desktopFlow) replaceText(label, value string) {
	d.t.Helper()
	d.click(label)
	d.Key(ui.Ctrl, ui.KeyA)
	d.Type(value)
}

func (d *desktopFlow) waitText(text string) {
	d.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		d.app.Refresh()
		d.Frame()
		if d.HasText(text) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	d.t.Fatalf("timed out waiting for %q", text)
}

func TestDesktopDeploymentSettings(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("部署测试")
	d.mount()
	d.click(s.Name)
	d.siteMenu(s.Name, "站点设置…")
	d.click("部署")
	d.click("配置 Cloudflare Pages")
	d.replaceText("项目名称", "demo-project")
	d.replaceText("服务器地址", strings.Repeat("a", 32))
	d.replaceText("部署令牌", "synthetic-token")
	d.click("保存部署配置")
	d.click("编辑")
	d.click("发布后自动部署")
	d.click("保存部署配置")
	root := d.lib.store.Directory()
	cfg, err := services.LoadConfig(root, s.ID, "cloudflare")
	if err != nil || cfg.Token != "synthetic-token" || !cfg.AutoDeploy {
		t.Fatalf("expected retained credentials and auto deployment: %v", err)
	}
	d.click("编辑")
	d.replaceText("项目名称", "other-project")
	d.click("保存部署配置")
	if !d.HasText("重新输入令牌") {
		t.Fatal("project change reused the old token")
	}
	d.Key(0, ui.KeyEscape)
	d.click("停用部署")
	if info, err := (&Library{}).DeploymentSummary(s.ID, "cloudflare"); err != nil || info.Configured {
		t.Fatal("cloudflare still enabled", err)
	}
	d.click("SSH (rsync)")
	d.click("配置 SSH (rsync)")
	d.replaceText("项目名称", "demo@host.example:/site")
	path := filepath.Join(t.TempDir(), "test-key")
	calls := 0
	d.lib.pickPaths = func(opts mygo.OpenDialogOptions) ([]string, error) {
		calls++
		if calls == 1 {
			return []string{path}, nil
		}
		return nil, nil
	}
	d.click("选择 SSH 私钥…")
	d.click("选择 SSH 私钥…")
	d.click("清理远端多余文件")
	d.click("保存部署配置")
	info, err := (&Library{}).DeploymentSummary(s.ID, "ssh")
	if err != nil || !info.Configured || info.Server != path || !info.DeleteRemote || calls != 2 {
		t.Fatalf("saved SSH configuration %+v %v", info, err)
	}
	d.click("停用部署")
	if info, err := (&Library{}).DeploymentSummary(s.ID, "ssh"); err != nil || info.Configured {
		t.Fatal("ssh still enabled", err)
	}
}

func TestDesktopRepositorySelection(t *testing.T) {
	assertDir := func(got, want string) {
		t.Helper()
		// Windows can normalize case and expand 8.3 names during migration.
		gotInfo, gotErr := os.Stat(got)
		wantInfo, wantErr := os.Stat(want)
		if gotErr != nil || wantErr != nil || !gotInfo.IsDir() || !os.SameFile(gotInfo, wantInfo) {
			t.Fatalf("repository = %q (%v), want %q (%v)", got, gotErr, want, wantErr)
		}
	}
	d := newDesktopFlow(t)
	site := d.site("迁移测试")
	original := d.lib.store.Directory()
	occupied, dest := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(occupied, "keep.txt"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	var paths []string
	d.lib.pickPaths = func(mygo.OpenDialogOptions) ([]string, error) { return paths, nil }
	d.mount()
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("数据仓库")
	d.click("更改数据存储位置…")
	if d.HasText("将在下次启动") {
		t.Fatal("cancel scheduled migration")
	}
	paths = []string{occupied}
	d.click("更改数据存储位置…")
	if !d.HasText("请选择一个空目录") {
		t.Fatal("non-empty directory accepted")
	}
	paths = []string{dest}
	d.click("更改数据存储位置…")
	if !d.HasText("将在下次启动") {
		t.Fatal("missing notice that migration will run on next startup")
	}
	assertDir(store.ResolveDataDir(original), original)
	d.click("关闭")
	next, err := store.ApplyScheduledDataDirMigration(original)
	if err != nil {
		t.Fatalf("next startup: %v", err)
	}
	assertDir(next, dest)
	assertDir(store.ResolveDataDir(original), dest)
	db, err := store.Open(next)
	if err != nil {
		t.Fatal(err)
	}
	sites, err := db.ListSites()
	if err != nil || len(sites) != 1 || sites[0].ID != site.ID {
		t.Fatal("site missing after migration", err)
	}
}

func TestDesktopFolderAddAndRemove(t *testing.T) {
	d := newDesktopFlow(t)
	dir := t.TempDir()
	d.lib.pickPaths = func(mygo.OpenDialogOptions) ([]string, error) { return []string{dir}, nil }
	d.mount()
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("已发布文件夹")
	d.click("添加")
	d.click("文件夹名称")
	d.Type("网站镜像")
	d.click("添加")
	list, err := (&Library{}).PublishedFolders()
	if err != nil || len(list) != 1 || list[0].Name != "网站镜像" {
		t.Fatalf("saved folders %+v %v", list, err)
	}
	d.click("移除")
	list, err = (&Library{}).PublishedFolders()
	if err != nil || len(list) != 0 {
		t.Fatalf("removed folders %+v %v", list, err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("removed original directory", err)
	}
}

func TestDesktopUpdateDownload(t *testing.T) {
	// Only the OS reveal operation is substituted. The client verifies a
	// signed manifest, downloads inert test bytes and checks the saved file.
	d := newDesktopFlow(t)
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("local update fixture")
	sum := sha256.Sum256(content)
	started := make(chan struct{})
	cancelled := make(chan struct{})
	var downloads atomic.Int32
	var feed atomic.Value
	var unavailable atomic.Bool
	unavailable.Store(true)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if unavailable.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.URL.Path == "/setup.exe" {
			if downloads.Add(1) == 1 {
				close(started)
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
				close(cancelled)
				return
			}
			_, _ = w.Write(content)
			return
		}
		_, _ = w.Write(feed.Load().([]byte))
	}))
	defer srv.Close()
	old := http.DefaultTransport
	http.DefaultTransport = srv.Client().Transport
	defer func() { http.DefaultTransport = old }()
	release := updates.Release{Schema: 1, App: updates.AppID, Platform: "windows-amd64", Version: appVersion, MinimumVersion: appVersion, URL: srv.URL + "/setup.exe", SHA256: hex.EncodeToString(sum[:]), Size: int64(len(content)), PublishedAt: time.Now().Add(-time.Hour), ExpiresAt: time.Now().Add(time.Hour)}
	payload, _ := json.Marshal(release)
	setFeed := func(signature []byte) {
		data, _ := json.Marshal(map[string][]byte{"payload": payload, "signature": signature})
		feed.Store(data)
	}
	setFeed(make([]byte, ed25519.SignatureSize))
	revealed := ""
	d.lib.revealUpdate = func(path string) { revealed = path }
	d.mount()
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("配置更新源")
	d.replaceText("HTTPS 清单地址", srv.URL+"/feed.json")
	d.replaceText("Ed25519 公钥（Base64）", base64.StdEncoding.EncodeToString(public))
	d.click("保存更新源")
	d.click("检查更新")
	d.waitText("更新服务器返回了错误")
	unavailable.Store(false)
	d.click("检查更新")
	d.waitText("更新清单签名验证失败")
	if d.HasText("下载更新") {
		t.Fatal("invalid signature allowed download")
	}
	setFeed(ed25519.Sign(private, payload))
	d.click("检查更新")
	d.waitText("当前已是最新版本")
	if d.HasText("下载更新") || downloads.Load() != 0 {
		t.Fatal("same-version update offered a download")
	}
	release.Version = nextTestUpdateVersion(t)
	payload, _ = json.Marshal(release)
	setFeed(ed25519.Sign(private, payload))
	d.click("检查更新")
	d.waitText("下载更新")
	d.click("下载更新")
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no download request")
	}
	d.click("取消")
	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("server did not receive cancellation")
	}
	if d.HasText("在资源管理器中显示") {
		t.Fatal("cancelled download appeared ready")
	}
	d.click("检查更新")
	d.waitText("下载更新")
	d.click("下载更新")
	d.waitText("在资源管理器中显示")
	d.click("在资源管理器中显示")
	actual, err := os.ReadFile(revealed)
	if err != nil || !bytes.Equal(actual, content) {
		t.Fatalf("wrong download: %v", err)
	}
}

func TestDesktopLocalAPIRecovery(t *testing.T) {
	d := newDesktopFlow(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	t.Cleanup(d.lib.StopLocalAPIPlugin)
	d.mount()
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("插件")
	d.Scroll(ui.Point{X: 845, Y: 569}, 0, 450)
	d.Advance(time.Second)
	d.click("启用本地 API")
	d.click("设置本地 API")
	for _, tt := range []struct{ value, warning string }{{"bad", "端口必须为整数"}, {"80", "1024 到 65535"}} {
		d.replaceText("端口", tt.value)
		d.click("保存并启动")
		if !d.HasText(tt.warning) {
			t.Fatalf("missing validation: %s", tt.warning)
		}
	}
	d.replaceText("端口", strconv.Itoa(port))
	d.click("启用 HTTP Basic Auth")
	d.click("保存并启动")
	if !d.HasText("请设置访问口令") {
		t.Fatal("empty credentials accepted")
	}
	d.replaceText("密码", "test-only")
	d.click("保存并启动")
	if !d.HasText("配置已保存，但服务启动失败") {
		t.Fatal("busy port was not reported")
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	d.click("保存并启动")
	status, err := d.lib.LocalAPIStatus()
	if err != nil || !status.Running || !status.AuthEnabled || status.Port != port || !status.HasPasscode {
		t.Fatalf("API did not recover: %+v, %v", status, err)
	}
}

func TestDesktopAIUsesCurrentDraft(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("草稿上下文")
	requests := make(chan string, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		content, _ := io.ReadAll(r.Body)
		requests <- string(content)
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	if _, err := d.lib.ConfigureAI(srv.URL+"/v1", "test-model", ""); err != nil {
		t.Fatal(err)
	}
	d.mount()
	d.editSavedDraft(s.Name)
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("插件")
	d.click("启用AI 助手")
	d.click("AI 助手")
	d.typeIn("输入问题（自动附带当前文章上下文）…", "帮我检查")
	for i := 0; i < 2; i++ {
		d.click("发送")
		if !d.HasText("AI 服务返回错误状态") {
			t.Fatal("failed chat did not show an error")
		}
		select {
		case body := <-requests:
			for _, text := range []string{"保留的初稿", "继续输入的正文", "帮我检查"} {
				if !strings.Contains(body, text) {
					t.Errorf("missing %q in article context", text)
				}
			}
		case <-time.After(2 * time.Second):
			t.Fatal("chat request not received")
		}
	}
	d.click("关闭")
	d.Key(ui.Ctrl, ui.KeyS)
	d.checkDraft(s.ID, "继续输入的正文")
}

func TestDesktopOfflineCleanup(t *testing.T) {
	d := newDesktopFlow(t)
	d.mount()
	root, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "offline-media", "snapshot-123")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, strings.Repeat("b", 64)+".media")
	unrelated := filepath.Join(dir, "notes.txt")
	for _, path := range []string{stale, unrelated} {
		if err := os.WriteFile(path, []byte("offline"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d.Key(ui.Ctrl, ui.KeyComma)
	d.click("离线存储")
	if !d.HasText("可清理 1 个文件") {
		t.Fatal("wrong cleanup estimate")
	}
	d.click("清理文件并释放空间")
	if _, err := os.Stat(stale); !os.IsNotExist(err) || !d.HasText("可清理 0 个文件") {
		t.Fatal("stale file not removed", err)
	}
	if _, err := os.Stat(unrelated); err != nil {
		t.Fatal("unrelated file removed", err)
	}
}

func TestDesktopConfirmPurge(t *testing.T) {
	for _, kind := range []string{"site", "article"} {
		t.Run(kind, func(t *testing.T) {
			d := newDesktopFlow(t)
			site := d.site("临时站点")
			if kind == "site" {
				if err := d.lib.RemoveSite(site.ID); err != nil {
					t.Fatal(err)
				}
			} else {
				article, err := d.lib.SaveArticle(site.ID, "", "临时文章", "待删除正文")
				if err != nil {
					t.Fatal(err)
				}
				if err := d.lib.DeleteArticle(site.ID, article.ID); err != nil {
					t.Fatal(err)
				}
			}
			d.mount()
			d.Key(ui.Ctrl, ui.KeyComma)
			d.click("回收站")
			check := func(want int) {
				t.Helper()
				disk := &Library{}
				sites, err := disk.RemovedSites()
				if err != nil {
					t.Fatal(err)
				}
				articles, err := disk.RemovedArticles()
				if err != nil || len(sites)+len(articles) != want {
					t.Fatalf("expected %d trash entries, got %d sites and %d articles: %v", want, len(sites), len(articles), err)
				}
			}
			d.click("永久删除")
			check(1)
			d.Key(0, ui.KeyEscape)
			check(1)
			d.click("永久删除")
			d.click("永久删除")
			check(0)
		})
	}
}

func TestDesktopDeleteOpenDraft(t *testing.T) {
	d := newDesktopFlow(t)
	s := d.site("删除验证")
	d.mount()
	d.editSavedDraft(s.Name)
	d.click("删除草稿")
	if !d.HasText("此操作无法撤销") {
		t.Fatal("missing delete confirmation")
	}
	d.Key(0, ui.KeyEscape)
	d.Key(ui.Ctrl, ui.KeyS)
	d.checkDraft(s.ID, "继续输入的正文")
	d.siteMenu("保留的初稿", "删除草稿")
	d.click("删除草稿")
	if drafts, err := (&Library{}).Drafts(s.ID); err != nil || len(drafts) > 0 {
		t.Fatal("confirmed deletion did not reach store", err)
	}
	if _, ok := d.Find("Markdown 正文编辑器"); ok {
		t.Fatal("deleted draft still open")
	}
}
