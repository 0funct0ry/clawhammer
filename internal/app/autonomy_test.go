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

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestAutonomyDemo is the M21 demo: atlas-api in act tier with Dockerfile protected; scout pushes to src/
// (allowed), then to Dockerfile (refused), opens a PR for the Dockerfile change and the PR merges only after a
// User approves. The same rule codes come back over Git, REST and MCP.
func TestAutonomyDemo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnvWith(t, "invite", agentsOn)
	boss, bcsrf := e.setup()
	srv := httptest.NewServer(e.h)
	t.Cleanup(srv.Close) // runs after the MCP session's own cleanup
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
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustGit(t, work, "init", "-q", "-b", "main")
	put("src/app.go", "package src\n")
	put("Dockerfile", "FROM scratch\n")
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	mustGit(t, work, "push", "-q", bu.String(), "main")

	if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": "scout", "provider": "anthropic", "model": "claude"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	tr := e.do("POST", "/api/v1/agents/scout/tokens", map[string]any{"name": "t", "scopes": []string{"repo:read", "repo:write", "issues:write", "mcp"}}, boss, bcsrf)
	secret := tr.json()["secret"].(string)
	if r := e.do("PUT", base+"/collaborators/scout", map[string]any{"role": "write"}, boss, bcsrf); r.Code >= 300 {
		t.Fatal(r.Code, r.Body.String())
	}
	su, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	su.User = url.UserPassword("scout", secret)
	agentHdr := map[string]string{"Authorization": "Bearer " + secret}
	commit := func(msg string) {
		t.Helper()
		mustGit(t, work, "add", ".")
		mustGit(t, work, "commit", "-q", "-m", msg+"\n\nGenerated-by: scout (anthropic/claude)")
	}
	push := func(spec string) (string, error) { return gitIn(t, work, "push", su.String(), spec) }

	// Instance default is the suggest tier: only agent/scout/** is writable.
	put("src/app.go", "package src\n// one\n")
	commit("tweak src")
	if out, err := push("HEAD:refs/heads/fix/src"); err == nil || !strings.Contains(out, "policy.branch") {
		t.Fatalf("suggest tier outside its prefix: %v\n%s", err, out)
	}
	if out, err := push("HEAD:refs/heads/agent/scout/src"); err != nil {
		t.Fatalf("suggest tier on own prefix: %v\n%s", err, out)
	}

	// Set atlas-api to act with Dockerfile protected (If-Match versioning).
	if r := e.do("PUT", base+"/policy", map[string]any{"tier": "act"}, boss, bcsrf); r.Code != 428 {
		t.Fatalf("PUT without If-Match: %d %s", r.Code, r.Body.String())
	}
	put1 := e.req("PUT", base+"/policy", map[string]any{"tier": "act", "paths": map[string]any{"protected": []string{"Dockerfile"}}},
		map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": bcsrf, "If-Match": "0", "Content-Type": "application/json"})
	if put1.Code != 200 {
		t.Fatalf("PUT policy: %d %s", put1.Code, put1.Body.String())
	}
	stale := e.req("PUT", base+"/policy", map[string]any{"tier": "suggest"},
		map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": bcsrf, "If-Match": "0", "Content-Type": "application/json"})
	if stale.Code != 412 {
		t.Fatalf("stale If-Match: %d", stale.Code)
	}
	if r := e.req("PUT", base+"/policy", map[string]any{"tier": "bogus"},
		map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": bcsrf, "If-Match": "1", "Content-Type": "application/json"}); r.Code != 422 {
		t.Fatalf("invalid policy: %d", r.Code)
	}
	// An Agent can never edit its own guardrails.
	if r := e.req("PUT", base+"/policy", map[string]any{"tier": "act"}, map[string]string{"Authorization": "Bearer " + secret, "If-Match": "1"}); r.Code != 403 {
		t.Fatalf("agent edits policy: %d", r.Code)
	}

	// src/ is allowed.
	if out, err := push("HEAD:refs/heads/fix/src"); err != nil {
		t.Fatalf("push to src/ in act tier: %v\n%s", err, out)
	}
	// Dockerfile is refused with the §7.4 message.
	put("Dockerfile", "FROM alpine\n")
	commit("bump base image")
	out, err := push("HEAD:refs/heads/fix/docker")
	if err == nil || !strings.Contains(out, "policy.path.protected") || !strings.Contains(out, "Dockerfile") || !strings.Contains(out, "approved by a User") {
		t.Fatalf("Dockerfile push should be refused: %v\n%s", err, out)
	}
	// A path outside every list is protected too (default-closed), and deny paths are never writable.
	mustGit(t, work, "reset", "-q", "--hard", "HEAD~1")
	put("scripts/run.sh", "echo hi\n")
	commit("script")
	if out, err := push("HEAD:refs/heads/fix/script"); err == nil || !strings.Contains(out, "policy.path.protected") {
		t.Fatalf("default-closed: %v\n%s", err, out)
	}
	mustGit(t, work, "reset", "-q", "--hard", "HEAD~1")
	put("keys/a.pem", "x\n")
	commit("key")
	if out, err := push("HEAD:refs/heads/agent/scout/key"); err == nil || !strings.Contains(out, "policy.path.deny") {
		t.Fatalf("deny path on own branch: %v\n%s", err, out)
	}
	mustGit(t, work, "reset", "-q", "--hard", "HEAD~1")

	// The Dockerfile change goes through a PR from the Agent's own branch.
	put("Dockerfile", "FROM alpine\n")
	commit("bump base image")
	if out, err := push("HEAD:refs/heads/agent/scout/docker"); err != nil {
		t.Fatalf("own branch accepts protected paths: %v\n%s", err, out)
	}
	pr := e.req("POST", base+"/pulls", map[string]any{"head": "agent/scout/docker", "title": "Bump base image"}, agentHdr)
	if pr.Code != 201 {
		t.Fatalf("agent opens PR: %d %s", pr.Code, pr.Body.String())
	}
	// Merge needs a User's approval; the author is the Agent, so boss approves.
	st := e.do("GET", base+"/pulls/1/status", nil, boss, "").json()
	if !strings.Contains(e.do("GET", base+"/pulls/1/status", nil, boss, "").Body.String(), "policy.human_approval") || st["can_merge"] == true {
		t.Fatalf("status should wait for human approval: %v", st)
	}
	if r := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "squash"}, boss, bcsrf); r.Code != 403 || !strings.Contains(r.Body.String(), "policy.human_approval") {
		t.Fatalf("merge before approval: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/pulls/1/reviews", map[string]any{"state": "approved"}, boss, bcsrf); r.Code != 201 {
		t.Fatalf("approve: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "squash"}, boss, bcsrf); r.Code != 200 {
		t.Fatalf("merge after approval: %d %s", r.Code, r.Body.String())
	}

	// REST explain returns the same rule code as the Git refusal.
	ex := e.do("GET", base+"/policy/explain?principal=scout&action=push&ref=fix/x&paths=Dockerfile,src/a.go", nil, boss, "")
	if ex.Code != 200 || !strings.Contains(ex.Body.String(), `"rule":"policy.path.protected"`) || !strings.Contains(ex.Body.String(), `"allow":false`) {
		t.Fatalf("explain: %d %s", ex.Code, ex.Body.String())
	}
	// The denial feed lists what was refused.
	den := e.do("GET", base+"/policy/denials", nil, boss, "")
	if den.Code != 200 || !strings.Contains(den.Body.String(), "policy.path.protected") || !strings.Contains(den.Body.String(), "policy.branch") {
		t.Fatalf("denials: %d %s", den.Code, den.Body.String())
	}
	// MCP: an Agent explains itself and gets identical codes.
	cs := mcpClient(t, srv.URL, secret)
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "policy_explain",
		Arguments: map[string]any{"owner": "boss", "repo": "atlas-api", "action": "push", "ref": "main", "paths": []string{"Dockerfile"}}})
	if err != nil || res.IsError {
		t.Fatal(err, res)
	}
	if txt := res.Content[0].(*sdk.TextContent).Text; !strings.Contains(txt, "policy.branch") {
		t.Fatalf("mcp explain: %s", txt)
	}
	// Over REST an agent in act tier cannot merge unless the policy says so (merge capability is off by default too).
	if r := e.req("POST", base+"/pulls/1/merge", map[string]any{}, agentHdr); r.Code == 200 {
		t.Fatalf("agent merge should be refused: %d", r.Code)
	}
}

