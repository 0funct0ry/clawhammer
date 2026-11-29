package validate

import (
	"os"
	"strings"
	"testing"
)

func codes(r *Result) []string {
	var c []string
	for _, d := range r.Errors {
		c = append(c, d.Code)
	}
	return c
}

func has(r *Result, code string) *struct {
	Line, Col int
	Hint, Ptr string
} {
	for _, d := range r.Errors {
		if d.Code == code {
			return &struct {
				Line, Col int
				Hint, Ptr string
			}{d.Line, d.Col, d.Hint, d.Pointer}
		}
	}
	return nil
}

func yaml(body string) File {
	return File{Path: ".clawhammer/pipeline.yaml", Content: "version: 1\n" + body}
}

func TestNeedsRules(t *testing.T) {
	r := Files([]File{yaml("jobs:\n  test:\n    steps: [{run: a}]\n  build:\n    needs: [tests, build]\n    steps: [{run: a}]\n")})[0]
	d := has(r, "job.needs.unknown")
	if d == nil || d.Hint != `Did you mean "test"?` || d.Ptr != "/jobs/build/needs/0" || d.Line != 6 {
		t.Fatalf("%+v %v", d, codes(r))
	}
	if has(r, "job.needs.self") == nil {
		t.Fatal(codes(r))
	}
}

func TestCycle(t *testing.T) {
	r := Files([]File{yaml("jobs:\n  a:\n    needs: [b]\n    steps: [{run: x}]\n  b:\n    needs: [a]\n    steps: [{run: x}]\n")})[0]
	if has(r, "job.needs.cycle") == nil || len(r.Errors) != 1 {
		t.Fatal(r.Errors)
	}
	if !strings.Contains(r.Errors[0].Message, "a → b → a") {
		t.Fatal(r.Errors[0].Message)
	}
}

func TestJobRules(t *testing.T) {
	r := Files([]File{yaml("env:\n  CLAWHAMMER_X: a\n  1BAD: b\njobs:\n  Bad:\n    retry: 9\n    steps: []\n")})[0]
	for _, c := range []string{"env.name_reserved", "env.name.invalid", "job.key.invalid", "retry.range", "job.steps.empty"} {
		if has(r, c) == nil {
			t.Errorf("missing %s in %v", c, codes(r))
		}
	}
	r = Files([]File{yaml("jobs: {}\n")})[0]
	if has(r, "pipeline.no_jobs") == nil {
		t.Fatal(codes(r))
	}
}

func TestSetRules(t *testing.T) {
	body := "jobs:\n  a:\n    steps: [{run: x}]\n"
	rs := Files([]File{
		{Path: ".clawhammer/pipeline.yaml", Content: "version: 1\nname: x\n" + body},
		{Path: ".clawhammer/pipelines/pipeline.toml", Content: "version = 1\nname = 'y'\n[[jobs.a.steps]]\nrun = 'x'\n"},
		{Path: ".clawhammer/pipelines/Bad Name.yaml", Content: "version: 1\nname: x\n" + body},
	})
	if has(rs[0], "pipeline.duplicate") == nil || has(rs[1], "pipeline.duplicate") == nil {
		t.Fatal(codes(rs[0]), codes(rs[1]))
	}
	if has(rs[2], "pipeline.stem_invalid") == nil || has(rs[0], "pipeline.name_duplicate") == nil {
		t.Fatal(codes(rs[2]), codes(rs[0]))
	}
}

func TestSpecExamplesValid(t *testing.T) {
	for _, r := range Files([]File{yaml("jobs:\n  a:\n    steps:\n      - run: go test\n")}) {
		if !r.OK || len(r.Errors) != 0 {
			t.Fatal(r.Errors)
		}
	}
}

func TestTextFormat(t *testing.T) {
	r := Files([]File{yaml("jobs:\n  a:\n    needs: [zz]\n    steps: [{run: x}]\n")})
	if got := Text(r); !strings.HasPrefix(got, ".clawhammer/pipeline.yaml:4:13: job.needs.unknown: ") {
		t.Fatal(got)
	}
}

func TestIsPipelinePath(t *testing.T) {
	for p, want := range map[string]bool{".clawhammer/pipeline.yaml": true, ".clawhammer/pipelines/ci.toml": true, ".clawhammer/other.yaml": false, ".clawhammer/pipelines/a/b.yaml": false, ".clawhammer/pipelines/ci.txt": false} {
		if IsPipelinePath(p) != want {
			t.Errorf("%s", p)
		}
	}
}

func exprYAML(body string) *Result {
	return Files([]File{yaml(body)})[0]
}

func TestExpressionDiagnostics(t *testing.T) {
	r := exprYAML("jobs:\n  a:\n    image: \"x:${ secrets.T }\"\n    when: ${ git.branch }\n    env:\n      K: ${ matrix.zz }\n    steps:\n      - run: 'echo ${ git.brnach }'\n      - run: echo ${HOME} ${ secrets.OK }\n        when: success()\n")
	type at struct{ l, c int }
	got := map[string][]at{}
	for _, d := range r.Errors {
		got[d.Code] = append(got[d.Code], at{d.Line, d.Col})
	}
	if g := got["expr.secret_context"]; len(g) != 1 || g[0] != (at{4, 18}) {
		t.Errorf("secret ctx at %v (%v)", g, codes(r))
	}
	if g := got["expr.syntax"]; len(g) != 1 || g[0].l != 5 {
		t.Errorf("when syntax: %v", g)
	}
	if g := got["expr.unknown_field"]; len(g) != 2 || g[0] != (at{7, 20}) || g[1] != (at{9, 27}) {
		t.Errorf("unknown_field at %v", g)
	}
	for _, d := range r.Errors {
		if d.Line >= 10 {
			t.Errorf("unexpected error on valid step: %+v", d)
		}
	}
}

func TestExpressionWarningAndStatus(t *testing.T) {
	r := exprYAML("jobs:\n  a:\n    steps:\n      - run: echo ${git.tag}\n        when: ok\n    env:\n      A: ${ success() }\n")
	var ws []string
	for _, w := range r.Warnings {
		if w.Severity == "warning" {
			ws = append(ws, w.Code)
		}
	}
	if len(ws) != 1 || ws[0] != "expr.missing_space" {
		t.Fatalf("%+v", r.Warnings)
	}
	if !r.OK == false && has(r, "expr.status_function_context") == nil {
		t.Fatal(codes(r))
	}
	if has(r, "expr.unknown_context") == nil {
		t.Fatalf("bare `ok` in when is an unknown context: %v", codes(r))
	}
}

func TestSpecExampleExpressionsValid(t *testing.T) {
	b := []byte{}
	_ = b
	for _, name := range []string{"ci", "release"} {
		for _, ext := range []string{"yaml", "toml"} {
			src, err := readTestdata(name + "." + ext)
			if err != nil {
				t.Fatal(err)
			}
			r := Files([]File{{Path: ".clawhammer/pipelines/" + name + "." + ext, Content: src}})[0]
			if len(r.Errors) != 0 {
				t.Errorf("%s.%s: %+v", name, ext, r.Errors)
			}
		}
	}
}

func readTestdata(n string) (string, error) {
	b, err := os.ReadFile("../parse/testdata/" + n)
	return string(b), err
}
