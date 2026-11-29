package glob

import "testing"

func TestMatch(t *testing.T) {
	for _, c := range []struct {
		pat, name string
		want      bool
	}{
		{"main", "main", true}, {"main", "mainline", false}, {"release/*", "release/1.0", true},
		{"release/*", "release/1/2", false}, {"release/**", "release/1/2", true}, {"v*", "v1.2.3", true},
		{"*", "feat/x", false}, {"**", "feat/x", true}, {"docs/**", "docs/a/b.md", true},
		{"**/*.go", "a/b/c.go", true}, {"**/*.go", "c.go", true}, {"?x", "ax", true}, {"?x", "/x", false},
		{"[a-c]x", "bx", true}, {"[!a-c]x", "bx", false}, {"*.{go,md}", "a.md", true}, {"*.{go,md}", "a.txt", false},
		{`a\*`, "a*", true}, {"a.b", "axb", false},
	} {
		if got := Match(c.pat, c.name); got != c.want {
			t.Errorf("Match(%q,%q)=%v want %v", c.pat, c.name, got, c.want)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, p := range []string{"[abc", "{a,b", "a}", `a\`} {
		if Valid(p) == nil {
			t.Errorf("%q should be invalid", p)
		}
	}
}

func TestMatchList(t *testing.T) {
	if !MatchList([]string{"src/**", "!src/gen/**"}, "src/a.go") || MatchList([]string{"src/**", "!src/gen/**"}, "src/gen/x.go") {
		t.Fatal("negation")
	}
	if !MatchList([]string{"!docs/**"}, "a.go") || MatchList([]string{"!docs/**"}, "docs/a") {
		t.Fatal("only negations means everything except")
	}
	if !MatchList([]string{"!a", "a"}, "a") {
		t.Fatal("last match wins")
	}
}

func FuzzGlob(f *testing.F) {
	for _, s := range []string{"a*", "**/x", "[a-", "{a,b}", "\\", "!x"} {
		f.Add(s, "a/b")
	}
	f.Fuzz(func(t *testing.T, p, n string) { _ = Match(p, n); _ = MatchList([]string{p}, n) })
}
