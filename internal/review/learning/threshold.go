package learning

// The bar for a rule learned from a reply: the model names what the rule
// rests on and quotes the reply, the code decides whether it is saved.

import (
	"context"
	"strings"

	"github.com/fixcik/gitlab-review-bot/internal/learn"
)

// What a proposed rule rests on. Only a team convention and a fact the
// repository does not show are saved.
const (
	BasisConvention   = "convention"
	BasisExternalFact = "external_fact"
	BasisRepoFact     = "repo_fact"
	BasisThisCase     = "this_case"
)

// minQuoteWords: a single word is found in almost any reply and states nothing.
const minQuoteWords = 2

// ruleRefusal is why a rule with this basis and quote is not saved from
// reply, "" when it may be saved.
func ruleRefusal(basis, quote, reply string) string {
	if basis != BasisConvention && basis != BasisExternalFact {
		return "basis " + basis + " is not a convention or an external fact"
	}
	q := learn.NormalizeKey(quote)
	if len(strings.Fields(q)) < minQuoteWords {
		return "no quoted phrase"
	}
	if !strings.Contains(learn.NormalizeKey(reply), q) {
		return "the quoted phrase is not in the reply"
	}
	return ""
}

// noLearnKey marks the context of a job whose reply asked not to be
// remembered: the chat answer to its question learns nothing.
type noLearnKey struct{}

func withoutLearning(ctx context.Context) context.Context {
	return context.WithValue(ctx, noLearnKey{}, true)
}

func learningBarred(ctx context.Context) bool {
	barred, _ := ctx.Value(noLearnKey{}).(bool)
	return barred
}
