package expr

import (
	"strings"
	"testing"
)

func ctx() *Env {
	return &Env{
		Ctx: map[string]any{
			"git":    map[string]any{"branch": "main", "tag": "", "ref": "refs/heads/main"},
			"pr":     map[string]any{"labels": []any{"bug", "ui"}, "draft": false},
			"inputs": map[string]any{"race": true, "n": float64(3)},
			"matrix": map[string]any{"go": "1.23"},
		},
		Open: map[string]bool{"vars": true, "secrets": true, "env": true},
	}
}

func run(t *testing.T, src string) any {
	t.Helper()
	n, err := Parse(src)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	v, e := Eval(n, ctx())
	if e != nil {
		t.Fatalf("%s: eval: %v", src, e)
	}
	return v
}

func TestEval(t *testing.T) {
	cases := []struct {
		src  string
		want any
	}{
		{`1 + 1 == 2`, nil}, // placeholder replaced below
	}
	_ = cases
	for src, want := range map[string]any{
		`git.branch == "main"`:                       true,
		`git.branch != 'main'`:                       false,
		`inputs.race && "-race" || ""`:               "-race",
		`!inputs.race && "-race" || ""`:              "",
		`"a" || "b"`:                                 "a",
		`"" || "b"`:                                  "b",
		`0 || null`:                                  nil,
		`1 == "1"`:                                   false,
		`null == null`:                               true,
		`[1,2] == [1,2]`:                             true,
		`2 in [1,2,3]`:                               true,
		`"x" in ["a"]`:                               false,
		`"bug" in pr.labels`:                         true,
		`inputs.n >= 3 && inputs.n < 4`:              true,
		`"abc" < "abd"`:                              true,
		`!false == true`:                             true,
		`a.b`:                                        nil,
		`pr.labels[0]`:                               "bug",
		`pr.labels[9]`:                               nil,
		`pr["draft"]`:                                false,
		`default(vars.X, "d")`:                       "d",
		`default(0, 5)`:                              float64(0),
		`default(false, 5)`:                          false,
		`starts_with(git.ref, "refs/heads/")`:        true,
		`ends_with(git.branch, "in")`:                true,
		`matches("release/1.2", "release/*")`:        true,
		`contains(pr.labels, "ui")`:                  true,
		`contains("hello", "ell")`:                   true,
		`(true || false) && !(false)`:                true,
		`"a\"b\nA" == "a\"b` + "\n" + `A"`:           true,
		`git.tag == "" || starts_with(git.tag, "v")`: true,
		`1 < 2 == true`:                              true,
		`-1 < 0`:                                     true,
		`[]`:                                         []any{},
	} {
		src, want := src, want
		if src == `a.b` {
			continue // unknown root is an eval error, covered below
		}
		got := run(t, src)
		if !equal(got, want) {
			t.Errorf("%s = %#v, want %#v", src, got, want)
		}
	}
}

func equal(a, b any) bool {
	if la, ok := a.([]any); ok {
		lb, ok := b.([]any)
		return ok && len(la) == len(lb)
	}
	return a == b
}

func TestTruthy(t *testing.T) {
	for v, want := range map[string]bool{`false`: false, `null`: false, `0`: false, `""`: false, `[]`: true, `"x"`: true, `1`: true} {
		if got := Truthy(run(t, v)); got != want {
			t.Errorf("%s truthy=%v", v, got)
		}
	}
}

func TestSyntaxErrors(t *testing.T) {
	for _, src := range []string{`a ==`, `a = b`, `a & b`, `(a`, `[1,`, `f(1,`, `"x`, `a.`, `1 2`, `@`, `a.[0]`, `in x`, `${ x }`, strings.Repeat("(", 40) + "1" + strings.Repeat(")", 40), strings.Repeat("a", 1100)} {
		if _, err := Parse(src); err == nil {
			t.Errorf("%q should fail", src)
		}
	}
}

func TestEvalErrors(t *testing.T) {
	for src, code := range map[string]string{
		`1 < "a"`: "expr.type", `"a" in "abc"`: "expr.type", `nope.x`: "expr.unknown_context",
		`unknown(1)`: "expr.unknown_function", `contains(1)`: "expr.arity", `starts_with(1, "a")`: "expr.type",
		`success()`: "expr.status_function_context",
	} {
		n, err := Parse(src)
		if err != nil {
			t.Fatal(src, err)
		}
		if _, e := Eval(n, ctx()); e == nil || e.Code != code {
			t.Errorf("%s: %v want %s", src, e, code)
		}
	}
}

func TestPrecedenceViaString(t *testing.T) {
	for src, want := range map[string]string{
		`a || b && c`: `(a || (b && c))`,
		`a == b && c`: `((a == b) && c)`,
		`!a == b`:     `(!a == b)`,
		`a < b == c`:  `((a < b) == c)`,
		`a in b || c`: `((a in b) || c)`,
		`x.y[0].z(1)`: ``,
	} {
		n, err := Parse(src)
		if want == "" {
			if err == nil {
				t.Errorf("%s: call on member should not parse", src)
			}
			continue
		}
		if err != nil || String(n) != want {
			t.Errorf("%s -> %v %v, want %s", src, String(n), err, want)
		}
	}
}

type fs map[string]string

func (f fs) List() ([]string, error) {
	var o []string
	for k := range f {
		o = append(o, k)
	}
	return o, nil
}
func (f fs) Read(p string) ([]byte, error) { return []byte(f[p]), nil }

