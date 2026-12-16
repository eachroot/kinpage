package nativeui

import (
	"path/filepath"
	"strings"
	"testing"
)

const lifecyclePanicDetail = "private plugin diagnostic 8b31"

// Catch an escaped panic only at the test boundary so the resource and retry
// assertions can still report what happened to the rest of the application.
func exercisePluginAction(t *testing.T, app *App, action func()) {
	t.Helper()
	defer func() {
		if recover() != nil {
			t.Error("a plugin panic escaped into the application")
		}
		if strings.Contains(app.statusText, lifecyclePanicDetail) {
			t.Error("private panic details reached the UI")
		}
	}()
	action()
}

func expectPluginToggleError(t *testing.T, app *App, id string, enabled bool) {
	t.Helper()
	exercisePluginAction(t, app, func() {
		err := app.setPluginEnabled(id, enabled)
		if err == nil || err.Error() == "" {
			t.Error("failed plugin transition did not report an error")
		} else if strings.Contains(err.Error(), lifecyclePanicDetail) {
			t.Error("plugin toggle returned private panic details")
		}
	})
}

func TestPluginLifecycleStartPanicRollsBackAndCanRetry(t *testing.T) {
	app := New(&fakeBackend{})
	attempts, resources := 0, 0
	plugin := nativePlugin{
		id: "test.start",
		start: func() error {
			attempts++
			resources++
			if attempts == 1 {
				panic(lifecyclePanicDetail)
			}
			return nil
		},
		stop: func() { resources-- },
	}
	app.plugins = []nativePlugin{plugin}
	expectPluginToggleError(t, app, plugin.id, true)
	if resources != 0 || app.pluginEnabledByID(plugin.id) {
		t.Error("failed activation left a resource or an enabled plugin behind")
	}
	if err := app.setPluginEnabled(plugin.id, true); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 || resources != 1 || !app.pluginEnabledByID(plugin.id) {
		t.Error("retry did not perform a clean activation")
	}
	app.Close()
	if resources != 0 {
		t.Error("resource remained after closing the application")
	}
}

func TestPluginLifecycleRestoreContinuesAfterPanic(t *testing.T) {
	app := New(&fakeBackend{})
	var partial, healthy bool
	app.plugins = []nativePlugin{
		{
			id: "test.broken", enabledByDefault: true, restoreOnStartup: true,
			start: func() error {
				partial = true
				panic(lifecyclePanicDetail)
			},
			stop: func() { partial = false },
		},
		{
			id: "test.healthy", enabledByDefault: true, restoreOnStartup: true,
			start: func() error { healthy = true; return nil },
			stop:  func() { healthy = false },
		},
	}
	defer app.Close()
	exercisePluginAction(t, app, app.RestoreServicePlugins)
	if partial || !healthy {
		t.Errorf("startup left the broken resource active=%v, healthy service running=%v", partial, healthy)
	}
	if !app.statusIsErr || app.statusText == "" {
		t.Error("startup failure was not reported to the user")
	}
}

func TestPluginLifecycleStopPanicCanRetry(t *testing.T) {
	prefs := filepath.Join(t.TempDir(), "layout.json")
	attempts := 0
	running := false
	plugin := nativePlugin{
		id:    "test.stop",
		start: func() error { running = true; return nil },
		stop: func() {
			attempts++
			if attempts == 1 {
				panic(lifecyclePanicDetail)
			}
			running = false
		},
	}
	open := func() *App {
		app := New(&fakeBackend{})
		app.plugins = []nativePlugin{plugin}
		app.EnablePrefsPersistence(prefs)
		return app
	}
	app := open()
	if err := app.setPluginEnabled(plugin.id, true); err != nil {
		t.Fatal(err)
	}
	expectPluginToggleError(t, app, plugin.id, false)
	if !app.pluginEnabledByID(plugin.id) || !open().pluginEnabledByID(plugin.id) {
		t.Error("failed stop was shown or saved as a successful shutdown")
	}
	if err := app.setPluginEnabled(plugin.id, false); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 || running || app.pluginEnabledByID(plugin.id) || open().pluginEnabledByID(plugin.id) {
		t.Error("retry did not stop the service and save its disabled state")
	}
}

func TestPluginLifecycleCloseContinuesAfterPanic(t *testing.T) {
	app := New(&fakeBackend{})
	var brokenStopped, healthyStopped bool
	app.plugins = []nativePlugin{
		{
			id: "test.broken", enabledByDefault: true,
			stop: func() {
				brokenStopped = true
				panic(lifecyclePanicDetail)
			},
		},
		{
			id: "test.healthy", enabledByDefault: true,
			stop: func() { healthyStopped = true },
		},
	}
	exercisePluginAction(t, app, app.Close)
	if !brokenStopped || !healthyStopped {
		t.Error("not all plugins were given a chance to release their resources")
	}
}
