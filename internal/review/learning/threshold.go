package learning

// The bar for a rule learned from a reply: the model names what the rule
// rests on and quotes the reply, the code decides whether it is saved.

import (
	"strings"
	"unicode"
)

// What a proposed rule rests on. Only a team convention and a fact the
// repository does not show are saved.
const (
	BasisConvention   = "convention"
	BasisExternalFact = "external_fact"
	BasisRepoFact     = "repo_fact"
	BasisThisCase     = "this_case"
)

// ruleBar is the threshold as both prompts (extraction and chat) state it.
const ruleBar = `A rule needs one of two bases: a team convention meant for future reviews ("convention"), or a fact that CANNOT be seen in the repository, such as a gateway, infrastructure, another service, a deployment or team process ("external_fact"). An explanation that can be checked in the repository's code, tests or documentation ("repo_fact") is not a rule: the reviewer can read it. A decision about this place or this merge request, or a temporary limitation ("for now", "in this version", "until X is done"), is "this_case" and not a rule either. A detailed, convincing explanation why the code is correct is NOT by itself a rule. When unsure, there is no rule.`

// minQuoteWords: a single word is found in almost any reply and states nothing.
const minQuoteWords = 2

// ruleRefusal is why a rule with this basis and quote is not saved from
// reply, "" when it may be saved.
func ruleRefusal(basis, quote, reply string) string {
	if basis != BasisConvention && basis != BasisExternalFact {
		return "basis " + basis + " is not a convention or an external fact"
	}
	q := quoteWords(quote)
	if len(q) < minQuoteWords {
		return "no quoted phrase"
	}
	if !strings.Contains(wordLine(quoteWords(reply)), wordLine(q)) {
		return "the quoted phrase is not in the reply"
	}
	return ""
}

// refusal is why the rule of an extraction answer to reply is not saved,
// "" when it may be.
func (o ExtractOutput) refusal(reply string) string {
	if o.OptOut {
		return "the reply asks not to be remembered"
	}
	return ruleRefusal(o.Basis, o.Quote, reply)
}

// quoteWords are the words a quote is compared by: the model rarely copies
// quotation marks, markdown, dashes or "ё" faithfully.
func quoteWords(s string) []string {
	s = strings.ReplaceAll(strings.ToLower(s), "ё", "е")
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// wordLine joins words so that a substring match is a whole-word match.
func wordLine(words []string) string { return " " + strings.Join(words, " ") + " " }
