package validate

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/0funct0ry/clawhammer/internal/pipeline/expr"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
)

// addExpr reports an expression problem at its offset inside the string at ptr.
func addExpr(r *Result, ptr, s string, e *expr.Error) {
	sp, _ := r.Map.Lookup(ptr)
	line, col := sp.Line, sp.Col
	if line == 0 {
		line, col = 1, 1
	}
	off := e.Off
	if off > len(s) {
		off = len(s)
	}
	if i := strings.LastIndexByte(s[:off], '\n'); i >= 0 {
		line += strings.Count(s[:off], "\n")
		col = utf8.RuneCountInString(s[i+1:off]) + 1
	} else {
		col += sp.Q + utf8.RuneCountInString(s[:off])
	}
	sev := parse.SevError
	if e.Warning {
		sev = parse.SevWarning
	}
	d := parse.Diag{File: r.Path, Severity: sev, Code: e.Code, Pointer: ptr, Line: line, Col: col, Message: e.Msg, Hint: e.Hint}
	if e.Warning {
		r.Warnings = append(r.Warnings, d)
	} else {
		r.Errors = append(r.Errors, d)
	}
}

func tpl(r *Result, ptr string, s string, c expr.CheckCtx) {
	if s == "" {
		return
	}
	t, err := expr.ParseTemplate(s)
	if err != nil {
		addExpr(r, ptr, s, err)
		return
	}
	for _, w := range t.Warns {
		addExpr(r, ptr, s, w)
	}
	for _, p := range t.Parts {
		if p.Expr == nil {
			continue
		}
		for _, e := range expr.Check(p.Expr, c) {
			e.Off += p.Off
			addExpr(r, ptr, s, e)
		}
	}
}

func cond(r *Result, ptr string, s string, c expr.CheckCtx) {
	if s == "" {
		return
	}
	if expr.HasInterpolation(s) {
		i := strings.Index(s, "${")
		addExpr(r, ptr, s, &expr.Error{Code: "expr.syntax", Off: i, Msg: "`when` holds a bare expression; `${ }` is not allowed here.", Hint: "Remove the `${ }` wrapper."})
		return
	}
	n, err := expr.Parse(s)
	if err != nil {
		addExpr(r, ptr, s, err)
		return
	}
	for _, e := range expr.Check(n, c) {
		addExpr(r, ptr, s, e)
	}
}

// transitiveNeeds returns the keys a Job needs directly or indirectly.
func transitiveNeeds(p *model.Pipeline, key string) []string {
	jobs := map[string]model.Job{}
	for _, e := range p.Jobs {
		jobs[e.Key] = e.Value
	}
	seen := map[string]bool{}
	var out []string
	var visit func(k string)
	visit = func(k string) {
		for _, n := range jobs[k].Needs {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
				visit(n)
			}
		}
	}
	visit(key)
	return out
}

func expressions(r *Result) {
	p := r.Pipeline
	var inputs []string
	if p.On != nil && p.On.Manual != nil {
		inputs = p.On.Manual.Inputs.Keys()
	}
	jobKeys := p.Jobs.Keys()
	plain := expr.CheckCtx{Inputs: inputs, JobKeys: jobKeys}
	withSecrets := plain
	withSecrets.AllowSecrets = true

	tpl(r, "/name", string(p.Name), plain)
	for _, e := range p.Env {
		tpl(r, "/env/"+esc(e.Key), string(e.Value), withSecrets)
	}
	if p.Defaults != nil {
		tpl(r, "/defaults/image", string(p.Defaults.Image), plain)
	}
	if p.Concurrency != nil {
		tpl(r, "/concurrency/group", string(p.Concurrency.Group), plain)
	}
	if p.Release != nil {
		for i, a := range p.Release.Assets {
			tpl(r, fmt.Sprintf("/release/assets/%d", i), string(a), plain)
		}
	}
	for _, jb := range p.Jobs {
		jp := "/jobs/" + esc(jb.Key)
		j := jb.Value
		jc := plain
		jc.AllowMatrix = true
		if j.Matrix != nil {
			for _, a := range j.Matrix.Axes {
				jc.Axes = append(jc.Axes, a.Key)
			}
			for _, inc := range j.Matrix.Include {
				for _, e := range inc {
					jc.Axes = append(jc.Axes, e.Key)
				}
			}
		}
		jcSecrets := jc
		jcSecrets.AllowSecrets = true
		whenJob := jc
		whenJob.AllowStatus, whenJob.AllowJobs = true, true
		whenJob.Needs = transitiveNeeds(p, jb.Key)
		whenStep := jc
		whenStep.AllowStatus = true

		tpl(r, jp+"/name", string(j.Name), jc)
		tpl(r, jp+"/image", string(j.Image), jc)
		cond(r, jp+"/when", string(j.When), whenJob)
		for _, e := range j.Env {
			tpl(r, jp+"/env/"+esc(e.Key), string(e.Value), jcSecrets)
		}
		for _, sv := range j.Services {
			sp := jp + "/services/" + esc(sv.Key)
			tpl(r, sp+"/image", string(sv.Value.Image), jc)
			for _, e := range sv.Value.Env {
				tpl(r, sp+"/env/"+esc(e.Key), string(e.Value), jcSecrets)
			}
		}
		for i, s := range j.Steps {
			sp := fmt.Sprintf("%s/steps/%d", jp, i)
			tpl(r, sp+"/name", string(s.Name), jc)
			tpl(r, sp+"/run", string(s.Run), jcSecrets)
			cond(r, sp+"/when", string(s.When), whenStep)
			for _, e := range s.Env {
				tpl(r, sp+"/env/"+esc(e.Key), string(e.Value), jcSecrets)
			}
		}
		for i, c := range j.Cache {
			tpl(r, fmt.Sprintf("%s/cache/%d/key", jp, i), string(c.Key), jc)
		}
		for i, a := range j.Artifacts {
			tpl(r, fmt.Sprintf("%s/artifacts/%d/name", jp, i), string(a.Name), jc)
		}
	}
}
