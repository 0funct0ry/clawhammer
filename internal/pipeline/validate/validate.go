// Package validate is the pure Pipeline validator: parse, bind and semantic
// checks over a set of files. It backs `clawhammer pipeline validate`, the HTTP
// endpoint, the push hook and (later) the MCP tool.
package validate

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
)

// MaxDiags is the per-file cap on diagnostics.
const (
	MaxDiags    = 100
	MaxFiles    = 64
	maxJobs     = 256
	maxSteps    = 256
	maxNeeds    = 64
	stemPattern = `^[a-z0-9][a-z0-9._-]{0,63}$`
)

var stemRe = regexp.MustCompile(stemPattern)

// File is one input file.
type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	// Oversize marks a file that was not read because it exceeds the size limit.
	Oversize bool `json:"-"`
}

// Result is the validation outcome of one file.
type Result struct {
	Path     string          `json:"path"`
	OK       bool            `json:"ok"`
	Errors   []parse.Diag    `json:"errors"`
	Warnings []parse.Diag    `json:"warnings"`
	Stem     string          `json:"-"`
	Pipeline *model.Pipeline `json:"-"`
	Map      parse.SourceMap `json:"-"`
	Format   string          `json:"-"`
}

// Files validates a set of files that belong to one tree.
func Files(files []File) []*Result {
	out := make([]*Result, len(files))
	for i, f := range files {
		out[i] = one(f)
	}
	setRules(out)
	scheduleLimit(out)
	for _, r := range out {
		finish(r)
	}
	return out
}

func one(f File) *Result {
	if f.Oversize {
		r := &Result{Path: f.Path, Stem: parse.Stem(f.Path), Map: parse.SourceMap{}, Format: parse.Format(f.Path)}
		r.Errors = append(r.Errors, parse.Diag{File: f.Path, Severity: parse.SevError, Code: "parse.too_large", Line: 1, Col: 1, Message: fmt.Sprintf("File is larger than %d KiB.", parse.MaxFileBytes>>10)})
		return r
	}
	pr := parse.Parse(f.Path, []byte(f.Content))
	r := &Result{Path: f.Path, Stem: parse.Stem(f.Path), Pipeline: pr.Pipeline, Map: pr.Map, Format: pr.Format}
	r.Errors = append(r.Errors, pr.Diags...)
	if pr.Pipeline != nil {
		semantic(r)
	}
	return r
}

func add(r *Result, sev, code, ptr string, key bool, msg, hint string) {
	sp, _ := r.Map.Lookup(ptr)
	line, col := sp.Line, sp.Col
	if key && sp.KeyLine > 0 {
		line, col = sp.KeyLine, sp.KeyCol
	}
	if line == 0 {
		line, col = 1, 1
	}
	d := parse.Diag{File: r.Path, Severity: sev, Code: code, Pointer: ptr, Line: line, Col: col, Message: msg, Hint: hint}
	if sev == parse.SevError {
		r.Errors = append(r.Errors, d)
	} else {
		r.Warnings = append(r.Warnings, d)
	}
}

func finish(r *Result) {
	parse.SortDiags(r.Errors)
	parse.SortDiags(r.Warnings)
	if len(r.Errors) > MaxDiags {
		r.Errors = r.Errors[:MaxDiags]
	}
	if len(r.Warnings) > MaxDiags {
		r.Warnings = r.Warnings[:MaxDiags]
	}
	if r.Errors == nil {
		r.Errors = []parse.Diag{}
	}
	if r.Warnings == nil {
		r.Warnings = []parse.Diag{}
	}
	r.OK = len(r.Errors) == 0
}

// setRules checks stems, duplicates and counts across the files of one tree.
func setRules(rs []*Result) {
	byStem := map[string][]*Result{}
	byName := map[string][]*Result{}
	for i, r := range rs {
		if !stemRe.MatchString(r.Stem) {
			addTop(r, "pipeline.stem_invalid", fmt.Sprintf("File name %q cannot be used as a Pipeline identity.", r.Stem), "Use lowercase letters, digits, `.`, `_` and `-`, starting with a letter or digit.")
		}
		byStem[r.Stem] = append(byStem[r.Stem], r)
		if r.Pipeline != nil {
			n := string(r.Pipeline.Name)
			if n == "" {
				n = r.Stem
			}
			byName[n] = append(byName[n], r)
		}
		if i >= MaxFiles {
			addTop(r, "pipeline.too_many", fmt.Sprintf("More than %d Pipeline files in this tree.", MaxFiles), "")
		}
	}
	for stem, g := range byStem {
		if len(g) > 1 {
			var paths []string
			for _, r := range g {
				paths = append(paths, r.Path)
			}
			sort.Strings(paths)
			for _, r := range g {
				addTop(r, "pipeline.duplicate", fmt.Sprintf("Pipeline %q is defined by more than one file.", stem), strings.Join(paths, ", "))
			}
		}
	}
	for name, g := range byName {
		stems := map[string]bool{}
		for _, r := range g {
			stems[r.Stem] = true
		}
		if len(stems) > 1 {
			for _, r := range g {
				add(r, parse.SevError, "pipeline.name_duplicate", "/name", false, fmt.Sprintf("Display name %q is used by more than one Pipeline.", name), "Names appear in check titles; make each unique.")
			}
		}
	}
}

