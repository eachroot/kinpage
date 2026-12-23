package nativeui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"windows/internal/store"
)

func TestNativeUIShowsIPNSReceiptWhenKinPinEndpointIsGone(t *testing.T) {
	site := store.Site{ID: "s1", Name: "山野通信"}
	backend := &fakeBackend{sites: []store.Site{site}, publishJobs: []store.PublishJob{{Task: store.PublishTask{
		TaskID: "task", SiteID: site.ID, SiteName: site.Name, Source: store.PublishDesktop, Status: store.PublishPublishing,
	}}}}
	app := New(backend)
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(site.Name); err != nil {
		t.Fatal(err)
	}
	job := &backend.publishJobs[0]
	job.Task.Status = store.PublishFailed
	job.Task.Failure = &store.PublishFailure{Code: store.PublishKinPinEndpointGone, Message: "IPNS 已发布，KinPin 接口已停用（HTTP 410）。"}
	job.Task.Result = &store.PublishOutput{CID: "bafy-test-cid"}
	job.NativeResult = []byte(`{"cid":"bafy-test-cid","ipns":"k51example","pinnableWarning":"Filebase 未完成"}`)
	app.MarkPublicationJobsDirty()
	app.Refresh()
	tt.Frame()
	if !tt.HasText("bafy-test-cid") || !tt.HasText("HTTP 410") || !tt.HasText("Filebase 未完成") || tt.HasText("已托管") {
		t.Fatalf("missing receipt or hosting warning: %+v", app.publishModal)
	}
	job.NativeResult = nil
	if got := app.publicationOutcome(*job); !strings.Contains(got.err, "410") {
		t.Fatal("missing IPNS receipt should still show a failure")
	}
}

func TestNativeUIOpensMobilePublishTaskFromSharedHistory(t *testing.T) {
	task := store.PublishTask{
		TaskID: "5ae2f836-e5d4-4359-be7d-4d9927219768", SiteID: "s1", SiteName: "山野通信",
		Title: "来自手机的稿件", Source: store.PublishMobile, Status: store.PublishVerifying, Version: 3,
	}
	backend := &fakeBackend{
		sites:       []store.Site{{ID: "s1", Name: task.SiteName}},
		publishJobs: []store.PublishJob{{Task: task}},
	}
	app := New(backend)
	t.Cleanup(app.Close)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click("发布任务"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(task.Title); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(task.TaskID) || !tt.HasText("手机发起") || !tt.HasText("托管核验") || tt.HasText("已托管") {
		t.Fatal("expected the persisted mobile ID, source and verification phase")
	}
	job := &backend.publishJobs[0]
	job.Task.Status = store.PublishCompleted
	job.Task.Version++
	job.Task.Result = &store.PublishOutput{
		CID: "test-cid", ArticleURL: "https://journal.example.org/field-notes/",
		Hosted: &store.HostedPublication{CID: "test-cid", VerifiedAt: 1787630400000},
	}
	app.MarkPublicationJobsDirty()
	app.Refresh()
	tt.Frame()
	if !tt.HasText(task.TaskID) || !tt.HasText("已完成") || !tt.HasText("已托管") {
		t.Fatal("completion did not update the originally selected task")
	}
}
