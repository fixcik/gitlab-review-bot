package compatcheck_test

import (
	"context"
	"strings"
	"testing"

	"github.com/fixcik/gitlab-review-bot/internal/compat"
	"github.com/fixcik/gitlab-review-bot/internal/core"
	"github.com/fixcik/gitlab-review-bot/internal/review/compatcheck"
	"github.com/fixcik/gitlab-review-bot/internal/review/reviewtest"
)

// A change the tool still finds but now rates as a warning closes its old
// thread without claiming that the incompatibility is gone.
func TestCompatThreadOfWarningSaysNotBreaking(t *testing.T) {
	h := reviewtest.New(t)
	reviewtest.WithModerator(h)
	c := reviewtest.OasdiffChange
	it := compatcheck.Item{ID: c.ID(), Source: c.Source, Path: "cache.go", Line: 3, Rule: c.Rule, Title: c.Message}
	h.GL.Discussions = []core.Discussion{{ID: "d-tool", Resolvable: true, Notes: []core.Note{
		reviewtest.BotNote(1, compatcheck.NoteBody(it, false, 0), &core.Position{NewPath: "cache.go", OldPath: "cache.go", NewLine: 3}),
	}}}
	h.Compat.Res = &compat.Result{Warnings: []compat.Change{c}}
	h.Runner.Resps = []reviewtest.RunResp{{Out: reviewtest.ReviewOutCompat(t, nil, nil)}}
	if err := h.R().Handle(context.Background(), reviewtest.AutoJob()); err != nil {
		t.Fatal(err)
	}
	if len(h.GL.Replies) != 1 || !strings.Contains(h.GL.Replies[0].Body, "проверка oasdiff больше не считает это изменение ломающим") {
		t.Errorf("replies %+v", h.GL.Replies)
	}
}
