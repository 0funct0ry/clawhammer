package dryrun

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tree(t *testing.T, name, content string) string {
	t.Helper()
	d := t.TempDir()
	p := filepath.Join(d, ".clawhammer", name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../parse/testdata/" + content)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return d
}

func run(o Options) (int, string, string) {
	var out, errb bytes.Buffer
	c := Run(o, &out, &errb)
	return c, out.String(), errb.String()
}

func TestPushMainGolden(t *testing.T) {
	for _, f := range [][2]string{{"pipeline.yaml", "ci.yaml"}, {"pipeline.toml", "ci.toml"}} {
		d := tree(t, f[0], f[1])
		code, out, _ := run(Options{Dir: d, Event: "push", Ref: "main"})
		want := "ci (.clawhammer/" + f[0] + "): push refs/heads/main: matched\n" +
			"  lint            queued\n" +
			"  test (go 1.22)  blocked   needs: lint\n" +
			"  test (go 1.23)  blocked   needs: lint\n" +
			"  build           blocked   needs: test[go=1.22], test[go=1.23]\n"
		if code != 0 || out != want {
			t.Fatalf("code %d\n%s", code, out)
		}
	}
}

func TestEventsAndExitCodes(t *testing.T) {
	d := tree(t, "pipeline.yaml", "ci.yaml")
	if c, out, _ := run(Options{Dir: d, Event: "push", Ref: "refs/tags/v1.0"}); c != 0 || !strings.Contains(out, "not matched") {
		t.Fatal(c, out)
	}
	if c, out, _ := run(Options{Dir: d, Event: "manual", Inputs: []string{"race=true"}, JSON: true}); c != 0 || !strings.Contains(out, `"race": true`) {
		t.Fatal(c, out)
	}
	if c, _, e := run(Options{Dir: d, Event: "manual", Inputs: []string{"nope=1"}}); c != 2 || !strings.Contains(e, "input.unknown") {
		t.Fatal(c, e)
	}
	if c, _, e := run(Options{Dir: d, Exec: true}); c != 1 || !strings.Contains(e, "M13") {
		t.Fatal(c, e)
	}
	if c, _, _ := run(Options{Dir: d, Event: "bogus"}); c != 1 {
		t.Fatal(c)
	}
	if c, _, _ := run(Options{Dir: t.TempDir()}); c != 1 {
		t.Fatal("no .clawhammer found is an I/O-class error")
	}
	bad := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bad, ".clawhammer"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, ".clawhammer", "pipeline.yaml"), []byte("version: 1\nbogus: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c, _, e := run(Options{Dir: bad}); c != 2 || !strings.Contains(e, "parse.unknown_key") {
		t.Fatal(c, e)
	}
}
