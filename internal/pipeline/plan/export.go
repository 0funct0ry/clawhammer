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
	return RenderFiles(s, ctx, nil)
}

// RenderFiles is Render with hash_files() resolved against files (nil leaves it unresolved).
func RenderFiles(s string, ctx map[string]any, files expr.Files) (out string, refsSecrets bool, err error) {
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
	env := &expr.Env{Ctx: ctx, Open: map[string]bool{"vars": true, "secrets": true, "env": true}, Files: files}
	out, rerr := t.Render(env)
	if rerr != nil {
		return s, refsSecrets, rerr
	}
	return out, refsSecrets, nil
}

// SecretNames returns the Secret names referenced as secrets.NAME (or secrets["NAME"]) in s.
func SecretNames(s string) []string {
	t, err := expr.ParseTemplate(s)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	var walk func(expr.Node)
	walk = func(n expr.Node) {
		switch x := n.(type) {
		case *expr.Member:
			if id, ok := x.X.(*expr.Ident); ok && id.Name == "secrets" {
				add(x.Name)
				return
			}
			walk(x.X)
		case *expr.Index:
			if id, ok := x.X.(*expr.Ident); ok && id.Name == "secrets" {
				if l, ok := x.Idx.(*expr.Lit); ok {
					if str, ok := l.Val.(string); ok {
						add(str)
					}
				}
				return
			}
			walk(x.X)
			walk(x.Idx)
		case *expr.Unary:
			walk(x.X)
		case *expr.Binary:
			walk(x.L)
			walk(x.R)
		case *expr.Call:
			for _, a := range x.Args {
				walk(a)
			}
		case *expr.List:
			for _, a := range x.Items {
				walk(a)
			}
		}
	}
	for _, p := range t.Parts {
		if p.Expr != nil {
			walk(p.Expr)
		}
	}
	return out
}
