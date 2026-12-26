package sysmap

import (
	"strings"
	"testing"
	"time"
)

func TestPrefilterTypedClientCalls(t *testing.T) {
	for src, want := range map[string]bool{
		`const r = await contextApi.GET('/roles/all')`:    true,
		"plainApi.post<User>(`/auth/login`, body)":        true,
		`api.delete("/users/{id}", { params })`:           true,
		"api.get<Array<User>>('/users')":                  true,
		"client.post<ApiResponse<User>>(`/orders`, body)": true,
		`const v = cache.get('user')`:                     false,
		`const n = items.put(key, value)`:                 false,
	} {
		if got := hintRe.MatchString(src); got != want {
			t.Errorf("%s: selected %v, want %v", src, got, want)
		}
	}
}

// A service or OpenAI-compatible path names no particular service: one
// repository having it says nothing about where the call goes.
func TestBuildSharedPaths(t *testing.T) {
	files := map[string][]FileRecord{
		"g/llm": {fr("app.py", prov("GET", "/api/v1/models"), prov("GET", "/health"), prov("GET", "/.well-known/openid-configuration"),
			prov("POST", "/v1/chat/completions"))},
		"g/gate": {fr("groq.go",
			cons("GET", "/models", "GROQ_URL"),
			cons("GET", "/health", ""),
			cons("GET", "/.well-known/openid-configuration", "ISSUER"),
			cons("POST", "/chat/completions", "LLM_URL"))},
	}
	x := Build(nil, files, map[string]string{"LLM_URL": "g/llm"}, time.Now())
	for _, p := range []string{"/models", "/health", "/.well-known/openid-configuration"} {
		e := find(x, "g/gate", p)
		if e.Status != Unresolved || e.Target != "" || len(e.Candidates) != 1 || e.Candidates[0] != "g/llm" {
			t.Errorf("%s: %q %q %v", p, e.Status, e.Target, e.Candidates)
		}
	}
	if e := find(x, "g/gate", "/chat/completions"); e.Status != Resolved || e.Target != "g/llm" || e.Via != ViaHint {
		t.Errorf("a hint still links a shared path: %+v", e)
	}
	own := Build(nil, map[string][]FileRecord{"g/a": {fr("a.go", prov("GET", "/health"), cons("GET", "/health", ""))}}, nil, time.Now())
	if e := find(own, "g/a", "/health"); e.Status != Internal {
		t.Errorf("own shared path: %+v", e)
	}
}

// A relative URL with no base goes to the page's own server when it serves
// that route, whoever else serves it too.
func TestBuildSameOrigin(t *testing.T) {
	call := func(path, raw, base string) Entry {
		return Entry{Side: Consumes, Protocol: HTTP, Method: "GET", Path: path, Raw: raw, Base: base}
	}
	files := map[string][]FileRecord{
		"g/bench": {fr("api.mjs", prov("GET", "/api/users"), prov("GET", "/api/runs"), prov("GET", "/api/keys")),
			fr("users.js", call("/api/users", "'/api/users'", ""), call("/api/runs", "`/api/runs`", "BIFROST_URL"),
				call("/api/keys", "`${host}/api/keys`", ""))},
		"g/gate": {fr("app.go", prov("GET", "/api/users"), prov("GET", "/api/runs"), prov("GET", "/api/keys"))},
	}
	x := Build(nil, files, nil, time.Now())
	calls := map[string]IndexedEntry{}
	for _, e := range x.Entries {
		if e.Side == Consumes {
			calls[e.Path] = e
		}
	}
	if e := calls["/api/users"]; e.Status != Internal || e.Target != "g/bench" {
		t.Errorf("same origin: %q %q", e.Status, e.Target)
	}
	for _, p := range []string{"/api/runs", "/api/keys"} {
		if e := calls[p]; e.Status != Resolved || e.Target != "g/gate" {
			t.Errorf("%s has a base: %q %q", p, e.Status, e.Target)
		}
	}
}

// A callback goes against the direction of the path calls: the service
// that is called reports back to its caller.
func TestBuildCallbackPairsReverse(t *testing.T) {
	files := map[string][]FileRecord{
		"g/core": {fr("core.go", cons("POST", "/jobs", ""), hook(Provides, "", "done"))},
		"g/work": {fr("work.py", prov("POST", "/jobs"), hook(Consumes, "", "done"))},
		"g/zzz":  {fr("z.py", hook(Provides, "", "done"))},
	}
	x := Build(nil, files, nil, time.Now())
	if e := find(x, "g/work", "done"); e.Status != Resolved || e.Target != "g/core" || e.Via != ViaPair {
		t.Errorf("callback: %q %q %q %v", e.Status, e.Target, e.Via, e.Candidates)
	}
}

