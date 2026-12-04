package release

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func pr(n int, title, slug, kind string, labels ...string) *store.MergedPull {
	return &store.MergedPull{Number: n, Title: title, AuthorSlug: slug, AuthorKind: kind, Labels: labels}
}

func TestCreditAndRender(t *testing.T) {
	if got := Credit("agent", "scout", "Daniel Brooks"); got != "by **scout**, sponsored by Daniel Brooks" {
		t.Fatal(got)
	}
	if got := Credit("user", "ana", ""); got != "by @ana" {
		t.Fatal(got)
	}
	prs := []*store.MergedPull{
		pr(1, "Add widgets", "ana", "user", "Feature"),
		pr(2, "Fix crash", "bob", "user", "bug"),
		pr(3, "Docs", "ana", "user", "documentation"),
		pr(4, "Refactor", "scout", "agent"),
		pr(5, "Internal", "ana", "user", "skip-changelog"),
		pr(6, "Both labels", "ana", "user", "bug", "feature"), // Features wins (first match in order)
	}
	body := RenderNotes(prs, []*store.MergedPull{prs[1]}, []gitengine.CommitDetail{{SHA: "abcdef0123", Message: "tidy\n\nbody"}},
		"http://x/o/r/compare/v1...v2", 0, func(string) string { return "Daniel Brooks" })
	want := []string{
		"## Features\n\n- Add widgets (#1, by @ana)\n- Both labels (#6, by @ana)\n",
		"## Fixes\n\n- Fix crash (#2, by @bob)\n",
		"## Documentation\n\n- Docs (#3, by @ana)\n",
		"## Other changes\n\n- Refactor (#4, by **scout**, sponsored by Daniel Brooks)\n",
		"## New contributors\n\n- @bob made their first contribution in #2\n",
		"<summary>Other commits</summary>",
		"- tidy (abcdef0)",
		"**Full changelog**: http://x/o/r/compare/v1...v2",
	}
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("missing %q in:\n%s", w, body)
		}
	}
	if strings.Contains(body, "Internal") {
		t.Error("skip-changelog PRs are omitted")
	}
	if body != RenderNotes(prs, []*store.MergedPull{prs[1]}, []gitengine.CommitDetail{{SHA: "abcdef0123", Message: "tidy\n\nbody"}},
		"http://x/o/r/compare/v1...v2", 0, func(string) string { return "Daniel Brooks" }) {
		t.Error("output is deterministic")
	}
	if !strings.Contains(RenderNotes(prs[:1], nil, nil, "", 7, nil), "… and 7 more") {
		t.Error("truncation line")
	}
}

func relRow(tag string, pre bool, min int) *store.ReleaseRow {
	t := time.Date(2026, 1, 1, 0, min, 0, 0, time.UTC)
	return &store.ReleaseRow{ID: tag, Tag: tag, Prerelease: pre, PublishedAt: &t}
}

func TestPickPrevious(t *testing.T) {
	rows := []*store.ReleaseRow{relRow("v1.0.0", false, 1), relRow("v1.1.0-rc.1", true, 2), relRow("v1.1.0", false, 3), relRow("v2.0.0", false, 9)}
	yes := func(*store.ReleaseRow) bool { return true }
	if p := PickPrevious("v1.2.0", false, rows, yes); p.Tag != "v1.1.0" {
		t.Fatal("stable: highest lower non-prerelease", p.Tag)
	}
	if p := PickPrevious("v1.1.0", false, rows, yes); p.Tag != "v1.0.0" {
		t.Fatal("stable skips pre-releases", p.Tag)
	}
	if p := PickPrevious("v1.1.0-rc.2", true, rows, yes); p.Tag != "v1.1.0-rc.1" {
		t.Fatal("pre-release may use any published lower", p.Tag)
	}
	if PickPrevious("v0.1.0", false, rows, yes) != nil {
		t.Fatal("no previous means whole history")
	}
	if p := PickPrevious("v3.0.0", false, rows, func(r *store.ReleaseRow) bool { return r.Tag != "v2.0.0" }); p.Tag != "v1.1.0" {
		t.Fatal("must be an ancestor of the target", p.Tag)
	}
}

func TestGenerateNotesRange(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0"}); err != nil {
		t.Fatal(err)
	}
	sig := gitengine.Sig{Name: "D", Email: "d@x.io", When: time.Now()}
	c2, err := e.s.Engine.CommitTree(e.repo.OwnerID, e.repo.ID, e.sha, []gitengine.TreeChange{{Path: "a.txt", Data: []byte("a")}}, sig, sig, "second change")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/heads/main", e.sha, c2); err != nil {
		t.Fatal(err)
	}
	n, err := e.s.GenerateNotes(ctx, e.owner, e.repo, NotesInput{Tag: "v1.1.0"})
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "v1.1.0" || !strings.Contains(n.Body, "second change") || strings.Contains(n.Body, "init") ||
		!strings.Contains(n.Body, "compare/v1.0.0...v1.1.0") {
		t.Fatalf("range is previous..target:\n%s", n.Body)
	}
	if _, err := e.s.GenerateNotes(ctx, e.reader, e.repo, NotesInput{Tag: "v1.1.0"}); err == nil {
		t.Fatal("generating needs write")
	}
}
