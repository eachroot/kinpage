package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"windows/internal/localapi"
	"windows/internal/publisher"
	"windows/internal/store"
)

func TestLocalAPIPluginStopsListenerWithoutCancellingQueuedPublication(t *testing.T) {
	root := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, root)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, port := probe.Addr().String(), probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	if _, err := localapi.SaveConfig(root, false, port, true, "Test", "example-passcode"); err != nil {
		t.Fatal(err)
	}
	library := &Library{publicationWake: make(chan struct{}, 1)}
	lib, err := library.open()
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Test site", "")
	if err != nil {
		t.Fatal(err)
	}

	workerCtx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	started := make(chan string, 1)
	complete, done := make(chan struct{}), make(chan struct{})
	queue := publicationQueue{
		lib: lib,
		publish: func(ctx context.Context, job store.PublishJob) (publisher.Result, error) {
			started <- job.Task.TaskID
			select {
			case <-ctx.Done():
				return publisher.Result{}, ctx.Err()
			case <-complete:
				return publisher.Result{CID: queueTestCID}, nil
			}
		},
	}
	go func() {
		defer close(done)
		queue.run(workerCtx, library.publicationWake)
	}()
	defer func() { cancel(); <-done }()

	if err := library.StartLocalAPIPlugin(); err != nil {
		t.Fatal(err)
	}
	defer library.StopLocalAPIPlugin()
	base := "http://" + address
	client := &http.Client{Timeout: 5 * time.Second}
	publish, err := http.NewRequestWithContext(workerCtx, http.MethodPost, base+"/v0/planets/my/"+site.ID+"/publish", nil)
	if err != nil {
		t.Fatal(err)
	}
	publish.SetBasicAuth("Test", "example-passcode")
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		if res, err := client.Do(publish); err == nil {
			_ = res.Body.Close()
		}
	}()
	var id string
	select {
	case id = <-started:
	case <-requestDone:
		t.Fatal("authenticated request did not reach the shared queue")
	case <-workerCtx.Done():
		t.Fatal("publication did not start")
	}
	library.StopLocalAPIPlugin()
	if res, err := client.Get(base + "/v0/ping"); err == nil {
		res.Body.Close()
		t.Fatal("local listener still accepts requests after plugin shutdown")
	}
	paired := httptest.NewRecorder()
	library.ensureAPIServer().ServePairedMobile(paired, httptest.NewRequest(http.MethodGet, "/v0/mobile/workspace", nil))
	if paired.Code != http.StatusOK {
		t.Fatalf("the paired handler stopped with the local listener: %d", paired.Code)
	}
	close(complete)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if job, _ := lib.PublishJob(id); job.Task.Status == store.PublishCompleted {
			break
		}
		select {
		case <-workerCtx.Done():
			t.Fatal("the accepted publication did not finish after plugin shutdown")
		case <-ticker.C:
		}
	}
	<-requestDone
	if err := library.StartLocalAPIPlugin(); err != nil {
		t.Fatal(err)
	}
	status, err := library.LocalAPIStatus()
	if err != nil || !status.Running || status.Port != port || !status.AuthEnabled || !status.HasPasscode {
		t.Fatalf("local API settings were lost after shutdown: %+v, %v", status, err)
	}
}
