package nativeui

import (
	"github.com/egoist/mygo/ui"
	"strings"
)

// WebViewHost abstracts an embedded sandboxed WebView2 instance created by
// mygo.Window.NewWebView so nativeui stays testable in headless ui.Tester runs.
type WebViewHost interface {
	Native() ui.NativeWebView
	LoadHTML(html, baseURL string)
	LoadURL(rawURL string) error
	Destroy()
}

// WebViewFactory constructs a new untrusted/sandboxed WebViewHost bound to the
// native host window.
type WebViewFactory func() (WebViewHost, error)

// SetWebViewFactory injects the host window's WebView creator for in-app
// template previews and subscription original-webpage viewing.
func (a *App) SetWebViewFactory(fn WebViewFactory) {
	a.newWebView = fn
}

func (a *App) destroyTemplatePreviewWV() {
	if a.templatePreview.wv != nil {
		a.templatePreview.wv.Destroy()
		a.templatePreview.wv = nil
	}
}

// Resolve the original-page mode before the toolbar and reader render, so
// both offer the same mode and a failed preview can be retried immediately.
func (a *App) syncSubscriptionWebView() {
	inSubMode := a.mode == viewToday || a.mode == viewUnread || a.mode == viewStarred || a.mode == viewSubscription
	if !inSubMode || !a.subShowWebView || a.newWebView == nil {
		a.destroySubWebView()
		return
	}
	cur, ok := a.currentSubItem()
	if !ok || strings.TrimSpace(cur.item.Link) == "" {
		a.destroySubWebView()
		return
	}
	target := strings.TrimSpace(cur.item.Link)
	if a.subWebView == nil {
		wv, err := a.newWebView()
		if err != nil || wv == nil {
			a.subShowWebView = false
			return
		}
		a.subWebView = wv
	}
	if target != a.subWebViewURL {
		if err := a.subWebView.LoadURL(target); err != nil {
			a.destroySubWebView()
			a.subShowWebView = false
			a.setError(a.tf("status.openWebErr", err.Error()))
			return
		}
		a.subWebViewURL = target
	}
}

func (a *App) destroySubWebView() {
	if a.subWebView != nil {
		a.subWebView.Destroy()
		a.subWebView = nil
	}
	a.subWebViewURL = ""
}
