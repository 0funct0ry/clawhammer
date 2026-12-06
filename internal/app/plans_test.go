package app

import (
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestPlansDemo is the M23 demo: scout is refused before a Plan is approved (plan.required), proposes a
// Plan, gets "request changes", revises, is approved, pushes within scope (test files ride the slack),
// is refused for an out-of-scope file (plan.scope), and attaches a redacted Trajectory to its PR.
func TestPlansDemo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnvWith(t, "invite", agentsOn)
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
	if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": "scout", "provider": "anthropic", "model": "claude"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	sec := e.do("POST", "/api/v1/agents/scout/tokens", map[string]any{"name": "t", "scopes": []string{"repo:read", "repo:write", "issues:write"}}, boss, bcsrf).json()["secret"].(string)
	if r := e.do("PUT", base+"/collaborators/scout", map[string]any{"role": "write"}, boss, bcsrf); r.Code >= 300 {
		t.Fatal(r.Code, r.Body.String())
	}
	hdr := map[string]string{"Authorization": "Bearer " + sec}
	scoutURL, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	scoutURL.User = url.UserPassword("scout", sec)
	if r := e.req("PUT", base+"/policy", map[string]any{"tier": "act", "require": map[string]any{"plan_before_code": true}},
		map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": bcsrf, "If-Match": "0", "Content-Type": "application/json"}); r.Code != 200 {
		t.Fatalf("policy: %d %s", r.Code, r.Body.String())
	}
	commit := func(msg string) {
		t.Helper()
		mustGit(t, work, "add", ".")
		mustGit(t, work, "commit", "-q", "-m", msg+"\n\nGenerated-by: scout (anthropic/claude)")
	}
	branch := "HEAD:refs/heads/agent/scout/1-retry"
	put("src/app.go", "package src\n// fix\n")
	commit("fix")

	// 1. Push before any Plan is refused.
	if out, err := gitIn(t, work, "push", scoutURL.String(), branch); err == nil || !strings.Contains(out, "plan.required") {
		t.Fatalf("push before plan: %v\n%s", err, out)
	}
	// 2. Propose, request changes, revise, approve.
	plan := map[string]any{"summary": "Fix retry", "approach": "off by one",
		"files": []map[string]any{{"path": "src/app.go", "change": "modify", "reason": "fix"}, {"path": "src/extra.go", "change": "add"}}}
	if r := e.req("POST", base+"/issues/1/plans", plan, hdr); r.Code != 201 {
		t.Fatalf("propose: %d %s", r.Code, r.Body.String())
	}
	if r := e.req("POST", base+"/issues/1/plans/decision", map[string]any{"decision": "approve"}, hdr); r.Code != 403 {
		t.Fatalf("agent must not decide: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/issues/1/plans/decision", map[string]any{"decision": "request_changes"}, boss, bcsrf); r.Code != 422 {
		t.Fatalf("note required: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("GET", "/api/v1/plans/awaiting", nil, boss, ""); r.Code != 200 || !strings.Contains(r.Body.String(), "retry is flaky") {
		t.Fatalf("awaiting: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/issues/1/plans/decision", map[string]any{"decision": "request_changes", "note": "drop extra.go"}, boss, bcsrf); r.Code != 200 {
		t.Fatalf("request changes: %d %s", r.Code, r.Body.String())
	}
	if out, err := gitIn(t, work, "push", scoutURL.String(), branch); err == nil || !strings.Contains(out, "plan.required") {
		t.Fatalf("push with changes requested: %v\n%s", err, out)
	}
	plan["files"] = []map[string]any{{"path": "src/app.go", "change": "modify"}}
	if r := e.req("POST", base+"/issues/1/plans", plan, hdr); r.Code != 201 || !strings.Contains(r.Body.String(), `"revision":2`) {
		t.Fatalf("revise: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/issues/1/plans/decision", map[string]any{"decision": "approve", "revision": 1}, boss, bcsrf); r.Code != 409 {
		t.Fatalf("stale revision: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/issues/1/plans/decision", map[string]any{"decision": "approve", "revision": 2}, boss, bcsrf); r.Code != 200 {
		t.Fatalf("approve: %d %s", r.Code, r.Body.String())
	}
	// 3. In-scope push (plus a test file via plan_slack) is accepted.
	put("src/app_test.go", "package src\n")
	commit("tests")
	if out, err := gitIn(t, work, "push", scoutURL.String(), branch); err != nil {
		t.Fatalf("in-scope push: %v\n%s", err, out)
	}
	// 4. A file outside the Plan is refused with the list of extras.
	put("src/other.go", "package src\n")
	commit("other")
	if out, err := gitIn(t, work, "push", scoutURL.String(), branch); err == nil || !strings.Contains(out, "plan.scope") || !strings.Contains(out, "src/other.go") {
		t.Fatalf("out-of-scope push: %v\n%s", err, out)
	}
	if r := e.do("GET", base+"/issues/1/plans", nil, boss, ""); r.Code != 200 || strings.Count(r.Body.String(), `"revision"`) != 2 {
		t.Fatalf("revisions: %d %s", r.Code, r.Body.String())
	}
	// 5. Open a PR and attach a redacted Trajectory.
	mustGit(t, work, "reset", "-q", "--hard", "HEAD~1")
	if out, err := gitIn(t, work, "push", "-f", scoutURL.String(), branch); err != nil {
		t.Fatalf("reset push: %v\n%s", err, out)
	}
	pr := e.req("POST", base+"/pulls", map[string]any{"head": "agent/scout/1-retry", "title": "Fix retry", "body": "Fixes #1"}, hdr)
	if pr.Code != 201 {
		t.Fatalf("open PR: %d %s", pr.Code, pr.Body.String())
	}
	jsonl := `{"schema":"clawhammer.trajectory/v1","agent":"scout","client":"claude-code","started_at":"2026-11-21T09:12:03Z"}
{"t":0,"kind":"note","title":"Read issue"}
{"t":9000,"kind":"command","title":"curl -H 'token=abcd1234efgh' x","data":{"exit":0}}
{"t":21000,"kind":"test","title":"all passed"}
`
	up := httptest.NewRequest("PUT", base+"/pulls/2/trajectory", strings.NewReader(jsonl))
	up.Header.Set("Authorization", "Bearer "+sec)
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, up)
	if w.Code != 201 || !strings.Contains(w.Body.String(), `"commands":1`) {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	g := e.do("GET", base+"/pulls/2/trajectory", nil, boss, "")
	if g.Code != 200 || strings.Contains(g.Body.String(), "abcd1234efgh") || !strings.Contains(g.Body.String(), "[REDACTED]") {
		t.Fatalf("trajectory not redacted: %d %s", g.Code, g.Body.String())
	}
}
