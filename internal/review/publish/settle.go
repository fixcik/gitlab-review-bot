package publish

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/fixcik/gitlab-review-bot/internal/core"
	"github.com/fixcik/gitlab-review-bot/internal/review/jobctx"
)

// refused reports a publish GitLab turned down (a 4xx): nothing will appear,
// so there is nothing to wait for.
func refused(err error) bool {
	var r interface{ Refused() bool }
	return errors.As(err, &r) && r.Refused()
}

// defaultSettle are the pauses before the looks at the MR after a failed
// bulk publish (env.PublishSettle overrides them).
var defaultSettle = []time.Duration{10 * time.Second, 30 * time.Second, 60 * time.Second}

// clockSkew is how far GitLab's clock may run behind the bot's.
const clockSkew = 2 * time.Minute

// settled reports which drafts of a failed bulk publish are in the MR after
// all. A slow GitLab goes on publishing after the request timed out, so the
// publish is never sent again (it would post the same notes twice): the MR
// is read a few times instead. since is when the batch was started; older
// notes with the same text belong to earlier reviews.
func (p *Publisher) settled(ctx context.Context, job core.Job, ds []Draft, created []bool, since time.Time) []bool {
	waits := p.env.PublishSettle
	if waits == nil {
		waits = defaultSettle
	}
	found := make([]bool, len(ds))
	for _, wait := range waits {
		select {
		case <-ctx.Done():
			return found
		case <-time.After(wait):
		}
		discussions, err := p.env.GitLab.ListDiscussions(jobctx.WithFreshGitLab(ctx), job.ProjectID, job.MRIID)
		if err != nil {
			p.env.Log.Warn("review: look for published notes", "mr", job.MRKey(), "err", err)
			continue
		}
		posted := map[string]bool{}
		for _, d := range discussions {
			if d.Resolved {
				continue // closed before: an earlier review's note
			}
			for _, n := range d.Notes {
				if p.env.IsBotNote(n) && n.CreatedAt.After(since.Add(-clockSkew)) {
					posted[strings.TrimSpace(n.Body)] = true
				}
			}
		}
		for i, d := range ds {
			found[i] = created[i] && posted[strings.TrimSpace(d.Body)]
		}
		if slices.Equal(found, created) {
			break
		}
	}
	return found
}
