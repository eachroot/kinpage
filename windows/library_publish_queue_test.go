package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"windows/internal/publicgateway"
	"windows/internal/publisher"
	"windows/internal/services"
	"windows/internal/store"
)

const (
	queueTestCID  = "bafybeihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	queueTestIPNS = "k51qzi5uqu5dlvj2baxnqndepeb86cbk3ng7n3i46uzyxzyqj2xjonzllnv0v8"
)

func TestPublicationStopsOnGoneKinPinEndpoint(t *testing.T) {
	for _, phase := range []string{"sync", "sync at shutdown", "verify"} {
		t.Run(phase, func(t *testing.T) {
			dir := t.TempDir()
			lib, _, task := queueTestPublication(t, dir)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			gone := fmt.Errorf("KinPin: %w", &services.KinPinAPIError{StatusCode: http.StatusGone})
			checks := 0
			q := publicationQueue{
				lib: lib,
				publish: func(context.Context, store.PublishJob) (publisher.Result, error) {
					result := publisher.Result{CID: queueTestCID, IPNS: queueTestIPNS, ArticlePath: "note/", KinPinConfigured: true}
					if phase == "sync at shutdown" {
						cancel()
					}
					if phase != "verify" {
						return result, gone
					}
					return result, nil
				},
				kinpinStatus: func(context.Context, string) (services.KinPinSite, error) {
					checks++
					if phase != "verify" || checks > 1 {
						t.Fatal("polled KinPin after a permanent rejection")
					}
					return services.KinPinSite{}, gone
				},
				postPublish: func(store.PublishJob, *publisher.Result) { t.Fatal("ran plugins without verified hosting") },
				verifyEvery: time.Millisecond,
			}
			job, _ := lib.NextPublishJob()
			if err := q.advance(ctx, &job); err != nil {
				t.Fatal(err)
			}
			if phase == "verify" {
				if job.Task.Status != store.PublishVerifying {
					t.Fatalf("missing verification checkpoint: %s", job.Task.Status)
				}
				if err := q.advance(t.Context(), &job); err != nil {
					t.Fatal(err)
				}
			}
			reopened, err := store.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			saved, ok := reopened.PublishJob(task.TaskID)
			failure, receipt := saved.Task.Failure, saved.Task.Result
			if !ok || saved.Task.Status != store.PublishFailed || failure == nil || failure.Code != "kinpin_endpoint_gone" ||
				!strings.Contains(failure.Message, "410") || !strings.Contains(failure.Message, "IPNS") {
				t.Fatalf("expected actionable hosting failure, got %+v", failure)
			}
			if receipt == nil || receipt.CID != queueTestCID || receipt.Hosted != nil || !strings.Contains(receipt.ArticleURL, queueTestIPNS) {
				t.Fatalf("expected IPNS receipt without verified hosting: %+v", receipt)
			}
			if _, ok := reopened.NextPublishJob(); ok {
				t.Fatal("rejected hosting blocked the queue or replayed the publish")
			}
		})
	}
}

