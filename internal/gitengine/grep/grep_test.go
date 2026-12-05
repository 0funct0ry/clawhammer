package grep

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

type memSrc map[string]string

func (m memSrc) Files(_ string, max int) ([]string, error) {
	var out []string
	for p := range m {
		out = append(out, p)
	}
	sort.Strings(out)
	if len(out) > max {
		out = out[:max]
	}
	return out, nil
}

func (m memSrc) Blob(_, p string, max int64) (storage.BlobData, error) {
	s, ok := m[p]
	if !ok {
		return storage.BlobData{}, errors.New("missing")
	}
	b := storage.BlobData{Size: int64(len(s)), Content: []byte(s), Binary: strings.Contains(s, "\x00")}
	if int64(len(s)) > max {
		b.Truncated, b.Content = true, b.Content[:max]
	}
	return b, nil
}

var fixture = memSrc{
	"a.go":        "package a\nfunc Hello() {}\nfunc hello2() {}\n",
	"sub/b.go":    "package b\n// Hello world\n",
	"sub/c.txt":   "nothing here\nHELLO\n",
	"bin.dat":     "Hello\x00binary",
	"vendor/v.go": "Hello vendored\n",
	"big.txt":     strings.Repeat("Hello\n", 400000),
}

func lines(r *Result) []string {
	var out []string
	for _, h := range r.Hits {
		out = append(out, fmt.Sprintf("%s:%d", h.Path, h.Line))
	}
	return out
}

func TestSearchBasics(t *testing.T) {
	r, err := Search(context.Background(), fixture, "x", Options{Pattern: "Hello"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(lines(r), " "); got != "a.go:2 sub/b.go:2 vendor/v.go:1" { // binary and >1MiB skipped, ordered
		t.Fatalf("got %s", got)
	}
	r, _ = Search(context.Background(), fixture, "x", Options{Pattern: "hello", IgnoreCase: true, Exclude: []string{"vendor/**"}, Include: []string{"**/*.go", "*.go", "**/*.txt"}})
	if got := strings.Join(lines(r), " "); got != "a.go:2 a.go:3 sub/b.go:2 sub/c.txt:2" {
		t.Fatalf("got %s", got)
	}
	r, _ = Search(context.Background(), fixture, "x", Options{Pattern: "Hello()", Fixed: true})
	if len(r.Hits) != 1 || r.Hits[0].Line != 2 {
		t.Fatalf("fixed: %v", lines(r))
	}
	r, _ = Search(context.Background(), fixture, "x", Options{Pattern: "world", Context: 1})
	if h := r.Hits[0]; len(h.Before) != 1 || h.Before[0] != "package b" || len(h.After) != 0 {
		t.Fatalf("context: %+v", h)
	}
}

func TestSearchLimitsAndErrors(t *testing.T) {
	r, _ := Search(context.Background(), fixture, "x", Options{Pattern: "Hello", MaxHits: 1})
	if !r.Truncated || len(r.Hits) != 1 || !strings.Contains(r.Reason, "max_hits") {
		t.Fatalf("%+v", r)
	}
	r, _ = Search(context.Background(), fixture, "x", Options{Pattern: "Hello", MaxFiles: 2})
	if !r.Truncated || !strings.Contains(r.Reason, "file limit") {
		t.Fatalf("%+v", r)
	}
	for _, o := range []Options{{Pattern: "("}, {Pattern: ""}, {Pattern: "x", Context: 9}, {Pattern: "x", Include: []string{"[bad"}}} {
		if _, err := Search(context.Background(), fixture, "x", o); !errors.Is(err, ErrPattern) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	long := memSrc{"l.txt": "needle " + strings.Repeat("é", 400)}
	r, _ = Search(context.Background(), long, "x", Options{Pattern: "needle"})
	if len(r.Hits[0].Text) > MaxText+len("…") {
		t.Fatalf("text not cut: %d", len(r.Hits[0].Text))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r, _ := Search(ctx, fixture, "x", Options{Pattern: "Hello", Budget: time.Nanosecond}); !r.Truncated {
		t.Fatal("budget not reported")
	}
}

// TestAgainstGitGrep uses a real git (tests only) as the oracle.
func TestAgainstGitGrep(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	files := memSrc{"a.go": fixture["a.go"], "sub/b.go": fixture["sub/b.go"], "sub/c.txt": fixture["sub/c.txt"], "bin.dat": fixture["bin.dat"]}
	for p, c := range files {
		fp := filepath.Join(dir, p)
		_ = os.MkdirAll(filepath.Dir(fp), 0o755)
		if err := os.WriteFile(fp, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		out, _ := cmd.Output() // exit 1 = no match
		return string(out)
	}
	run("init", "-q")
	run("add", ".")
	for _, c := range []struct {
		name string
		o    Options
		args []string
	}{
		{"regex", Options{Pattern: "[Hh]ello"}, []string{"grep", "-n", "-I", "-E", "[Hh]ello"}},
		{"fixed", Options{Pattern: "Hello()", Fixed: true}, []string{"grep", "-n", "-I", "-F", "Hello()"}},
		{"icase", Options{Pattern: "hello", IgnoreCase: true}, []string{"grep", "-n", "-I", "-i", "-E", "hello"}},
		{"none", Options{Pattern: "zzzz"}, []string{"grep", "-n", "-I", "-E", "zzzz"}},
	} {
		want := []string{}
		for _, l := range strings.Split(strings.TrimSpace(run(c.args...)), "\n") {
			if l == "" {
				continue
			}
			f := strings.SplitN(l, ":", 3)
			want = append(want, f[0]+":"+f[1])
		}
		sort.Strings(want)
		r, err := Search(context.Background(), files, "x", c.o)
		if err != nil {
			t.Fatal(err)
		}
		got := lines(r)
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: got %v want %v", c.name, got, want)
		}
	}
}
