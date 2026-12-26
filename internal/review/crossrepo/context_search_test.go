package crossrepo

import (
	"strings"
	"testing"

	"github.com/fixcik/gitlab-review-bot/internal/review/prompts"
)

// With the code-search subagent the block must not tell the main model to
// grep the other repositories itself.
func TestContextPromptSendsSearchesToSubagent(t *testing.T) {
	for _, docker := range []bool{true, false} {
		for _, search := range []bool{true, false} {
			got, err := prompts.Render(contextPromptTmpl, contextPromptData{Root: "/repos", Docker: docker, Search: search,
				Repos: []contextRepoView{{Name: "group/other", Mount: "/repos/group/other"}}})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(got, "`code-search` subagent") != search || strings.Contains(got, "Grep and Glob") == search {
				t.Errorf("docker=%v search=%v:\n%s", docker, search, got)
			}
		}
	}
}
