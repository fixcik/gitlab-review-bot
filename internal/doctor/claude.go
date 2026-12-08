package doctor

import (
	"context"
	"strings"
)

// ClaudeInput: the Claude credentials (CLAUDE_CODE_OAUTH_TOKEN or
// ANTHROPIC_API_KEY) and the endpoint override (ANTHROPIC_BASE_URL). Only
// presence and format are checked; a live call costs money and happens on
// the first review.
type ClaudeInput struct {
	OAuthToken, APIKey string
	// BaseURL is an Anthropic-compatible endpoint instead of
	// api.anthropic.com; empty means the default.
	BaseURL string
}

// Claude checks the Claude token and the endpoint.
func Claude(in ClaudeInput) Provider {
	return ProviderFunc(func(context.Context) []Result {
		r := Result{ID: "claude.token", Group: "Claude", Title: "токен"}
		switch {
		case in.OAuthToken != "" && strings.HasPrefix(in.OAuthToken, "sk-ant-oat"):
			r.Status, r.Detail = OK, "CLAUDE_CODE_OAUTH_TOKEN принят (формат); живая проверка — на первом ревью"
		case in.APIKey != "" && strings.HasPrefix(in.APIKey, "sk-ant-api"):
			r.Status, r.Detail = OK, "ANTHROPIC_API_KEY принят (формат); живая проверка — на первом ревью"
		case in.OAuthToken != "" || in.APIKey != "":
			if in.BaseURL != "" {
				// The credential belongs to the custom endpoint: its format
				// is that endpoint's business, not the Anthropic one.
				r.Status, r.Detail = OK, "ключ задан; endpoint переопределён, формат не проверяем"
			} else {
				r.Status, r.Detail = Warn, "токен задан, но формат необычный (ожидается sk-ant-oat… или sk-ant-api…)"
				r.Action = "проверьте, что скопирован весь токен из `claude setup-token` или консоли Anthropic"
			}
		default:
			r.Status, r.Detail = Fail, "нет ни CLAUDE_CODE_OAUTH_TOKEN, ни ANTHROPIC_API_KEY"
			r.Action = "получите токен `claude setup-token` (подписка) или ключ API и запишите в .env (`reviewbot init`)"
		}
		ep := Result{ID: "claude.endpoint", Group: "Claude", Title: "endpoint"}
		if in.BaseURL != "" {
			ep.Status, ep.Detail = OK, in.BaseURL
		} else {
			ep.Status, ep.Detail = OK, "api.anthropic.com (по умолчанию)"
		}
		return []Result{r, ep}
	})
}
