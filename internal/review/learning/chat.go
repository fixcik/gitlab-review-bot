package learning

// Learning from chat answers: in a thread the bot started, the chat answer
// may carry an optional "learning" rule.

import (
	"context"

	"github.com/fixcik/gitlab-review-bot/internal/config"
	"github.com/fixcik/gitlab-review-bot/internal/core"
	"github.com/fixcik/gitlab-review-bot/internal/learn"
	"github.com/fixcik/gitlab-review-bot/internal/review/jobctx"
	"github.com/fixcik/gitlab-review-bot/internal/review/jsonschema"
)

// chatLearning is the optional "learning" field of the chat answer.
type chatLearning struct {
	Rule  string `json:"rule"`
	Scope string `json:"scope"`
	Basis string `json:"basis"`
	Quote string `json:"quote"`
}

// ChatLearnOn reports whether the chat run may propose a rule: learning on
// for the repo and the thread was started by the bot. (The asker already
// passed the Developer+ check of the chat flow.)
func (l *Feature) ChatLearnOn(eff config.Effective, disc *core.Discussion) bool {
	if !l.RulesOn(eff) || disc == nil || len(disc.Notes) == 0 {
		return false
	}
	first := disc.Notes[0]
	return !first.System && l.env.IsBotNote(first)
}

// ChatLearnNote is appended to the chat system prompt when learning is on
// for the repository (RulesOn), for every thread: the system prompt and
// the schema stay the same whoever started the thread (prompt caching). The
// rule itself is kept only for a thread the bot started (ChatLearnOn, see
// LearnFromChat).
func ChatLearnNote(on bool, lang string) string {
	if !on {
		return ""
	}
	return "\n- Only when this thread was started by you (the review bot: the first note of the discussion is yours): if the user's message states a team convention meant for future reviews (\"basis\": \"convention\"), or a fact that cannot be seen in the repository, such as a gateway, infrastructure, another service or a deployment process (\"basis\": \"external_fact\"), ALSO fill \"learning\" with a short imperative review rule in " + lang +
		" (e.g. \"Не требуй ретраев для вызовов через API-шлюз: ретраи делает шлюз.\"), its scope (\"project\" if it is specific to this repository, \"global\" if it applies to any repository of the team) and \"quote\": the user's phrase stating it, copied verbatim. Omit \"learning\" in threads you did not start, for explanations that can be checked in the repository's code, tests or documentation, for temporary limitations and one-off decisions, for questions and thanks, when the user asks not to remember it, or when unsure. Never put secrets, tokens or URLs with credentials into a rule."
}

// ChatSchemaFor returns ChatSchema, extended with the optional "learning"
// object when on (learning on for the repository, see ChatLearnNote).
func ChatSchemaFor(on bool) string {
	if !on {
		return jsonschema.Chat
	}
	out, err := jsonschema.EditProps(jsonschema.Chat, func(props map[string]any) bool {
		props["learning"] = map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"rule", "scope", "basis", "quote"},
			"description":          "Optional, only in a thread started by you (the review bot): a team review rule learned from the user's explanation in this thread.",
			"properties": map[string]any{
				"rule":  map[string]any{"type": "string", "description": "One short imperative sentence usable as reviewer guidance."},
				"scope": map[string]any{"type": "string", "enum": []string{learn.ScopeProject, learn.ScopeGlobal}},
				"basis": map[string]any{"type": "string", "enum": []string{BasisConvention, BasisExternalFact, BasisRepoFact, BasisThisCase}},
				"quote": map[string]any{"type": "string", "description": "The user's phrase stating the convention or the external fact, copied verbatim."},
			},
		}
		return true
	})
	if err != nil {
		return jsonschema.Chat
	}
	return out
}

// LearnFromChat stores the chat answer's "learning" (if any) and returns the
// text to append to the reply ("" when nothing was learned).
func (l *Feature) LearnFromChat(ctx context.Context, job core.Job, mr *core.MergeRequest, raw string, on bool) string {
	if !on || raw == "" || learningBarred(ctx) {
		return ""
	}
	var wrap struct {
		Learning *chatLearning `json:"learning"`
	}
	if err := jsonschema.UnmarshalStrict(raw, &wrap); err != nil || wrap.Learning == nil {
		return ""
	}
	rule := learn.CleanRule(wrap.Learning.Rule)
	if rule == "" {
		return ""
	}
	if why := ruleRefusal(wrap.Learning.Basis, wrap.Learning.Quote, job.Question); why != "" {
		l.env.Log.Info("learn: chat rule refused", "mr", job.MRKey(), "why", why, "rule", rule)
		return ""
	}
	saved, created, err := l.addNoteRule(ctx, job, mr, wrap.Learning.Scope, rule)
	if err != nil {
		l.env.Log.Warn("learn: save chat rule", "mr", job.MRKey(), "err", err)
		return ""
	}
	l.env.Log.Info("learn: rule saved from chat", "id", saved.ID, "scope", saved.Scope, "created", created)
	jobctx.Learned(ctx) // 🧠 on the question (review/reactions.go)
	return "\n\n" + l.rememberedMsg(saved, created)
}
