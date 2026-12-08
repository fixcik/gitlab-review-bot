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
		case in.BaseURL != "" && in.APIKey != "":
			// The key belongs to the custom endpoint: its format is that
			// endpoint's business. The runner sends it instead of the token.
			r.Status, r.Detail = OK, "ANTHROPIC_API_KEY задан; endpoint переопределён, формат не проверяем"
		case in.BaseURL != "" && in.OAuthToken != "":
			r.Status, r.Detail = Warn, "токен подписки CLAUDE_CODE_OAUTH_TOKEN будет отправлен на переопределённый endpoint"
			r.Action = "задайте ключ этого endpoint в ANTHROPIC_API_KEY; оставляйте токен, только если доверяете endpoint"
		case in.OAuthToken != "" && strings.HasPrefix(in.OAuthToken, "sk-ant-oat"):
			r.Status, r.Detail = OK, "CLAUDE_CODE_OAUTH_TOKEN принят (формат); живая проверка — на первом ревью"
		case in.APIKey != "" && strings.HasPrefix(in.APIKey, "sk-ant-api"):
			r.Status, r.Detail = OK, "ANTHROPIC_API_KEY принят (формат); живая проверка — на первом ревью"
		case in.OAuthToken != "" || in.APIKey != "":
			r.Status, r.Detail = Warn, "токен задан, но формат необычный (ожидается sk-ant-oat… или sk-ant-api…)"
			r.Action = "проверьте, что скопирован весь токен из `claude setup-token` или консоли Anthropic"
		default:
			r.Status, r.Detail = Fail, "нет ни CLAUDE_CODE_OAUTH_TOKEN, ни ANTHROPIC_API_KEY"
			r.Action = "получите токен `claude setup-token` (подписка) или ключ API и запишите в .env (`reviewbot init`)"
		}
		ep := Result{ID: "claude.endpoint", Group: "Claude", Title: "endpoint", Status: OK, Detail: defaultEndpointHost + " (по умолчанию)"}
		if in.BaseURL != "" {
			if u, ok := endpointURL(in.BaseURL); ok {
				ep.Detail = u.Scheme + "://" + u.Host // a path may carry a key
			} else {
				ep.Status, ep.Detail = Fail, "ANTHROPIC_BASE_URL не разбирается"
				ep.Action = "ожидается https://host/…"
			}
		}
		return []Result{r, ep}
	})
}
