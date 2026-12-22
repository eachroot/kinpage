package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"windows/internal/publisher"
	"windows/internal/services"
	"windows/internal/store"
)

func checkRecoveredPublication(t *testing.T, lib *store.Store, id string) {
	t.Helper()
	job, ok := lib.PublishJob(id)
	if !ok || job.Task.Status != store.PublishCompleted || job.Task.Result == nil || job.Task.Result.CID != queueTestCID || job.Task.Failure != nil {
		t.Errorf("lost successful publication %s: status=%q result=%+v failure=%+v", id, job.Task.Status, job.Task.Result, job.Task.Failure)
	}
}

func TestPublicationRecoveryAfterCancellation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		result    publisher.Result
		err       error
		wantCalls int
	}{
		{"published", publisher.Result{CID: queueTestCID}, nil, 1},
		{"ipns committed before shutdown", publisher.Result{CID: queueTestCID, IPNS: queueTestIPNS}, context.Canceled, 1},
		{"interrupted", publisher.Result{}, context.Canceled, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			lib, _, task := queueTestPublication(t, dir)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			calls := 0
			queue := publicationQueue{
				lib: lib,
				publish: func(context.Context, store.PublishJob) (publisher.Result, error) {
					calls++
					// The desktop shuts down as the publisher returns its outcome.
					cancel()
					return tc.result, tc.err
				},
			}
			queue.run(ctx, nil)

			reopened, err := store.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			queue.lib = reopened
			queue.publish = func(context.Context, store.PublishJob) (publisher.Result, error) {
				calls++
				return publisher.Result{CID: queueTestCID}, nil
			}
			if pending, ok := reopened.NextPublishJob(); ok {
				if err := queue.advance(t.Context(), &pending); err != nil {
					t.Fatal(err)
				}
			}
			if calls != tc.wantCalls {
				t.Errorf("publish calls across restart = %d, want %d", calls, tc.wantCalls)
			}
			checkRecoveredPublication(t, reopened, task.TaskID)
		})
	}
}

func TestPublicationRecoveryAfterPostPublishPanic(t *testing.T) {
	dir := t.TempDir()
	lib, site, first := queueTestPublication(t, dir)
	second, err := lib.AcceptDesktopPublication(site.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := make(map[string]int)
	hookRan := false
	queue := publicationQueue{
		lib: lib,
		publish: func(_ context.Context, job store.PublishJob) (publisher.Result, error) {
			calls[job.Task.TaskID]++
			return publisher.Result{CID: queueTestCID}, nil
		},
		postPublish: func(job store.PublishJob, _ *publisher.Result) {
			if job.Task.TaskID == first.TaskID {
				hookRan = true
				panic("post-publish plugin failed")
			}
		},
		changed: func() {
			if job, ok := lib.PublishJob(second.TaskID); ok && job.Task.Status.Done() {
				cancel()
			}
		},
	}
	func() {
		defer func() {
			if v := recover(); v != nil {
				t.Errorf("plugin panic escaped the publication worker: %v", v)
			}
		}()
		queue.run(ctx, nil)
	}()
	if !hookRan {
		t.Fatal("post-publish plugin was not invoked")
	}
	reopened, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{first.TaskID, second.TaskID} {
		if calls[id] != 1 {
			t.Errorf("publish calls for %s = %d, want 1", id, calls[id])
		}
		checkRecoveredPublication(t, reopened, id)
	}
	finished, _ := reopened.PublishJob(first.TaskID)
	if !bytes.Contains(finished.NativeResult, []byte("发布后插件")) || bytes.Contains(finished.NativeResult, []byte("post-publish plugin failed")) {
		t.Fatal("missing safe native warning after failed plugin")
	}
}

// Closing after publishing must leave only the optional post-publish work to resume.
func TestPublicationRecoveryAfterCheckpoint(t *testing.T) {
	dir := t.TempDir()
	lib, _, task := queueTestPublication(t, dir)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runs := 0
	q := publicationQueue{lib: lib, publish: func(context.Context, store.PublishJob) (publisher.Result, error) {
		cancel()
		return publisher.Result{CID: queueTestCID, ArticlePath: "post/", Revision: 19}, nil
	}, postPublish: func(job store.PublishJob, result *publisher.Result) {
		runs++
		if result.CID != queueTestCID || result.Revision != 19 || result.ArticlePath != "post/" {
			t.Fatal("lost confirmed publication on restart")
		}
	}}
	q.run(ctx, nil)
	if runs != 0 {
		t.Fatal("started a plugin during shutdown")
	}
	s, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	q.lib = s
	q.publish = func(context.Context, store.PublishJob) (publisher.Result, error) {
		t.Fatal("already published before shutdown")
		return publisher.Result{}, nil
	}
	job, ok := s.NextPublishJob()
	if !ok || job.Task.Result == nil || job.Task.Result.CID != queueTestCID {
		t.Fatal("missing durable receipt before plugin")
	}
	if err := q.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Fatalf("plugin runs=%d", runs)
	}
	checkRecoveredPublication(t, s, task.TaskID)
	if _, ok = s.NextPublishJob(); ok {
		t.Fatal("completed job still queued")
	}
}

