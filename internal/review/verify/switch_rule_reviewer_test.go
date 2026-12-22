package verify_test

import (
	"context"
	"strings"
	"testing"

	"github.com/fixcik/gitlab-review-bot/internal/review/output"
	"github.com/fixcik/gitlab-review-bot/internal/review/reviewtest"
	"github.com/fixcik/gitlab-review-bot/internal/review/verify"
)

// The review is told to report a behaviour change without a switch as
// "major". The verifier must know that this severity is team policy, or it
// lowers every such finding because nothing is broken.
func TestVerifyKnowsTheSwitchRule(t *testing.T) {
	for _, on := range []bool{true, false} {
		h, _ := reviewtest.VerifyHarness(t)
		h.Cfg.Review.TBD.FeatureFlags = on
		h.Runner.Resps = []reviewtest.RunResp{
			{Out: reviewtest.MustJSON(t, output.ReviewOutput{Summary: "s", Findings: []output.Finding{reviewtest.VfRace}})},
			{Out: reviewtest.MustJSON(t, verify.Output{Findings: []verify.FindingVerdict{{ID: "F1", Verdict: "confirm", Reason: "да"}}})},
		}
		if err := h.R().Handle(context.Background(), reviewtest.AutoJob()); err != nil {
			t.Fatal(err)
		}
		if len(h.Runner.Reqs) != 2 {
			t.Fatalf("runs %d", len(h.Runner.Reqs))
		}
		if got := strings.Contains(h.Runner.Reqs[1].SystemPrompt, "cannot be switched off without a deploy"); got != on {
			t.Errorf("feature_flags=%v: switch policy in the verifier prompt = %v:\n%s", on, got, h.Runner.Reqs[1].SystemPrompt)
		}
	}
}
