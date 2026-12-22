package claude

import (
	"slices"
	"testing"
)

// A subagent sent to the background reports neither its failure nor its
// answer in the Task tool_result the stream capture reads: both modes turn
// background tasks off.
func TestBackgroundTasksOff(t *testing.T) {
	const off = "CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1"
	if env := reviewSpec(Options{}, "n", "/h", "1:1", nil, nil).SetEnv; !slices.Contains(env, off) {
		t.Errorf("docker env %v", env)
	}
	if env := localClaudeEnv(nil); !slices.Contains(env, off) {
		t.Errorf("local env %v", env)
	}
}
