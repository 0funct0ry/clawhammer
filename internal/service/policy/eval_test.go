package policy

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestMatch(t *testing.T) {
	cases := []struct {
		pat, path string
		want      bool
	}{
		{"Dockerfile", "Dockerfile", true},
		{"Dockerfile", "sub/Dockerfile", true},
		{"Dockerfile", "Dockerfile.dev", false},
		{"src/**", "src/a/b.go", true},
		{"src/**", "src", true},
		{"src/**", "other/src/a.go", false},
		{"**/*.lock", "yarn.lock", true},
		{"**/*.lock", "a/b/Cargo.lock", true},
		{"**/*.pem", "keys/a.pem", true},
		{"go.mod", "go.mod", true},
		{".clawhammer/**", ".clawhammer/release.toml", true},
		{"deploy/prod/**", "deploy/prod/x/y.yaml", true},
		{"deploy/prod/**", "deploy/staging/x.yaml", false},
		{"/README.md", "README.md", true},
		{"/README.md", "docs/README.md", false},
		{"docs/", "docs/a.md", true},
		{"a/**/c", "a/c", true},
		{"a/**/c", "a/b/b/c", true},
		{"*.go", "x/y/z.go", true},
		{"a?c", "abc", true},
		{"a?c", "a/c", false},
		{"", "x", false},
	}
	for _, c := range cases {
		if got := Match(c.pat, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pat, c.path, got, c.want)
		}
	}
}

func agent(slug string, caps ...string) *domain.Agent {
	if len(caps) == 0 {
		caps = domain.DefaultCapabilities()
	}
	return &domain.Agent{ID: "a1", Slug: slug, Capabilities: caps}
}

func act() domain.Policy { return domain.DefaultPolicy(domain.TierAct) }

