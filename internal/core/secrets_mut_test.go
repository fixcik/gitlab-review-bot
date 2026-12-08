package core

import (
	"slices"
	"testing"
)

func TestSecretEnvClassification(t *testing.T) {
	for _, tc := range []struct {
		name            string
		secret, service bool
	}{
		{"GITLAB_TOKEN", true, true},
		{"gitlab_token", true, true}, // case-insensitive
		{"Gitlab_Webhook_Secret", true, true},
		{"MAP_TOKEN", true, true},
		{"CLAUDE_CODE_OAUTH_TOKEN", true, false}, // Claude gets its own credential
		{"anthropic_api_key", true, false},
		// Endpoint overrides are not secrets: they may appear in logs and
		// exec environments.
		{"ANTHROPIC_BASE_URL", false, false},
		{"ANTHROPIC_DEFAULT_SONNET_MODEL", false, false},
		{"PATH", false, false},
		{"GITLAB_TOKEN_X", false, false}, // exact names only
		{"", false, false},
	} {
		if got := IsSecretEnv(tc.name); got != tc.secret {
			t.Errorf("IsSecretEnv(%q) = %v", tc.name, got)
		}
		if got := IsServiceSecretEnv(tc.name); got != tc.service {
			t.Errorf("IsServiceSecretEnv(%q) = %v", tc.name, got)
		}
	}
	for _, n := range ClaudeEndpointEnv() {
		if IsSecretEnv(n) {
			t.Errorf("IsSecretEnv(%q) = true; endpoint overrides are not secrets", n)
		}
	}
}

func TestSecretEnvListsAreCopies(t *testing.T) {
	all := SecretEnv()
	for _, n := range append(ClaudeAuthEnv(), ServiceSecretEnv()...) {
		if !slices.Contains(all, n) {
			t.Errorf("SecretEnv() misses %s", n)
		}
	}
	if len(all) != len(ClaudeAuthEnv())+len(ServiceSecretEnv()) {
		t.Errorf("SecretEnv() = %v", all)
	}
	// Callers mutating the returned slices must not change the shared lists.
	s := ServiceSecretEnv()
	s[0] = "PATH"
	c := ClaudeAuthEnv()
	c[0] = "HOME"
	e := ClaudeEndpointEnv()
	e[0] = "HOME"
	all[0], all[len(all)-1] = "X", "Y"
	if !IsServiceSecretEnv("GITLAB_TOKEN") || IsSecretEnv("PATH") || IsSecretEnv("HOME") ||
		!IsSecretEnv("CLAUDE_CODE_OAUTH_TOKEN") || !IsSecretEnv("MAP_TOKEN") {
		t.Fatal("shared secret lists were modified through a returned slice")
	}
	if ClaudeEndpointEnv()[0] != "ANTHROPIC_BASE_URL" {
		t.Fatal("shared endpoint list was modified through a returned slice")
	}
}
