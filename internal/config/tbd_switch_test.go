package config

import "testing"

func TestTBDSwitchRule(t *testing.T) {
	for _, tc := range []struct {
		enabled, flags, want bool
	}{{true, true, true}, {true, false, false}, {false, true, false}} {
		if got := (TBD{Enabled: tc.enabled, FeatureFlags: tc.flags}).SwitchRule(); got != tc.want {
			t.Errorf("enabled=%v flags=%v: %v", tc.enabled, tc.flags, got)
		}
	}
}
