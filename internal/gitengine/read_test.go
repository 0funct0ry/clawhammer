package gitengine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// browseFixture builds a small history with real git (test-time oracle) and
// pushes it into the engine's bare repository.
func browseFixture(t *testing.T) (*Engine, *Reader) {
	t.Helper()
	needGit(t)
	e := New(filepath.Join(t.TempDir(), "repos"), Limits{})
	if err := e.Init("own", "rep", "main"); err != nil {
		t.Fatal(err)
	}
	w := t.TempDir()
	write := func(p, c string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(w, p)), 0o750)
		if err := os.WriteFile(filepath.Join(w, p), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g := func(args ...string) { git(t, w, args...) }
	g("init", "-q", "-b", "main")
	g("config", "user.name", "Ann")
	g("config", "user.email", "ann@example.com")
	g("config", "commit.gpgsign", "false")
	write("README.md", "# Hello\n")
	write("src/a.go", "package a\n\nfunc A() {}\n")
	write("src/old.txt", "one\ntwo\nthree\nfour\nfive\nsix\n")
	g("add", "-A")
	g("commit", "-qm", "first")
	write("src/a.go", "package a\n\nfunc A() {}\nfunc B() {}\n")
	g("add", "-A")
	g("commit", "-qm", "add B")
	g("mv", "src/old.txt", "src/new.txt")
	write("src/new.txt", "one\ntwo\nthree\nfour\nfive\nSIX\n")
	g("add", "-A")
	g("commit", "-qm", "rename")
	g("tag", "v1")
	g("checkout", "-qb", "feature")
	write("f.txt", "x\n")
	g("add", "-A")
	g("commit", "-qm", "feature work")
	g("push", "-q", e.repo("own", "rep").Path, "main", "feature", "v1")
	return e, e.Reader("own", "rep")
}

func TestReadAPI(t *testing.T) {
	_, r := browseFixture(t)
	head, kind, err := r.ResolveRev("main")
	if err != nil || kind != "branch" {
		t.Fatalf("resolve: %v %s", err, kind)
	}
	if _, k, _ := r.ResolveRev("v1"); k != "tag" {
		t.Fatalf("tag kind %s", k)
	}
	if _, _, err := r.ResolveRev("nope"); err != ErrRevNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	br, tags, _ := r.Refs()
	if len(br) != 2 || len(tags) != 1 {
		t.Fatalf("refs %v %v", br, tags)
	}
	ents, err := r.Tree(head, "")
	if err != nil || ents[0].Name != "src" || ents[0].Type != "tree" || ents[1].Name != "README.md" {
		t.Fatalf("tree %+v %v", ents, err)
	}
	if _, err := r.Tree(head, "missing"); err != ErrPathNotFound {
		t.Fatalf("got %v", err)
	}
	b, err := r.Blob(head, "src/a.go", 1<<20)
	if err != nil || !strings.Contains(string(b.Content), "func B") || b.Binary {
		t.Fatalf("blob %+v %v", b, err)
	}
	if bt, _ := r.Blob(head, "src/a.go", 5); !bt.Truncated || len(bt.Content) != 5 {
		t.Fatalf("truncate %+v", bt)
	}
	logs, more, _ := r.Log(head, "", 0, 2)
	if len(logs) != 2 || !more || logs[0].Message != "rename\n" {
		t.Fatalf("log %+v more=%v", logs, more)
	}
	pl, _, _ := r.Log(head, "src/a.go", 0, 10)
	if len(pl) != 2 {
		t.Fatalf("path log %d", len(pl))
	}
	lc, _ := r.LastCommits(head, "src", 100)
	if lc["a.go"].Message != "add B\n" || lc["new.txt"].Message != "rename\n" {
		t.Fatalf("last commits %+v", lc)
	}
	feat, _, _ := r.ResolveRev("feature")
	ahead, behind, _ := r.AheadBehind(head, feat)
	if ahead != 1 || behind != 0 {
		t.Fatalf("ahead/behind %d %d", ahead, behind)
	}
	if mb, _ := r.MergeBase(head, feat); mb != head {
		t.Fatalf("merge base %s", mb)
	}
	files, _ := r.Files(head, 100)
	if len(files) != 3 {
		t.Fatalf("files %v", files)
	}
}

func TestDiffRenameAndBlame(t *testing.T) {
	_, r := browseFixture(t)
	head, _, _ := r.ResolveRev("main")
	c, _ := r.Commit(head)
	d, err := r.Diff(c.Parents[0], head, DiffOptions{})
	if err != nil || len(d) != 1 || d[0].Status != "R" || d[0].OldPath != "src/old.txt" || d[0].Added != 1 || d[0].Deleted != 1 {
		t.Fatalf("diff %+v %v", d, err)
	}
	root, _ := r.Diff("", head, DiffOptions{})
	if len(root) != 3 || root[0].Status != "A" {
		t.Fatalf("root diff %+v", root)
	}
	bl, err := r.BlameFile(head, "src/a.go")
	if err != nil || len(bl) != 4 {
		t.Fatalf("blame %+v %v", bl, err)
	}
	if bl[3].SHA == bl[0].SHA {
		t.Fatalf("line 4 should come from a later commit: %+v", bl)
	}
}
