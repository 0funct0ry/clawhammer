package plan

import (
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/pipeline/expr"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// Job instance states at plan time.
const (
	StateQueued  = "queued"
	StateBlocked = "blocked"
	StateSkipped = "skipped"
)

// Config carries server settings the model deliberately does not bake in.
type Config struct {
	DefaultImage string
	JobTimeout   time.Duration
	RepoOwner    string
	RepoName     string
	RepoURL      string
}

// DefaultConfig matches the server defaults.
func DefaultConfig() Config {
	return Config{DefaultImage: "alpine:3.20", JobTimeout: time.Hour}
}

// JobPlan is one Job instance (one matrix combination of one Job).
type JobPlan struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Name  string `json:"name"`
	Check string `json:"check"`
	// Matrix holds the instance's matrix values in axis order.
	Matrix model.OrderedMap[any] `json:"matrix,omitempty"`
	Image  string                `json:"image"`
	Needs  []string              `json:"needs,omitempty"`
	State  string                `json:"state"`
	Reason string                `json:"reason,omitempty"`
	When   string                `json:"when,omitempty"`
	// Conditional is set when `when` can only be decided at run time.
	Conditional bool     `json:"conditional,omitempty"`
	Deferred    []string `json:"deferred,omitempty"`
	Timeout     string   `json:"timeout"`
	EnvKeys     []string `json:"env_keys,omitempty"`
	Steps       int      `json:"steps"`
	Services    []string `json:"services,omitempty"`
}

// Plan is the planned Job tree for one Pipeline and event.
type Plan struct {
	Pipeline    string         `json:"pipeline"`
	Stem        string         `json:"stem"`
	Event       string         `json:"event"`
	Matched     bool           `json:"matched"`
	Reason      string         `json:"reason,omitempty"`
	Group       string         `json:"concurrency_group,omitempty"`
	GroupCancel bool           `json:"cancel_previous,omitempty"`
	GroupDefer  bool           `json:"concurrency_deferred,omitempty"`
	Jobs        []JobPlan      `json:"jobs"`
	Inputs      map[string]any `json:"inputs,omitempty"`
}

// Build plans a validated Pipeline for an event. files may be nil (hash_files yields a placeholder).
func Build(p *model.Pipeline, stem string, ev Event, cfg Config, files expr.Files) (*Plan, []InputError, error) {
	ev.Ref = NormalizeRef(ev.Ref)
	name := stem
	pl := &Plan{Stem: stem, Event: ev.Kind, Jobs: []JobPlan{}}
	inputs, ierrs := CoerceInputs(p, ev.Inputs)
	if ev.Kind == KindManual && len(ierrs) > 0 {
		return nil, ierrs, nil
	}
	pl.Inputs = inputs
	runCtx := context(ev, cfg, inputs, nil)
	env := &expr.Env{Ctx: runCtx, Open: map[string]bool{"vars": true, "secrets": true, "env": true}, Files: files}
	if p.Name != "" {
		if s, deferred := render(string(p.Name), env); !deferred {
			name = s
		}
	}
	pl.Pipeline = name
	ok, reason := Match(p, ev)
	pl.Matched, pl.Reason = ok, reason
	if !ok {
		return pl, nil, nil
	}
	if p.Concurrency != nil {
		pl.GroupCancel = p.Concurrency.CancelPrevious
		g, deferred := render(string(p.Concurrency.Group), env)
		pl.Group, pl.GroupDefer = g, deferred
		if deferred {
			pl.Group = string(p.Concurrency.Group)
		}
	}
	// instances per job key, in declaration order
	byKey := map[string][]int{}
	var order []string
	for _, jb := range p.Jobs {
		order = append(order, jb.Key)
		j := jb.Value
		ex, err := Expand(j.Matrix)
		if err != nil {
			return nil, nil, fmt.Errorf("job %s: %w", jb.Key, err)
		}
		for _, combo := range ex.Combos {
			jp := buildJob(p, jb.Key, j, combo, runCtx, env, cfg, name, files)
			byKey[jb.Key] = append(byKey[jb.Key], len(pl.Jobs))
			pl.Jobs = append(pl.Jobs, jp)
		}
	}
	if len(pl.Jobs) > 256 {
		return nil, nil, fmt.Errorf("the Pipeline expands to %d Job instances (maximum 256)", len(pl.Jobs))
	}
	propagate(p, pl, byKey)
	return pl, nil, nil
}

