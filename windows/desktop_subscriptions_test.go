package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"windows/internal/store"
)

func localDesktopFeed(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/feed.xml" && r.URL.Path != "/new.xml" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = io.WriteString(w, "<rss version=\"2.0\"><channel><title>本地周刊</title>"+
			"<item><guid>one</guid><title>山间小屋</title><description>山林</description></item>"+
			"<item><guid>two</guid><title>午后散步</title><description>公园</description></item>"+
			"<item><guid>three</guid><title>远方来信</title><description>书信</description></item></channel></rss>")
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func (d *desktopFlow) follow(url string) {
	d.t.Helper()
	d.click("关注站点…")
	d.typeIn("订阅地址", url)
	d.click("关注")
}

func TestDesktopFollowWhileEditing(t *testing.T) {
	for _, choice := range []string{"取消", "放弃更改", "保存并继续"} {
		t.Run(choice, func(t *testing.T) {
			feed := localDesktopFeed(t)
			d := newDesktopFlow(t)
			s := d.site("写作站")
			d.mount()
			d.editSavedDraft(s.Name)
			d.follow(feed + "/feed.xml")
			deadline := time.Now().Add(5 * time.Second)
			for !d.app.NavigationPending() && !d.HasText("山间小屋") && time.Now().Before(deadline) {
				d.app.Refresh()
				d.Frame()
				time.Sleep(time.Millisecond)
			}
			if !d.app.NavigationPending() {
				t.Fatal("following a feed skipped the unsaved editor prompt")
			}
			d.click(choice)
			if subs, err := (&Library{}).Subscriptions(); err != nil || len(subs) != 1 {
				t.Fatalf("successful follow lost: %v, %d feeds", err, len(subs))
			}
			_, editor := d.Find("Markdown 正文编辑器")
			if choice == "取消" {
				if !editor || d.HasText("山间小屋") {
					t.Fatal("cancel left the editor")
				}
				d.Key(ui.Ctrl, ui.KeyS)
			} else if editor || !d.HasText("山间小屋") {
				t.Fatal("did not open the new subscription")
			}
			want := "继续输入的正文"
			if choice == "放弃更改" {
				want = ""
			}
			d.checkDraft(s.ID, want)
		})
	}
}

func TestDesktopSubscriptionLifecycle(t *testing.T) {
	server := localDesktopFeed(t)
	d := newDesktopFlow(t)
	d.site("周刊读者")
	d.mount()
	d.follow(server + "/feed.xml")
	d.waitText("山间小屋")
	check := func(unread, starred int) store.Subscription {
		t.Helper()
		all, err := (&Library{}).Subscriptions()
		if err != nil || len(all) != 1 || len(all[0].Feed.Items) != 3 {
			t.Fatalf("subscriptions on disk: %d, %v", len(all), err)
		}
		u, s := 0, 0
		for _, item := range all[0].Feed.Items {
			if !item.Read {
				u++
			}
			if item.Starred {
				s++
			}
		}
		if u != unread || s != starred {
			t.Fatalf("got unread=%d starred=%d, want %d/%d", u, s, unread, starred)
		}
		// The sidebar renders a badge immediately after its label only
		// for a nonempty group. Also check the zero transition.
		texts := slices.Compact(d.Texts())
		for label, want := range map[string]int{"未读": unread, "收藏": starred} {
			idx := slices.Index(texts, label)
			if idx < 0 || idx+1 >= len(texts) {
				t.Fatal("missing smart group", label)
			}
			count, _ := strconv.Atoi(texts[idx+1])
			if count != want {
				t.Fatalf("%s badge=%d want=%d", label, count, want)
			}
		}
		return all[0]
	}
	action := func(label string) {
		t.Helper()
		d.click("订阅操作")
		if err := d.ChooseMenuItem(label); err != nil {
			t.Fatal(err)
		}
		d.Frame()
	}
	check(2, 0)
	if !d.HasText("2 未读 · 共 3 篇") {
		t.Fatal("wrong unread count on first open")
	}
	d.click("星标")
	check(2, 1)
	d.siteMenu("午后散步", "标为已读")
	check(1, 1)
	if !d.HasText("1 未读 · 共 3 篇") {
		t.Fatal("wrong unread count after marking one")
	}
	d.click("收藏")
	if !d.HasText("山间小屋") || d.HasText("远方来信") {
		t.Fatal("starred smart list did not filter items")
	}
	d.click("本地周刊")
	action("全部标为已读")
	check(0, 1)
	d.click("未读")
	if !d.HasText("暂无订阅内容") {
		t.Fatal("unread smart list still has read items")
	}
	d.click("本地周刊")
	action("编辑订阅…")
	d.replaceText("订阅地址", server+"/new.xml")
	d.replaceText("自定义名称", "散步周报")
	d.click("保存订阅")
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		d.app.Refresh()
		d.Frame()
		if !d.HasText("编辑订阅") && d.HasText("散步周报") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if d.HasText("编辑订阅") || !d.HasText("散步周报") {
		t.Fatal("timed out waiting for subscription edit modal to close with updated title")
	}
	sub := check(0, 1)
	if sub.CustomTitle != "散步周报" || sub.URL != server+"/new.xml" {
		t.Fatal("subscription edit was not persisted")
	}
	action("取消关注")
	d.click("取消")
	check(0, 1)
	action("取消关注")
	d.click("取消关注")
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		d.app.Refresh()
		d.Frame()
		subs, err := (&Library{}).Subscriptions()
		if err != nil {
			t.Fatal(err)
		}
		if len(subs) == 0 && !d.HasExactText("散步周报") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("unfollow did not remove the persisted subscription and sidebar item")
}