func TestEvaluateTable(t *testing.T) {
	suggest := domain.DefaultPolicy(domain.TierSuggest)
	off := domain.DefaultPolicy(domain.TierOff)
	merge := agent("scout", append(domain.DefaultCapabilities(), domain.CapMerge)...)
	paused := agent("scout")
	paused.Paused = true
	actMerge := act()
	actMerge.Merge.Allowed = true

	cases := []struct {
		name string
		p    domain.Policy
		ag   *domain.Agent
		req  Request
		rule string // "" = allow
		sub  string // expected subject of the first denial
	}{
		{"paused", act(), paused, Request{Action: ActPush, Ref: "refs/heads/fix/x", Paths: []string{"src/a.go"}}, RulePaused, ""},
		{"off push", off, agent("scout"), Request{Action: ActPush, Ref: "refs/heads/agent/scout/x", Paths: []string{"src/a.go"}}, RuleTier, ""},
		{"missing capability", act(), agent("scout", domain.CapRead), Request{Action: ActPush, Ref: "refs/heads/fix/x"}, RuleCapability, ""},
		{"suggest own branch", suggest, agent("scout"), Request{Action: ActPush, Ref: "refs/heads/agent/scout/x", Paths: []string{"src/a.go", "Dockerfile"}}, "", ""},
		{"suggest other agent's branch", suggest, agent("scout"), Request{Action: ActPush, Ref: "refs/heads/agent/other/x", Paths: []string{"src/a.go"}}, RuleBranch, "agent/other/x"},
		{"suggest main", suggest, agent("scout"), Request{Action: ActPush, Ref: "refs/heads/main", Paths: []string{"src/a.go"}}, RuleBranch, "main"},
		{"suggest own branch deny path", suggest, agent("scout"), Request{Action: ActPush, Ref: "refs/heads/agent/scout/x", Paths: []string{"keys/a.pem"}}, RulePathDeny, "keys/a.pem"},
		{"act allowed path", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/fix/x", Paths: []string{"src/a.go", "docs/x.md"}}, "", ""},
		{"act protected path", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/fix/x", Paths: []string{"src/a.go", "Dockerfile"}}, RulePathProtected, "Dockerfile"},
		{"act deny beats allow", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/fix/x", Paths: []string{"deploy/prod/src/x.go"}}, RulePathDeny, "deploy/prod/src/x.go"},
		{"act default closed", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/fix/x", Paths: []string{"scripts/run.sh"}}, RulePathProtected, "scripts/run.sh"},
		{"act protected on own branch", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/agent/scout/df", Paths: []string{"Dockerfile"}}, "", ""},
		{"act branch not allowed", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/release", Paths: []string{"src/a.go"}}, RuleBranch, "release"},
		{"act tag", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/tags/v1"}, RuleBranch, "refs/tags/v1"},
		{"act delete own branch", act(), agent("scout"), Request{Action: ActPush, Ref: "refs/heads/agent/scout/x", Delete: true}, "", ""},
		{"pr open draft suggest", suggest, agent("scout"), Request{Action: ActPROpen, Draft: true}, "", ""},
		{"pr open ready suggest", suggest, agent("scout"), Request{Action: ActPROpen}, RuleTier, ""},
		{"pr open off", off, agent("scout"), Request{Action: ActPROpen, Draft: true}, RuleTier, ""},
		{"pr ready suggest", suggest, agent("scout"), Request{Action: ActPRReady}, RuleTier, ""},
		{"pr ready act", act(), agent("scout"), Request{Action: ActPRReady}, "", ""},
		{"pr open no cap", act(), agent("scout", domain.CapRead), Request{Action: ActPROpen, Draft: true}, RuleCapability, ""},
		{"merge default capability", actMerge, agent("scout"), Request{Action: ActMerge}, RuleCapability, ""},
		{"merge suggest", suggest, merge, Request{Action: ActMerge}, RuleTier, ""},
		{"merge not allowed", act(), merge, Request{Action: ActMerge}, RuleMerge, ""},
		{"merge ok", actMerge, merge, Request{Action: ActMerge, Strategy: "squash", ChangedLines: 10}, "", ""},
		{"merge strategy", actMerge, merge, Request{Action: ActMerge, Strategy: "rebase"}, RuleMerge, ""},
		{"merge too big", actMerge, merge, Request{Action: ActMerge, Strategy: "squash", ChangedLines: 401}, RuleMerge, ""},
		{"run trigger ok", act(), agent("scout"), Request{Action: ActRunTrigger, Ref: "main"}, "", ""},
		{"run trigger off in policy", func() domain.Policy { p := act(); p.Runs.Trigger = false; return p }(), agent("scout"), Request{Action: ActRunTrigger}, RulePipeline, ""},
		{"run trigger suggest own", suggest, agent("scout"), Request{Action: ActRunTrigger, Ref: "agent/scout/x"}, "", ""},
		{"run trigger suggest main", suggest, agent("scout"), Request{Action: ActRunTrigger, Ref: "main"}, RulePipeline, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := Evaluate(c.p, c.ag, c.req)
			d, denied := res.First()
			if c.rule == "" {
				if !res.Allow || denied {
					t.Fatalf("want allow, got %+v", res)
				}
				return
			}
			if res.Allow || !denied || d.Rule != c.rule || (c.sub != "" && d.Subject != c.sub) {
				t.Fatalf("want deny %s (%s), got %+v", c.rule, c.sub, res)
			}
		})
	}
}

func TestClassifyAndSecrets(t *testing.T) {
	p := act()
	for file, want := range map[string]string{"src/x.go": ClassAllow, "Dockerfile": ClassProtected, "a.pem": ClassDeny, "weird/file": ClassProtected} {
		if got, _ := ClassifyPath(p, file); got != want {
			t.Errorf("%s: %s want %s", file, got, want)
		}
	}
	if SecretsAllowed(p) {
		t.Error("secrets default off")
	}
	p.Runs.Secrets = true
	if !SecretsAllowed(p) {
		t.Error("act+secrets")
	}
	p.Tier = domain.TierSuggest
	if SecretsAllowed(p) {
		t.Error("suggest never gets secrets")
	}
	if !TouchesProtected(act(), []string{"src/a.go", "go.mod"}) || TouchesProtected(act(), []string{"src/a.go"}) {
		t.Error("TouchesProtected")
	}
}

// A suggest-tier Agent can never write outside its own branch prefix, whatever the policy lists say.
func TestSuggestNeverWritesOutsideOwnPrefix(t *testing.T) {
	rng := rand.New(rand.NewSource(21))
	segs := []string{"agent", "scout", "other", "main", "fix", "src", "docs", "x", "y", "release", "refs", "heads"}
	pick := func() string {
		n := 1 + rng.Intn(4)
		parts := make([]string, n)
		for i := range parts {
			parts[i] = segs[rng.Intn(len(segs))]
		}
		return strings.Join(parts, "/")
	}
	list := func() []string {
		out := make([]string, rng.Intn(4))
		for i := range out {
			out[i] = []string{"**", "agent/**", "src/**", "*", "**/*.go", pick()}[rng.Intn(6)]
		}
		return out
	}
	ag := agent("scout")
	for i := 0; i < 5000; i++ {
		p := domain.DefaultPolicy(domain.TierSuggest)
		p.Branches.PushAllow = list()
		p.Paths.Allow, p.Paths.Protected, p.Paths.Deny = list(), list(), list()
		ref := "refs/heads/" + pick()
		if rng.Intn(5) == 0 {
			ref = "refs/tags/" + pick()
		}
		req := Request{Action: ActPush, Ref: ref, Paths: []string{pick(), pick()}, Delete: rng.Intn(4) == 0}
		res := Evaluate(p, ag, req)
		if res.Allow && !strings.HasPrefix(ref, "refs/heads/agent/scout/") {
			t.Fatalf("suggest allowed %s: policy %+v", ref, p)
		}
	}
}

func TestMergeOwnPrefixTemplate(t *testing.T) {
	p := act()
	p.Branches.OwnPrefix = "bots/{agent}"
	if got := OwnPrefix(p, "scout"); got != "bots/scout/" {
		t.Fatal(got)
	}
	_ = fmt.Sprint
}
