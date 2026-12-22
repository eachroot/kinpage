//go:build windows

package nativeui

import (
	"cmp"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"windows/internal/remoteworkspace"
)

const kinLinkDefault = "https://kinlink.eachroot.com"

// Use the real Windows configuration store without opening a network connection.
type relaySettingsBackend struct {
	servicePluginTestBackend
	host *remoteworkspace.Host
}

func (b *relaySettingsBackend) DefaultRemoteRelay() string { return kinLinkDefault }
func (b *relaySettingsBackend) RemoteWorkspaceStatus() (remoteworkspace.Status, error) {
	return b.host.Status(), nil
}
func (b *relaySettingsBackend) ConfigureRemoteWorkspace(origin string) error {
	return b.host.Configure(origin)
}
func (b *relaySettingsBackend) SetRemoteWorkspacePaused(paused bool) error {
	b.host.SetPaused(paused)
	return nil
}

func TestKinLinkRelaySettingsSurviveRestart(t *testing.T) {
	const legacy = "https://paired.example.test"
	for _, tc := range []struct {
		name, saved, input, want string
		invalid                  bool
	}{
		{name: "default", want: kinLinkDefault},
		{name: "self-hosted", input: "  https://Relay.example.test:8443/  ", want: "https://relay.example.test:8443"},
		{name: "existing pairing", saved: legacy, want: legacy},
		{name: "blank input", saved: legacy, input: "   ", want: legacy},
		{name: "invalid input", saved: legacy, input: "http://example.test", want: legacy, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			openHost := func() *remoteworkspace.Host {
				t.Helper()
				host, err := remoteworkspace.OpenHost(root, "Test desktop", nil, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				host.SetPaused(true)
				return host
			}
			if tc.saved != "" {
				if err := openHost().Configure(tc.saved); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "integrations", "remote", "devices.json")
				device := `[{"id":"old-phone","name":"Paired phone","relay":"https://paired.example.test"}]`
				if err := os.WriteFile(path, []byte(device), 0600); err != nil {
					t.Fatal(err)
				}
			}
			openSettings := func(host *remoteworkspace.Host, firstRun bool) (*App, *ui.Tester) {
				t.Helper()
				app := New(&relaySettingsBackend{host: host})
				app.EnablePrefsPersistence(filepath.Join(root, "nativeui-layout.json"))
				app.RestoreServicePlugins()
				if firstRun {
					if err := app.setPluginEnabled(remoteWorkspacePluginID, true); err != nil {
						t.Fatal(err)
					}
				} else if !app.pluginEnabledByID(remoteWorkspacePluginID) {
					t.Fatal("plugin was not restored after restart")
				}
				app.openToolsModal(toolsTabRemote)
				tt := ui.NewTester(app.View, 1360, 960)
				tt.Frame()
				return app, tt
			}
			host := openHost()
			app, tt := openSettings(host, true)
			initial := cmp.Or(tc.saved, kinLinkDefault)
			if app.toolsModal.remote.relay != initial || host.Status().Relay != tc.saved {
				t.Fatal("opening settings must prefill without configuring a relay")
			}
			if tc.input != "" {
				label, ok := tt.Find(app.t("settings.remote.address"))
				if !ok {
					t.Fatal("relay address field not found")
				}
				tt.ClickAt(ui.Point{X: label.X + label.W/2, Y: label.Y + label.H + 18})
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type(tc.input)
				if app.toolsModal.remote.relay != tc.input {
					t.Fatal("failed to edit the relay field")
				}
			}
			connect := app.t("settings.remote.enable")
			_, canSubmit := tt.Find(connect)
			if canSubmit != (tc.saved != tc.want || tc.invalid) {
				t.Errorf("unexpected connect button visibility for %q", tc.input)
			}
			if canSubmit {
				if err := tt.Click(connect); err != nil {
					t.Fatal(err)
				}
			}
			if (app.toolsModal.err != "") != tc.invalid {
				t.Errorf("unexpected validation result for %q", tc.input)
			}
			app.Close()

			restarted := openHost()
			if got := restarted.Status().Relay; got != tc.want {
				t.Fatalf("saved relay after restart = %q, want %q", got, tc.want)
			}
			reopened, view := openSettings(restarted, false)
			defer reopened.Close()
			if got := reopened.toolsModal.remote.relay; got != tc.want {
				t.Fatalf("reopened relay field = %q, want %q", got, tc.want)
			}
			if _, found := view.Find("Paired phone"); tc.saved != "" && !found {
				t.Fatal("existing pairing is no longer visible")
			}
		})
	}
}