func context(ev Event, cfg Config, inputs map[string]any, matrix map[string]any) map[string]any {
	ref := NormalizeRef(ev.Ref)
	sha := ev.After
	if sha == "" {
		sha = strings.Repeat("0", 40)
	}
	short := sha
	if len(short) > 7 {
		short = short[:7]
	}
	actor := ev.Actor
	if actor == "" {
		actor = "dryrun"
	}
	kind := ev.ActorKind
	if kind == "" {
		kind = "user"
	}
	pr := map[string]any{"number": float64(0), "base": "", "head": "", "draft": false, "labels": []any{}}
	if ev.PR != nil {
		labels := []any{}
		for _, l := range ev.PR.Labels {
			labels = append(labels, l)
		}
		pr = map[string]any{"number": float64(ev.PR.Number), "base": ev.PR.Base, "head": ev.PR.Head, "draft": ev.PR.Draft, "labels": labels}
	}
	if inputs == nil {
		inputs = map[string]any{}
	}
	ctx := map[string]any{
		"git":    map[string]any{"ref": ref, "branch": BranchName(ref), "tag": TagName(ref), "sha": sha, "short_sha": short, "event": ev.Kind, "actor": actor, "actor_kind": kind},
		"pr":     pr,
		"run":    map[string]any{"number": float64(0), "id": "dryrun", "trigger": ev.Kind},
		"repo":   map[string]any{"owner": cfg.RepoOwner, "name": cfg.RepoName, "url": cfg.RepoURL},
		"inputs": inputs,
	}
	if matrix != nil {
		ctx["matrix"] = matrix
	}
	return ctx
}

// render evaluates a template; deferred is true when it needs secrets or vars (kept as a template).
func render(s string, env *expr.Env) (string, bool) {
	if s == "" {
		return "", false
	}
	t, err := expr.ParseTemplate(s)
	if err != nil {
		return s, true
	}
	for _, p := range t.Parts {
		if p.Expr != nil {
			r := expr.Refs(p.Expr)
			if r["secrets"] || r["vars"] || r["status"] || r["jobs"] {
				return s, true
			}
		}
	}
	out, e := t.Render(env)
	if e != nil {
		return s, true
	}
	return out, false
}

func comboLabel(c Combo) string {
	var v []string
	for _, e := range c {
		s, _ := expr.Stringify(fmt.Sprint(e.Value))
		v = append(v, s)
	}
	return strings.Join(v, ", ")
}

