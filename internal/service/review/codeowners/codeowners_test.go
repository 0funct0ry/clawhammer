package codeowners

import (
	"reflect"
	"testing"
)

func TestOwnersFor(t *testing.T) {
	f := Parse(`# comment
* @org/everyone
*.go @alice @bob   # trailing comment
/docs/ @carol
docs/internal/** @dave
/build/logs/
src/**/gen/ @scout
README.md ops@example.com
/internal/ @org/backend
/internal/secret.txt
`)
	cases := []struct {
		path string
		want []string
	}{
		{"main.go", []string{"alice", "bob"}},
		{"cmd/x/main.go", []string{"alice", "bob"}},
		{"notes.txt", []string{"org/everyone"}},
		{"docs/a.md", []string{"carol"}},
		{"docs/internal/a.md", []string{"dave"}},
		{"sub/docs/a.md", []string{"org/everyone"}}, // anchored /docs/
		{"build/logs/x.log", nil},                   // later line with no owners clears ownership
		{"src/a/b/gen/x.go", []string{"scout"}},
		{"src/gen/x.go", []string{"scout"}},
		{"README.md", nil}, // email owner dropped, last match still wins
		{"internal/x.go", []string{"org/backend"}},
		{"internal/secret.txt", nil},
	}
	for _, c := range cases {
		if got := f.OwnersFor(c.path); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v want %v", c.path, got, c.want)
		}
	}
}

func TestForPaths(t *testing.T) {
	f := Parse("*.go @a\n*.md @b @a\n")
	by, order := f.ForPaths([]string{"x.go", "y.md", "z.txt"})
	if !reflect.DeepEqual(order, []string{"a", "b"}) || len(by["a"]) != 2 || len(by["b"]) != 1 {
		t.Fatal(by, order)
	}
}