// TestAutonomyQuotaAndRunawayGuard drives the api_calls quota to a 429 and shows repeated hits pause the Agent (423).
func TestAutonomyQuotaAndRunawayGuard(t *testing.T) {
	e := newEnvWith(t, "invite", agentsOn)
	boss, bcsrf := e.setup()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "visibility": "private"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": "scout"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	secret := e.do("POST", "/api/v1/agents/scout/tokens", map[string]any{"name": "t"}, boss, bcsrf).json()["secret"].(string)
	// Owner-level default: 2 API calls per hour.
	hdr := map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": bcsrf, "If-Match": "0", "Content-Type": "application/json"}
	if r := e.req("PUT", "/api/v1/user/policy", map[string]any{"quota": map[string]any{"api_calls_per_hour": 2}}, hdr); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	agentHdr := map[string]string{"Authorization": "Bearer " + secret}
	for i := 1; i <= 2; i++ {
		if r := e.req("GET", "/api/v1/user", nil, agentHdr); r.Code != 200 {
			t.Fatalf("call %d: %d %s", i, r.Code, r.Body.String())
		}
	}
	r := e.req("GET", "/api/v1/user", nil, agentHdr)
	if r.Code != 429 || r.Header().Get("Retry-After") == "" || !strings.Contains(r.Body.String(), "quota.api_calls") {
		t.Fatalf("over quota: %d %v %s", r.Code, r.Header(), r.Body.String())
	}
	// Two more hits make three within the hour: the runaway guard pauses the Agent and its token is locked (423).
	for i := 0; i < 2; i++ {
		if r := e.req("GET", "/api/v1/user", nil, agentHdr); r.Code != 429 {
			t.Fatalf("hit %d: %d", i, r.Code)
		}
	}
	r = e.req("GET", "/api/v1/user", nil, agentHdr)
	if r.Code != 423 || !strings.Contains(r.Body.String(), "agent.paused") {
		t.Fatalf("paused agent: %d %s", r.Code, r.Body.String())
	}
	v := e.do("GET", "/api/v1/agents/scout", nil, boss, "").Body.String()
	if !strings.Contains(v, "runaway guard") {
		t.Fatalf("pause reason not shown: %s", v)
	}
	// The Sponsor is notified and can resume it.
	if n := e.do("GET", "/api/v1/user/notifications", nil, boss, "").Body.String(); !strings.Contains(n, "paused") {
		t.Fatalf("sponsor notification: %s", n)
	}
	if r := e.do("POST", "/api/v1/agents/scout/resume", nil, boss, bcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.req("GET", "/api/v1/user", nil, agentHdr); r.Code == 423 {
		t.Fatalf("resumed agent still locked")
	}
}
