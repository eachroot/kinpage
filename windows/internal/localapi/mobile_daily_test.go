package localapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"windows/internal/store"
)

func TestMobileWorkspaceDailyOnBothTransports(t *testing.T) {
	root := t.TempDir()
	lib, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveConfig(root, true, 8086, true, "Planet", "test-passcode"); err != nil {
		t.Fatal(err)
	}
	api := NewServer(Backend{
		OpenStore:        func() (*store.Store, error) { return lib, nil },
		MobileCalendar:   func(time.Time) (string, string) { return "", "03-atmospheric-wash" },
		WakePublications: func() { t.Fatal("workspace read started publication") },
	})
	direct := api.buildHandler(root)
	read := func(h http.Handler, auth bool) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v0/mobile/workspace", nil)
		if auth {
			req.SetBasicAuth("Planet", "test-passcode")
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		var body map[string]any
		if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "no-store" ||
			json.Unmarshal(res.Body.Bytes(), &body) != nil || body["articlesVersion"] != float64(1) ||
			body["publishTasksVersion"] != float64(1) || body["publishImagesVersion"] != float64(1) {
			t.Fatalf("workspace: %d %s", res.Code, res.Body)
		}
		daily, _ := body["daily"].(map[string]any)
		for _, k := range []string{"date", "calendarText", "quote", "imageUrl"} {
			if v, _ := daily[k].(string); v == "" {
				t.Fatalf("missing daily.%s: %v", k, daily)
			}
		}
		images, _ := daily["images"].([]any)
		if len(images) != 6 || images[3] != daily["imageUrl"] {
			t.Fatalf("expected six images with the desktop choice selected: %v", daily)
		}
		for _, image := range images {
			if url, ok := image.(string); !ok || !strings.HasPrefix(url, "https://daily.eachroot.com/v1/") {
				t.Fatalf("unexpected daily image: %v", image)
			}
		}
		return daily
	}
	before := time.Now().Format(time.DateOnly)
	first := read(direct, true)
	second := read(http.HandlerFunc(api.ServePairedMobile), false)
	if before == time.Now().Format(time.DateOnly) {
		if first["date"] != before || !reflect.DeepEqual(first, second) {
			t.Fatalf("desktop date %s, direct %v, paired %v", before, first, second)
		}
	}
}