func buildJob(p *model.Pipeline, key string, j model.Job, combo Combo, runCtx map[string]any, runEnv *expr.Env, cfg Config, pipeName string, files expr.Files) JobPlan {
	jp := JobPlan{Key: key, ID: key, Matrix: model.OrderedMap[any](combo), Steps: len(j.Steps)}
	mctx := map[string]any{}
	for _, e := range combo {
		v := e.Value
		if i, ok := v.(int64); ok {
			v = float64(i)
		}
		mctx[e.Key] = v
	}
	ctx := map[string]any{}
	for k, v := range runCtx {
		ctx[k] = v
	}
	ctx["matrix"] = mctx
	env := &expr.Env{Ctx: ctx, Open: runEnv.Open, Files: files}
	if len(combo) > 0 {
		var kv []string
		for _, e := range combo {
			kv = append(kv, fmt.Sprintf("%s=%v", e.Key, e.Value))
		}
		jp.ID = key + "[" + strings.Join(kv, ",") + "]"
	}
	defer1 := func(field string) {
		for _, d := range jp.Deferred {
			if d == field {
				return
			}
		}
		jp.Deferred = append(jp.Deferred, field)
	}
	// name
	jp.Name = key
	if j.Name != "" {
		s, d := render(string(j.Name), env)
		jp.Name = s
		if d {
			defer1("name")
		}
	} else if len(combo) > 0 {
		jp.Name = key + " (" + comboLabel(combo) + ")"
	}
	jp.Check = pipeName + " / " + jp.Name
	// image
	img := string(j.Image)
	if img == "" && p.Defaults != nil {
		img = string(p.Defaults.Image)
	}
	if img == "" {
		img = cfg.DefaultImage
	}
	s, d := render(img, env)
	jp.Image = s
	if d {
		defer1("image")
	}
	// timeout
	to := cfg.JobTimeout
	if p.Defaults != nil && !p.Defaults.Timeout.IsZero() {
		to = p.Defaults.Timeout.D
	}
	if !j.Timeout.IsZero() {
		to = j.Timeout.D
	}
	jp.Timeout = to.String()
	// env keys and deferral of env/run/cache fields that use secrets or vars
	seen := map[string]bool{}
	for _, e := range p.Env {
		seen[e.Key] = true
		jp.EnvKeys = append(jp.EnvKeys, e.Key)
	}
	for _, e := range j.Env {
		if !seen[e.Key] {
			jp.EnvKeys = append(jp.EnvKeys, e.Key)
		}
	}
	for _, e := range append(append(model.OrderedMap[model.Expr]{}, p.Env...), j.Env...) {
		if _, d := render(string(e.Value), env); d {
			defer1("env")
		}
	}
	for _, sv := range j.Services {
		jp.Services = append(jp.Services, sv.Key)
	}
	for _, c := range j.Cache {
		if _, d := render(string(c.Key), env); d {
			defer1("cache.key")
		}
	}
	for _, st := range j.Steps {
		if _, d := render(string(st.Run), env); d {
			defer1("run")
			break
		}
	}
	for _, a := range j.Artifacts {
		if _, d := render(string(a.Name), env); d {
			defer1("artifacts.name")
		}
	}
	// when
	jp.When = string(j.When)
	jp.State = StateQueued
	if j.When != "" {
		n, err := expr.Parse(string(j.When))
		if err == nil {
			r := expr.Refs(n)
			if r["status"] || r["jobs"] || r["vars"] || r["secrets"] {
				jp.Conditional = true
			} else if v, e := expr.Eval(n, env); e == nil && !expr.Truthy(v) {
				jp.State, jp.Reason = StateSkipped, "when is false: "+string(j.When)
			} else if e != nil {
				jp.Conditional = true
			}
		}
	}
	return jp
}

func hasAlways(when string) bool {
	n, err := expr.Parse(when)
	if err != nil {
		return false
	}
	found := false
	var w func(expr.Node)
	w = func(n expr.Node) {
		switch x := n.(type) {
		case *expr.Call:
			if x.Fn == "always" {
				found = true
			}
			for _, a := range x.Args {
				w(a)
			}
		case *expr.Binary:
			w(x.L)
			w(x.R)
		case *expr.Unary:
			w(x.X)
		}
	}
	w(n)
	return found
}

// propagate wires `needs` fan-in and applies the skip rule: a Job is skipped
// when every instance of a Job it needs is skipped, unless its `when` uses always().
func propagate(p *model.Pipeline, pl *Plan, byKey map[string][]int) {
	jobs := map[string]model.Job{}
	for _, e := range p.Jobs {
		jobs[e.Key] = e.Value
	}
	done := map[string]bool{}
	var visit func(k string)
	visit = func(k string) {
		if done[k] {
			return
		}
		done[k] = true
		for _, n := range jobs[k].Needs {
			if _, ok := byKey[n]; ok {
				visit(n)
			}
		}
		for _, idx := range byKey[k] {
			jp := &pl.Jobs[idx]
			for _, n := range jobs[k].Needs {
				for _, ni := range byKey[n] {
					jp.Needs = append(jp.Needs, pl.Jobs[ni].ID)
				}
			}
			if len(jp.Needs) > 0 && jp.State == StateQueued {
				jp.State = StateBlocked
			}
			if jp.State == StateSkipped {
				continue
			}
			if hasAlways(jp.When) {
				continue
			}
			for _, n := range jobs[k].Needs {
				all := len(byKey[n]) > 0
				for _, ni := range byKey[n] {
					all = all && pl.Jobs[ni].State == StateSkipped
				}
				if all {
					jp.State, jp.Reason = StateSkipped, fmt.Sprintf("needs %q, which is skipped", n)
					break
				}
			}
		}
	}
	for _, e := range p.Jobs {
		visit(e.Key)
	}
}