func TestHashFiles(t *testing.T) {
	n, _ := Parse(`hash_files("*.sum")`)
	e := ctx()
	if v, _ := Eval(n, e); v != Unresolved {
		t.Fatal(v)
	}
	e.Files = fs{"a.sum": "1", "b.sum": "2", "c.go": "x"}
	v1, _ := Eval(n, e)
	e.Files = fs{"a.sum": "1", "b.sum": "2", "c.go": "y"}
	v2, _ := Eval(n, e)
	e.Files = fs{"a.sum": "1", "b.sum": "3"}
	v3, _ := Eval(n, e)
	if v1 != v2 || v1 == v3 || len(v1.(string)) != 64 {
		t.Fatal(v1, v2, v3)
	}
}

func TestTemplate(t *testing.T) {
	render := func(s string) (string, *Error) {
		tp, err := ParseTemplate(s)
		if err != nil {
			return "", err
		}
		return tp.Render(ctx())
	}
	for in, want := range map[string]string{
		`go ${ matrix.go }-alpine`:          "go 1.23-alpine",
		`echo ${HOME} ${ git.branch }`:      "echo ${HOME} main",
		`$${ literal }`:                     "${ literal }",
		`x${ inputs.n }y`:                   "x3y",
		`${ null }`:                         "",
		`${ "}" }`:                          "}",
		`gomod-${ hash_files("go.sum") }`:   "gomod-<unresolved>",
		`${ inputs.race && "-race" || "" }`: "-race",
	} {
		got, err := render(in)
		if err != nil || got != want {
			t.Errorf("%q -> %q (%v), want %q", in, got, err, want)
		}
	}
	for _, in := range []string{`${ a `, `${ a == }`, `${ pr.labels }`} {
		if _, err := render(in); err == nil {
			t.Errorf("%q should fail", in)
		}
	}
	tp, _ := ParseTemplate(`tag ${git.tag} and ${NAME}`)
	if len(tp.Warns) != 1 || tp.Warns[0].Code != "expr.missing_space" {
		t.Fatalf("%+v", tp.Warns)
	}
	if _, err := ParseTemplate("x${ 1 ==\n}"); err == nil || err.Off < 4 {
		t.Fatalf("offset should point into the string: %v", err)
	}
}

func chk(src string, c CheckCtx) []string {
	n, err := Parse(src)
	if err != nil {
		return []string{err.Code}
	}
	var out []string
	for _, e := range Check(n, c) {
		out = append(out, e.Code)
	}
	return out
}

func TestCheck(t *testing.T) {
	job := CheckCtx{AllowMatrix: true, Axes: []string{"go"}, Inputs: []string{"race"}, JobKeys: []string{"lint", "test"}, Needs: []string{"lint"}}
	for _, c := range []struct {
		src  string
		ctx  CheckCtx
		want string
	}{
		{`git.brnach`, job, "expr.unknown_field"},
		{`gt.branch`, job, "expr.unknown_context"},
		{`matrix.go`, job, ""},
		{`matrix.os`, job, "expr.unknown_field"},
		{`matrix.go`, CheckCtx{}, "expr.context_unavailable"},
		{`inputs.race`, job, ""},
		{`inputs.rce`, job, "expr.unknown_field"},
		{`secrets.TOKEN`, job, "expr.secret_context"},
		{`secrets.TOKEN`, CheckCtx{AllowSecrets: true}, ""},
		{`vars.ANYTHING.goes`, job, ""},
		{`success()`, job, "expr.status_function_context"},
		{`success() || always()`, CheckCtx{AllowStatus: true}, ""},
		{`jobs.lint.outcome == "success"`, CheckCtx{AllowJobs: true, Needs: []string{"lint"}, JobKeys: []string{"lint", "test"}}, ""},
		{`jobs.test.outcome`, CheckCtx{AllowJobs: true, Needs: []string{"lint"}, JobKeys: []string{"lint", "test"}}, "expr.job_not_needed"},
		{`jobs.lint.outcome`, job, "expr.context_unavailable"},
		{`1 < "a"`, job, "expr.type"},
		{`pr.number < "a"`, job, "expr.type"},
		{`"a" in "abc"`, job, "expr.type"},
		{`starts_with(pr.number, "a")`, job, "expr.type"},
		{`nofunc(1)`, job, "expr.unknown_function"},
		{`contains(1)`, job, "expr.arity"},
		{`hash_files()`, job, "expr.arity"},
		{`pr.labels == [] && run.number > 1`, job, ""},
	} {
		got := chk(c.src, c.ctx)
		switch {
		case c.want == "" && len(got) != 0, c.want != "" && (len(got) == 0 || got[0] != c.want):
			t.Errorf("%s: got %v want %q", c.src, got, c.want)
		}
	}
}

func FuzzParseExpr(f *testing.F) {
	for _, s := range []string{`a && b || c`, `f(1, "x", [1,2])`, `a.b[0] in [1]`, `!x == y`, `"éA"`, `((((1))))`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, err := Parse(s)
		if err != nil {
			return
		}
		// printed AST parses back to the same printed AST
		n2, err := Parse(String(n))
		if err != nil || String(n2) != String(n) {
			t.Fatalf("round trip: %q -> %q (%v)", s, String(n), err)
		}
		Check(n, CheckCtx{})
	})
}

func FuzzEvalExpr(f *testing.F) {
	for _, s := range []string{`inputs.race && "-race" || ""`, `contains(pr.labels, "a")`, `matrix.go < "2"`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, err := Parse(s)
		if err != nil {
			return
		}
		_, _ = Eval(n, ctx())
	})
}

func FuzzInterpolate(f *testing.F) {
	for _, s := range []string{`a ${ x } b`, `$${ y }`, `${ "}" }`, `${HOME}`, `${ a `} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		tp, err := ParseTemplate(s)
		if err != nil {
			return
		}
		_, _ = tp.Render(ctx())
	})
}
