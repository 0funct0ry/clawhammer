package expr

import (
	"fmt"
	"sort"
	"strings"
)

// CheckCtx says where an expression appears and what it may reference.
type CheckCtx struct {
	// AllowSecrets permits `secrets.*` (only in `run` and `env` values).
	AllowSecrets bool
	// AllowStatus permits success(), failure() and always() (only in `when`).
	AllowStatus bool
	// AllowMatrix permits `matrix.*`; Axes lists the declared axis and include names.
	AllowMatrix bool
	Axes        []string
	// AllowJobs permits `jobs.<key>.outcome`; Needs lists the Jobs that are needed, directly or not.
	AllowJobs bool
	Needs     []string
	// Inputs lists the declared manual inputs.
	Inputs []string
	// JobKeys lists all Job keys (for hints).
	JobKeys []string
}

var fixed = map[string][]string{
	"git":  {"ref", "branch", "tag", "sha", "short_sha", "event", "actor", "actor_kind"},
	"pr":   {"number", "base", "head", "draft", "labels"},
	"run":  {"number", "id", "trigger"},
	"repo": {"owner", "name", "url"},
}

var roots = []string{"git", "pr", "run", "repo", "matrix", "inputs", "vars", "secrets", "env", "jobs"}

// Static types of fixed fields.
var fieldType = map[string]string{
	"pr.number": "number", "pr.draft": "bool", "pr.labels": "list", "run.number": "number",
}

// Check statically validates a parsed expression and returns every problem found.
func Check(n Node, c CheckCtx) []*Error {
	ck := &checker{c: c}
	ck.walk(n)
	return ck.errs
}

type checker struct {
	c    CheckCtx
	errs []*Error
}

func (k *checker) add(code string, off int, hint, format string, a ...any) {
	e := errf(code, off, format, a...)
	e.Hint = hint
	k.errs = append(k.errs, e)
}

func did(word string, cands []string) string {
	best, bd := "", 3
	for _, c := range cands {
		if d := dist(word, c); d < bd && d < len(word) {
			best, bd = c, d
		}
	}
	if best == "" {
		return ""
	}
	return fmt.Sprintf("Did you mean %q?", best)
}

