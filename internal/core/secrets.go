package core

import "strings"

// Secret environment variables. This is the single list every package uses
// to keep secrets out of child processes (git on the host, setup/exec
// containers, Claude), so the lists cannot drift apart.

// serviceSecretEnv are the service's own secrets (GitLab, Jira, page
// tokens): they never reach any child process, Claude included.
var serviceSecretEnv = []string{
	"GITLAB_TOKEN", "GITLAB_WEBHOOK_SECRET", "GITLAB_SERVICE_TOKEN", "GITLAB_HOOKS_TOKEN",
	"JIRA_TOKEN", "USAGE_TOKEN", "DIAG_TOKEN", "METRICS_TOKEN", "MAP_TOKEN",
	// Trace exporter credentials (tracing.headers, OTel convention).
	"OTEL_EXPORTER_OTLP_HEADERS", "OTEL_EXPORTER_OTLP_TRACES_HEADERS",
}

// claudeAuthEnv are the Claude credentials: only the Claude process itself
// gets them (by name), never setup/exec commands or host-side git.
var claudeAuthEnv = []string{"CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_API_KEY"}

// claudeEndpointEnv are the non-secret Claude endpoint overrides: they point
// the CLI at an Anthropic-compatible endpoint instead of api.anthropic.com
// and pin the model IDs the sonnet/opus/haiku aliases resolve to. Not
// secrets: they may show up in logs and exec environments. Like the
// credentials, in docker mode they reach only the Claude container.
var claudeEndpointEnv = []string{
	"ANTHROPIC_BASE_URL",
	"ANTHROPIC_DEFAULT_SONNET_MODEL",
	"ANTHROPIC_DEFAULT_OPUS_MODEL",
	"ANTHROPIC_DEFAULT_HAIKU_MODEL",
}

// ServiceSecretEnv returns the names of the service's own secret variables.
func ServiceSecretEnv() []string { return append([]string(nil), serviceSecretEnv...) }

// ClaudeAuthEnv returns the names of the Claude credential variables.
func ClaudeAuthEnv() []string { return append([]string(nil), claudeAuthEnv...) }

// ClaudeEndpointEnv returns the names of the endpoint override variables.
func ClaudeEndpointEnv() []string { return append([]string(nil), claudeEndpointEnv...) }

// SecretEnv returns every secret variable name (Claude credentials first).
func SecretEnv() []string {
	return append(ClaudeAuthEnv(), serviceSecretEnv...)
}

// IsServiceSecretEnv reports whether name (case-insensitive) is one of the
// service's own secrets.
func IsServiceSecretEnv(name string) bool { return inFold(serviceSecretEnv, name) }

// IsSecretEnv reports whether name (case-insensitive) is any secret: a
// service secret or a Claude credential.
func IsSecretEnv(name string) bool {
	return inFold(claudeAuthEnv, name) || inFold(serviceSecretEnv, name)
}

func inFold(list []string, name string) bool {
	for _, s := range list {
		if strings.EqualFold(s, name) {
			return true
		}
	}
	return false
}
