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

// signInAs creates (as admin) and signs in a plain user, returning cookie and csrf.
func (e *env) signInAs(adminCookie, adminCSRF, name string) (string, string) {
	e.t.Helper()
	if w := e.do("POST", "/api/v1/admin/users", map[string]any{"username": name, "email": name + "@x.io", "password": "long enough pw"}, adminCookie, adminCSRF); w.Code != 201 {
		e.t.Fatal(w.Code, w.Body.String())
	}
	r := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": name, "password": "long enough pw"}, "", "")
	if r.Code != 200 {
		e.t.Fatal(r.Code, r.Body.String())
	}
	return r.cookie(), r.json()["csrf"].(string)
}

func TestOrganizationsAndAccess(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")

	// Slug namespace is shared between users and Organizations.
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "tom"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("org named like a user must conflict", w.Code)
	}
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "northwind", "display_name": "Northwind"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/auth/register", map[string]any{"username": "northwind"}, "", ""); w.Code == 201 {
		t.Fatal("user named like an org must not register")
	}

	// Only owners manage members; the last owner cannot be removed.
	if w := e.do("PUT", "/api/v1/orgs/northwind/members/tom", map[string]any{"role": "member"}, tom, tcsrf); w.Code != 403 {
		t.Fatal("non-owner must not add members", w.Code)
	}
	if w := e.do("PUT", "/api/v1/orgs/northwind/members/tom", map[string]any{"role": "member"}, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("DELETE", "/api/v1/orgs/northwind/members/sarah", nil, sarah, scsrf); w.Code != 409 {
		t.Fatal("last owner removal must fail", w.Code)
	}

	// A private Organization Repository is invisible to a plain member until granted.
	if w := e.do("POST", "/api/v1/orgs/northwind/repos", map[string]any{"name": "atlas-api", "visibility": "private"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/northwind/atlas-api", nil, tom, ""); w.Code != 404 {
		t.Fatal("member has no implicit private access", w.Code)
	}
	e.do("POST", "/api/v1/orgs/northwind/teams", map[string]any{"slug": "backend", "default_role": "write"}, sarah, scsrf)
	e.do("PUT", "/api/v1/orgs/northwind/teams/backend/members/tom", nil, sarah, scsrf)
	if w := e.do("PUT", "/api/v1/repos/northwind/atlas-api/teams/backend", map[string]any{"role": "write"}, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/northwind/atlas-api", nil, tom, ""); w.Code != 200 {
		t.Fatal("team grant must give read", w.Code)
	}
	// Write via the Team, but no admin: collaborators cannot be managed by tom.
	if w := e.do("PUT", "/api/v1/repos/northwind/atlas-api/collaborators/boss", map[string]any{"role": "read"}, tom, tcsrf); w.Code != 403 {
		t.Fatal(w.Code)
	}

	// internal is readable by any signed-in user, not anonymous.
	if w := e.do("PATCH", "/api/v1/repos/northwind/atlas-api", map[string]any{"visibility": "internal"}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	e.do("DELETE", "/api/v1/repos/northwind/atlas-api/teams/backend", nil, sarah, scsrf)
	if w := e.do("GET", "/api/v1/repos/northwind/atlas-api", nil, tom, ""); w.Code != 200 {
		t.Fatal("internal readable when signed in", w.Code)
	}
	if w := e.do("GET", "/api/v1/repos/northwind/atlas-api", nil, "", ""); w.Code != 404 {
		t.Fatal("internal hidden from anonymous", w.Code)
	}

	// member_create=false stops members creating Repositories.
	f := false
	if w := e.do("PATCH", "/api/v1/orgs/northwind", map[string]any{"member_create": f}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/orgs/northwind/repos", map[string]any{"name": "x"}, tom, tcsrf); w.Code != 403 {
		t.Fatal("member_create=false must refuse", w.Code)
	}

	// Rename leaves a redirect that still resolves.
	if w := e.do("POST", "/api/v1/orgs/northwind/rename", map[string]any{"slug": "contoso"}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/northwind/atlas-api", nil, sarah, ""); w.Code != 200 {
		t.Fatal("old owner slug must redirect", w.Code)
	}
	if w := e.do("GET", "/api/v1/owners/northwind", nil, sarah, ""); w.Code != 200 || w.json()["redirect_to"] != "contoso" {
		t.Fatal("owners lookup must report redirect", w.Code, w.Body.String())
	}
}

func TestTeamGrantedPushOverGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	srv := httptest.NewServer(e.h)
	defer srv.Close()

	e.do("POST", "/api/v1/orgs", map[string]any{"slug": "northwind"}, sarah, scsrf)
	e.do("PUT", "/api/v1/orgs/northwind/members/tom", nil, sarah, scsrf)
	e.do("POST", "/api/v1/orgs/northwind/repos", map[string]any{"name": "atlas-api", "visibility": "private"}, sarah, scsrf)
	e.do("POST", "/api/v1/orgs/northwind/teams", map[string]any{"slug": "backend"}, sarah, scsrf)
	e.do("PUT", "/api/v1/orgs/northwind/teams/backend/members/tom", nil, sarah, scsrf)
	pat := e.newPAT(tom, tcsrf, "rw", "repo:read", "repo:write")

	remote := func(path string) string {
		u, _ := url.Parse(srv.URL + path)
		u.User = url.UserPassword("tom", pat)
		return u.String()
	}
	dir := t.TempDir()
	mustGit(t, dir, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, dir, "add", ".")
	mustGit(t, dir, "commit", "-m", "first")

	if _, err := gitIn(t, dir, "push", remote("/northwind/atlas-api.git"), "main"); err == nil {
		t.Fatal("push without a grant must fail")
	}
	e.do("PUT", "/api/v1/repos/northwind/atlas-api/teams/backend", map[string]any{"role": "write"}, sarah, scsrf)
	mustGit(t, dir, "push", remote("/northwind/atlas-api.git"), "main")

	// Transfer keeps old clone URLs working through the redirect.
	if w := e.do("POST", "/api/v1/repos/northwind/atlas-api/transfer", map[string]any{"owner": "sarah"}, sarah, scsrf); w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/northwind/atlas-api/transfer/accept", nil, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	e.do("PUT", "/api/v1/repos/sarah/atlas-api/collaborators/tom", map[string]any{"role": "read"}, sarah, scsrf)
	mustGit(t, t.TempDir(), "ls-remote", remote("/northwind/atlas-api.git"))
}

func TestUnknownMemberAndUserSuggestions(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	e.signInAs(boss, bcsrf, "samantha")
	e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, sarah, scsrf)

	w := e.do("PUT", "/api/v1/orgs/acme/members/toute", map[string]any{"role": "member"}, sarah, scsrf)
	if w.Code != 404 || w.json()["rule"] != "user.not_found" {
		t.Fatal("unknown user must be 404 user.not_found", w.Code, w.Body.String())
	}
	if d, _ := w.json()["detail"].(string); !strings.Contains(d, "toute") || !strings.Contains(d, "invite") {
		t.Fatal("message must name the user and suggest an action:", d)
	}

	if w := e.do("GET", "/api/v1/users?q=sa", nil, sarah, ""); w.Code != 200 {
		t.Fatal(w.Code)
	} else if us, _ := w.json()["users"].([]any); len(us) != 2 {
		t.Fatal("expected sarah and samantha", w.Body.String())
	}
	if w := e.do("GET", "/api/v1/users?q=", nil, sarah, ""); len(w.json()["users"].([]any)) != 0 {
		t.Fatal("empty prefix must return nothing")
	}
	if w := e.do("GET", "/api/v1/users?q=sa", nil, "", ""); w.Code != 401 {
		t.Fatal("anonymous must not search users", w.Code)
	}
}

