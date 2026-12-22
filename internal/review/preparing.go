package review

import (
	"context"
	"time"

	"github.com/fixcik/gitlab-review-bot/internal/core"
)

// A new MR is "preparing" until GitLab has built its diff and its
// refs/merge-requests/<iid>/head: minutes when GitLab is slow. Until then
// there is nothing to check out, so the review is postponed.
const (
	reasonPreparing = "GitLab ещё не подготовил MR (дифф не посчитан)"
	preparingRetry  = 2 * time.Minute
	// preparingLimit: an MR preparing for longer is stuck; the review runs
	// and reports what fails.
	preparingLimit = time.Hour
)

// reviewPreparing runs after step 5 (the state is loaded). done: the MR is not ready yet.
func (r *Reviewer) reviewPreparing(ctx context.Context, rv *reviewRun) (done bool, err error) {
	mr := rv.mr
	if mr.MergeStatus != "preparing" || mr.DiffRefs.BaseSHA != "" || r.env.Now().Sub(mr.CreatedAt) > preparingLimit {
		return false, nil
	}
	rv.log.Info("review: gitlab is still preparing the mr, postponed")
	at := r.env.Now().Add(preparingRetry)
	// No reply: a command would get one per retry. The progress thread says
	// why (once); without it the summary status does.
	if !r.env.Cfg.Review.ProgressThread {
		r.notePostponed(ctx, rv.job, rv.state, rv.knownSummary, at, reasonPreparing)
	}
	return true, &core.RetryLater{At: at, Reason: reasonPreparing}
}
