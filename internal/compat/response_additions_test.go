package compat

import (
	"fmt"
	"testing"

	"github.com/fixcik/gitlab-review-bot/internal/core"
)

// oasdiff rates a new enum value or oneOf variant in a response as ERR. Here
// it is a minor contract change (clients skip values they do not know), so it
// is a warning: listed, not blocking.
func TestResponseAdditionsAreWarnings(t *testing.T) {
	for _, rule := range []string{
		"response-property-enum-value-added",
		"response-mediatype-enum-value-added",
		"response-property-one-of-added",
		"response-body-one-of-added",
	} {
		in := []byte(fmt.Sprintf(`[{"id":%q,"text":"added","level":3,"operation":"GET","path":"/events"}]`, rule))
		items, errs, warns, err := ParseOasdiffChangelog(in, "api.yaml", false)
		if err != nil {
			t.Fatal(err)
		}
		if len(errs) != 0 || len(warns) != 1 || len(items) != 1 || items[0].Level != 2 {
			t.Errorf("%s: errs=%+v warns=%+v items=%+v", rule, errs, warns, items)
		}
	}
}

func TestOtherResponseChangesStayBreaking(t *testing.T) {
	in := []byte(`[{"id":"response-property-type-changed","text":"t","level":3}]`)
	_, errs, warns, err := ParseOasdiffChangelog(in, "api.yaml", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) != 1 || len(warns) != 0 {
		t.Errorf("errs=%+v warns=%+v", errs, warns)
	}
}

// oasdiff exits 1 (--fail-on ERR) when it rated anything ERR, also when the bot
// then lowers every such finding to a warning: that run is a successful check.
// Exit 1 without any ERR finding is still a failure of the tool.
func TestCheckOpenAPIExitCodeWithResponseAdditions(t *testing.T) {
	const (
		added   = `{"id":"response-property-enum-value-added","text":"added","level":3,"operation":"GET","path":"/events"}`
		oneOf   = `{"id":"response-body-one-of-added","text":"added","level":3,"operation":"GET","path":"/items"}`
		removed = `{"id":"response-property-removed","text":"removed","level":3,"operation":"GET","path":"/items"}`
		lowWarn = `{"id":"response-property-one-of-added","text":"added","level":2,"operation":"GET","path":"/items"}`
	)
	for _, tc := range []struct {
		name                   string
		stdout                 string
		failed                 bool
		changes, warnings, api int
	}{
		{name: "every ERR lowered", stdout: "[" + added + "," + oneOf + "]", warnings: 2, api: 2},
		{name: "lowered next to a real ERR", stdout: "[" + added + "," + removed + "]", changes: 1, warnings: 1, api: 2},
		{name: "only a WARN by origin", stdout: "[" + lowWarn + "]", failed: true},
		{name: "no findings", stdout: "[]", failed: true},
		{name: "no output", stdout: "", failed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			co := newCheckout(t)
			co.changed = []string{"openapi.yaml"}
			bothSides(co, "openapi.yaml", "openapi: 3.0.0\n")
			r := &scriptRunner{answers: map[string]core.ExecResult{"oasdiff": {ExitCode: 1, Stdout: tc.stdout}}}
			res := check(t, co, r, Config{})

			if len(res.Changes) != tc.changes || len(res.Warnings) != tc.warnings {
				t.Errorf("changes=%+v warnings=%+v", res.Changes, res.Warnings)
			}
			if tc.failed {
				onlyIssue(t, res, SourceOasdiff, IssueFailed, "oasdiff завершился с ошибкой")
				if len(res.API) != 0 {
					t.Errorf("a failed check has no changelog: %+v", res.API)
				}
				return
			}
			if len(res.Issues) != 0 || !res.SourceOK(SourceOasdiff) {
				t.Errorf("must be a successful check: %+v", res.Issues)
			}
			if len(res.API) != 1 || len(res.API[0].Items) != tc.api {
				t.Errorf("api: %+v", res.API)
			}
		})
	}
}
