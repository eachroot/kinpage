package nativeui

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

const publishTasksPluginID = "kinpage.publish-tasks"

type pluginRailPosition int

const (
	pluginRailHidden pluginRailPosition = iota
	pluginRailWorkspace
	pluginRailTools
)

// nativePlugin contributes a trusted, bundled surface to the native shell.
type nativePlugin struct {
	id, title, description     string
	required, enabledByDefault bool
	icon                       func() *ui.SVG
	rail                       pluginRailPosition
	start                      func() error
	restoreOnStartup           bool
	open, stop                 func()
	configure                  func()
	workspace, dialogs         func(*ui.Context)
	modalOpen                  func() bool
	settings                   *nativePluginSettings
	siteSettings               *nativePluginSiteSettings
}

type nativePluginSettings struct {
	tab      int
	targetID string
	keywords []string
	view     func(*ui.Context)
	refresh  func()
}

type nativePluginSiteSettings struct {
	tab      int
	keywords []string
	view     func(*ui.Context)
}

func (a *App) registerPublishTasksPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: publishTasksPluginID, title: "publish.tasks", description: "plugins.publishTasksDesc",
		required: true, icon: lucide.ListTodo,
		open: func() {
			a.publicationHistory = publishHistoryState{open: true}
			a.MarkPublicationJobsDirty()
			a.refreshPublicationJobs()
		},
		dialogs:   a.viewPublishHistory,
		modalOpen: func() bool { return a.publicationHistory.open },
	})
}

func (a *App) pluginByID(id string) (nativePlugin, bool) {
	for _, plugin := range a.plugins {
		if plugin.id == id {
			return plugin, true
		}
	}
	return nativePlugin{}, false
}

func (a *App) pluginEnabled(plugin nativePlugin) bool {
	return plugin.required || !slices.Contains(a.disabledPlugins, plugin.id) &&
		(plugin.enabledByDefault || slices.Contains(a.enabledPlugins, plugin.id))
}

func (a *App) pluginEnabledByID(id string) bool {
	plugin, ok := a.pluginByID(id)
	return ok && a.pluginEnabled(plugin)
}

func (a *App) inheritLegacyPluginEnabled(id string, enabled bool) {
	if enabled && !slices.Contains(a.enabledPlugins, id) && !slices.Contains(a.disabledPlugins, id) {
		a.enabledPlugins = append(a.enabledPlugins, id)
	}
}

// Contain faults at the plugin boundary. A callback may panic with credentials
// or private content, so report the affected plugin without the panic value.
func (a *App) startNativePlugin(p nativePlugin) (err error) {
	if p.start == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			err = errors.New(a.tf("plugins.startFailed", a.t(p.title)))
		}
		if err != nil {
			err = errors.Join(err, a.stopNativePlugin(p))
		}
	}()
	return p.start()
}

func (a *App) stopNativePlugin(p nativePlugin) (err error) {
	if p.stop == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			err = errors.New(a.tf("plugins.stopFailed", a.t(p.title)))
		}
	}()
	p.stop()
	return nil
}

// RestoreServicePlugins applies stored enablement after the service hosts are ready.
func (a *App) RestoreServicePlugins() {
	if a.backend == nil {
		return
	}
	api, _ := a.backend.LocalAPIStatus()
	a.inheritLegacyPluginEnabled(localAPIPluginID, api.Enabled)
	for _, plugin := range a.plugins {
		if plugin.restoreOnStartup && a.pluginEnabled(plugin) {
			if err := a.startNativePlugin(plugin); err != nil {
				a.setError(err.Error())
			}
		}
	}
	_ = a.maybeSaveLayoutPrefs()
}

func (a *App) siteSettingsPlugin(tab int) (nativePlugin, bool) {
	for _, plugin := range a.plugins {
		if plugin.siteSettings != nil && plugin.siteSettings.tab == tab && a.pluginEnabled(plugin) {
			return plugin, true
		}
	}
	return nativePlugin{}, false
}

func (a *App) pluginForSettingsTab(tab int) (nativePlugin, bool) {
	for _, plugin := range a.plugins {
		if plugin.settings != nil && plugin.settings.tab == tab {
			return plugin, true
		}
	}
	return nativePlugin{}, false
}

func (a *App) setPluginEnabled(id string, enabled bool) error {
	plugin, ok := a.pluginByID(id)
	if !ok || plugin.required && !enabled {
		return errors.New("plugin cannot be changed")
	}
	if enabled == a.pluginEnabled(plugin) {
		return nil
	}

	previousEnabled, previousDisabled := a.enabledPlugins, a.disabledPlugins
	matchesID := func(value string) bool { return value == id }
	a.enabledPlugins = slices.DeleteFunc(slices.Clone(previousEnabled), matchesID)
	a.disabledPlugins = slices.DeleteFunc(slices.Clone(previousDisabled), matchesID)
	if enabled {
		a.enabledPlugins = append(a.enabledPlugins, id)
	} else {
		a.disabledPlugins = append(a.disabledPlugins, id)
	}
	if enabled && plugin.start != nil {
		if err := a.startNativePlugin(plugin); err != nil {
			a.enabledPlugins, a.disabledPlugins = previousEnabled, previousDisabled
			return err
		}
	}
	if err := a.maybeSaveLayoutPrefs(); err != nil {
		a.enabledPlugins, a.disabledPlugins = previousEnabled, previousDisabled
		saveErr := fmt.Errorf("%s (%w)", a.t("plugins.saveFailed"), err)
		if enabled && plugin.start != nil {
			return errors.Join(saveErr, a.stopNativePlugin(plugin))
		}
		return saveErr
	}
	if !enabled {
		if err := a.stopNativePlugin(plugin); err != nil {
			// A failed stop may leave a live service. Keep the switch available
			// for retry and undo the disabled preference we just saved.
			a.enabledPlugins, a.disabledPlugins = previousEnabled, previousDisabled
			return errors.Join(err, a.maybeSaveLayoutPrefs())
		}
		if a.mode == viewPlugin && a.activePlugin == id {
			a.mode, a.activePlugin = viewOverview, ""
			a.clearStatus()
		}
		if plugin.settings != nil && a.toolsModal.open && a.toolsModal.tab == plugin.settings.tab {
			a.openToolsModal(toolsTabPlugins)
		}
	}
	return nil
}

func (a *App) openPlugin(id string) {
	plugin, ok := a.pluginByID(id)
	if !ok || !a.pluginEnabled(plugin) || plugin.open == nil {
		return
	}
	if plugin.workspace == nil {
		plugin.open()
		return
	}
	a.guardUnsaved(func() {
		if !a.pluginEnabled(plugin) {
			return
		}
		a.mode, a.activePlugin = viewPlugin, plugin.id
		a.editing = false
		a.clearStatus()
		plugin.open()
	})
}

func (a *App) openPluginConfiguration(plugin nativePlugin) {
	if !a.pluginEnabled(plugin) || plugin.configure == nil {
		return
	}
	if plugin.settings != nil {
		a.refreshToolsTab(plugin.settings.tab)
	}
	plugin.configure()
}

func (a *App) viewPluginWorkspace(c *ui.Context) {
	if plugin, ok := a.pluginByID(a.activePlugin); ok && a.pluginEnabled(plugin) && plugin.workspace != nil {
		plugin.workspace(c)
	}
}
