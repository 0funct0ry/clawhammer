// Package dryrun implements `clawhammer pipeline dryrun`: it plans the Job tree
// of the discovered Pipelines for a simulated event, fully offline.
package dryrun

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
)

// Options are the dryrun inputs.
type Options struct {
	Dir    string
	Files  []string
	Event  string
	Ref    string
	Inputs []string
	Paths  []string
	JSON   bool
	Exec   bool
}

// Run plans and prints; the return value is the process exit code (0, 2 invalid, 1 other).
func Run(o Options, out, errOut io.Writer) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(errOut, "error: "+format+"\n", a...)
		return 1
	}
	if o.Exec {
		return fail("--exec needs the Docker executor, which arrives in M13")
	}
	if o.Event == "" {
		o.Event = plan.KindPush
	}
	switch o.Event {
	case plan.KindPush, plan.KindPullRequest, plan.KindManual, plan.KindSchedule, plan.KindWebhook, plan.KindAgent:
	default:
		return fail("unknown event %q (push, pull_request, manual, schedule, webhook, agent)", o.Event)
	}
	var files []validate.File
	var err error
	if len(o.Files) > 0 {
		files, err = validate.ReadFiles(o.Files)
	} else {
		var root string
		if root, err = validate.FindRoot(o.Dir); err == nil {
			files, err = validate.Discover(root)
		}
	}
	if err != nil {
		return fail("%v", err)
	}
	rs := validate.Files(files)
	if validate.HasErrors(rs) {
		_, _ = io.WriteString(errOut, validate.Text(rs))
		return 2
	}
	inputs := map[string]string{}
	for _, kv := range o.Inputs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return fail("--input must be key=value, got %q", kv)
		}
		inputs[k] = v
	}
	var plans []*plan.Plan
	var notes []string
	for _, r := range rs {
		ev := plan.Event{Kind: o.Event, Ref: o.Ref, Inputs: inputs, ChangedPaths: o.Paths, PathsKnown: len(o.Paths) > 0, DefaultBranch: "main"}
		if ev.Ref == "" {
			ev.Ref = "main"
		}
		if o.Event == plan.KindPullRequest {
			ev.PR = &plan.PREvent{Base: plan.BranchName(ev.Ref), Action: "opened"}
		}
		if o.Event == plan.KindSchedule && r.Pipeline.On != nil && len(r.Pipeline.On.Schedule) > 0 {
			if b := r.Pipeline.On.Schedule[0].Branch; b != "" && o.Ref == "" {
				ev.Ref = b
			}
		}
		pl, ierrs, err := plan.Build(r.Pipeline, r.Stem, ev, plan.DefaultConfig(), nil)
		if err != nil {
			return fail("%s: %v", r.Path, err)
		}
		if len(ierrs) > 0 {
			for _, e := range ierrs {
				fmt.Fprintf(errOut, "error: %s: %s: %s\n", r.Path, e.Code, e.Msg)
			}
			return 2
		}
		plans = append(plans, pl)
		if pl.Matched && pl.Reason != "" {
			notes = append(notes, r.Path+": "+pl.Reason)
		}
	}
	if o.JSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"plans": plans})
		return 0
	}
	fmt.Fprint(out, Text(plans, rs, o))
	for _, n := range notes {
		fmt.Fprintln(errOut, "note: "+n)
	}
	return 0
}

// Text renders the Job trees.
func Text(plans []*plan.Plan, rs []*validate.Result, o Options) string {
	var b strings.Builder
	for i, pl := range plans {
		ref := plan.NormalizeRef(o.Ref)
		if ref == "" {
			ref = "refs/heads/main"
		}
		fmt.Fprintf(&b, "%s (%s): %s %s: ", pl.Pipeline, rs[i].Path, pl.Event, ref)
		if !pl.Matched {
			fmt.Fprintf(&b, "not matched (%s)\n", pl.Reason)
			continue
		}
		b.WriteString("matched\n")
		if pl.Group != "" {
			fmt.Fprintf(&b, "  concurrency group: %s\n", pl.Group)
		}
		w := 0
		for _, j := range pl.Jobs {
			if len(j.Name) > w {
				w = len(j.Name)
			}
		}
		for _, j := range pl.Jobs {
			extra := ""
			switch {
			case j.State == plan.StateSkipped:
				extra = "  " + j.Reason
			case len(j.Needs) > 0:
				extra = "  needs: " + strings.Join(j.Needs, ", ")
			}
			if j.Conditional {
				extra += "  runs if " + j.When
			}
			if len(j.Deferred) > 0 {
				extra += "  deferred: " + strings.Join(j.Deferred, ", ")
			}
			b.WriteString(strings.TrimRight(fmt.Sprintf("  %-*s  %-8s%s", w, j.Name, j.State, extra), " ") + "\n")
		}
	}
	return b.String()
}
