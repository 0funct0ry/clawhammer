package plan

import "github.com/0funct0ry/clawhammer/internal/pipeline/expr"

// Context builds the expression context of an event for execution (the Runner side renders Step
// scripts with it). The caller sets run.number and run.id.
func Context(ev Event, cfg Config, inputs, matrix map[string]any) map[string]any {
	ev.Ref = NormalizeRef(ev.Ref)
	return context(ev, cfg, inputs, matrix)
}

// Render evaluates a `${ … }` template against ctx at execution time. The vars, secrets and env
// contexts are open, so unknown fields render empty. refsSecrets reports whether the template read
// secrets.* (which are empty until Secrets exist).
func Render(s string, ctx map[string]any) (out string, refsSecrets bool, err error) {
	if s == "" {
		return "", false, nil
	}
	t, perr := expr.ParseTemplate(s)
	if perr != nil {
		return s, false, perr
	}
	for _, p := range t.Parts {
		if p.Expr != nil && expr.Refs(p.Expr)["secrets"] {
			refsSecrets = true
		}
	}
	env := &expr.Env{Ctx: ctx, Open: map[string]bool{"vars": true, "secrets": true, "env": true}}
	out, rerr := t.Render(env)
	if rerr != nil {
		return s, refsSecrets, rerr
	}
	return out, refsSecrets, nil
}
