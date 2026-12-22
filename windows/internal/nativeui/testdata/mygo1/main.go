// Run a hidden Windows window with synthetic data. CapturePage renders the
// actual native content, so an unchanged loading frame is observable.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func main() {
	out := flag.String("out", "", "optional directory for native window captures")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out string) error {
	dir, err := os.MkdirTemp("", "kinpage-mygo1-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	db, err := store.Open(dir)
	if err != nil {
		return err
	}
	site, err := db.CreateSite("邻页 · 验证站点", "")
	if err != nil {
		return err
	}
	mygo.App.SetName("KinPage MyGo Probe")
	mygo.App.SetPath(mygo.PathUserData, dir)
	result := make(chan error, 1)
	mygo.App.WhenReady(func() {
		ready := ui.NewSignal(snapshot{})
		preview := ui.NewSignal[*mygo.WebView](nil)
		ed := newEditor()
		ed.Buffer.Reset("# 邻页\n\n中文编辑与 Markdown 预览。\n\n```go\nfmt.Println(42)\n```")
		pending := snapshot{}
		opts := mygo.WindowOptions{
			Title: "KinPage · MyGo 1.0", Width: 1000, Height: 620, Hidden: true,
			TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 44,
			Content: ui.View(func() {
				// Only a rerun of the old-style view could show this change.
				if pending.site != "" {
					ui.Text(pending.site)
					return
				}
				ui.Show(func() bool { return preview.Get() != nil }, func() {
					v := preview.Peek()
					ui.OnCleanup(v.Destroy)
					ui.WebView(v).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, func() {
					workspace(ready, ed, func(body string) error {
						_, err := db.SaveDraft(site.ID, "", "", "草稿", body)
						return err
					})
				})
			}),
		}
		win := mygo.NewWindow(opts)
		go func() {
			err := compareFrames(win, db, &pending, ready, out)
			if err == nil {
				err = checkWebView(win, preview)
			}
			result <- err
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		return err
	}
	select {
	case err := <-result:
		return err
	default:
		return fmt.Errorf("window closed before the probe completed")
	}
}

// Use the same untrusted WebView2 configuration as the desktop host. A
// unique title confirms that the local HTML document really loaded.
func checkWebView(win *mygo.Window, preview *ui.Signal[*mygo.WebView]) error {
	for i := 1; i <= 2; i++ {
		v, err := win.NewWebView(mygo.WebViewOptions{Page: mygo.PageOptions{Untrusted: true}})
		if err != nil {
			return err
		}
		title := fmt.Sprintf("KinPage preview %d", i)
		done := make(chan error, 1)
		onResult := func(err error) {
			select {
			case done <- err:
			default:
			}
		}
		win.Update(func() {
			preview.Set(v)
			v.Page().OnPageTitleUpdated(func(e *mygo.TitleEvent) {
				if e.Title == title {
					onResult(nil)
				}
			})
			v.Page().OnDidFailLoad(func(e *mygo.LoadError) { onResult(e) })
			v.Page().LoadHTML("<!doctype html><title>"+title+"</title><p>本地预览</p>", "")
		})
		select {
		case err := <-done:
			if err != nil {
				return err
			}
		case <-time.After(10 * time.Second):
			return fmt.Errorf("WebView2 did not load %q", title)
		}
		win.Update(func() { preview.Set(nil) })
		if _, err := win.CapturePage(); err != nil {
			return err
		}
		if !v.IsDestroyed() {
			return fmt.Errorf("preview %d survived unmount", i)
		}
	}
	fmt.Println("PASS: loaded local HTML and released two untrusted WebView2 instances")
	return nil
}

func compareFrames(win *mygo.Window, db *store.Store, pending *snapshot, ready *ui.Signal[snapshot], out string) error {
	capture := func(name string) ([]byte, error) {
		img, err := win.CapturePage()
		if err == nil && out != "" {
			err = os.WriteFile(filepath.Join(out, name+".png"), img, 0600)
		}
		return img, err
	}
	loading, err := capture("loading")
	if err != nil {
		return err
	}
	next, err := readLibrary(db)
	if err != nil {
		return err
	}
	// Sequence posts on the window thread. CapturePage waits for earlier
	// updates and renders the current tree without any user input.
	mygo.RunOnMain(func() { *pending = next })
	win.Invalidate()
	plain, err := capture("plain")
	if err != nil {
		return err
	}
	if !bytes.Equal(loading, plain) {
		return fmt.Errorf("unexpected change after updating the plain field")
	}
	done := make(chan struct{})
	win.Update(func() {
		ready.Set(next)
		close(done)
	})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		return fmt.Errorf("window update timed out")
	}
	loaded, err := capture("signal")
	if err != nil {
		return err
	}
	if bytes.Equal(plain, loaded) {
		return fmt.Errorf("signal update did not replace the loading frame")
	}
	fmt.Println("PASS: plain field + Invalidate retained the loading frame; signal + Window.Update replaced it")
	return nil
}