// MaxScheduleEntries is how many `on.schedule` entries one Repository registers; the rest are ignored.
const MaxScheduleEntries = 50

// scheduleLimit warns about schedule entries beyond the per-Repository limit (they are not registered).
func scheduleLimit(rs []*Result) {
	n := 0
	for _, r := range rs {
		if r.Pipeline == nil || len(r.Errors) > 0 || r.Pipeline.On == nil {
			continue
		}
		for i := range r.Pipeline.On.Schedule {
			if n++; n > MaxScheduleEntries {
				add(r, parse.SevWarning, "trigger.schedule.limit", fmt.Sprintf("/on/schedule/%d", i), false,
					fmt.Sprintf("This Repository registers at most %d schedule entries; this one will not fire.", MaxScheduleEntries), "Remove unused entries or combine schedules.")
			}
		}
	}
}

func addTop(r *Result, code, msg, hint string) {
	r.Errors = append(r.Errors, parse.Diag{File: r.Path, Severity: parse.SevError, Code: code, Line: 1, Col: 1, Message: msg, Hint: hint})
}

func semantic(r *Result) {
	p := r.Pipeline
	triggers(r)
	releaseChecks(r)
	for _, e := range p.Env {
		envName(r, "/env/"+esc(e.Key), e.Key)
	}
	if len(p.Jobs) == 0 {
		if !hasDiag(r, "parse.required", "") {
			add(r, parse.SevError, "pipeline.no_jobs", "/jobs", false, "A Pipeline needs at least one Job.", "")
		}
		return
	}
	if len(p.Jobs) > maxJobs {
		add(r, parse.SevError, "parse.limit", "/jobs", false, fmt.Sprintf("More than %d Jobs.", maxJobs), "")
	}
	keys := p.Jobs.Keys()
	for _, jb := range p.Jobs {
		jp := "/jobs/" + esc(jb.Key)
		j := jb.Value
		if !model.JobKeyRe.MatchString(jb.Key) {
			add(r, parse.SevError, "job.key.invalid", jp, true, fmt.Sprintf("Job key %q is not valid.", jb.Key), "Use lowercase letters, digits, `_` and `-`, starting with a letter (max 64).")
		}
		if len(j.Steps) == 0 && !hasDiag(r, "parse.required", jp) {
			add(r, parse.SevError, "job.steps.empty", jp+"/steps", false, fmt.Sprintf("Job %q has no Steps.", jb.Key), "")
		}
		if len(j.Steps) > maxSteps {
			add(r, parse.SevError, "parse.limit", jp+"/steps", false, fmt.Sprintf("Job %q has more than %d Steps.", jb.Key, maxSteps), "")
		}
		if len(j.Needs) > maxNeeds {
			add(r, parse.SevError, "parse.limit", jp+"/needs", false, fmt.Sprintf("Job %q needs more than %d Jobs.", jb.Key, maxNeeds), "")
		}
		for i, n := range j.Needs {
			np := fmt.Sprintf("%s/needs/%d", jp, i)
			switch {
			case n == jb.Key:
				add(r, parse.SevError, "job.needs.self", np, false, fmt.Sprintf("Job %q cannot need itself.", n), "")
			case !contains(keys, n):
				hint := ""
				if s := parse.Suggest(n, keys); s != "" {
					hint = fmt.Sprintf("Did you mean %q?", s)
				}
				add(r, parse.SevError, "job.needs.unknown", np, false, fmt.Sprintf("Job %q needs %q, which is not defined.", jb.Key, n), hint)
			}
		}
		for _, e := range j.Env {
			envName(r, jp+"/env/"+esc(e.Key), e.Key)
		}
		for i, s := range j.Steps {
			for _, e := range s.Env {
				envName(r, fmt.Sprintf("%s/steps/%d/env/%s", jp, i, esc(e.Key)), e.Key)
			}
		}
		for _, sv := range j.Services {
			sp := jp + "/services/" + esc(sv.Key)
			if !model.JobKeyRe.MatchString(sv.Key) {
				add(r, parse.SevError, "service.name.invalid", sp, true, fmt.Sprintf("Service name %q is not valid.", sv.Key), "Use lowercase letters, digits, `_` and `-`.")
			}
			for _, e := range sv.Value.Env {
				envName(r, sp+"/env/"+esc(e.Key), e.Key)
			}
		}
		if j.Executor == "shell" && len(j.Services) > 0 {
			add(r, parse.SevError, "job.services.shell_executor", jp+"/services", false, "`services` need the container executor, but this Job uses `executor: shell`.", "Remove `services`, or drop `executor: shell` to run the Job in a container.")
		}
		if j.Retry < 0 || j.Retry > 3 {
			add(r, parse.SevError, "retry.range", jp+"/retry", false, "`retry` must be between 0 and 3.", "")
		}
		if rs := j.Resources; rs != nil {
			if rs.CPUs < 0 || rs.CPUs > 64 {
				add(r, parse.SevError, "resources.invalid", jp+"/resources/cpus", false, "`cpus` must be greater than 0 and at most 64.", "")
			}
			if !rs.Memory.IsZero() && rs.Memory.Bytes < 16<<20 {
				add(r, parse.SevError, "resources.invalid", jp+"/resources/memory", false, "`memory` must be at least 16MiB.", "")
			}
		}
		if c := j.Checkout; c != nil && c.Depth != nil && *c.Depth < 0 {
			add(r, parse.SevError, "checkout.depth.invalid", jp+"/checkout/depth", false, "`depth` must be 0 (full history) or greater.", "")
		}
	}
	cycles(r)
	jobsExtra(r)
	expressions(r)
}

