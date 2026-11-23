package diff

import (
	"encoding/json"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// apply rebuilds the new text from old and hunks.
func apply(old []string, hunks []Hunk) []string {
	var out []string
	pos := 0
	for _, h := range hunks {
		start := h.OldStart - 1
		if h.OldLines == 0 {
			start = h.OldStart
		}
		out = append(out, old[pos:start]...)
		for _, l := range h.Lines {
			if l.Kind != Del {
				out = append(out, l.Text)
			}
		}
		pos = start + h.OldLines
	}
	return append(out, old[pos:]...)
}

func TestHunksReproduceNew(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	alpha := []string{"a", "b", "c", "d", "e", "f", ""}
	gen := func() []string {
		n := r.Intn(30)
		l := make([]string, n)
		for i := range l {
			l[i] = alpha[r.Intn(len(alpha))]
		}
		return l
	}
	for i := 0; i < 500; i++ {
		a, b := gen(), gen()
		got := apply(a, HunksLines(a, b, Options{Context: 2}))
		if strings.Join(got, "\n") != strings.Join(b, "\n") || len(got) != len(b) {
			t.Fatalf("iteration %d: apply mismatch\nold=%q\nnew=%q\ngot=%q", i, a, b, got)
		}
	}
}

func TestIgnoreWhitespace(t *testing.T) {
	h := Hunks("a\n  b\nc\n", "a\nb\nc\n", Options{IgnoreWhitespace: true})
	if len(h) != 0 {
		t.Fatalf("whitespace-only change should produce no hunks, got %v", h)
	}
}

func TestSimilarity(t *testing.T) {
	if s := Similarity("a\nb\nc\nd\n", "a\nb\nc\nx\n"); s != 75 {
		t.Fatalf("got %d", s)
	}
}

// TestGoldenAgainstGit compares unified output to real `git diff` (test-time
// oracle only) on cases where the minimal script is unambiguous.
func TestGoldenAgainstGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	cases := []struct{ old, new string }{
		{"a\nb\nc\nd\ne\nf\ng\nh\n", "a\nb\nc\nX\ne\nf\ng\nh\n"},
		{"1\n2\n3\n", "1\n2\n3\n4\n5\n"},
		{"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n", "1\n2\nX\n4\n5\n6\n7\n8\n9\n10\nY\n12\n"},
		{"x\n", "y\n"},
	}
	dir := t.TempDir()
	for i, c := range cases {
		o, n := filepath.Join(dir, "o"), filepath.Join(dir, "n")
		_ = os.WriteFile(o, []byte(c.old), 0o600)
		_ = os.WriteFile(n, []byte(c.new), 0o600)
		cmd := exec.Command("git", "diff", "--no-index", "--no-color", "-U3", "o", "n")
		cmd.Dir = dir
		out, _ := cmd.Output() // exit status 1 when files differ
		s := string(out)
		idx := strings.Index(s, "@@")
		want := s[idx:]
		got := Unified(Hunks(c.old, c.new, Options{Context: 3}))
		if got != want {
			t.Fatalf("case %d:\n got:\n%s\nwant:\n%s", i, got, want)
		}
	}
}

func TestKindJSON(t *testing.T) {
	b, err := json.Marshal([]Line{{Kind: Add, New: 43, Text: "package main"}, {Kind: Del}, {Kind: Context}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `[{"kind":"+","new":43,"text":"package main"},{"kind":"-","text":""},{"kind":" ","text":""}]`; string(b) != want {
		t.Fatalf("got %s", b)
	}
	var back []Line
	if err := json.Unmarshal(b, &back); err != nil || back[0].Kind != Add || back[1].Kind != Del || back[2].Kind != Context {
		t.Fatal(back, err)
	}
	var k Kind
	if err := json.Unmarshal([]byte(`"x"`), &k); err == nil {
		t.Fatal("accepted invalid kind")
	}
}
