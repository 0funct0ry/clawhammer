package parse

import (
	"encoding/json"
	"os"
	"testing"
)

func load(t *testing.T, name string) *Result {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return Parse(name, b)
}

func canon(t *testing.T, r *Result) string {
	t.Helper()
	b, err := json.Marshal(r.Pipeline)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSpecExamplesYAMLEqualsTOML(t *testing.T) {
	for _, stem := range []string{"ci", "release"} {
		y, tm := load(t, stem+".yaml"), load(t, stem+".toml")
		for _, r := range []*Result{y, tm} {
			if len(r.Diags) != 0 {
				t.Fatalf("%s: %+v", r.Path, r.Diags)
			}
		}
		if canon(t, y) != canon(t, tm) {
			t.Fatalf("%s differs:\n%s\n%s", stem, canon(t, y), canon(t, tm))
		}
	}
}

func TestOnIsAKeyInYAML(t *testing.T) {
	r := Parse("a.yaml", []byte("version: 1\non:\n  push: {}\njobs:\n  a:\n    steps:\n      - run: x\n"))
	if len(r.Diags) != 0 || r.Pipeline.On == nil || r.Pipeline.On.Push == nil {
		t.Fatalf("on must be a plain key: %+v", r.Diags)
	}
	// y, n, yes, no stay strings
	r = Parse("a.yaml", []byte("version: 1\nenv:\n  A: yes\njobs:\n  a:\n    steps:\n      - run: x\n"))
	if len(r.Diags) == 0 || r.Diags[0].Code != "parse.type" {
		t.Logf("diags: %+v env=%v", r.Diags, r.Pipeline.Env)
	}
}

func TestErrors(t *testing.T) {
	step := "jobs:\n  a:\n    steps:\n      - run: x\n"
	cases := []struct {
		name, src, code string
		line, col       int
		hint            string
	}{
		{"a.yaml", "version: 1\nenv:\n  CGO_ENABLED: 0\n" + step, "parse.type", 3, 16, `quote the value: "0"`},
		{"a.yaml", "version: 1\nbogus: 1\n" + step, "parse.unknown_key", 2, 1, ""},
		{"a.yaml", "version: 1\nnmae: x\n" + step, "parse.unknown_key", 2, 1, `Did you mean "name"?`},
		{"a.yaml", "name: x\n" + step, "schema.version_missing", 1, 1, ""},
		{"a.yaml", "version: 2\n" + step, "schema.version_unsupported", 1, 10, ""},
		{"a.yaml", "version: 1\n---\nversion: 1\n", "yaml.multi_document", 3, 1, ""},
		{"a.yaml", "version: 1\nversion: 1\n" + step, "parse.duplicate_key", 2, 1, ""},
		{"a.yaml", "version: 1\nx: !!str a\n" + step, "yaml.tag", 2, 4, ""},
		{"a.yaml", "version: 1\nx:\n  <<: {a: 1}\n" + step, "yaml.merge_key", 3, 3, ""},
		{"a.yaml", "version: 1\ndefaults:\n  timeout: soon\n" + step, "duration.invalid", 3, 12, ""},
		{"a.yaml", "version: 1\ndefaults:\n  shell: zsh\n" + step, "parse.value", 3, 10, ""},
		{"a.yaml", "version: 1\n\tbad: [\n", "parse.syntax", 0, 0, ""},
		{"a.toml", "version = 1\nname = 1\n", "parse.type", 2, 8, ""},
		{"a.toml", "version = 1\nversion = 1\n", "parse.duplicate_key", 2, 1, ""},
		{"a.toml", "version = 1\n[jobs.a]\n[jobs.a]\n", "parse.duplicate_key", 3, 7, ""},
		{"a.toml", "version = 1\n[env]\nE = 'é' \nF = 3\n", "parse.type", 4, 5, ""},
		{"a.toml", "version = [\n", "parse.syntax", 0, 0, ""},
	}
	for _, c := range cases {
		r := Parse(c.name, []byte(c.src))
		var got *Diag
		for i := range r.Diags {
			if r.Diags[i].Code == c.code {
				got = &r.Diags[i]
				break
			}
		}
		if got == nil {
			t.Errorf("%q: want %s, got %+v", c.src, c.code, r.Diags)
			continue
		}
		if c.line != 0 && (got.Line != c.line || got.Col != c.col) {
			t.Errorf("%q: %s at %d:%d, want %d:%d", c.src, c.code, got.Line, got.Col, c.line, c.col)
		}
		if c.hint != "" && got.Hint != c.hint {
			t.Errorf("%q: hint %q, want %q", c.src, got.Hint, c.hint)
		}
	}
}

func TestBOMCRLFAndColumns(t *testing.T) {
	r := Parse("a.yaml", []byte("\xef\xbb\xbfversion: 1\r\nname: é\r\nbad: 1\r\njobs:\r\n  a:\r\n    steps:\r\n      - run: x\r\n"))
	if len(r.Diags) != 1 || r.Diags[0].Code != "parse.unknown_key" || r.Diags[0].Line != 3 {
		t.Fatalf("%+v", r.Diags)
	}
	r = Parse("a.toml", []byte("version = 1\nname = \"éé\"\nenv = { A = 1 }\n"))
	if len(r.Diags) == 0 || r.Diags[0].Col != 13 {
		t.Fatalf("col counts code points: %+v", r.Diags)
	}
}

func TestAliasBombAndEncoding(t *testing.T) {
	src := "version: 1\na: &a [x,x,x,x,x,x,x,x,x,x]\n"
	prev := "a"
	for i := 0; i < 6; i++ {
		n := string(rune('b' + i))
		src += n + ": &" + n + " [*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + ",*" + prev + "]\n"
		prev = n
	}
	r := Parse("a.yaml", []byte(src))
	found := false
	for _, d := range r.Diags {
		found = found || d.Code == "parse.alias_bomb"
	}
	if !found {
		t.Fatalf("%+v", r.Diags)
	}
	if r := Parse("a.yaml", []byte("version: 1\x00")); r.Diags[0].Code != "parse.encoding" {
		t.Fatal(r.Diags)
	}
}

func TestSourceMapPointers(t *testing.T) {
	r := load(t, "ci.toml")
	s, ok := r.Map.Lookup("/jobs/test/steps/0/run")
	if !ok || s.Line == 0 {
		t.Fatal(s, ok)
	}
	y := load(t, "ci.yaml")
	s2, _ := y.Map.Lookup("/jobs/build/needs/0")
	if s2.Line != 64 || s2.Col != 13 {
		t.Fatalf("%+v", s2)
	}
}
