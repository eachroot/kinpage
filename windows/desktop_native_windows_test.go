//go:build kinpage_native

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"windows/internal/nativeui"
)

// MyGo must own the initial OS thread. The child process keeps its event loop,
// single-instance identity and WebView2 profile separate from the normal tests.
func TestMain(m *testing.M) {
	root := os.Getenv("KINPAGE_NATIVE_TEST_ROOT")
	if root == "" {
		os.Exit(m.Run())
	}
	mygo.App.SetName("KinPage Test " + filepath.Base(root))
	mygo.App.SetPath(mygo.PathUserData, root)
	if os.Getenv("KINPAGE_NATIVE_TEST_SECOND") == "1" {
		if mygo.App.RequestSingleInstanceLock() {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if err := runNativeDesktopProbe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func TestDesktopNativeWindow(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	root, err := os.MkdirTemp(t.TempDir(), "desktop-")
	if err != nil {
		t.Fatal(err)
	}
	cmd.Env = append(os.Environ(), "KINPAGE_NATIVE_TEST_ROOT="+root, "TEMP="+root, "TMP="+root)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("desktop smoke: %v (%v)\n%s", err, ctx.Err(), output)
	}
}

// Keep the web content local and deterministic. Library, store, App, the
// template preview sheet and the untrusted WebView2 host are the real ones.
type nativeProbeLibrary struct{ *Library }

func (nativeProbeLibrary) BuiltinTemplatePreview(string) (string, error) {
	return "<!doctype html><title>KinPage Local Preview</title><p>本地预览</p>", nil
}

func runNativeDesktopProbe() error {
	if !mygo.App.RequestSingleInstanceLock() {
		return fmt.Errorf("could not get test instance lock")
	}
	result := make(chan error, 1)
	second := make(chan struct{}, 1)
	mygo.App.OnSecondInstance(func([]string, string) { second <- struct{}{} })
	mygo.App.WhenReady(func() {
		lib := &Library{}
		app := nativeui.NewDeferred(nativeProbeLibrary{lib})
		win := mygo.NewWindow(mygo.WindowOptions{Title: "KinPage Native Test", Width: 1280, Height: 820, Hidden: true, Content: ui.View(app.View)})
		initial := app.InitialLoad(context.Background(), win.Update)
		go func() {
			result <- exerciseNativeWindow(win, app, lib, initial, second)
			mygo.RunOnMain(func() { app.Close(); win.Destroy(); mygo.App.Quit() })
		}()
	})
	if err := mygo.App.Run(); err != nil {
		return err
	}
	select {
	case err := <-result:
		return err
	default:
		return fmt.Errorf("window closed before probe finished")
	}
}

func exerciseNativeWindow(win *mygo.Window, app *nativeui.App, lib *Library, initial func(), second <-chan struct{}) error {
	site, err := lib.CreateSite("窗口验证", "")
	if err != nil {
		return err
	}
	initial()
	onWindow := func(fn func() error) error {
		done := make(chan error, 1)
		win.Update(func() { done <- fn() })
		return <-done
	}
	if err := onWindow(func() error { return app.NativeSmokeDraft(site.ID) }); err != nil {
		return err
	}
	if png, err := win.CapturePage(); err != nil || len(png) == 0 {
		return fmt.Errorf("draft capture: %v", err)
	}
	drafts, err := (&Library{}).Drafts(site.ID)
	if err != nil || len(drafts) != 1 || drafts[0].Content != "本地正文" {
		return fmt.Errorf("missing saved draft: %v", err)
	}
	child := exec.Command(os.Args[0], "-test.run=^$")
	child.Env = append(os.Environ(), "KINPAGE_NATIVE_TEST_SECOND=1")
	if out, err := child.CombinedOutput(); err != nil {
		return fmt.Errorf("second launch: %v %s", err, out)
	}
	select {
	case <-second:
	case <-time.After(5 * time.Second):
		return fmt.Errorf("missing second launch notification")
	}
	for i := 0; i < 2; i++ {
		load := make(chan error, 1)
		var preview *mygo.WebView
		if err := onWindow(func() error {
			app.SetWebViewFactory(func() (nativeui.WebViewHost, error) {
				host, err := newDesktopWebView(win)
				if err != nil {
					return nil, err
				}
				preview = host.wv
				preview.Page().OnPageTitleUpdated(func(e *mygo.TitleEvent) {
					if e.Title == "KinPage Local Preview" {
						select {
						case load <- nil:
						default:
						}
					}
				})
				preview.Page().OnDidFailLoad(func(e *mygo.LoadError) {
					select {
					case load <- e:
					default:
					}
				})
				return host, nil
			})
			return app.NativeSmokePreview(true)
		}); err != nil {
			return err
		}
		select {
		case err := <-load:
			if err != nil {
				return err
			}
		case <-time.After(10 * time.Second):
			return fmt.Errorf("preview %d did not load", i)
		}
		if err := onWindow(func() error { return app.NativeSmokePreview(false) }); err != nil {
			return err
		}
		if _, err := win.CapturePage(); err != nil {
			return err
		}
		if preview == nil || !preview.IsDestroyed() {
			return fmt.Errorf("preview %d was not released", i)
		}
	}
	return nil
}
