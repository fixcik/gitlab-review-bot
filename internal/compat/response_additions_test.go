package compat

import (
	"fmt"
	"testing"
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
