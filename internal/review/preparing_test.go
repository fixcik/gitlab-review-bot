package review_test

import (
	"strings"
	"testing"
	"time"

	"github.com/fixcik/gitlab-review-bot/internal/core"
	"github.com/fixcik/gitlab-review-bot/internal/review/reviewtest"
)

// GitLab has not built the MR yet (no diff, no MR ref): the checkout would
// fail, so the review waits.
func TestReviewWaitsForAnMRGitLabIsPreparing(t *testing.T) {
	for _, job := range []core.Job{reviewtest.AutoJob(), reviewtest.ManualJob(core.JobReview), reviewtest.ManualJob(core.JobForceReview)} {
		h := progressHarness(t)
		h.GL.MR.MergeStatus, h.GL.MR.DiffRefs.BaseSHA = "preparing", ""
		h.GL.MR.CreatedAt = reviewtest.TestNow.Add(-5 * time.Minute)
		rl, ok := core.AsRetryLater(handle(t, h, job))
		if !ok || !rl.At.Equal(reviewtest.TestNow.Add(2*time.Minute)) {
			t.Fatalf("%s: retry %+v", job.Kind, rl)
		}
		if len(h.Runner.Reqs) != 0 || !strings.Contains(lastBody(oneThread(t, h)), "GitLab ещё не подготовил MR") {
			t.Fatalf("%s: runs %d, thread %q", job.Kind, len(h.Runner.Reqs), lastBody(oneThread(t, h)))
		}
	}
}

// Stuck for an hour, or already prepared: the review goes on as usual.
func TestReviewDoesNotWaitForeverOrNeedlessly(t *testing.T) {
	for name, set := range map[string]func(*core.MergeRequest){
		"stuck": func(mr *core.MergeRequest) {
			mr.DiffRefs.BaseSHA = ""
			mr.CreatedAt = reviewtest.TestNow.Add(-2 * time.Hour)
		},
		"has diff": func(mr *core.MergeRequest) { mr.CreatedAt = reviewtest.TestNow },
	} {
		h := progressHarness(t)
		h.GL.MR.MergeStatus = "preparing"
		set(&h.GL.MR)
		h.Runner.Resps = okRun(t)
		if err := handle(t, h, reviewtest.AutoJob()); err != nil || len(h.Runner.Reqs) == 0 {
			t.Fatalf("%s: err %v, runs %d", name, err, len(h.Runner.Reqs))
		}
	}
}
