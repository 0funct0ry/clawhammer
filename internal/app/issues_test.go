package app

import (
	"bytes"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/output"
)

func TestIssuesAPI(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "visibility": "public"}, cookie, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	base := "/api/v1/repos/boss/atlas-api"
	// Default labels are seeded on creation.
	r := e.do("GET", base+"/labels", nil, cookie, "")
	if ls, _ := r.json()["labels"].([]any); len(ls) != 8 {
		t.Fatalf("default labels: %s", r.Body.String())
	}
	mk := func(title, body string, labels ...string) map[string]any {
		r := e.do("POST", base+"/issues", map[string]any{"title": title, "body": body, "labels": labels}, cookie, csrf)
		if r.Code != 201 {
			t.Fatal(r.Code, r.Body.String())
		}
		return r.json()
	}
	a := mk("Retry logic is flaky", "timeouts when upstream is slow", "bug")
	b := mk("Docs typo", "fix #1 in the readme")
	if a["number"].(float64) != 1 || b["number"].(float64) != 2 {
		t.Fatalf("numbers %v %v", a["number"], b["number"])
	}
	if r := e.do("POST", base+"/issues", map[string]any{"title": ""}, cookie, csrf); r.Code != 422 {
		t.Fatalf("empty title: %d", r.Code)
	}
	// Search.
	r = e.do("GET", base+"/issues?q="+url.QueryEscape(`is:open label:bug "slow"`), nil, cookie, "")
	if got := r.json()["issues"].([]any); len(got) != 1 {
		t.Fatalf("search: %s", r.Body.String())
	}
	r = e.do("GET", "/api/v1/search/issues?q="+url.QueryEscape("lease:held"), nil, cookie, "")
	if got := r.json()["issues"].([]any); len(got) != 0 {
		t.Fatalf("lease:held must be empty: %s", r.Body.String())
	}
	// Assign, comment, react, close, reopen.
	if r := e.do("PATCH", base+"/issues/1", map[string]any{"assignees": []string{"boss"}}, cookie, csrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	r = e.do("GET", "/api/v1/search/issues?q="+url.QueryEscape("assignee:@me"), nil, cookie, "")
	if got := r.json()["issues"].([]any); len(got) != 1 {
		t.Fatalf("assignee:@me: %s", r.Body.String())
	}
	cr := e.do("POST", base+"/issues/1/comments", map[string]any{"body": "see #2 and @boss"}, cookie, csrf)
	if cr.Code != 201 || !strings.Contains(cr.json()["body_html"].(string), "/boss/atlas-api/issues/2") {
		t.Fatal(cr.Code, cr.Body.String())
	}
	if r := e.do("POST", base+"/issues/1/reactions", map[string]any{"emoji": "🎉"}, cookie, csrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/issues/1/reactions", map[string]any{"emoji": "x"}, cookie, csrf); r.Code != 422 {
		t.Fatal(r.Code)
	}
	if r := e.do("PATCH", base+"/issues/1", map[string]any{"state": "closed", "state_reason": "not_planned"}, cookie, csrf); r.Code != 200 || r.json()["state"] != "closed" {
		t.Fatal(r.Code, r.Body.String())
	}
	d := e.do("GET", base+"/issues/1", nil, "", "").json() // anonymous read of a public repo
	if d["comment_count"].(float64) != 1 || len(d["comments"].([]any)) != 3 {
		t.Fatalf("timeline: %v", d)
	}
	// Stale If-Match.
	r = e.req("PATCH", base+"/issues/1", map[string]any{"title": "x"}, map[string]string{"If-Match": `"bogus"`, "Cookie": "cwh_session=" + cookie, "X-Clawhammer-CSRF": csrf})
	if r.Code != 412 {
		t.Fatalf("stale: %d", r.Code)
	}
	// Anonymous cannot write.
	if r := e.do("POST", base+"/issues", map[string]any{"title": "x"}, "", ""); r.Code != 401 {
		t.Fatal(r.Code)
	}
}

func TestIssueClosedByCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api"}, cookie, csrf)
	base := "/api/v1/repos/boss/atlas-api"
	e.do("POST", base+"/issues", map[string]any{"title": "first"}, cookie, csrf)
	e.do("POST", base+"/issues", map[string]any{"title": "second"}, cookie, csrf)
	rw := e.newPAT(cookie, csrf, "rw", "repo:read", "repo:write")
	u, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	u.User = url.UserPassword("boss", rw)
	work := t.TempDir()
	mustGit(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "Fix the thing\n\nFixes #1")
	// A feature branch does not close anything.
	mustGit(t, work, "push", "-q", u.String(), "main:refs/heads/feature")
	if s := e.do("GET", base+"/issues/1", nil, cookie, "").json()["state"]; s != "open" {
		t.Fatalf("feature push closed the issue: %v", s)
	}
	mustGit(t, work, "push", "-q", u.String(), "main")
	d := e.do("GET", base+"/issues/1", nil, cookie, "").json()
	if d["state"] != "closed" || d["state_reason"] != "completed" {
		t.Fatalf("not closed by commit: %v", d)
	}
	if e.do("GET", base+"/issues/2", nil, cookie, "").json()["state"] != "open" {
		t.Fatal("issue 2 must stay open")
	}
}

func TestIssueCLIClient(t *testing.T) {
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
	if err := client.RepoCreate(ctx, "", client.RepoCreateParams{Name: "atlas-api"}, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	repo := "boss/atlas-api"
	out.Reset()
	if err := client.IssueCreate(ctx, "", repo, client.IssueCreateOptions{Title: "Retry is flaky", Labels: []string{"bug"}}, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "Created #1") {
		t.Fatal(err, out.String())
	}
	if err := client.IssueLabel(ctx, "", repo, 1, []string{"help wanted"}, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	if err := client.IssueComment(ctx, "", repo, 1, "on it", &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := client.IssueList(ctx, "", repo, client.IssueListOptions{Labels: []string{"help wanted"}, Search: "retry"}, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "#1\topen\tRetry is flaky\tbug,help wanted") {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := client.IssueView(ctx, "", repo, 1, false, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "on it") {
		t.Fatal(err, out.String())
	}
	if err := client.IssueClose(ctx, "", repo, 1, "not_planned", "", &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := client.IssueList(ctx, "", repo, client.IssueListOptions{State: "open"}, &out, output.Options{}); err != nil || strings.TrimSpace(out.String()) != "" {
		t.Fatalf("closed issue must not list as open: %q %v", out.String(), err)
	}
	if err := client.IssueReopen(ctx, "", repo, 1, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
}
