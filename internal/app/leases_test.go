package app

import (
	"context"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLeasesDemo is the M22 demo: scout and fixer both try to take Issue #42-style work; only one succeeds,
// the other gets lease.conflict with holder and expiry; pushes by the other Agent are refused, a User is only
// warned; the Lease releases when the PR with `Fixes #N` merges.
func TestLeasesDemo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnvWith(t, "invite", agentsOn)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	e.dep.Store.SetEventHook(e.dep.Bus.Kick)
	go func() { _ = e.dep.Bus.Run(ctx) }()
	e.dep.Leases.Start(ctx, e.dep.Bus)

	boss, bcsrf := e.setup()
	srv := httptest.NewServer(e.h)
	t.Cleanup(srv.Close)
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "visibility": "private"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/atlas-api"
	rw := e.newPAT(boss, bcsrf, "rw", "repo:read", "repo:write", "repo:admin", "issues:write")
	bu, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	bu.User = url.UserPassword("boss", rw)
	work := t.TempDir()
	put := func(name, content string) {
		t.Helper()
		p := filepath.Join(work, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustGit(t, work, "init", "-q", "-b", "main")
	put("src/app.go", "package src\n")
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	mustGit(t, work, "push", "-q", bu.String(), "main")
	if r := e.do("POST", base+"/issues", map[string]any{"title": "retry is flaky"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}

	mkAgent := func(slug string) (string, map[string]string, *url.URL) {
		if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": slug, "provider": "anthropic", "model": "claude"}, boss, bcsrf); r.Code != 201 {
			t.Fatal(r.Code, r.Body.String())
		}
		tr := e.do("POST", "/api/v1/agents/"+slug+"/tokens", map[string]any{"name": "t", "scopes": []string{"repo:read", "repo:write", "issues:write"}}, boss, bcsrf)
		sec := tr.json()["secret"].(string)
		if r := e.do("PUT", base+"/collaborators/"+slug, map[string]any{"role": "write"}, boss, bcsrf); r.Code >= 300 {
			t.Fatal(r.Code, r.Body.String())
		}
		u, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
		u.User = url.UserPassword(slug, sec)
		return sec, map[string]string{"Authorization": "Bearer " + sec}, u
	}
	_, scoutHdr, scoutURL := mkAgent("scout")
	_, fixerHdr, fixerURL := mkAgent("fixer")

	// Both want Issue #1; exactly one wins, the other learns holder and expiry.
	r1 := e.req("POST", base+"/leases", map[string]any{"kind": "issue", "target": "#1", "ttl": "1h", "purpose": "investigate"}, scoutHdr)
	if r1.Code != 201 {
		t.Fatalf("scout claim: %d %s", r1.Code, r1.Body.String())
	}
	r2 := e.req("POST", base+"/leases", map[string]any{"kind": "issue", "target": "1"}, fixerHdr)
	if r2.Code != 409 || !strings.Contains(r2.Body.String(), "lease.conflict") || !strings.Contains(r2.Body.String(), "@scout") || !strings.Contains(r2.Body.String(), "until") {
		t.Fatalf("fixer claim: %d %s", r2.Code, r2.Body.String())
	}
	if r := e.req("POST", base+"/leases", map[string]any{"kind": "issue", "target": "1", "ttl": "9h"}, scoutHdr); r.Code != 422 {
		t.Fatalf("ttl over max: %d", r.Code)
	}
	if r := e.do("GET", base+"/issues?q=lease:held", nil, boss, ""); r.Code != 200 || !strings.Contains(r.Body.String(), "retry is flaky") {
		t.Fatalf("lease:held filter: %d %s", r.Code, r.Body.String())
	}

	commit := func(slug, msg string) {
		t.Helper()
		mustGit(t, work, "add", ".")
		mustGit(t, work, "commit", "-q", "-m", msg+"\n\nGenerated-by: "+slug+" (anthropic/claude)")
	}
	// fixer pushing an Agent branch for the leased Issue is refused.
	put("src/fix.go", "package src\n// fixer\n")
	commit("fixer", "fixer change")
	if out, err := gitIn(t, work, "push", fixerURL.String(), "HEAD:refs/heads/agent/fixer/1-retry"); err == nil || !strings.Contains(out, "lease.conflict") || !strings.Contains(out, "@scout") {
		t.Fatalf("fixer push on leased issue: %v\n%s", err, out)
	}
	// A path Lease protects src/** from the other Agent, but not from the holder.
	if r := e.req("POST", base+"/leases", map[string]any{"kind": "path", "target": "src/**", "ttl": "30m"}, scoutHdr); r.Code != 201 {
		t.Fatalf("scout path claim: %d %s", r.Code, r.Body.String())
	}
	if out, err := gitIn(t, work, "push", fixerURL.String(), "HEAD:refs/heads/agent/fixer/other"); err == nil || !strings.Contains(out, "lease.conflict") {
		t.Fatalf("fixer push on leased path: %v\n%s", err, out)
	}
	// A User is only warned by default.
	out, err := gitIn(t, work, "push", bu.String(), "HEAD:refs/heads/boss/work")
	if err != nil || !strings.Contains(out, "leased by @scout") {
		t.Fatalf("user warning: %v\n%s", err, out)
	}
	// The holder pushes its own branch and opens a PR that fixes the Issue.
	mustGit(t, work, "reset", "-q", "--hard", "HEAD~1")
	put("src/app.go", "package src\n// scout\n")
	commit("scout", "scout fix")
	if out, err := gitIn(t, work, "push", scoutURL.String(), "HEAD:refs/heads/agent/scout/1-retry"); err != nil {
		t.Fatalf("holder push: %v\n%s", err, out)
	}
	if r := e.req("PUT", base+"/policy", map[string]any{"tier": "act"},
		map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": bcsrf, "If-Match": "0", "Content-Type": "application/json"}); r.Code != 200 {
		t.Fatalf("policy: %d %s", r.Code, r.Body.String())
	}
	pr := e.req("POST", base+"/pulls", map[string]any{"head": "agent/scout/1-retry", "title": "Fix retry", "body": "Fixes #1"}, scoutHdr)
	if pr.Code != 201 {
		t.Fatalf("open PR: %d %s", pr.Code, pr.Body.String())
	}
	_ = e.do("POST", base+"/pulls/2/reviews", map[string]any{"state": "approved"}, boss, bcsrf)
	if r := e.do("POST", base+"/pulls/2/merge", map[string]any{"strategy": "squash"}, boss, bcsrf); r.Code != 200 {
		t.Fatalf("merge: %d %s", r.Code, r.Body.String())
	}
	// The Issue Lease releases once the PR merges (the Issue closes and the PR event arrives).
	deadline := time.Now().Add(5 * time.Second)
	for {
		l := e.do("GET", base+"/leases", nil, boss, "").Body.String()
		if !strings.Contains(l, `"target_kind":"issue"`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("issue lease still held after merge: %s", l)
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Now fixer may take a Lease on the Issue's neighbour; an admin can break scout's path Lease.
	list := e.do("GET", base+"/leases", nil, boss, "").Body.String()
	id := between(list, `"id":"`, `"`)
	if r := e.req("POST", base+"/leases/"+id+"/break", nil, fixerHdr); r.Code != 403 {
		t.Fatalf("agent break: %d", r.Code)
	}
	if r := e.do("POST", base+"/leases/"+id+"/break", nil, boss, bcsrf); r.Code != 200 {
		t.Fatalf("admin break: %d %s", r.Code, r.Body.String())
	}
	if r := e.req("POST", base+"/leases", map[string]any{"kind": "path", "target": "src/x.go"}, fixerHdr); r.Code != 201 {
		t.Fatalf("claim after break: %d %s", r.Code, r.Body.String())
	}
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	if i < 0 {
		return ""
	}
	s = s[i+len(a):]
	if j := strings.Index(s, b); j >= 0 {
		return s[:j]
	}
	return s
}
