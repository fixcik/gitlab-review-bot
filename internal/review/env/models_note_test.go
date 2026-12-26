package env

import (
	"strings"
	"testing"
)

// A mere suggestion is ignored: the main model searched on its own instead.
func TestModelsNoteRequiresCodeSearch(t *testing.T) {
	got := ModelsNote(true, false)
	for _, want := range []string{
		"you MUST delegate it to the `code-search` subagent",
		"Do not run such a search with Grep or Glob yourself",
		"If it is unavailable or fails, search yourself",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("search note lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(ModelsNote(false, true), "code-search") {
		t.Errorf("the search rule without the subagent")
	}
}
