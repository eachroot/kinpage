package remoteworkspace

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

const testDesktopID = "52461525-6e36-4a93-9f30-9c0ea1bedd20"

func openTestHost(t *testing.T, origin, root, name string, identify func() (string, error), mobile http.Handler) (*Host, string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("host credentials use Windows DPAPI")
	}
	host, err := OpenHost(root, name, identify, mobile, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := host.Configure(origin); err != nil {
		t.Fatal(err)
	}
	return host, keyID(relayKey(host.config.Token, origin))
}

func runTestHost(t *testing.T, server *httptest.Server, root, name string, identify func() (string, error), mobile http.Handler) (*Host, string, func()) {
	t.Helper()
	host, id := openTestHost(t, server.URL, root, name, identify, mobile)
	host.dialer = &websocket.Dialer{
		HandshakeTimeout: writeLimit,
		TLSClientConfig:  server.Client().Transport.(*http.Transport).TLSClientConfig,
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		host.Run(ctx)
	}()
	stop := func() {
		cancel()
		<-done
	}
	t.Cleanup(stop)
	waitUntil(t, func() bool {
		return host.Status().Connected && relayDesktopStatus(t.Context(), server, id) == http.StatusUnauthorized
	})
	return host, id, stop
}

func relayDesktopStatus(ctx context.Context, server *httptest.Server, id string) int {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+desktopPath+id+"/mobile/workspace", nil)
	if err != nil {
		return 0
	}
	req.Header.Set("Authorization", "Bearer "+strings.Repeat("f", 64))
	res, err := server.Client().Do(req)
	if err != nil {
		return 0
	}
	_ = res.Body.Close()
	return res.StatusCode
}

func waitUntil(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for relay state")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func newTestPairing(t *testing.T, host *Host) (*url.URL, string) {
	t.Helper()
	offer, err := host.NewPairing()
	if err != nil {
		t.Fatal(err)
	}
	link, err := url.Parse(offer.Link)
	if err != nil || link.Scheme != "kinlink" || link.Host != "pair" {
		t.Fatal("desktop produced an invalid pairing link", err)
	}
	return link, link.Query().Get("code")
}

