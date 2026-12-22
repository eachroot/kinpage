package services

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestKinPinSwarmAddress(t *testing.T) {
	const peerID = "12D3KooWFDpahx2medRbWCMxxLmGDomiEj5mSmV1CjGjFXv9LKoa"
	cases := []struct {
		name   string
		server string
		peerID string
		want   string
		ok     bool
	}{
		{
			name:   "official IPFS peer uses the service origin",
			server: "https://kinpin.eachroot.com",
			peerID: peerID,
			want:   "/dns/kinpin.eachroot.com/tcp/443/tls/sni/kinpin.eachroot.com/ws/p2p/" + peerID, ok: true,
		},
		{
			name:   "official origin with explicit TLS port",
			server: "https://kinpin.eachroot.com:443",
			peerID: peerID,
			want:   "/dns/kinpin.eachroot.com/tcp/443/tls/sni/kinpin.eachroot.com/ws/p2p/" + peerID, ok: true,
		},
		{
			name:   "custom service port retains configured host",
			server: "https://kinpin.eachroot.com:8443",
			peerID: peerID,
			want:   "/dns/kinpin.eachroot.com/tcp/8443/tls/sni/kinpin.eachroot.com/ws/p2p/" + peerID, ok: true,
		},
		{
			name:   "https hostname default port",
			server: "https://pin.example",
			peerID: peerID,
			want:   "/dns/pin.example/tcp/443/tls/sni/pin.example/ws/p2p/" + peerID,
			ok:     true,
		},
		{
			name:   "https hostname custom port",
			server: "https://pin.example:8443",
			peerID: peerID,
			want:   "/dns/pin.example/tcp/8443/tls/sni/pin.example/ws/p2p/" + peerID,
			ok:     true,
		},
		{
			name:   "path rejected",
			server: "https://pin.example:8443/prefix",
			peerID: peerID,
			ok:     false,
		},
		{
			name:   "https ipv4",
			server: "https://127.0.0.1:8443",
			peerID: peerID,
			want:   "/ip4/127.0.0.1/tcp/8443/tls/ws/p2p/" + peerID,
			ok:     true,
		},
		{
			name:   "https ipv6",
			server: "https://[::1]:8443",
			peerID: peerID,
			want:   "/ip6/::1/tcp/8443/tls/ws/p2p/" + peerID,
			ok:     true,
		},
		{
			name:   "http rejected",
			server: "http://127.0.0.1:8790",
			peerID: peerID,
			ok:     false,
		},
		{
			name:   "empty peer id rejected",
			server: "https://pin.example",
			peerID: "",
			ok:     false,
		},
		{
			name:   "multiaddr peer id rejected",
			server: "https://pin.example",
			peerID: "/ip4/127.0.0.1/tcp/5001",
			ok:     false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := KinPinSwarmAddress(tc.server, tc.peerID)
			if ok != tc.ok || got != tc.want {
				t.Errorf("KinPinSwarmAddress(%q, %q) = (%q, %v), want (%q, %v)", tc.server, tc.peerID, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestSyncKinPinPublishedPersistsSwarmPeerID(t *testing.T) {
	const peerID = "12D3KooWFDpahx2medRbWCMxxLmGDomiEj5mSmV1CjGjFXv9LKoa"
	const ipns = "k51qzi5uqu5dlvj2baxnqndepeb86cbk3ng7n3i46uzyxzyqj2xjonzllnv0v8"

	for _, tc := range []struct {
		name     string
		returned string
		want     string
	}{
		{name: "valid peer id persisted", returned: peerID, want: peerID},
		{name: "invalid peer id ignored", returned: "/ip4/127.0.0.1/tcp/5001", want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusAccepted)
				_ = json.NewEncoder(w).Encode(KinPinSite{
					Slug:        "puremix",
					Status:      "syncing",
					SwarmPeerID: tc.returned,
					URL:         "https://puremix.pin.example/",
				})
			}))
			defer server.Close()

			root := t.TempDir()
			if err := SaveConfig(root, "site-1", "kinpin", Config{
				Name:   "puremix",
				Token:  "example",
				Server: server.URL,
			}); err != nil {
				t.Fatal(err)
			}
			site, err := SyncKinPinPublished(root, "site-1", ipns, "", "bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi", newClient(server.Client()))
			if err != nil || site.Status != "syncing" {
				t.Fatalf("SyncKinPinPublished returned %+v, %v", site, err)
			}
			saved, err := LoadConfig(root, "site-1", "kinpin")
			if err != nil {
				t.Fatal(err)
			}
			if saved.KinPinSwarmPeerID != tc.want {
				t.Errorf("saved KinPinSwarmPeerID = %q, want %q", saved.KinPinSwarmPeerID, tc.want)
			}
		})
	}
}

