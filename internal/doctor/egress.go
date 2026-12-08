package doctor

import (
	"bufio"
	"context"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"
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
	// Dial sends CONNECT <target>:443 to the proxy at host:port and returns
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

// endpointTarget is what the sandbox must reach: host for the allowlist
// check, host:port for the CONNECT probe (the override's port when it names
// one, 443 otherwise). ok is false when the override does not parse.
func endpointTarget(baseURL string) (host, probe string, ok bool) {
	if baseURL == "" {
		return "api.anthropic.com", "api.anthropic.com:443", true
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Hostname() == "" {
		return "", "", false
	}
	host = u.Hostname()
	if p := u.Port(); p != "" {
		return host, host + ":" + p, true
	}
	return host, host + ":443", true
}

// Egress checks the egress allowlist and the proxy.
func Egress(in EgressInput) Provider {
	return ProviderFunc(func(ctx context.Context) []Result {
		if in.Proxy == "" {
			return []Result{{ID: "egress.proxy", Group: "Egress", Title: "прокси песочницы", Status: Skip, Detail: "sandbox.egress_proxy не задан"}}
		}
		if in.Dial == nil {
			in.Dial = dialConnect
		}
		host, probe, ok := endpointTarget(in.BaseURL)
		allow := Result{ID: "egress.allow", Group: "Egress", Title: "разрешённые хосты"}
		switch {
		case !ok:
			allow.Status, allow.Detail, allow.Action = Fail,
				"ANTHROPIC_BASE_URL не разбирается: "+oneLine(in.BaseURL),
				"проверьте ANTHROPIC_BASE_URL (ожидается https://host/…)"
		case slices.Contains(in.Allow, host):
			allow.Status, allow.Detail = OK, host+" в sandbox.egress_allow"
		default:
			allow.Status, allow.Detail, allow.Action = Fail, host+" не в sandbox.egress_allow", "добавьте "+host+" в sandbox.egress_allow"
		}
		px := Result{ID: "egress.proxy", Group: "Egress", Title: "прокси песочницы"}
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
		default:
			px.Status, px.Detail = Fail, "прокси отказал: "+oneLine(line)
			px.Action = "проверьте sandbox.egress_allow в конфиге, смонтированном в egress, и перезапустите egress"
		}
		return []Result{allow, px}
	})
}
