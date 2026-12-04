package validate

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/glob"
	"github.com/0funct0ry/clawhammer/internal/pipeline/cron"
	"github.com/0funct0ry/clawhammer/internal/pipeline/expr"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
)

const maxInstances = 256

var (
	secretNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	runnerRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]*$`)
)

func globs(r *Result, ptr string, list []string, code, what string) {
	for i, g := range list {
		pat := strings.TrimPrefix(g, "!")
		if pat == "" {
			add(r, parse.SevError, code, fmt.Sprintf("%s/%d", ptr, i), false, "Empty glob pattern.", "")
		} else if err := glob.Valid(pat); err != nil {
			add(r, parse.SevError, code, fmt.Sprintf("%s/%d", ptr, i), false, fmt.Sprintf("Invalid %s %q: %v.", what, g, err), "")
		}
	}
}

func triggers(r *Result) {
	t := r.Pipeline.On
	if t == nil {
		add(r, parse.SevInfo, "pipeline.no_triggers", "/on", false, "No triggers: this Pipeline runs only when started manually.", "")
		return
	}
	if p := t.Push; p != nil {
		for _, l := range []struct {
			k string
			v []string
		}{{"branches", p.Branches}, {"tags", p.Tags}, {"paths", p.Paths}, {"paths_ignore", p.PathsIgnore}} {
			globs(r, "/on/push/"+l.k, l.v, "trigger.glob.invalid", "glob")
		}
	}
	if p := t.PullRequest; p != nil {
		globs(r, "/on/pull_request/branches", p.Branches, "trigger.glob.invalid", "glob")
		globs(r, "/on/pull_request/paths", p.Paths, "trigger.glob.invalid", "glob")
	}
	for i, s := range t.Schedule {
		sp := fmt.Sprintf("/on/schedule/%d", i)
		loc, err := cron.Location(s.Timezone)
		if err != nil {
			add(r, parse.SevError, "trigger.timezone.unknown", sp+"/timezone", false, fmt.Sprintf("Unknown time zone %q.", s.Timezone), "Use an IANA name such as Europe/London or UTC.")
			loc = time.UTC
		}
		sc, err := cron.Parse(s.Cron)
		if err != nil {
			add(r, parse.SevError, "trigger.cron.invalid", sp+"/cron", false, "Invalid cron expression: "+err.Error()+".", "")
		} else if g := sc.MinGap(loc); g < cron.MinInterval {
			add(r, parse.SevError, "trigger.cron.too_frequent", sp+"/cron", false, fmt.Sprintf("Schedule runs every %s; the minimum interval is 5 minutes.", g), "")
		}
	}
	if m := t.Manual; m != nil {
		for _, in := range m.Inputs {
			ip := "/on/manual/inputs/" + esc(in.Key)
			v := in.Value
			if !model.AxisNameRe.MatchString(in.Key) {
				add(r, parse.SevError, "trigger.input.invalid", ip, true, fmt.Sprintf("Input name %q is not valid.", in.Key), "Use lowercase letters, digits and `_`, starting with a letter.")
			}
			if v.Type == "choice" && len(v.Options) == 0 {
				add(r, parse.SevError, "trigger.input.invalid", ip+"/options", false, "A choice input needs a non-empty `options` list.", "")
			}
			if v.Type != "choice" && v.Type != "" && len(v.Options) > 0 {
				add(r, parse.SevError, "trigger.input.invalid", ip+"/options", false, "`options` is only allowed for choice inputs.", "")
			}
			if v.Default != nil {
				ok := true
				switch v.Type {
				case "string":
					_, ok = v.Default.(string)
				case "bool":
					_, ok = v.Default.(bool)
				case "number":
					switch v.Default.(type) {
					case int64, float64:
					default:
						ok = false
					}
				case "choice":
					s, isStr := v.Default.(string)
					ok = isStr
					if ok && len(v.Options) > 0 {
						ok = false
						for _, o := range v.Options {
							ok = ok || o == s
						}
					}
				}
				if !ok {
					add(r, parse.SevError, "trigger.input.invalid", ip+"/default", false, fmt.Sprintf("The default does not match the input type %q.", v.Type), "")
				}
			}
		}
	}
	if w := t.Webhook; w != nil && w.Secret != "" && !secretNameRe.MatchString(w.Secret) {
		add(r, parse.SevError, "trigger.webhook.secret_name", "/on/webhook/secret", false, fmt.Sprintf("%q is not a valid Secret name.", w.Secret), "Use letters, digits and `_`.")
	}
}

func jobsExtra(r *Result) {
	p := r.Pipeline
	total := 0
	literalArtifacts := map[string]string{}
	for _, jb := range p.Jobs {
		jp := "/jobs/" + esc(jb.Key)
		j := jb.Value
		for i, l := range j.Runner {
			if !runnerRe.MatchString(l) {
				add(r, parse.SevError, "job.runner.invalid", fmt.Sprintf("%s/runner/%d", jp, i), false, fmt.Sprintf("Runner label %q is not valid.", l), "")
			}
		}
		n := 1
		if m := j.Matrix; m != nil {
			n = matrixChecks(r, jp, m)
		}
		total += n
		if j.When != "" && !expr.HasInterpolation(string(j.When)) {
			if node, err := expr.Parse(string(j.When)); err == nil && len(expr.Refs(node)) == 0 {
				if v, e := expr.Eval(node, &expr.Env{}); e == nil && !expr.Truthy(v) {
					add(r, parse.SevWarning, "job.unreachable_when", jp+"/when", false, "This condition is always false; the Job never runs.", "")
				}
			}
		}
		for i, s := range j.Steps {
			if strings.TrimSpace(string(s.Run)) == "" {
				add(r, parse.SevWarning, "step.empty_run", fmt.Sprintf("%s/steps/%d/run", jp, i), false, "This Step's `run` is empty.", "")
			}
		}
		for i, c := range j.Cache {
			cp := fmt.Sprintf("%s/cache/%d", jp, i)
			if c.Key == "" {
				add(r, parse.SevError, "cache.key.required", cp+"/key", false, "A cache needs a non-empty `key`.", "")
			}
			if len(c.Paths) == 0 {
				add(r, parse.SevError, "cache.paths.empty", cp+"/paths", false, "A cache needs at least one path.", "")
			}
			globs(r, cp+"/paths", c.Paths, "glob.invalid", "glob")
		}
		seen := map[string]bool{}
		for i, a := range j.Artifacts {
			ap := fmt.Sprintf("%s/artifacts/%d", jp, i)
			globs(r, ap+"/paths", a.Paths, "glob.invalid", "glob")
			name := string(a.Name)
			if seen[name] {
				add(r, parse.SevError, "artifact.name.duplicate", ap+"/name", false, fmt.Sprintf("Artifact name %q is used twice in Job %q.", name, jb.Key), "")
			}
			seen[name] = true
			if !expr.HasInterpolation(name) {
				if other, ok := literalArtifacts[name]; ok && other != jb.Key {
					add(r, parse.SevError, "artifact.name.duplicate", ap+"/name", false, fmt.Sprintf("Artifact name %q is also used by Job %q.", name, other), "Give each artifact a unique name.")
				}
				literalArtifacts[name] = jb.Key
			}
		}
	}
	if total > maxInstances {
		add(r, parse.SevError, "plan.too_many_jobs", "/jobs", false, fmt.Sprintf("The Pipeline expands to %d Job instances (maximum %d).", total, maxInstances), "")
	}
}

func matrixChecks(r *Result, jp string, m *model.Matrix) int {
	mp := jp + "/matrix"
	bad := false
	axisVals := map[string][]any{}
	for _, a := range m.Axes {
		ap := mp + "/" + esc(a.Key)
		axisVals[a.Key] = a.Value
		if !model.AxisNameRe.MatchString(a.Key) || a.Key == "include" || a.Key == "exclude" {
			add(r, parse.SevError, "matrix.reserved_axis", ap, true, fmt.Sprintf("Matrix axis name %q is not valid.", a.Key), "Use lowercase letters, digits and `_`, starting with a letter.")
			bad = true
		}
		if len(a.Value) == 0 {
			add(r, parse.SevError, "matrix.empty_axis", ap, false, fmt.Sprintf("Matrix axis %q has no values.", a.Key), "")
			bad = true
		}
		for i := range a.Value {
			for k := 0; k < i; k++ {
				if fmt.Sprintf("%T:%v", a.Value[i], a.Value[i]) == fmt.Sprintf("%T:%v", a.Value[k], a.Value[k]) {
					add(r, parse.SevError, "matrix.duplicate_value", fmt.Sprintf("%s/%d", ap, i), false, fmt.Sprintf("Duplicate value %v in axis %q.", a.Value[i], a.Key), "")
					break
				}
			}
		}
	}
	for i, ex := range m.Exclude {
		if len(ex) == 0 {
			add(r, parse.SevError, "matrix.include.invalid", fmt.Sprintf("%s/exclude/%d", mp, i), false, "An exclude entry must name at least one axis.", "")
			bad = true
		}
		for _, e := range ex {
			if _, ok := axisVals[e.Key]; !ok {
				add(r, parse.SevError, "matrix.include.invalid", fmt.Sprintf("%s/exclude/%d/%s", mp, i, esc(e.Key)), true, fmt.Sprintf("%q is not a matrix axis.", e.Key), "")
				bad = true
			}
		}
	}
	for i, in := range m.Include {
		if len(in) == 0 {
			add(r, parse.SevError, "matrix.include.invalid", fmt.Sprintf("%s/include/%d", mp, i), false, "An include entry must have at least one key.", "")
			bad = true
		}
	}
	if bad {
		return 1
	}
	ex, err := plan.Expand(m)
	if err != nil {
		if me, ok := err.(*plan.MatrixError); ok {
			add(r, parse.SevError, me.Code, mp, false, me.Msg, "")
		}
		return 1
	}
	for _, i := range ex.UnmatchedExcludes {
		add(r, parse.SevWarning, "matrix.exclude_no_match", fmt.Sprintf("%s/exclude/%d", mp, i), false, "This exclude entry matches no combination.", "")
	}
	return len(ex.Combos)
}

func releaseChecks(r *Result) {
	rl := r.Pipeline.Release
	if rl == nil {
		return
	}
	artNames, dynamic := map[string]bool{}, false
	for _, jb := range r.Pipeline.Jobs {
		for _, a := range jb.Value.Artifacts {
			if expr.HasInterpolation(string(a.Name)) {
				dynamic = true
			}
			artNames[string(a.Name)] = true
		}
	}
	for i, a := range rl.Assets {
		s := string(a)
		p := fmt.Sprintf("/release/assets/%d", i)
		if strings.TrimSpace(s) == "" {
			add(r, parse.SevError, "release.assets.invalid", p, false, "Empty asset glob.", "")
			continue
		}
		art, file, ok := glob.SplitAsset(s)
		if !ok {
			add(r, parse.SevError, "release.assets.invalid", p, false, fmt.Sprintf("Asset glob %q must look like <artifact>/<path>, for example packages/*.tar.gz.", s), "The first segment matches Artifact names of the Run, the rest matches file paths inside it.")
			continue
		}
		if !expr.HasInterpolation(s) {
			if err := glob.Valid(s); err != nil {
				add(r, parse.SevError, "release.assets.invalid", p, false, fmt.Sprintf("Invalid asset glob %q: %v.", s, err), "")
				continue
			}
		}
		if !dynamic && !expr.HasInterpolation(art) && !strings.ContainsAny(art, `*?[]{}\!`) && !artNames[art] {
			add(r, parse.SevWarning, "release.assets.unknown_artifact", p, true, fmt.Sprintf("Asset glob %q names Artifact %q, which no Job uploads.", s, art), "Declare it under a Job's `artifacts`.")
		}
		_ = file
	}
	t := r.Pipeline.On
	hasTag := t != nil && t.Push != nil && (len(t.Push.Tags) > 0 || len(t.Push.Branches) == 0)
	if !hasTag {
		add(r, parse.SevWarning, "release.no_tag_trigger", "/release", true, "`release` is set but no trigger fires on tags.", "Add `on.push.tags`, for example [\"v*\"].")
	}
}
