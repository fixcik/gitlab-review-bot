package publish_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/fixcik/gitlab-review-bot/internal/core"
	"github.com/fixcik/gitlab-review-bot/internal/gitlab"
	"github.com/fixcik/gitlab-review-bot/internal/review/env"
	"github.com/fixcik/gitlab-review-bot/internal/review/publish"
	"github.com/fixcik/gitlab-review-bot/internal/review/reviewtest"
)

// A slow GitLab publishes drafts (some or all) and never answers: what is in
// the MR counts as published, nothing is posted again, the rest is dropped.
func TestDraftsSettleAfterPublishError(t *testing.T) {
	timeout := errors.New("context deadline exceeded")
	drafts := []publish.Draft{{Body: "one\n", What: "1"}, {Body: "two", What: "2"}}
	for _, tc := range []struct {
		name      string
		delivered int
		old       bool // an identical note from long before is in the MR
		listErr   bool
		want      []bool
		wantErr   bool
	}{
		{name: "all arrived", delivered: 2, want: []bool{true, true}},
		{name: "one arrived", delivered: 1, want: []bool{true, false}},
		{name: "nothing arrived", want: []bool{false, false}, wantErr: true},
		{name: "old note does not count", old: true, want: []bool{false, false}, wantErr: true},
		{name: "mr unreadable", delivered: 2, listErr: true, want: []bool{false, false}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gl := &reviewtest.FaultGitLab{FakeGitLab: reviewtest.NewFakeGitLab()}
			gl.PublishErr, gl.PublishDelivers, gl.PublishMakesThreads = timeout, tc.delivered, true
			if tc.listErr {
				gl.Fail = reviewtest.FailOn(timeout, "ListDiscussions")
			}
			if tc.old {
				gl.Discussions = []core.Discussion{{ID: "old", Notes: []core.Note{{ID: 1, AuthorID: reviewtest.BotID, Body: "one", CreatedAt: time.Now().Add(-time.Hour)}}}}
			}
			p := publish.New(&env.Env{GitLab: gl, BotID: reviewtest.BotID, BotUsername: reviewtest.BotName,
				Log: slog.New(slog.NewTextHandler(io.Discard, nil)), PublishSettle: []time.Duration{0, 0}})
			created, err := p.Drafts(context.Background(), core.Job{ProjectID: reviewtest.PID, MRIID: reviewtest.IID}, drafts)
			if (err != nil) != tc.wantErr || !tc.wantErr && !slices.Equal(created, tc.want) {
				t.Fatalf("created %v err %v", created, err)
			}
			if gl.Calls("PublishDraftNotes") != 1 || len(gl.Drafts) != 0 {
				t.Errorf("publish calls %d, leftover drafts %d", gl.Calls("PublishDraftNotes"), len(gl.Drafts))
			}
		})
	}
}

// Shutting down stops the wait.
func TestDraftsSettleCancelled(t *testing.T) {
	gl := reviewtest.NewFakeGitLab()
	gl.PublishErr = errors.New("boom")
	p := publish.New(&env.Env{GitLab: gl, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), PublishSettle: []time.Duration{time.Hour}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.Drafts(ctx, core.Job{}, []publish.Draft{{Body: "x"}}); err == nil {
		t.Fatal("want the publish error")
	}
}

// A refused publish (4xx) posts nothing: the MR is not watched.
func TestDraftsRefusedPublishDoesNotWait(t *testing.T) {
	gl := &reviewtest.FaultGitLab{FakeGitLab: reviewtest.NewFakeGitLab()}
	gl.PublishErr = &gitlab.Error{StatusCode: 422}
	p := publish.New(&env.Env{GitLab: gl, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), PublishSettle: []time.Duration{time.Hour}})
	if _, err := p.Drafts(context.Background(), core.Job{}, []publish.Draft{{Body: "x"}}); err == nil {
		t.Fatal("want the publish error")
	}
	if n := gl.Calls("ListDiscussions"); n != 0 || len(gl.Drafts) != 0 {
		t.Fatalf("reads %d, drafts %d", n, len(gl.Drafts))
	}
}
