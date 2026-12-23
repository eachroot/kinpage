//go:build kinpage_native

package nativeui

import "fmt"

// These entry points are compiled only for the opt-in native desktop probe.
// Headless interaction tests drive the same actions through the controls.
func (a *App) NativeSmokeDraft(siteID string) error {
	if a.findSiteByID(siteID) == nil {
		return fmt.Errorf("initial load missed smoke site")
	}
	a.startNewDraft(siteID)
	a.editorTitle = "窗口草稿"
	a.editorBuffer.Reset("本地正文")
	if !a.saveCurrentDraft() {
		return fmt.Errorf("draft save failed")
	}
	a.Refresh()
	return nil
}

func (a *App) NativeSmokePreview(open bool) error {
	if open {
		a.openExternal = func(string) error { return fmt.Errorf("external browser fallback in native test") }
		a.previewBuiltinTemplate("local-probe", "本地预览")
		if !a.templatePreview.open {
			return fmt.Errorf("template preview failed: %s", a.integrations.err)
		}
	} else {
		a.templatePreview.open = false
	}
	a.Refresh()
	return nil
}
