package domain

import (
	"reflect"
	"testing"
)

func TestGlobMatch(t *testing.T) {
	for _, c := range []struct {
		pat, name string
		want      bool
	}{
		{"main", "main", true}, {"main", "mainline", false}, {"release/*", "release/1.0", true},
		{"release/*", "release/1/2", false}, {"release/**", "release/1/2", true}, {"v*", "v1.2.3", true},
		{"*", "feat/x", false}, {"**", "feat/x", true},
	} {
		if got := GlobMatch(c.pat, c.name); got != c.want {
			t.Errorf("GlobMatch(%q,%q)=%v want %v", c.pat, c.name, got, c.want)
		}
	}
}

func TestMergeRulesStrictestWins(t *testing.T) {
	got := MergeRules([]ProtectionRules{
		{RequirePR: true, RequiredApprovals: 1, RequiredChecks: []string{"a"}, Bypass: []string{"x"}},
		{BlockForcePush: true, RequiredApprovals: 2, RequiredChecks: []string{"a", "b"}, Bypass: []string{"y"}},
	})
	want := ProtectionRules{RequirePR: true, BlockForcePush: true, RequiredApprovals: 2,
		RequiredChecks: []string{"a", "b"}, Bypass: []string{"x", "y"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}
