package glob

import (
	"math/rand"
	"strings"
	"testing"
)

func TestOverlapTable(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"internal/retry/**", "internal/retry/x.go", true},
		{"internal/**", "internal/retry/**", true},
		{"docs/**", "internal/**", false},
		{"a/b.go", "a/b.go", true},
		{"a/b.go", "a/c.go", false},
		{"**/*.go", "src/a.go", true},
		{"*.md", "docs/**", true}, // conservative: empty literal prefix
	}
	for _, c := range cases {
		if got := Overlap(c.a, c.b); got != c.want {
			t.Errorf("Overlap(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
		if Overlap(c.a, c.b) != Overlap(c.b, c.a) {
			t.Errorf("Overlap not symmetric for %q,%q", c.a, c.b)
		}
	}
}

// Property: no false negatives. If some path matches both globs, Overlap is true.
func TestOverlapNoFalseNegatives(t *testing.T) {
	segs := []string{"a", "b", "src", "ab", "x.go", "*", "**", "*.go", "a*", "?", "[ab]", "{a,b}"}
	lits := []string{"a", "b", "src", "ab", "x.go", "bx", "a.go"}
	rng := rand.New(rand.NewSource(22))
	gen := func(src []string) string {
		n := 1 + rng.Intn(4)
		parts := make([]string, n)
		for i := range parts {
			parts[i] = src[rng.Intn(len(src))]
		}
		return strings.Join(parts, "/")
	}
	checked := 0
	for i := 0; i < 20000; i++ {
		a, b, p := gen(segs), gen(segs), gen(lits)
		if Match(a, p) && Match(b, p) {
			checked++
			if !Overlap(a, b) {
				t.Fatalf("false negative: %q and %q both match %q", a, b, p)
			}
		}
	}
	if checked < 100 {
		t.Fatalf("property exercised only %d times", checked)
	}
}
