package plan

import (
	"os"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
)

func load(t *testing.T, name string) *model.Pipeline {
	t.Helper()
	b, err := os.ReadFile("../parse/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	r := parse.Parse(name, b)
	if len(r.Diags) != 0 {
		t.Fatal(r.Diags)
	}
	return r.Pipeline
}

func mk(t *testing.T, src string) *model.Pipeline {
	t.Helper()
	r := parse.Parse("p.yaml", []byte("version: 1\n"+src))
	if len(r.Diags) != 0 {
		t.Fatal(r.Diags)
	}
	return r.Pipeline
}

const jobs = "jobs:\n  a:\n    steps:\n      - run: x\n"

func TestTriggerMatching(t *testing.T) {
	sha := strings.Repeat("a", 40)
	cases := []struct {
		name string
		on   string
		ev   Event
		want bool
	}{
		{"no filters match branch", "on:\n  push: {}\n", Event{Kind: "push", Ref: "main", After: sha}, true},
		{"no filters match tag", "on:\n  push:\n", Event{Kind: "push", Ref: "refs/tags/v1", After: sha}, true},
		{"branches only: tag does not match", "on:\n  push:\n    branches: [main]\n", Event{Kind: "push", Ref: "refs/tags/main", After: sha}, false},
		{"tags only: branch does not match", "on:\n  push:\n    tags: ['v*']\n", Event{Kind: "push", Ref: "v1", After: sha}, false},
		{"tags only: tag matches", "on:\n  push:\n    tags: ['v*']\n", Event{Kind: "push", Ref: "refs/tags/v1", After: sha}, true},
		{"both fire on either", "on:\n  push:\n    branches: [main]\n    tags: ['v*']\n", Event{Kind: "push", Ref: "refs/tags/v2", After: sha}, true},
		{"glob", "on:\n  push:\n    branches: ['release/*']\n", Event{Kind: "push", Ref: "release/1.2", After: sha}, true},
		{"glob not nested", "on:\n  push:\n    branches: ['release/*']\n", Event{Kind: "push", Ref: "release/1/2", After: sha}, false},
		{"negation", "on:\n  push:\n    branches: ['**', '!wip/**']\n", Event{Kind: "push", Ref: "wip/x", After: sha}, false},
		{"only negation", "on:\n  push:\n    branches: ['!wip/**']\n", Event{Kind: "push", Ref: "main", After: sha}, true},
		{"deletion", "on:\n  push: {}\n", Event{Kind: "push", Ref: "main", After: strings.Repeat("0", 40)}, false},
		{"paths ignore all", "on:\n  push:\n    paths_ignore: ['docs/**']\n", Event{Kind: "push", Ref: "main", After: sha, PathsKnown: true, ChangedPaths: []string{"docs/a.md"}}, false},
		{"paths ignore one survives", "on:\n  push:\n    paths_ignore: ['docs/**']\n", Event{Kind: "push", Ref: "main", After: sha, PathsKnown: true, ChangedPaths: []string{"docs/a.md", "x.go"}}, true},
		{"paths positive", "on:\n  push:\n    paths: ['src/**', '!src/gen/**']\n", Event{Kind: "push", Ref: "main", After: sha, PathsKnown: true, ChangedPaths: []string{"src/gen/a.go"}}, false},
		{"paths unknown assumed", "on:\n  push:\n    paths: ['src/**']\n", Event{Kind: "push", Ref: "main", After: sha}, true},
		{"tag ignores paths", "on:\n  push:\n    paths: ['src/**']\n", Event{Kind: "push", Ref: "refs/tags/v1", After: sha, PathsKnown: true, ChangedPaths: []string{"x"}}, true},
		{"pr default types", "on:\n  pull_request:\n    branches: [main]\n", Event{Kind: "pull_request", PR: &PREvent{Base: "main", Action: "synchronized"}}, true},
		{"pr ready needs listing", "on:\n  pull_request: {}\n", Event{Kind: "pull_request", PR: &PREvent{Base: "main", Action: "ready"}}, false},
		{"pr ready listed", "on:\n  pull_request:\n    types: [ready]\n", Event{Kind: "pull_request", PR: &PREvent{Base: "main", Action: "ready"}}, true},
		{"pr base mismatch", "on:\n  pull_request:\n    branches: [main]\n", Event{Kind: "pull_request", PR: &PREvent{Base: "dev", Action: "opened"}}, false},
		{"manual when on absent", "", Event{Kind: "manual"}, true},
		{"manual not declared", "on:\n  push: {}\n", Event{Kind: "manual"}, false},
		{"manual declared", "on:\n  manual: {}\n", Event{Kind: "manual"}, true},
		{"schedule", "on:\n  schedule:\n    - cron: '0 4 * * 1'\n", Event{Kind: "schedule", ScheduleIndex: 0}, true},
		{"schedule bad index", "on:\n  schedule:\n    - cron: '0 4 * * 1'\n", Event{Kind: "schedule", ScheduleIndex: 3}, false},
		{"webhook", "on:\n  webhook: {}\n", Event{Kind: "webhook"}, true},
		{"agent default", "on:\n  agent: {}\n", Event{Kind: "agent"}, true},
		{"agent disabled", "on:\n  agent:\n    allowed: false\n", Event{Kind: "agent"}, false},
	}
	for _, c := range cases {
		p := mk(t, c.on+jobs)
		if got, why := Match(p, c.ev); got != c.want {
			t.Errorf("%s: got %v (%s), want %v", c.name, got, why, c.want)
		}
	}
}

func names(p *Plan) []string {
	var o []string
	for _, j := range p.Jobs {
		o = append(o, j.ID+"="+j.State)
	}
	return o
}

func TestPlanSpecExample(t *testing.T) {
	p := load(t, "ci.yaml")
	pl, _, err := Build(p, "pipeline", Event{Kind: "push", Ref: "main"}, DefaultConfig(), nil)
	if err != nil || !pl.Matched {
		t.Fatal(err, pl)
	}
	want := "lint=queued test[go=1.22]=blocked test[go=1.23]=blocked build=blocked"
	if got := strings.Join(names(pl), " "); got != want {
		t.Fatalf("%s", got)
	}
	if pl.Jobs[1].Name != "test (go 1.22)" || pl.Jobs[1].Check != "ci / test (go 1.22)" || pl.Jobs[1].Image != "golang:1.22-alpine" {
		t.Fatalf("%+v", pl.Jobs[1])
	}
	if len(pl.Jobs[3].Needs) != 2 {
		t.Fatalf("fan-in: %v", pl.Jobs[3].Needs)
	}
	// tag v1.0: build when matches via starts_with; a feature branch skips build and nothing else
	pl, _, _ = Build(p, "pipeline", Event{Kind: "push", Ref: "refs/tags/v1.0"}, DefaultConfig(), nil)
	if pl.Matched {
		t.Fatal("push trigger lists branches only, so a tag does not match")
	}
	pl, _, _ = Build(p, "pipeline", Event{Kind: "push", Ref: "release/1"}, DefaultConfig(), nil)
	if pl.Jobs[3].State != StateSkipped || !strings.Contains(pl.Jobs[3].Reason, "when is false") {
		t.Fatalf("%+v", pl.Jobs[3])
	}
	pl, _, _ = Build(p, "pipeline", Event{Kind: "pull_request", Ref: "feature", PR: &PREvent{Base: "main", Action: "opened"}}, DefaultConfig(), nil)
	if !pl.Matched || pl.Jobs[3].State != StateSkipped {
		t.Fatalf("%v", names(pl))
	}
	// manual with race=true
	pl, ierr, _ := Build(p, "pipeline", Event{Kind: "manual", Ref: "main", Inputs: map[string]string{"race": "true"}}, DefaultConfig(), nil)
	if ierr != nil || !pl.Matched || pl.Inputs["race"] != true {
		t.Fatal(ierr, pl)
	}
	if _, ierr, _ := Build(p, "pipeline", Event{Kind: "manual", Inputs: map[string]string{"nope": "1"}}, DefaultConfig(), nil); len(ierr) != 1 || ierr[0].Code != "input.unknown" {
		t.Fatal(ierr)
	}
}

func TestSkipPropagationAndAlways(t *testing.T) {
	p := mk(t, `jobs:
  a:
    when: 'false'
    steps: [{run: x}]
  b:
    needs: [a]
    steps: [{run: x}]
  c:
    needs: [b]
    steps: [{run: x}]
  d:
    needs: [a]
    when: always()
    steps: [{run: x}]
`)
	pl, _, _ := Build(p, "p", Event{Kind: "manual"}, DefaultConfig(), nil)
	if got := strings.Join(names(pl), " "); got != "a=skipped b=skipped c=skipped d=blocked" {
		t.Fatal(got)
	}
	if !pl.Jobs[3].Conditional {
		t.Fatal("always() is conditional")
	}
}

func TestDeferredAndConcurrency(t *testing.T) {
	p := mk(t, `on:
  push: {}
concurrency:
  group: ci-${ git.branch }
  cancel_previous: true
jobs:
  a:
    image: reg/${ vars.IMG }
    env:
      T: ${ secrets.TOKEN }
    steps:
      - run: echo ${ git.sha }
`)
	pl, _, _ := Build(p, "p", Event{Kind: "push", Ref: "main"}, DefaultConfig(), nil)
	if pl.Group != "ci-main" || !pl.GroupCancel {
		t.Fatalf("%q", pl.Group)
	}
	j := pl.Jobs[0]
	if len(j.Deferred) != 2 || j.Image != "reg/${ vars.IMG }" {
		t.Fatalf("%+v", j)
	}
	p2 := mk(t, "on:\n  push: {}\nconcurrency:\n  group: ${ git.tag }\n"+jobs)
	pl, _, _ = Build(p2, "p", Event{Kind: "push", Ref: "main"}, DefaultConfig(), nil)
	if pl.Group != "" {
		t.Fatalf("empty group means none: %q", pl.Group)
	}
}

func TestDefaultsAndTimeouts(t *testing.T) {
	p := mk(t, "defaults:\n  image: d:1\n  timeout: 20m\njobs:\n  a:\n    timeout: 5m\n    steps: [{run: x}]\n  b:\n    steps: [{run: x}]\n")
	pl, _, _ := Build(p, "p", Event{Kind: "manual"}, DefaultConfig(), nil)
	if pl.Jobs[0].Timeout != "5m0s" || pl.Jobs[1].Timeout != "20m0s" || pl.Jobs[1].Image != "d:1" {
		t.Fatalf("%+v", pl.Jobs)
	}
	p = mk(t, jobs)
	pl, _, _ = Build(p, "p", Event{Kind: "manual"}, DefaultConfig(), nil)
	if pl.Jobs[0].Image != "alpine:3.20" || pl.Jobs[0].Timeout != "1h0m0s" {
		t.Fatalf("%+v", pl.Jobs[0])
	}
}

func TestInputCoercion(t *testing.T) {
	p := mk(t, `on:
  manual:
    inputs:
      n: {type: number, default: 2}
      c: {type: choice, options: [a, b], required: true}
      s: {type: string}
`+jobs)
	v, errs := CoerceInputs(p, map[string]string{"c": "a", "n": "3.5"})
	if len(errs) != 0 || v["n"] != 3.5 || v["c"] != "a" {
		t.Fatal(v, errs)
	}
	_, errs = CoerceInputs(p, map[string]string{})
	if len(errs) != 1 || errs[0].Code != "input.required" {
		t.Fatal(errs)
	}
	_, errs = CoerceInputs(p, map[string]string{"c": "z", "n": "x"})
	if len(errs) != 2 {
		t.Fatal(errs)
	}
}

func TestSecretNames(t *testing.T) {
	got := SecretNames("a ${ secrets.TOKEN } b ${ format('{0}', secrets['KEY']) } ${ vars.X } ${ secrets.TOKEN }")
	if len(got) != 2 || got[0] != "TOKEN" || got[1] != "KEY" {
		t.Fatalf("%v", got)
	}
	if SecretNames("no templates") != nil {
		t.Fatal("none expected")
	}
}
