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

func TestProtectionRules(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	mira, mcsrf := e.signInAs(boss, bcsrf, "mira")
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "visibility": "public"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/atlas-api"
	rw := e.newPAT(boss, bcsrf, "rw", "repo:read", "repo:write", "repo:admin")
	u, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	u.User = url.UserPassword("boss", rw)
	work := t.TempDir()
	put := func(name, content string) {
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustGit(t, work, "init", "-q", "-b", "main")
	put("a.txt", "one\n")
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	mustGit(t, work, "push", "-q", u.String(), "main")

	// Non-admins cannot read or write rules.
	if r := e.do("GET", base+"/protection", nil, mira, mcsrf); r.Code != 403 && r.Code != 404 {
		t.Fatalf("non-admin list: %d", r.Code)
	}
	r := e.do("POST", base+"/protection", map[string]any{"pattern": "main", "rules": map[string]any{
		"require_pr": true, "required_approvals": 1, "block_force_push": true, "block_deletion": true}}, boss, bcsrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/protection", map[string]any{"pattern": "main", "rules": map[string]any{}}, boss, bcsrf); r.Code != 409 {
		t.Fatalf("duplicate: %d", r.Code)
	}
	if m := e.do("GET", base+"/protection/preview?pattern=ma*", nil, boss, "").json()["matches"].([]any); len(m) != 1 || m[0] != "main" {
		t.Fatalf("preview: %v", m)
	}

	// Direct push to main is refused with the protection rule code.
	put("a.txt", "one\ntwo\n")
	mustGit(t, work, "commit", "-q", "-am", "direct")
	out, err := gitIn(t, work, "push", u.String(), "main")
	if err == nil || !strings.Contains(out, "protection.require_pr") {
		t.Fatalf("direct push should be refused: %v\n%s", err, out)
	}
	// Deleting main is refused.
	out, err = gitIn(t, work, "push", u.String(), ":main")
	if err == nil || !strings.Contains(out, "protection.deletion") {
		t.Fatalf("deletion should be refused: %v\n%s", err, out)
	}
	// A feature branch is unprotected, and a PR cannot merge without its approval.
	mustGit(t, work, "checkout", "-q", "-b", "feat")
	mustGit(t, work, "push", "-q", u.String(), "feat")
	if r := e.do("POST", base+"/pulls", map[string]any{"head": "feat", "title": "Two"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	st := e.do("GET", base+"/pulls/1/status", nil, boss, "").json()
	if st["can_merge"] == true {
		t.Fatalf("merge must wait for the approval: %v", st)
	}
	found := false
	for _, rq := range st["requirements"].([]any) {
		found = found || rq.(map[string]any)["code"] == "protection.approvals"
	}
	if !found {
		t.Fatalf("missing approvals requirement: %v", st["requirements"])
	}
	if r := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "squash"}, boss, bcsrf); r.Code != 403 {
		t.Fatalf("merge without approval: %d %s", r.Code, r.Body.String())
	}
	// With the approval of a second User the merge goes through.
	if r := e.do("PUT", base+"/collaborators/mira", map[string]any{"role": "write"}, boss, bcsrf); r.Code != 204 && r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/pulls/1/reviews", map[string]any{"state": "approved"}, mira, mcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "squash"}, boss, bcsrf); r.Code != 200 {
		t.Fatalf("merge after approval: %d %s", r.Code, r.Body.String())
	}
}