func TestDeleteRepository(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "doomed"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("DELETE", "/api/v1/repos/sarah/doomed", nil, tom, tcsrf); w.Code != 403 && w.Code != 404 {
		t.Fatal("non-admin must not delete", w.Code)
	}
	if w := e.do("DELETE", "/api/v1/repos/sarah/doomed", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/sarah/doomed", nil, sarah, ""); w.Code != 404 {
		t.Fatal("deleted repo must 404", w.Code)
	}
}

func TestOrgLabelsAPI(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/orgs/acme/labels", map[string]any{"name": "bug", "color": "#D73A4A"}, tom, tcsrf); w.Code != 403 {
		t.Fatal("non-owner must not create", w.Code)
	}
	if w := e.do("POST", "/api/v1/orgs/acme/labels", map[string]any{"name": "bug", "color": "#D73A4A"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/orgs/acme/labels", map[string]any{"name": "BUG"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("case-insensitive duplicate must conflict", w.Code)
	}
	if w := e.do("PATCH", "/api/v1/orgs/acme/labels/bug", map[string]any{"name": "defect", "color": "000000"}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w := e.do("GET", "/api/v1/orgs/acme/labels", nil, tom, "")
	if w.Code != 200 || len(w.json()["labels"].([]any)) != 1 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("DELETE", "/api/v1/orgs/acme/labels/defect", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
}

func TestPinsAndContributions(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	names := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7"}
	for _, n := range names {
		if w := e.do("POST", "/api/v1/repos", map[string]any{"name": n, "visibility": "public"}, sarah, scsrf); w.Code != 201 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for _, n := range names[:6] {
		if w := e.do("PUT", "/api/v1/user/pins/sarah/"+n, nil, sarah, scsrf); w.Code != 204 {
			t.Fatal(n, w.Code, w.Body.String())
		}
	}
	if w := e.do("PUT", "/api/v1/user/pins/sarah/a7", nil, sarah, scsrf); w.Code != 409 {
		t.Fatal("seventh pin must conflict", w.Code)
	}
	if w := e.do("PUT", "/api/v1/user/pins/sarah/a1", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal("re-pinning is a no-op", w.Code)
	}
	if w := e.do("DELETE", "/api/v1/user/pins/sarah/a1", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	w := e.do("GET", "/api/v1/users/sarah/pins", nil, "", "")
	if w.Code != 200 || len(w.json()["repos"].([]any)) != 5 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/sarah/a2/issues", map[string]any{"title": "first"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = e.do("GET", "/api/v1/users/sarah/contributions", nil, "", "")
	days, _ := w.json()["days"].([]any)
	if w.Code != 200 || len(days) != 1 || days[0].(map[string]any)["Issues"].(float64) != 1 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/users/nobody/contributions", nil, "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestRepoFeaturesAndPullTemplate(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "app", "visibility": "public"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	w := e.do("GET", "/api/v1/repos/sarah/app/features", nil, tom, "")
	if w.Code != 200 || w.json()["issues"] != true || w.json()["pipelines"] != true {
		t.Fatal("features default to on", w.Body.String())
	}
	body := map[string]any{"issues": false, "pulls": true, "releases": true, "pipelines": false}
	if w := e.do("PUT", "/api/v1/repos/sarah/app/features", body, tom, tcsrf); w.Code != 403 {
		t.Fatal("non-admin must be refused", w.Code)
	}
	if w := e.do("PUT", "/api/v1/repos/sarah/app/features", body, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/sarah/app/features", nil, "", ""); w.json()["issues"] != false || w.json()["pulls"] != true {
		t.Fatal(w.Body.String())
	}

	for _, path := range []string{"issues", "issues/1"} {
		w := e.do("GET", "/api/v1/repos/sarah/app/"+path, nil, "", "")
		if w.Code != 404 || w.json()["rule"] != "feature.disabled" {
			t.Fatal("issues switched off must 404", path, w.Code, w.Body.String())
		}
	}
	if w := e.do("POST", "/api/v1/repos/sarah/app/issues", map[string]any{"title": "x"}, sarah, scsrf); w.Code != 404 {
		t.Fatal("issue create must 404", w.Code)
	}
	for _, path := range []string{"labels", "milestones", "pulls", "pulls/template", "pulls/settings"} {
		if w := e.do("GET", "/api/v1/repos/sarah/app/"+path, nil, "", ""); w.Code != 200 {
			t.Fatal("still reachable", path, w.Code)
		}
	}
	if w := e.do("PUT", "/api/v1/repos/sarah/app/features", map[string]any{"issues": true, "pulls": false, "releases": true, "pipelines": false}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := e.do("GET", "/api/v1/repos/sarah/app/pulls", nil, "", ""); w.Code != 404 || w.json()["rule"] != "feature.disabled" {
		t.Fatal("pulls switched off must 404", w.Code)
	}
	if w := e.do("GET", "/api/v1/repos/sarah/app/issues", nil, "", ""); w.Code != 200 {
		t.Fatal("issues back on", w.Code)
	}
	if w := e.do("PUT", "/api/v1/repos/sarah/app/features", body, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code)
	}

	set := map[string]any{"merge_strategies": []string{"squash"}, "delete_branch_on_merge": true, "template": "## Summary\n"}
	if w := e.do("PUT", "/api/v1/repos/sarah/app/pulls/settings", set, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/sarah/app/pulls/template", nil, "", ""); w.json()["body"] != "## Summary\n" {
		t.Fatal(w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/sarah/app/pulls/settings", nil, "", ""); w.json()["template"] != "## Summary\n" || w.json()["delete_branch_on_merge"] != true {
		t.Fatal(w.Body.String())
	}
}
