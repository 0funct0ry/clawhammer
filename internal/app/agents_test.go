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

	"github.com/0funct0ry/clawhammer/internal/config"
)

func agentsOn(c *config.Config) { c.Agents.Enabled = true }

// TestAgentLifecycleAndTrailerEnforcement drives the whole slice over HTTP: create an Agent, give it an
// Agent token, grant it access, push with and without a Generated-by trailer, see the audit trail,
// then pause it and check that its credentials stop working.
func TestAgentLifecycleAndTrailerEnforcement(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnvWith(t, "invite", agentsOn)
	boss, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "private"}, boss, csrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": "scout", "client": "claude-code", "provider": "anthropic", "model": "claude"}, boss, csrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": "scout"}, boss, csrf); r.Code != 409 {
		t.Fatalf("duplicate: %d", r.Code)
	}
	tr := e.do("POST", "/api/v1/agents/scout/tokens", map[string]any{"name": "laptop"}, boss, csrf)
	if tr.Code != 201 {
		t.Fatal(tr.Code, tr.Body.String())
	}
	secret := tr.json()["secret"].(string)
	if !strings.HasPrefix(secret, "cwh_agt_") {
		t.Fatalf("secret %q", secret)
	}
	// Agents cannot manage anything with their token, and cannot use a web session.
	if r := e.req("POST", "/api/v1/agents/scout/tokens", map[string]any{"name": "x"}, map[string]string{"Authorization": "Bearer " + secret}); r.Code != 403 {
		t.Fatalf("agent token managing tokens: %d", r.Code)
	}
	// No grant yet: the Agent does not see a private repository.
	u, _ := url.Parse(srv.URL + "/boss/atlas.git")
	u.User = url.UserPassword("scout", secret)
	work := t.TempDir()
	mustGit(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "no trailer")
	if out, err := gitIn(t, work, "push", u.String(), "main"); err == nil {
		t.Fatalf("push without a grant must fail:\n%s", out)
	}
	if r := e.do("PUT", "/api/v1/repos/boss/atlas/collaborators/scout", map[string]any{"role": "write"}, boss, csrf); r.Code >= 300 {
		t.Fatal(r.Code, r.Body.String())
	}
	// M21: the default policy keeps Agents off main; this Repository lets scout push anything to main.
	if r := e.req("PUT", "/api/v1/repos/boss/atlas/policy", map[string]any{"tier": "act", "branches": map[string]any{"push_allow": []string{"main"}}, "paths": map[string]any{"allow": []string{"**"}, "protected": []string{}}},
		map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": csrf, "If-Match": "0", "Content-Type": "application/json"}); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	out, err := gitIn(t, work, "push", u.String(), "main")
	if err == nil || !strings.Contains(out, "agent.generated_by_required") {
		t.Fatalf("push without trailer must be refused: %v\n%s", err, out)
	}
	mustGit(t, work, "commit", "-q", "--amend", "-m", "with trailer\n\nGenerated-by: scout (anthropic/claude)")
	mustGit(t, work, "push", "-q", u.String(), "main")
	// A trailer naming someone else is not accepted.
	if err := os.WriteFile(filepath.Join(work, "b.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "other\n\nGenerated-by: rival (x/y)")
	if out, err := gitIn(t, work, "push", u.String(), "main"); err == nil || !strings.Contains(out, "agent.generated_by_required") {
		t.Fatalf("mismatched trailer must be refused: %v\n%s", err, out)
	}
	// The pushed commit exposes the trailer for the badge.
	c := e.do("GET", "/api/v1/repos/boss/atlas/commits?ref=main", nil, boss, "")
	if c.Code != 200 || !strings.Contains(c.Body.String(), "scout") {
		t.Fatalf("commits: %d %s", c.Code, c.Body.String())
	}
	// The Agent's writes are audited on behalf of the Sponsor, and the log can be filtered.
	a := e.do("GET", "/api/v1/admin/audit?sponsor=boss&actor=scout", nil, boss, "")
	if a.Code != 200 || !strings.Contains(a.Body.String(), `"on_behalf_of":"boss"`) {
		t.Fatalf("audit: %d %s", a.Code, a.Body.String())
	}
	// /whoami-style identity through REST, then pause.
	if r := e.req("GET", "/api/v1/user", nil, map[string]string{"Authorization": "Bearer " + secret}); r.Code != 200 || !strings.Contains(r.Body.String(), `"kind":"agent"`) {
		t.Fatalf("user as agent: %d %s", r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/agents/scout/pause", nil, boss, csrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if out, err := gitIn(t, work, "push", u.String(), "main"); err == nil {
		t.Fatalf("paused agent must not push:\n%s", out)
	}
	if r := e.req("GET", "/api/v1/user", nil, map[string]string{"Authorization": "Bearer " + secret}); r.Code != 423 {
		t.Fatalf("paused agent API: %d", r.Code)
	}
}

// TestAgentRoutesAbsentWhenOff sweeps every Agent route and checks it answers 404 while agents.enabled is false.
func TestAgentRoutesAbsentWhenOff(t *testing.T) {
	e := newEnv(t, "invite")
	boss, csrf := e.setup()
	for _, rt := range []struct{ m, p string }{
		{"GET", "/api/v1/user/agents"}, {"POST", "/api/v1/user/agents"}, {"PUT", "/api/v1/user/agent-settings"},
		{"GET", "/api/v1/orgs/acme/agents"}, {"POST", "/api/v1/orgs/acme/agents"}, {"PUT", "/api/v1/orgs/acme/agent-settings"},
		{"GET", "/api/v1/agents/scout"}, {"PATCH", "/api/v1/agents/scout"}, {"DELETE", "/api/v1/agents/scout"},
		{"POST", "/api/v1/agents/scout/pause"}, {"POST", "/api/v1/agents/scout/resume"},
		{"GET", "/api/v1/agents/scout/tokens"}, {"POST", "/api/v1/agents/scout/tokens"},
		{"DELETE", "/api/v1/agents/scout/tokens/x"}, {"POST", "/api/v1/agents/scout/ssh-keys"},
		{"GET", "/api/v1/principals/scout"},
	} {
		r := e.do(rt.m, rt.p, map[string]any{}, boss, csrf)
		if r.Code != 404 {
			t.Errorf("%s %s: %d %s", rt.m, rt.p, r.Code, r.Body.String())
		}
	}
	if m := e.do("GET", "/api/v1/meta", nil, "", "").json(); m["features"].(map[string]any)["agents"] != false {
		t.Fatalf("meta: %v", m)
	}
	if r := e.req("GET", "/api/v1/user", nil, map[string]string{"Authorization": "Bearer cwh_agt_" + strings.Repeat("a", 32)}); r.Code != 401 {
		t.Fatalf("agent token while off: %d", r.Code)
	}
}

// TestAgentMCPWhoami connects over MCP with an Agent token: whoami reports kind, Sponsor and capabilities.
func TestAgentMCPWhoami(t *testing.T) {
	e := newEnvWith(t, "invite", agentsOn)
	boss, csrf := e.setup()
	ts := httptest.NewServer(e.h)
	t.Cleanup(ts.Close)
	if r := e.do("POST", "/api/v1/user/agents", map[string]any{"slug": "scout", "capabilities": []string{"read", "push"}}, boss, csrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	tr := e.do("POST", "/api/v1/agents/scout/tokens", map[string]any{"name": "mcp"}, boss, csrf)
	cs := mcpClient(t, ts.URL, tr.json()["secret"].(string))
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "whoami"})
	if err != nil || res.IsError {
		t.Fatal(err, res)
	}
	txt := res.Content[0].(*sdk.TextContent).Text
	for _, want := range []string{`"principal":"scout"`, `"kind":"agent"`, `"sponsor":"boss"`, `"capabilities":["read","push"]`, `"agents"`} {
		if !strings.Contains(txt, want) {
			t.Fatalf("missing %s in %s", want, txt)
		}
	}
}
