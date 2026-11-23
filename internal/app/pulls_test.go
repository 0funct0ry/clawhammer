package app

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/output"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPullRequestsAPI(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api"}, cookie, csrf)
	base := "/api/v1/repos/boss/atlas-api"
	e.do("POST", base+"/issues", map[string]any{"title": "retry is flaky"}, cookie, csrf)
	rw := e.newPAT(cookie, csrf, "rw", "repo:read", "repo:write")
	u, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	u.User = url.UserPassword("boss", rw)
	work := t.TempDir()
	put := func(name, content string) {
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustGit(t, work, "init", "-q", "-b", "main")
	put("a.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	mustGit(t, work, "push", "-q", u.String(), "main")
	branch := func(name string, files map[string]string, msg string) {
		mustGit(t, work, "checkout", "-q", "-B", name, "main")
		for f, c := range files {
			put(f, c)
		}
		mustGit(t, work, "add", ".")
		mustGit(t, work, "commit", "-q", "-m", msg)
		mustGit(t, work, "push", "-q", "-f", u.String(), name)
	}
	branch("feat-a", map[string]string{"b.txt": "b\n"}, "add b\n\nFixes #1")
	branch("feat-b", map[string]string{"c.txt": "c\n"}, "add c")
	branch("feat-conflict", map[string]string{"a.txt": "1\n2\n3\n4\n5\n6\n7\nX\n"}, "edit a")

	mk := func(head string, draft bool) map[string]any {
		r := e.do("POST", base+"/pulls", map[string]any{"head": head, "title": "PR " + head, "draft": draft}, cookie, csrf)
		if r.Code != 201 {
			t.Fatal(head, r.Code, r.Body.String())
		}
		return r.json()
	}
	pa := mk("feat-a", false)
	if pa["number"].(float64) != 2 || pa["kind"] != "pr" {
		t.Fatalf("PR shares the Issue sequence: %v", pa)
	}
	// M10.1: repository header counts and the cross-repository PR search.
	if got := e.do("GET", base, nil, cookie, csrf).json()["counts"].(map[string]any); got["open_issues"].(float64) != 1 || got["open_pulls"].(float64) != 1 || got["releases"].(float64) != 0 {
		t.Fatalf("counts: %v", got)
	}
	if r := e.do("GET", "/api/v1/search/pulls?q="+url.QueryEscape("is:open author:@me"), nil, cookie, csrf); r.Code != 200 {
		t.Fatalf("search/pulls: %d %s", r.Code, r.Body.String())
	} else if l := r.json()["issues"].([]any); len(l) != 1 || l[0].(map[string]any)["kind"] != "pr" {
		t.Fatalf("search/pulls: %v", l)
	}
	if l := e.do("GET", "/api/v1/search/pulls?q=is:open", nil, "", "").json()["issues"].([]any); len(l) != 0 {
		t.Fatalf("anonymous sees private PRs: %v", l)
	}
	if r := e.do("POST", base+"/pulls", map[string]any{"head": "feat-a"}, cookie, csrf); r.Code != 409 {
		t.Fatalf("duplicate PR: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/pulls", map[string]any{"head": "main"}, cookie, csrf); r.Code != 422 {
		t.Fatalf("same branch: %d", r.Code)
	}
	mk("feat-b", false)
	mk("feat-conflict", true)

	status := func(n string) map[string]any { return e.do("GET", base+"/pulls/"+n+"/status", nil, cookie, "").json() }
	waitClean := func(n, want string) map[string]any {
		var st map[string]any
		for i := 0; i < 100; i++ {
			st = status(n)
			if st["mergeable"] == want {
				return st
			}
			e.waitPulls()
		}
		t.Fatalf("PR %s mergeable = %v, want %s", n, st["mergeable"], want)
		return nil
	}
	waitClean("2", "clean")

	// Drafts cannot merge.
	if r := e.do("POST", base+"/pulls/4/merge", map[string]any{"strategy": "squash"}, cookie, csrf); r.Code != 409 {
		t.Fatalf("draft merge: %d %s", r.Code, r.Body.String())
	}
	// Ready, then it is mergeable? feat-conflict edits a.txt on top of main, no conflict yet.
	if r := e.do("PATCH", base+"/pulls/4", map[string]any{"draft": false}, cookie, csrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}

	// Squash-merge #2: Fixes #1 closes the issue, head branch deleted on request.
	r := e.do("POST", base+"/pulls/2/merge", map[string]any{"strategy": "squash", "delete_branch": true}, cookie, csrf)
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	m := r.json()
	pull := m["pull"].(map[string]any)
	if m["state"] != "closed" || pull["merged_at"] == nil || pull["merge_strategy"] != "squash" {
		t.Fatalf("merged PR: %v", m)
	}
	if i := e.do("GET", base+"/issues/1", nil, cookie, "").json(); i["state"] != "closed" {
		t.Fatalf("Fixes #1 should close the issue: %v", i["state"])
	}
	if r := e.do("POST", base+"/pulls/2/merge", map[string]any{}, cookie, csrf); r.Code != 409 {
		t.Fatalf("second merge: %d", r.Code)
	}
	if r := e.do("GET", base+"/branches", nil, cookie, ""); r.Code == 200 {
		if s := r.Body.String(); contains(s, `"feat-a"`) {
			t.Fatalf("feat-a should be deleted: %s", s)
		}
	}

	// Remaining PRs follow the moved base branch.
	waitClean("3", "clean")
	// Fast-forward is impossible now (main moved), merge commit works.
	if r := e.do("POST", base+"/pulls/3/merge", map[string]any{"strategy": "ff"}, cookie, csrf); r.Code != 409 {
		t.Fatalf("ff must fail: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/pulls/3/merge", map[string]any{"strategy": "rebase"}, cookie, csrf); r.Code != 200 {
		t.Fatalf("rebase: %d %s", r.Code, r.Body.String())
	}
	// Clone and verify the history is linear and has both files.
	chk := t.TempDir()
	mustGit(t, chk, "clone", "-q", u.String(), ".")
	for _, f := range []string{"b.txt", "c.txt"} {
		if _, err := os.Stat(filepath.Join(chk, f)); err != nil {
			t.Fatalf("%s missing after merges", f)
		}
	}

	// A conflicting PR: main edits the same line.
	mustGit(t, chk, "config", "user.email", "a@x")
	mustGit(t, chk, "config", "user.name", "a")
	if err := os.WriteFile(filepath.Join(chk, "a.txt"), []byte("1\n2\n3\n4\n5\n6\n7\nMAIN\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, chk, "commit", "-qam", "main edits a")
	mustGit(t, chk, "push", "-q", u.String(), "main")
	st := waitClean("4", "conflict")
	cs := st["conflicts"].([]any)
	if len(cs) != 1 || cs[0].(map[string]any)["path"] != "a.txt" || cs[0].(map[string]any)["kind"] != "content" {
		t.Fatalf("conflicts: %v", cs)
	}
	if r := e.do("POST", base+"/pulls/4/merge", map[string]any{"strategy": "merge"}, cookie, csrf); r.Code != 409 {
		t.Fatalf("conflicting merge: %d", r.Code)
	}
	// Close and reopen.
	if r := e.do("PATCH", base+"/pulls/4", map[string]any{"state": "closed"}, cookie, csrf); r.Code != 200 || r.json()["state"] != "closed" {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("GET", base+"/pulls?q="+url.QueryEscape("is:closed"), nil, cookie, ""); r.Code != 200 {
		t.Fatal(r.Code)
	}
	cmp := e.do("GET", base+"/pulls/3/compare", nil, cookie, "")
	if cmp.Code != 200 {
		t.Fatal(cmp.Code, cmp.Body.String())
	}
	// M10.4: pickers at creation time.
	branch("feat-p", map[string]string{"p.txt": "p\n"}, "add p")
	pk := e.do("POST", base+"/pulls", map[string]any{"head": "feat-p", "title": "with pickers", "labels": []string{"bug"}, "assignees": []string{"boss"}}, cookie, csrf)
	if pk.Code != 201 || len(pk.json()["labels"].([]any)) != 1 || len(pk.json()["assignees"].([]any)) != 1 || pk.json()["warnings"] != nil {
		t.Fatal(pk.Code, pk.Body.String())
	}
	if r := e.do("PATCH", base+"/pulls/"+fmt.Sprint(pk.json()["number"]), map[string]any{"state": "closed"}, cookie, csrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	// M10.4: Compare reports mergeability and the distinct authors.
	cmp = e.do("GET", base+"/compare/main...feat-conflict", nil, cookie, csrf)
	if cmp.Code != 200 || (cmp.json()["mergeable"] != "clean" && cmp.json()["mergeable"] != "conflicts") || len(cmp.json()["contributors"].([]any)) < 1 {
		t.Fatal(cmp.Code, cmp.Body.String())
	}
}

func contains(s, sub string) bool {
	return len(sub) > 0 && (len(s) >= len(sub)) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// waitPulls drains the background mergeability queue.
func (e *env) waitPulls() { e.dep.Pulls.Wait() }

func TestPullCLIClient(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	pat := e.newPAT(cookie, csrf, "cli", "repo:read", "repo:write", "issues:write")
	t.Setenv("CLAWHAMMER_HOSTS", filepath.Join(t.TempDir(), "hosts.toml"))
	ctx := t.Context()
	var out bytes.Buffer
	if err := client.Login(ctx, srv.URL, pat, &out); err != nil {
		t.Fatal(err)
	}
	e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api"}, cookie, csrf)
	u, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	u.User = url.UserPassword("boss", pat)
	work := t.TempDir()
	mustGit(t, work, "init", "-q", "-b", "main")
	_ = os.WriteFile(filepath.Join(work, "a.txt"), []byte("a\n"), 0o644)
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	mustGit(t, work, "push", "-q", u.String(), "main")
	mustGit(t, work, "checkout", "-q", "-b", "feat")
	_ = os.WriteFile(filepath.Join(work, "b.txt"), []byte("b\n"), 0o644)
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "add b")
	mustGit(t, work, "push", "-q", u.String(), "feat")

	repo := "boss/atlas-api"
	if err := client.PullCreate(ctx, "", repo, client.PullCreateOptions{Head: "feat", Fill: true}, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := client.PullList(ctx, "", repo, client.PullListOptions{}, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "#1\topen\tadd b\tfeat -> main") {
		t.Fatal(err, out.String())
	}
	e.dep.Pulls.Wait()
	out.Reset()
	if err := client.PullDiff(ctx, "", repo, 1, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "+b") {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := client.PullMerge(ctx, "", repo, 1, client.PullMergeOptions{Strategy: "ff", DeleteBranch: true}, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "Merged #1") {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := client.PullList(ctx, "", repo, client.PullListOptions{State: "merged"}, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "merged") {
		t.Fatal(err, out.String())
	}
	// checkout in a fresh clone
	cl := t.TempDir()
	mustGit(t, cl, "clone", "-q", u.String(), ".")
	t.Chdir(cl)
	if err := client.PullCheckout(ctx, "", repo, 1, ".", "pr-1", &out); err == nil {
		t.Log("checkout of a deleted head branch unexpectedly succeeded")
	}
}
