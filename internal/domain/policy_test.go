package domain

import (
	"strings"
	"testing"
)

func TestMergePolicyKeyWiseAndOverrides(t *testing.T) {
	base := DefaultPolicy(TierSuggest)
	owner := []byte(`{"tier":"act","quota":{"pushes_per_hour":5}}`)
	repo := []byte(`{"paths":{"protected":["Dockerfile"]},"overrides":[{"agents":["scout"],"tier":"suggest"}]}`)
	p, err := MergePolicy(base, "atlas", owner, repo)
	if err != nil || p.Tier != TierAct || p.Quota.PushesPerHour != 5 || p.Quota.APICallsPerHour != 3000 || len(p.Paths.Protected) != 1 || len(p.Paths.Allow) != 4 {
		t.Fatalf("merged: %+v %v", p, err)
	}
	if p, _ = MergePolicy(base, "scout", owner, repo); p.Tier != TierSuggest {
		t.Fatalf("per-Agent override: %s", p.Tier)
	}
}

func TestPolicyTextRoundTripAndValidation(t *testing.T) {
	toml := "tier = \"act\"\n[paths]\nprotected = [\"Dockerfile\"]\n[merge]\nmax_changed_lines = 100\n"
	doc, err := PolicyFromText(toml)
	if err != nil || !strings.Contains(string(doc), `"max_changed_lines":100`) {
		t.Fatalf("%s %v", doc, err)
	}
	back, err := PolicyToTOML(doc)
	if err != nil || !strings.Contains(back, "max_changed_lines = 100") {
		t.Fatalf("%s %v", back, err)
	}
	for _, bad := range []string{`{"tier":"god"}`, `{"nope":1}`, "tier = ", `{"paths":{"allow":"src"}}`, `{"overrides":[{"tier":"act"}]}`} {
		if _, err := PolicyFromText(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
