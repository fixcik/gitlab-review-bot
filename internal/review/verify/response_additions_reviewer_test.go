package verify_test

import (
	"strings"
	"testing"

	"github.com/fixcik/gitlab-review-bot/internal/review/compatcheck"
	"github.com/fixcik/gitlab-review-bot/internal/review/verify"
)

// The policy on new response values is not only the oasdiff override: the
// model must not report them, and the verifier must not confirm them.
func TestModelKnowsResponseAdditionsAreNotBreaking(t *testing.T) {
	const rule = "A new enum value or oneOf variant in an HTTP API response is not breaking by itself"
	for name, rules := range map[string]string{"review": compatcheck.SystemRules, "verify": verify.ClaimsRules} {
		if !strings.Contains(rules, rule) {
			t.Errorf("%s rules lack %q:\n%s", name, rule, rules)
		}
	}
}