func TestPublicationWaitsForARealHostingTimestamp(t *testing.T) {
	lib, _, task := queueTestPublication(t, t.TempDir())
	times := []string{"0001-01-01T00:00:00Z", "1970-01-01T00:00:00Z", "2026-01-01T10:00:00Z"}
	calls := 0
	queue := publicationQueue{
		lib: lib, verifyEvery: time.Millisecond,
		publish: func(context.Context, store.PublishJob) (publisher.Result, error) {
			return publisher.Result{CID: queueTestCID, KinPinConfigured: true}, nil
		},
		kinpinStatus: func(context.Context, string) (services.KinPinSite, error) {
			if calls >= len(times) {
				t.Fatal("missed valid snapshot")
			}
			calls++
			return services.KinPinSite{Current: &services.KinPinSnapshot{Path: "/ipfs/" + queueTestCID, VerifiedAt: times[calls-1]}}, nil
		},
	}
	job, _ := lib.NextPublishJob()
	if err := queue.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	if err := queue.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	checkRecoveredPublication(t, lib, task.TaskID)
	if calls != len(times) || job.Task.Result.Hosted == nil || job.Task.Result.Hosted.VerifiedAt <= 0 {
		t.Fatal("uninitialized verification time reported as hosted")
	}
}

func TestPublicationHostingDeadlineSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	lib, site, first := queueTestPublication(t, dir)
	next, err := lib.AcceptDesktopPublication(site.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		publishes := 0
		queue := publicationQueue{
			lib: lib,
			publish: func(context.Context, store.PublishJob) (publisher.Result, error) {
				publishes++
				return publisher.Result{CID: queueTestCID, IPNS: queueTestIPNS, KinPinConfigured: true}, nil
			},
			kinpinStatus: func(context.Context, string) (services.KinPinSite, error) {
				return services.KinPinSite{Status: "syncing"}, nil
			},
		}
		job, _ := lib.NextPublishJob()
		if err := queue.advance(t.Context(), &job); err != nil {
			t.Fatal(err)
		}
		// Interrupt verification after two minutes. The restarted worker gets
		// just the remaining minute, even though no snapshot has arrived.
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		defer cancel()
		if err := queue.advance(ctx, &job); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("interrupted verification: %v", err)
		}
		reopened, err := store.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		queue.lib = reopened
		job, ok := reopened.NextPublishJob()
		if !ok || job.Task.TaskID != first.TaskID || job.Task.Status != store.PublishVerifying {
			t.Fatal("lost the pending verification checkpoint")
		}
		if err := queue.advance(t.Context(), &job); err != nil {
			t.Fatal(err)
		}
		if elapsed := time.Since(start); elapsed != 3*time.Minute || publishes != 1 {
			t.Fatalf("elapsed=%s publishes=%d, want 3m and one IPNS publication", elapsed, publishes)
		}
		if job.Task.Status != store.PublishFailed || job.Task.Failure == nil || job.Task.Failure.Code != "kinpin_verification_timeout" ||
			job.Task.Result == nil || job.Task.Result.CID != queueTestCID || job.Task.Result.Hosted != nil {
			t.Fatalf("expected an unverified receipt after timeout: %+v", job.Task)
		}
		if pending, ok := reopened.NextPublishJob(); !ok || pending.Task.TaskID != next.TaskID {
			t.Fatal("timeout did not release the next queued publication")
		}
	})
}
