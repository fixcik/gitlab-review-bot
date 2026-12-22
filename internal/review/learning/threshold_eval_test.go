package learning

// TestLearnEval runs the extraction prompt against a real light model:
//
//	LEARN_EVAL=1 [LEARN_EVAL_CASES=cases.json] go test ./internal/review/learning/ -run LearnEval -v
//
// It costs real runs, so it is skipped otherwise. Cases taken from a private
// GitLab belong in LEARN_EVAL_CASES, outside the repository.

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/fixcik/gitlab-review-bot/internal/review/prompts"
)

type evalCase struct {
	Name       string `json:"name"`
	Title      string `json:"title"`
	Remark     string `json:"remark"`
	Reply      string `json:"reply"`
	WantRule   bool   `json:"want_rule"`
	WantOptOut bool   `json:"want_opt_out"`
}

func evalCases(t *testing.T, path string) []evalCase {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []evalCase
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return cases
}

func TestLearnEval(t *testing.T) {
	if os.Getenv("LEARN_EVAL") == "" {
		t.Skip("set LEARN_EVAL=1 to run against a real model")
	}
	cases := evalCases(t, "testdata/learn_eval.json")
	if extra := os.Getenv("LEARN_EVAL_CASES"); extra != "" {
		cases = append(cases, evalCases(t, extra)...)
	}
	lang := prompts.LanguageName("ru")
	sys, err := prompts.Render(extractSystemTmpl, extractSystem(lang))
	if err != nil {
		t.Fatal(err)
	}
	extraRules, lost, wrongOptOut := 0, 0, 0
	for _, c := range cases {
		prompt, err := prompts.Render(extractUserTmpl, extractData{
			ProjectPath: "group/app", Language: lang, Title: c.Title, Body: c.Remark, Replier: "dev",
			Notes: []prompts.ChatNote{{Author: "@dev", Text: c.Reply}},
		})
		if err != nil {
			t.Fatal(err)
		}
		// Close to a tool-less run of the bot (internal/claude/args.go), but
		// with the local CLI login and without the local user's settings,
		// hooks and plugins.
		ctx, cancel := context.WithTimeout(context.Background(), ExtractTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, "claude", "-p", "--output-format", "json", "--no-session-persistence",
			"--setting-sources", "", "--strict-mcp-config", "--permission-mode", "dontAsk",
			"--tools", "Read", "--disable-slash-commands",
			"--append-system-prompt", sys, "--json-schema", ExtractSchema, "--model", "haiku")
		cmd.Dir, cmd.Stdin = t.TempDir(), strings.NewReader(prompt)
		raw, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: claude: %v: %s", c.Name, err, raw)
		}
		var res struct {
			Out *ExtractOutput `json:"structured_output"`
		}
		if err := json.Unmarshal(raw, &res); err != nil || res.Out == nil {
			t.Fatalf("%s: no structured output: %v: %s", c.Name, err, raw)
		}
		out := res.Out
		saved := out.Learn && out.refusal(c.Reply) == ""
		switch {
		case saved && !c.WantRule:
			extraRules++
		case !saved && c.WantRule:
			lost++
		}
		if out.OptOut != c.WantOptOut {
			wrongOptOut++
		}
		t.Logf("%-20s saved=%-5v want=%-5v learn=%-5v basis=%-13s opt_out=%-5v question=%-5v rule=%q",
			c.Name, saved, c.WantRule, out.Learn, out.Basis, out.OptOut, out.Question, out.Rule)
	}
	t.Logf("cases %d: extra rules %d, lost rules %d, wrong opt_out %d", len(cases), extraRules, lost, wrongOptOut)
}
