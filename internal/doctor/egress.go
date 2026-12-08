package doctor

import (
	"bufio"
	"cmp"
	"context"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/fixcik/gitlab-review-bot/internal/egress"
)

// EgressInput is what the egress checks need.
type EgressInput struct {
	// Proxy: sandbox.egress_proxy; Allow: sandbox.egress_allow.
	Proxy string
	Allow []string
	// BaseURL is the Claude endpoint override (ANTHROPIC_BASE_URL); empty
	// means api.anthropic.com. The allowlist must contain its host, and the
	// CONNECT probe goes to it instead of the default.
	BaseURL string
	// Local is sandbox.mode "local": Claude does not go through the proxy.
	Local bool
	// Dial sends CONNECT <target> (host:port) to the proxy at host:port and returns
	// the status line (nil = a real TCP connection).
	Dial func(ctx context.Context, hostport, target string) (string, error)
}

func dialConnect(ctx context.Context, hostport, target string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", hostport)
	if err != nil {
		return "", err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	// A failed write shows up as a failed read below.
	_, _ = c.Write([]byte("CONNECT " + target + " HTTP/1.1\r\nHost: " + target + "\r\n\r\n"))
	line, err := bufio.NewReader(c).ReadString('\n')
	return strings.TrimSpace(line), err
}

const defaultEndpointHost = "api.anthropic.com"

// endpointURL parses the Claude endpoint (empty = the default one). ok is
// false when it is not an http(s) URL with a host.
func endpointURL(baseURL string) (u *url.URL, ok bool) {
	u, err := url.Parse(cmp.Or(baseURL, "https://"+defaultEndpointHost))
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, false
	}
	return u, true
}

// Egress checks the egress allowlist and the proxy.
func Egress(in EgressInput) Provider {
	return ProviderFunc(func(ctx context.Context) []Result {
		if in.Local {
			return []Result{{ID: "egress.proxy", Group: "Egress", Title: "прокси песочницы", Status: Skip, Detail: "sandbox.mode: local — прокси не используется"}}
		}
		if in.Proxy == "" {
			return []Result{{ID: "egress.proxy", Group: "Egress", Title: "прокси песочницы", Status: Skip, Detail: "sandbox.egress_proxy не задан"}}
		}
		if in.Dial == nil {
			in.Dial = dialConnect
		}
		allow := Result{ID: "egress.allow", Group: "Egress", Title: "разрешённые хосты"}
		px := Result{ID: "egress.proxy", Group: "Egress", Title: "прокси песочницы"}
		// unreachable: no allowlist entry would help, so nothing to probe.
		unreachable := func(detail string) []Result {
			allow.Status, allow.Detail = Fail, detail
			allow.Action = "песочнице нужен ANTHROPIC_BASE_URL вида https://доменное-имя/… на порту 443"
			px.Status, px.Detail = Skip, "не проверяем: сначала исправьте ANTHROPIC_BASE_URL"
			return []Result{allow, px}
		}
		u, ok := endpointURL(in.BaseURL)
		if !ok || u.Scheme != "https" {
			return unreachable("ANTHROPIC_BASE_URL не https-адрес")
		}
		host, port := u.Hostname(), cmp.Or(u.Port(), "443")
		probe := net.JoinHostPort(host, port)
		switch reason := egress.Refusal(in.Allow, host, port); reason {
		case "":
			allow.Status, allow.Detail = OK, host+" в sandbox.egress_allow"
		case egress.NotInAllowlist:
			allow.Status, allow.Detail, allow.Action = Fail, host+" не в sandbox.egress_allow", "добавьте "+host+" в sandbox.egress_allow"
		default:
			return unreachable("прокси не пропустит " + probe + ": " + reason)
		}
		proxyHost := in.Proxy
		if u, err := url.Parse(in.Proxy); err == nil && u.Host != "" {
			proxyHost = u.Host
		}
		line, err := in.Dial(ctx, proxyHost, probe)
		switch {
		case err != nil:
			px.Status, px.Detail = Warn, proxyHost+" недоступен отсюда: "+oneLine(err.Error())
			px.Action = "прокси виден только из сети compose: docker compose up -d и docker compose exec reviewbot reviewbot doctor -config /etc/reviewbot/config.yaml"
		case strings.Contains(line, " 200"):
			px.Status, px.Detail = OK, "CONNECT "+probe+" через "+proxyHost
		case strings.Contains(line, " 502"):
			px.Status, px.Detail = Fail, "прокси не достучался до "+probe+": "+oneLine(line)
			px.Action = "проверьте имя хоста (ANTHROPIC_BASE_URL), DNS и доступность endpoint"
		default:
			px.Status, px.Detail = Fail, "прокси отказал: "+oneLine(line)
			px.Action = "проверьте sandbox.egress_allow в конфиге, смонтированном в egress, и перезапустите egress"
		}
		return []Result{allow, px}
	})
}