func dist(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// path flattens a.b.c; ok is false when the chain does not start at an identifier.
func path(n Node) (parts []string, offs []int, ok bool) {
	switch x := n.(type) {
	case *Ident:
		return []string{x.Name}, []int{x.Off}, true
	case *Member:
		p, o, ok := path(x.X)
		if !ok {
			return nil, nil, false
		}
		return append(p, x.Name), append(o, x.Off+1), true
	}
	return nil, nil, false
}

// walk checks n and returns its static type ("" when unknown).
func (k *checker) walk(n Node) string {
	switch x := n.(type) {
	case *Lit:
		switch x.Val.(type) {
		case nil:
			return "null"
		case bool:
			return "bool"
		case float64:
			return "number"
		}
		return "string"
	case *List:
		for _, it := range x.Items {
			k.walk(it)
		}
		return "list"
	case *Unary:
		k.walk(x.X)
		return "bool"
	case *Ident, *Member:
		if p, offs, ok := path(n); ok {
			return k.ref(p, offs)
		}
		if m, ok := n.(*Member); ok {
			k.walk(m.X)
		}
		return ""
	case *Index:
		// a["b"] with a literal key behaves like a.b for the checks.
		if lit, ok := x.Idx.(*Lit); ok {
			if s, ok := lit.Val.(string); ok {
				if p, offs, ok := path(x.X); ok {
					return k.ref(append(p, s), append(offs, x.Off))
				}
			}
		}
		k.walk(x.X)
		k.walk(x.Idx)
		return ""
	case *Binary:
		lt, rt := k.walk(x.L), k.walk(x.R)
		switch x.Op {
		case "&&", "||":
			if lt == rt {
				return lt
			}
			return ""
		case "in":
			if rt != "" && rt != "list" {
				k.add("expr.type", x.Off, "", "The right side of \"in\" must be a list, found %s.", rt)
			}
			return "bool"
		case "<", "<=", ">", ">=":
			if lt != "" && rt != "" && (lt != rt || (lt != "number" && lt != "string")) {
				k.add("expr.type", x.Off, "", "Cannot compare %s with %s using %q.", lt, rt, x.Op)
			}
		}
		return "bool"
	case *Call:
		return k.call(x)
	}
	return ""
}

func (k *checker) ref(p []string, offs []int) string {
	root := p[0]
	if _, isFixed := fixed[root]; !isFixed {
		known := false
		for _, r := range roots {
			known = known || r == root
		}
		if !known {
			k.add("expr.unknown_context", offs[0], did(root, roots), "Unknown context %q.", root)
			return ""
		}
	}
	switch root {
	case "git", "pr", "run", "repo":
		if len(p) > 1 && !contains(fixed[root], p[1]) {
			k.add("expr.unknown_field", offs[1], did(p[1], fixed[root]), "%s has no field %q.", root, p[1])
			return ""
		}
		if len(p) == 2 {
			if t, ok := fieldType[root+"."+p[1]]; ok {
				return t
			}
			return "string"
		}
	case "secrets":
		if !k.c.AllowSecrets {
			k.add("expr.secret_context", offs[0], "Secrets are only allowed in `run` and `env` values.", "`secrets.*` cannot be used here.")
		}
	case "matrix":
		if !k.c.AllowMatrix {
			k.add("expr.context_unavailable", offs[0], "", "`matrix` is only available inside a Job.")
		} else if len(p) > 1 && !contains(k.c.Axes, p[1]) {
			k.add("expr.unknown_field", offs[1], did(p[1], k.c.Axes), "This Job has no matrix axis %q.", p[1])
		}
	case "inputs":
		if len(p) > 1 && !contains(k.c.Inputs, p[1]) {
			k.add("expr.unknown_field", offs[1], did(p[1], k.c.Inputs), "No manual input named %q is declared.", p[1])
		}
	case "jobs":
		switch {
		case !k.c.AllowJobs:
			k.add("expr.context_unavailable", offs[0], "", "`jobs` is only available in a Job's `when`.")
		case len(p) > 1 && !contains(k.c.JobKeys, p[1]):
			k.add("expr.unknown_field", offs[1], did(p[1], k.c.JobKeys), "There is no Job %q.", p[1])
		case len(p) > 1 && !contains(k.c.Needs, p[1]):
			k.add("expr.job_not_needed", offs[1], fmt.Sprintf("Add %q to `needs`.", p[1]), "Job %q is not needed by this Job, so its outcome is not available.", p[1])
		case len(p) > 2 && p[2] != "outcome":
			k.add("expr.unknown_field", offs[2], "Only `outcome` exists.", "Jobs have no field %q.", p[2])
		}
	}
	return ""
}

func contains(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func (k *checker) call(x *Call) string {
	sg, ok := funcs[x.Fn]
	if !ok {
		names := make([]string, 0, len(funcs))
		for n := range funcs {
			names = append(names, n)
		}
		sort.Strings(names)
		k.add("expr.unknown_function", x.Off, did(x.Fn, names), "Unknown function %q.", x.Fn)
		for _, a := range x.Args {
			k.walk(a)
		}
		return ""
	}
	types := make([]string, len(x.Args))
	for i, a := range x.Args {
		types[i] = k.walk(a)
	}
	if len(x.Args) < sg.min || len(x.Args) > sg.max {
		k.add("expr.arity", x.Off, "", "%s() takes %s argument(s), got %d.", x.Fn, sg.arity(), len(x.Args))
		return ""
	}
	switch x.Fn {
	case "success", "failure", "always":
		if !k.c.AllowStatus {
			k.add("expr.status_function_context", x.Off, "Status functions are only valid in `when`.", "%s() cannot be used here.", x.Fn)
		}
		return "bool"
	case "starts_with", "ends_with", "matches":
		for i, t := range types {
			if t != "" && t != "string" {
				k.add("expr.type", x.Args[i].Offset(), "", "%s() argument %d must be a string, found %s.", x.Fn, i+1, t)
			}
		}
		return "bool"
	case "contains":
		if types[0] != "" && types[0] != "list" && types[0] != "string" {
			k.add("expr.type", x.Args[0].Offset(), "", "contains() needs a list or a string, found %s.", types[0])
		}
		return "bool"
	case "hash_files":
		for i, t := range types {
			if t != "" && t != "string" {
				k.add("expr.type", x.Args[i].Offset(), "", "hash_files() arguments must be globs (strings), found %s.", t)
			}
		}
		return "string"
	}
	return ""
}

// Refs returns the root contexts referenced by n (for deferral decisions in the plan).
func Refs(n Node) map[string]bool {
	out := map[string]bool{}
	var w func(Node)
	w = func(n Node) {
		switch x := n.(type) {
		case *Ident:
			out[x.Name] = true
		case *Member:
			w(x.X)
		case *Index:
			w(x.X)
			w(x.Idx)
		case *Unary:
			w(x.X)
		case *Binary:
			w(x.L)
			w(x.R)
		case *Call:
			for _, a := range x.Args {
				w(a)
			}
			if x.Fn == "success" || x.Fn == "failure" || x.Fn == "always" {
				out["status"] = true
			}
		case *List:
			for _, a := range x.Items {
				w(a)
			}
		}
	}
	w(n)
	return out
}

// String renders an AST back to source (used for round-trip tests and "runs if" text).
func String(n Node) string {
	switch x := n.(type) {
	case *Lit:
		switch v := x.Val.(type) {
		case nil:
			return "null"
		case string:
			return quote(v)
		case float64:
			s, _ := Stringify(v)
			return s
		}
		return fmt.Sprint(x.Val)
	case *Ident:
		return x.Name
	case *Member:
		return String(x.X) + "." + x.Name
	case *Index:
		return String(x.X) + "[" + String(x.Idx) + "]"
	case *Unary:
		return "!" + String(x.X)
	case *Binary:
		return "(" + String(x.L) + " " + x.Op + " " + String(x.R) + ")"
	case *Call:
		a := make([]string, len(x.Args))
		for i, v := range x.Args {
			a[i] = String(v)
		}
		return x.Fn + "(" + strings.Join(a, ", ") + ")"
	case *List:
		a := make([]string, len(x.Items))
		for i, v := range x.Items {
			a[i] = String(v)
		}
		return "[" + strings.Join(a, ", ") + "]"
	}
	return ""
}

func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '\\' || r == '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r > 0xFFFF || r == 0x7f:
			if r > 0xFFFF {
				b.WriteRune(r)
			} else {
				fmt.Fprintf(&b, `\u%04x`, r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