// Only a real route of the merge request makes a call its own: not a copy
// of another service's spec, not a mock server.
func TestResolveNewSpecAndMockAreNotOwnRoutes(t *testing.T) {
	x := Build([]RepoState{{Path: "g/back", Status: StatusOK}, {Path: "g/web", Status: StatusOK}},
		map[string][]FileRecord{"g/back": {fr("app.go", prov("GET", "/api/orders"))}}, nil, time.Now())
	for file, source := range map[string]string{"swagger.json": SourceOpenAPI, "deploy/local/mock-api/server.js": SourceCode} {
		head := map[string][]Entry{
			file:          {{Side: Provides, Protocol: HTTP, Method: "GET", Path: "/api/orders", File: file, Line: 1, Source: source}},
			"src/page.js": {{Side: Consumes, Protocol: HTTP, Method: "GET", Path: "/api/orders", Raw: "'/api/orders'", File: "src/page.js", Line: 1}},
		}
		added := map[string][]LineRange{file: {{From: 1, To: 1}}, "src/page.js": {{From: 1, To: 1}}}
		var found bool
		for _, c := range x.depContracts(DepsRequest{Repo: "g/web", Added: added}, head) {
			found = found || c.Role == RoleConsumesNew && c.Provider == "g/back"
		}
		if !found {
			t.Errorf("%s hides the dependency on g/back", file)
		}
	}
}

// A spec path item without a method (a $ref) only stands in for a route
// the map does not know from code, with or without an API prefix.
func TestBuildSpecPlaceholders(t *testing.T) {
	files := map[string][]FileRecord{
		"g/api": {fr("api.go", spec("", "/api/users"), prov("GET", "/users"), prov("POST", "/users"), spec("", "/only"))},
	}
	var got []string
	for _, e := range Build(nil, files, nil, time.Now()).Entries {
		got = append(got, e.Method+" "+e.Path)
	}
	if strings.Join(got, ",") != "GET /users,POST /users, /only" {
		t.Errorf("entries = %q", got)
	}
}

// The review of a merge request matches its new calls like the map does.
func TestResolveNewQualityRules(t *testing.T) {
	files := map[string][]FileRecord{
		"g/llm": {fr("app.py", prov("GET", "/models"), prov("POST", "/chat"), prov("GET", "/api/x"))},
		"g/web": {fr("api.ts", cons("POST", "/chat", "LLM"))},
	}
	x := Build([]RepoState{{Path: "g/llm", Status: StatusOK}, {Path: "g/web", Status: StatusOK}}, files, nil, time.Now())
	if tg, via := x.resolveNew("g/web", cons("GET", "/models", "LLM")); tg != "g/llm" || via != ViaBase {
		t.Errorf("shared path with a known base: %q %q", tg, via)
	}
	if tg, _ := x.resolveNew("g/web", cons("GET", "/models", "OTHER")); tg != "" {
		t.Errorf("shared path with an unknown base: %q", tg)
	}
	// The merge request adds a route and the page's call to it.
	head := map[string][]Entry{
		"server.mjs": {{Side: Provides, Protocol: HTTP, Method: "GET", Path: "/api/x", File: "server.mjs", Line: 1}},
		"page.js":    {{Side: Consumes, Protocol: HTTP, Method: "GET", Path: "/api/x", Raw: "'/api/x'", File: "page.js", Line: 1}},
	}
	added := map[string][]LineRange{"server.mjs": {{From: 1, To: 1}}, "page.js": {{From: 1, To: 1}}}
	for _, c := range x.depContracts(DepsRequest{Repo: "g/web", Added: added}, head) {
		if c.Role == RoleConsumesNew {
			t.Errorf("own new route reported as a dependency: %+v", c)
		}
	}
}

func TestExtractPromptQualityRules(t *testing.T) {
	for _, s := range []string{
		"the default value of the base variable or config field assigned elsewhere in the SAME file",
		"Never return a constant or variable name as a path",
		"is not a literal name",
		"is not a WebSocket/SSE server",
		"a client SDK constructed with an explicit base URL",
	} {
		if !strings.Contains(extractSystemPrompt, s) {
			t.Errorf("prompt lacks %q", s)
		}
	}
	if CodeVersion != "code-4" {
		t.Errorf("a prompt or prefilter change needs a new CodeVersion, got %s", CodeVersion)
	}
}