func envName(r *Result, ptr, name string) {
	switch {
	case !model.EnvNameRe.MatchString(name):
		add(r, parse.SevError, "env.name.invalid", ptr, true, fmt.Sprintf("Environment variable name %q is not valid.", name), "Use letters, digits and `_`, not starting with a digit.")
	case strings.HasPrefix(name, "CLAWHAMMER_"):
		add(r, parse.SevError, "env.name_reserved", ptr, true, fmt.Sprintf("Environment variable %q uses the reserved CLAWHAMMER_ prefix.", name), "")
	}
}

func hasDiag(r *Result, code, ptr string) bool {
	for _, d := range r.Errors {
		if d.Code == code && (ptr == "" || strings.HasPrefix(d.Pointer, ptr)) {
			return true
		}
	}
	return false
}

func contains(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func esc(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

// cycles reports each loop once, at the `needs` entry of the earliest-declared
// Job on the loop that points to the next Job of the loop.
func cycles(r *Result) {
	jobs := map[string]model.Job{}
	order := map[string]int{}
	for i, e := range r.Pipeline.Jobs {
		jobs[e.Key] = e.Value
		order[e.Key] = i
	}
	state := map[string]int{}
	var stack []string
	reported := map[string]bool{}
	var visit func(k string)
	visit = func(k string) {
		state[k] = 1
		stack = append(stack, k)
		for _, n := range jobs[k].Needs {
			if _, ok := jobs[n]; !ok || n == k {
				continue
			}
			if state[n] == 1 {
				start := 0
				for j, s := range stack {
					if s == n {
						start = j
					}
				}
				loop := append(append([]string{}, stack[start:]...), n)
				nodes := loop[:len(loop)-1]
				first := 0
				for i, nd := range nodes {
					if order[nd] < order[nodes[first]] {
						first = i
					}
				}
				from, to := nodes[first], loop[first+1]
				idx := 0
				for i, nn := range jobs[from].Needs {
					if nn == to {
						idx = i
						break
					}
				}
				id := strings.Join(loop, ">")
				if !reported[id] {
					reported[id] = true
					add(r, parse.SevError, "job.needs.cycle", fmt.Sprintf("/jobs/%s/needs/%d", esc(from), idx), false,
						"Jobs form a cycle: "+strings.Join(loop, " → ")+".", "")
				}
			} else if state[n] == 0 {
				visit(n)
			}
		}
		stack = stack[:len(stack)-1]
		state[k] = 2
	}
	for _, e := range r.Pipeline.Jobs {
		if state[e.Key] == 0 {
			visit(e.Key)
		}
	}
}

// IsPipelinePath reports whether a repository path is a Pipeline file (not recursive).
func IsPipelinePath(p string) bool {
	if parse.Format(p) == "" {
		return false
	}
	dir := path.Dir(p)
	if dir == ".clawhammer" {
		return strings.HasPrefix(path.Base(p), "pipeline.")
	}
	return dir == ".clawhammer/pipelines"
}