func TestHostPersistsDeviceGrantsAndIsolatesDesktops(t *testing.T) {
	const origin = "https://relay.example.test"
	root := t.TempDir()
	identify := func() (string, error) { return testDesktopID, nil }
	mobile := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v0/mobile/articles" {
			if r.Method != http.MethodGet || r.Header.Get("X-KinLink-Desktop-Id") != testDesktopID {
				t.Error("incorrect method or target for the article list")
			}
			_, _ = io.WriteString(w, `{"articles":[]}`)
			return
		}
		if r.URL.Path != "/v0/mobile/workspace" {
			t.Error("unexpected desktop path", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"workspace":"test"}`)
	})
	open := func(root, name string) (*Host, string) {
		t.Helper()
		host, id := openTestHost(t, origin, root, name, identify, mobile)
		host.setOnline(t.Context(), true)
		return host, id
	}
	host, hostID := open(root, "Desktop A")
	otherHost, otherID := open(t.TempDir(), "Desktop B")
	send := func(target *Host, id, method, path, token, body string, want int) []byte {
		t.Helper()
		res := target.handle(t.Context(), origin, id, request{
			ID: 1, Method: method, Path: path, Credential: token, Body: []byte(body),
		})
		if res.ID != 1 || res.Status != want {
			t.Fatalf("%s returned %d, want %d: %s", path, res.Status, want, res.Body)
		}
		return res.Body
	}
	pair := func(code, token string, want int) []byte {
		t.Helper()
		return send(host, hostID, http.MethodPost, "pair", token, `{"name":"Android","code":"`+code+`"}`, want)
	}
	token := strings.Repeat("b", 64)
	secondToken := strings.Repeat("c", 64)
	_, cancelled := newTestPairing(t, host)
	link, code := newTestPairing(t, host)
	if link.Query().Get("host") != hostID || link.Query().Get("relay") != origin {
		t.Fatal("pairing offer has incorrect routing")
	}
	pair(cancelled, token, http.StatusForbidden)
	initial := pair(code, token, http.StatusCreated)
	var receipt map[string]string
	if err := json.Unmarshal(initial, &receipt); err != nil || receipt["desktopId"] != testDesktopID || receipt["name"] != "Desktop A" {
		t.Fatal("incorrect pairing receipt", err)
	}
	pair(code, secondToken, http.StatusForbidden)
	_, unused := newTestPairing(t, host)
	host.SetPaused(true)
	status := host.Status()
	if status.Connected || status.Relay != origin || !status.PairingEnd.IsZero() || len(status.Devices) != 1 {
		t.Fatalf("pausing should keep relay and device settings while disconnecting: %+v", status)
	}
	if _, err := host.NewPairing(); err == nil {
		t.Fatal("issued an offer while remote access was paused")
	}
	pair(unused, secondToken, http.StatusServiceUnavailable)
	send(host, hostID, http.MethodGet, "mobile/workspace", token, "", http.StatusUnauthorized)
	host.SetPaused(false)
	host.setOnline(t.Context(), true)
	pair(unused, secondToken, http.StatusForbidden)
	send(host, hostID, http.MethodGet, "mobile/workspace", token, "", http.StatusOK)
	send(otherHost, otherID, http.MethodGet, "mobile/workspace", token, "", http.StatusUnauthorized)
	req := request{ID: 2, Method: http.MethodGet, Path: "mobile/articles", Credential: token, DesktopID: testDesktopID}
	if res := host.handle(t.Context(), origin, hostID, req); res.Status != http.StatusOK || string(res.Body) != `{"articles":[]}` {
		t.Fatalf("article list was not forwarded: %d %s", res.Status, res.Body)
	}
	send(otherHost, otherID, http.MethodGet, "mobile/articles", token, "", http.StatusUnauthorized)
	send(host, hostID, http.MethodPost, "mobile/articles", token, "", http.StatusBadRequest)
	send(host, hostID, http.MethodGet, "mobile/articles/extra", token, "", http.StatusBadRequest)
	req.Query = "limit=1"
	if res := host.handle(t.Context(), origin, hostID, req); res.Status != http.StatusBadRequest {
		t.Fatalf("accepted a partial mirror request: %d", res.Status)
	}
	var restartedID string
	host, restartedID = open(root, "Desktop A")
	if restartedID != hostID || len(host.Status().Devices) != 1 {
		t.Fatal("host identity or device grant was lost across restart")
	}
	if replay := pair(code, token, http.StatusOK); string(replay) != string(initial) {
		t.Fatal("recovered pairing receipt differs")
	}
	send(host, hostID, http.MethodGet, "mobile/workspace", token, "", http.StatusOK)
	_, secondCode := newTestPairing(t, host)
	pair(secondCode, secondToken, http.StatusCreated)
	if err := host.Revoke(deviceID(origin, token)); err != nil {
		t.Fatal(err)
	}
	send(host, hostID, http.MethodGet, "mobile/workspace", token, "", http.StatusUnauthorized)
	send(host, hostID, http.MethodGet, "mobile/workspace", secondToken, "", http.StatusOK)
	host, restartedID = open(root, "Desktop A")
	if restartedID != hostID {
		t.Fatal("host identity changed")
	}
	send(host, hostID, http.MethodGet, "mobile/workspace", token, "", http.StatusUnauthorized)
	send(host, hostID, http.MethodGet, "mobile/workspace", secondToken, "", http.StatusOK)
}

func TestHostPauseDisconnectsAndResumesRelay(t *testing.T) {
	disconnected := make(chan struct{}, 4)
	upgrader := websocket.Upgrader{}
	relay := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != connectPath {
			http.NotFound(w, r)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_, _, _ = conn.ReadMessage()
		disconnected <- struct{}{}
	}))
	defer relay.Close()
	host, _ := openTestHost(t, relay.URL, t.TempDir(), "Desktop", func() (string, error) { return testDesktopID, nil }, nil)
	host.dialer = &websocket.Dialer{TLSClientConfig: relay.Client().Transport.(*http.Transport).TLSClientConfig}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		host.Run(ctx)
	}()
	defer func() { cancel(); <-done }()
	waitUntil(t, func() bool { return host.Status().Connected })
	host.SetPaused(true)
	select {
	case <-disconnected:
	case <-time.After(5 * time.Second):
		t.Fatal("pausing did not close the relay connection")
	}
	if status := host.Status(); status.Connected || status.Relay != relay.URL {
		t.Fatalf("unexpected relay status after pause: %+v", status)
	}
	host.SetPaused(false)
	waitUntil(t, func() bool { return host.Status().Connected })
}