func TestValidKinPinSlug(t *testing.T) {
	valid := []string{"a", "0", "puremix", "my-site-1", strings.Repeat("a", 40)}
	for _, s := range valid {
		if !ValidKinPinSlug(s) {
			t.Errorf("expected valid slug %q", s)
		}
	}
	invalid := []string{"", "-abc", "abc-", "a--b", "PureMix", "a_b", "a.b", strings.Repeat("a", 41)}
	for _, s := range invalid {
		if ValidKinPinSlug(s) {
			t.Errorf("expected invalid slug %q", s)
		}
	}
}

func TestKinPinServerOrigin(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "", true},
		{DefaultKinPinBaseURL, "https://kinpin.eachroot.com", false},
		{"https://pin.ethna.me:8443", "https://pin.ethna.me:8443", false},
		{"https://pin.ethna.me.example", "https://pin.ethna.me.example", false},
		{"https://pin.example.org", "https://pin.example.org", false},
		{"http://localhost:8790", "http://localhost:8790", false},
		{"http://localhost:8790/", "http://localhost:8790", false},
		{"http://127.0.0.1:8790", "http://127.0.0.1:8790", false},
		{"localhost:8790", "http://localhost:8790", false},
		{"https://host.example.com", "https://host.example.com", false},
		{"host.example.com", "https://host.example.com", false},
		{"http://host.example.com", "", true},
		{"https://user:pass@host.example.com", "", true},
		{"https://host.example.com/api", "", true},
		{"ftp://localhost:8790", "", true},
	}
	for _, tc := range cases {
		got, err := KinPinServerOrigin(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("KinPinServerOrigin(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("KinPinServerOrigin(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRetiredKinPinOriginStaysEditableWithoutSendingToken(t *testing.T) {
	root := t.TempDir()
	path, err := configPath(root, "site-1", "kinpin", true)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a configuration written before the official endpoint moved.
	sealed, err := protect([]byte(`{"name":"journal","server":"https://PIN.ethna.me:443/","token":"test-token"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, sealed, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(root, "site-1", "kinpin")
	if err != nil || cfg.Server != "https://pin.ethna.me:443" || cfg.Name != "journal" {
		t.Fatalf("old endpoint must stay editable: %v", err)
	}
	if err := SaveConfig(root, "site-1", "kinpin", cfg); !KinPinEndpointGone(err) {
		t.Fatalf("accepted retired server: %v", err)
	}
	// No HTTP client: both calls must fail locally, including on queue recovery.
	client := &Client{}
	_, err = SyncKinPinPublished(root, "site-1", "k51example", "", "test-cid", client)
	if !KinPinEndpointGone(err) || !strings.Contains(err.Error(), DefaultKinPinBaseURL) {
		t.Fatalf("expected the replacement address: %v", err)
	}
	if _, err := client.KinPinSiteStatus("pin.ethna.me", cfg.Token, cfg.Name); !KinPinEndpointGone(err) {
		t.Fatalf("unexpected status error: %v", err)
	}
	if _, ok := KinPinSwarmAddress(cfg.Server, "12D3KooWFDpahx2medRbWCMxxLmGDomiEj5mSmV1CjGjFXv9LKoa"); ok {
		t.Fatal("dialed a retired swarm endpoint")
	}
}

func TestKinPinGoneDoesNotTrustResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusGone)
		_, _ = w.Write([]byte(`{"error":"untrusted redirect"}`))
	}))
	defer server.Close()
	client := newClient(server.Client())
	_, syncErr := client.KinPinSyncSite(server.URL, "test-token", "journal")
	_, statusErr := client.KinPinSiteStatus(server.URL, "test-token", "journal")
	for _, err := range []error{syncErr, statusErr} {
		if !KinPinEndpointGone(err) || !strings.Contains(err.Error(), "410") || strings.Contains(err.Error(), "untrusted") {
			t.Fatalf("unexpected server error: %v", err)
		}
	}
}

func TestKinPinPathMatchesCIDNormalizesV0AndV1(t *testing.T) {
	cidV0 := "QmRzyJsLxEaNfnQxH1iSFmE67L4JjW3HnABTeJ8KYC4WPE"
	cidV1, ok := canonicalCIDString(cidV0)
	if !ok {
		t.Fatal("failed to convert CIDv0 to CIDv1")
	}
	if !KinPinPathMatchesCID("/ipfs/"+cidV0, cidV1) {
		t.Error("expected CIDv0 snapshot path to match equivalent CIDv1")
	}
	if !KinPinPathMatchesCID("/ipfs/"+cidV1+"/", cidV0) {
		t.Error("expected CIDv1 snapshot path to match equivalent CIDv0")
	}
	if KinPinPathMatchesCID("/ipfs/"+cidV0+"/subdir", cidV0) {
		t.Error("subpath should not match root CID")
	}
	if KinPinPathMatchesCID("/ipns/"+cidV0, cidV0) {
		t.Error("non-/ipfs/ path should not match")
	}
}

func TestKinPinConfigRoundTripAndRemoval(t *testing.T) {
	root := t.TempDir()
	cfg := Config{
		Name:         "puremix",
		Token:        "secret-kinpin-token",
		Server:       "http://localhost:8790",
		KinPinSource: "puremix.eth",
		LastURL:      "http://puremix.localhost:8790/",
	}
	if err := SaveConfig(root, "site-1", "kinpin", cfg); err != nil {
		t.Fatal(err)
	}
	got, err := LoadConfig(root, "site-1", "kinpin")
	if err != nil || got != cfg {
		t.Fatalf("round trip got=%+v err=%v", got, err)
	}
	if err := SaveConfig(root, "site-1", "kinpin", Config{Name: "Bad--Slug", Token: "tok", Server: "http://localhost:8790"}); err == nil {
		t.Fatal("expected invalid slug to be rejected")
	}
	if err := SaveConfig(root, "site-1", "kinpin", Config{}); err != nil {
		t.Fatal(err)
	}
	got, err = LoadConfig(root, "site-1", "kinpin")
	if err != nil || got.Token != "" {
		t.Fatalf("expected removed config, got=%+v err=%v", got, err)
	}
}

func TestKinPinClientEndpointsAndSyncFlow(t *testing.T) {
	const token = "kinpin-admin-token"
	const cid = "QmRzyJsLxEaNfnQxH1iSFmE67L4JjW3HnABTeJ8KYC4WPE"
	registered := false
	syncCalls := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/healthz" {
			if r.Header.Get("Authorization") != "" {
				t.Errorf("/healthz should not require Authorization header")
			}
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/sites":
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/sites":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["slug"] != "puremix" || body["source"] != "puremix.eth" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid body"}`))
				return
			}
			registered = true
			w.Header().Set("Location", "/api/v1/sites/puremix")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"slug":"puremix","source":"puremix.eth","status":"syncing","url":"http://puremix.localhost:8790/","snapshots":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/sites/puremix/sync":
			syncCalls++
			if !registered {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":"site not found"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"slug":"puremix","source":"puremix.eth","status":"syncing","url":"http://puremix.localhost:8790/","snapshots":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/sites/puremix":
			_, _ = w.Write([]byte(`{
				"slug":"puremix",
				"source":"puremix.eth",
				"status":"ready",
				"url":"http://puremix.localhost:8790/",
				"lastChecked":"2026-12-02T02:00:01Z",
				"observed":"/ipfs/` + cid + `",
				"current":{"id":"b5bf05abb5238140","cid":"` + cid + `","path":"/ipfs/` + cid + `","verifiedAt":"2026-12-02T02:00:01Z","url":"http://puremix--b5bf05abb5238140.localhost:8790/"},
				"snapshots":[{"id":"b5bf05abb5238140","cid":"` + cid + `","path":"/ipfs/` + cid + `","verifiedAt":"2026-12-02T02:00:01Z","url":"http://puremix--b5bf05abb5238140.localhost:8790/"}]
			}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	defer server.Close()

	client := newClient(server.Client())
	if err := client.KinPinVerify(server.URL, token); err != nil {
		t.Fatalf("KinPinVerify: %v", err)
	}
	if err := client.KinPinVerify(server.URL, "wrong-token"); err == nil {
		t.Fatal("expected unauthorized error")
	} else {
		var apiErr *KinPinAPIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 KinPinAPIError, got %v", err)
		}
	}

	root := t.TempDir()
	if err := SaveConfig(root, "site-1", "kinpin", Config{
		Name:         "puremix",
		Token:        token,
		Server:       server.URL,
		KinPinSource: "puremix.eth",
	}); err != nil {
		t.Fatal(err)
	}

	// First SyncKinPinPublished gets 404 on sync, then registers (201 Created).
	site, err := SyncKinPinPublished(root, "site-1", "k51qzi5uqu5dlvj2baxnqndepeb86cbk3ng7n3i46uzyxzyqj2xjonzllnv0v8", "puremix.eth", cid, client)
	if err != nil {
		t.Fatalf("first SyncKinPinPublished: %v", err)
	}
	if site.Status != "syncing" || site.URL != "http://puremix.localhost:8790/" || !registered {
		t.Fatalf("unexpected first sync result: %+v", site)
	}

	// Second SyncKinPinPublished calls sync directly (202 Accepted).
	site, err = SyncKinPinPublished(root, "site-1", "k51qzi5uqu5dlvj2baxnqndepeb86cbk3ng7n3i46uzyxzyqj2xjonzllnv0v8", "puremix.eth", cid, client)
	if err != nil {
		t.Fatalf("second SyncKinPinPublished: %v", err)
	}
	if syncCalls != 2 {
		t.Fatalf("expected 2 sync attempts (1 initial 404 + 1 accepted), got %d", syncCalls)
	}

	// Status check returns verified snapshot matching published CID.
	status, err := client.KinPinSiteStatus(server.URL, token, "puremix")
	if err != nil {
		t.Fatalf("KinPinSiteStatus: %v", err)
	}
	if !KinPinSiteMatchesCID(status, cid) || status.Current == nil || status.Current.URL == "" {
		t.Fatalf("expected verified snapshot matching CID, got %+v", status)
	}
}