func TestPublicationWorkerResumesHostingWithoutRepublishing(t *testing.T) {
	const articleURL = "https://ethna.me/ipns/" + queueTestIPNS + "/Field-Notes/"
	dir := t.TempDir()
	lib, site, task := queueTestPublication(t, dir)
	postRuns := 0
	queue := publicationQueue{
		lib: lib,
		publish: func(_ context.Context, job store.PublishJob) (publisher.Result, error) {
			if job.Task.TaskID != task.TaskID {
				t.Fatalf("started task %q, want %q", job.Task.TaskID, task.TaskID)
			}
			return publisher.Result{
				CID: queueTestCID, IPNS: queueTestIPNS, KinPinConfigured: true, ArticlePath: "Field-Notes/",
			}, nil
		},
		gateway: func() string { return publicgateway.Default },
		postPublish: func(job store.PublishJob, result *publisher.Result) {
			postRuns++
			if job.Task.Result.Hosted == nil || job.Task.Result.Hosted.CID != queueTestCID || !result.KinPinHasCurrent {
				t.Fatal("post-publish ran before the correct CID was verified")
			}
		},
	}
	job, ok := lib.NextPublishJob()
	if !ok {
		t.Fatal("task disappeared before execution")
	}
	if err := queue.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	if postRuns != 0 {
		t.Fatal("post-publish ran while verification was pending")
	}
	if got := job.Task; got.Status != store.PublishVerifying || got.Result == nil || got.Result.CID != queueTestCID ||
		got.Result.Hosted != nil || got.Result.ArticleURL != articleURL {
		t.Fatalf("hosting checkpoint: %+v", got)
	}
	// Older versions persisted a CID URL while the task was waiting for verification.
	job.Task.Result.ArticleURL = "https://ethna.me/ipfs/" + queueTestCID + "/Field-Notes/"
	if err := lib.UpdatePublishJob(&job); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	queue.lib = reopened
	queue.publish = func(context.Context, store.PublishJob) (publisher.Result, error) {
		t.Fatal("a verifying task must resume without publishing again")
		return publisher.Result{}, nil
	}
	snapshots := 0
	queue.verifyEvery = time.Millisecond
	queue.kinpinStatus = func(_ context.Context, siteID string) (services.KinPinSite, error) {
		if siteID != site.ID {
			t.Fatalf("verifying wrong site: %q", siteID)
		}
		snapshots++
		before, _ := reopened.PublishJob(task.TaskID)
		if before.Task.Status != store.PublishVerifying || before.Task.Result.Hosted != nil {
			t.Fatalf("recorded hosting too early: %+v", before.Task)
		}
		if snapshots == 1 {
			return services.KinPinSite{}, &services.KinPinAPIError{StatusCode: http.StatusServiceUnavailable}
		}
		cid := queueTestCID
		if snapshots == 2 {
			cid = "bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi"
		}
		return services.KinPinSite{URL: "https://site.example.org/", Current: &services.KinPinSnapshot{
			Path: "/ipfs/" + cid, VerifiedAt: "2026-12-02T02:00:01Z", URL: "https://snapshot.example.org/",
		}}, nil
	}
	job, ok = reopened.NextPublishJob()
	if !ok {
		t.Fatal("lost verifying checkpoint after restart")
	}
	if err := queue.advance(t.Context(), &job); err != nil {
		t.Fatal(err)
	}
	if got := job.Task; snapshots != 3 || postRuns != 1 || got.TaskID != task.TaskID || got.Status != store.PublishCompleted ||
		got.Result == nil || got.Result.Hosted == nil || got.Result.Hosted.CID != queueTestCID || got.Result.ArticleURL != articleURL {
		t.Fatalf("completed task: %+v, result %+v, snapshots=%d", got, got.Result, snapshots)
	}
}

func TestPublicationWorkerLeavesInterruptedJobPending(t *testing.T) {
	lib, _, task := queueTestPublication(t, t.TempDir())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	queue := publicationQueue{
		lib: lib,
		publish: func(_ context.Context, _ store.PublishJob) (publisher.Result, error) {
			cancel()
			return publisher.Result{}, context.Canceled
		},
	}
	job, _ := lib.NextPublishJob()
	if err := queue.advance(ctx, &job); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled publish: %v", err)
	}
	job, ok := lib.NextPublishJob()
	if !ok || job.Task.TaskID != task.TaskID || job.Task.Status != store.PublishPublishing {
		t.Fatalf("interrupted job: %+v", job.Task)
	}
}

func TestPublicationPipelineRejectsChangedQueuedMobileArticle(t *testing.T) {
	lib, site, task := queueTestPublication(t, t.TempDir())
	if _, err := lib.SaveArticle(site.ID, task.ArticleID, "Changed on desktop", "Different body"); err != nil {
		t.Fatal(err)
	}
	job, _ := lib.NextPublishJob()
	if _, err := (&Library{}).prepareSitePublication(t.Context(), lib, site.ID, &job); !errors.Is(err, store.ErrPublishConflict) {
		t.Fatalf("changed article reached publication: %v", err)
	}
}

func queueTestPublication(t *testing.T, dir string) (*store.Store, store.Site, store.PublishTask) {
	t.Helper()
	lib, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	site, err := lib.CreateSite("Field Notes", "")
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := lib.PublishWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	task, _, err := lib.AcceptMobilePublication(id, "f6e595ad-286c-48f6-a1d9-1e8ec0d3c9d3", store.MobilePublishRequest{
		SiteID: site.ID, ArticleID: "ef62d160-8da1-41fb-b397-8b19c246086d", Title: "Field Notes", Content: "Hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	return lib, site, task
}
