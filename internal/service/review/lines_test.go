package review

import "testing"

func TestMapRange(t *testing.T) {
	old := "a\nb\nc\nd\ne\n"
	cases := []struct {
		name       string
		new        string
		start, end int
		ns, ne     int
		ok         bool
	}{
		{"unchanged", old, 3, 3, 3, 3, true},
		{"insert above shifts down", "x\ny\na\nb\nc\nd\ne\n", 3, 3, 5, 5, true},
		{"delete above shifts up", "b\nc\nd\ne\n", 3, 3, 2, 2, true},
		{"edited line is outdated", "a\nb\nC\nd\ne\n", 3, 3, 0, 0, false},
		{"range kept", "x\na\nb\nc\nd\ne\n", 2, 4, 3, 5, true},
		{"range split by insertion", "a\nb\nNEW\nc\nd\ne\n", 2, 3, 0, 0, false},
		{"out of range", old, 9, 9, 0, 0, false},
	}
	for _, c := range cases {
		s, e, ok := MapRange(old, c.new, c.start, c.end)
		if ok != c.ok || s != c.ns || e != c.ne {
			t.Errorf("%s: got %d,%d,%v want %d,%d,%v", c.name, s, e, ok, c.ns, c.ne, c.ok)
		}
	}
}

func TestSuggestion(t *testing.T) {
	got, ok := Suggestion("Use this:\n```suggestion\nfoo()\n  bar()\n```\nthanks")
	if !ok || len(got) != 2 || got[1] != "  bar()" {
		t.Fatal(got, ok)
	}
	if got, ok := Suggestion("```suggestion\n```"); !ok || len(got) != 0 {
		t.Fatal("empty suggestion deletes lines", got, ok)
	}
	if _, ok := Suggestion("```go\nx\n```"); ok {
		t.Fatal("not a suggestion")
	}
	if _, ok := Suggestion("```suggestion\nx"); ok {
		t.Fatal("unterminated")
	}
}

func TestApplyEdits(t *testing.T) {
	src := "1\n2\n3\n4\n5\n6\n"
	got, err := ApplyEdits(src, []Edit{{Start: 2, End: 3, Lines: []string{"two-three"}}, {Start: 5, End: 5, Lines: []string{"five", "five-b"}}, {Start: 1, End: 1}})
	if err != nil || got != "two-three\n4\nfive\nfive-b\n6\n" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := ApplyEdits(src, []Edit{{Start: 2, End: 3}, {Start: 3, End: 4}}); err != ErrOverlap {
		t.Fatal("overlap", err)
	}
	if _, err := ApplyEdits(src, []Edit{{Start: 9, End: 9}}); err == nil {
		t.Fatal("out of range")
	}
	if got, _ := ApplyEdits("a\nb", []Edit{{Start: 2, End: 2, Lines: []string{"B"}}}); got != "a\nB" {
		t.Fatalf("no trailing newline preserved: %q", got)
	}
}
