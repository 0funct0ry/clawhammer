package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/store"
)

// gitIn runs a real git client (a test-time tool only, SPEC §7.5).
func gitIn(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@x", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@x",
		"GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitIn(t, dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func (e *env) req(method, path string, body any, headers map[string]string) resp {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{w}
}

func (e *env) newPAT(cookie, csrf, name string, scopes ...string) string {
	r := e.do("POST", "/api/v1/user/tokens", map[string]any{"name": name, "scopes": scopes}, cookie, csrf)
	if r.Code != 201 {
		e.t.Fatal(r.Code, r.Body.String())
	}
	return r.json()["secret"].(string)
}

func TestReposAndTokensAPI(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()

	r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "description": "API", "visibility": "private", "readme": true, "gitignore": "go", "license": "mit"}, cookie, csrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	repo := r.json()["repo"].(map[string]any)
	if repo["owner"] != "boss" || repo["empty"] != false || repo["visibility"] != "private" {
		t.Fatalf("%v", repo)
	}
	if got := r.json()["clone"].(map[string]any)["http"]; got != "http://localhost:7420/boss/atlas-api.git" {
		t.Fatal(got)
	}
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "Atlas-API"}, cookie, csrf); w.Code != 409 {
		t.Fatal("duplicate must conflict", w.Code)
	}
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "x", "visibility": "internal"}, cookie, csrf); w.Code != 201 {
		t.Fatal("internal visibility is allowed since M6", w.Code)
	}
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "bad name"}, cookie, csrf); w.Code != 422 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "x"}, cookie, ""); w.Code != 403 {
		t.Fatal("CSRF is enforced for sessions", w.Code)
	}
	e.do("POST", "/api/v1/repos", map[string]any{"name": "empty-one"}, cookie, csrf)
	if w := e.do("GET", "/api/v1/repos/boss/empty-one", nil, cookie, ""); w.json()["repo"].(map[string]any)["empty"] != true {
		t.Fatal(w.Body.String())
	}

	// Private Repositories are invisible to anonymous callers.
	if w := e.do("GET", "/api/v1/repos/boss/atlas-api", nil, "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := e.do("GET", "/api/v1/repos?owner=boss", nil, "", ""); w.Code != 200 || len(w.json()["repos"].([]any)) != 0 {
		t.Fatal(w.Body.String())
	}

	// PAT as Bearer: no CSRF header needed, scopes enforced, tokens cannot mint tokens.
	read := e.newPAT(cookie, csrf, "ro", "repo:read")
	rw := e.newPAT(cookie, csrf, "rw", "repo:read", "repo:write")
	auth := func(s string) map[string]string { return map[string]string{"Authorization": "Bearer " + s} }
	if w := e.req("GET", "/api/v1/repos/boss/atlas-api", nil, auth(read)); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.req("POST", "/api/v1/repos", map[string]any{"name": "viapat"}, auth(read)); w.Code != 403 || w.json()["rule"] != "auth.scope" {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.req("POST", "/api/v1/repos", map[string]any{"name": "viapat"}, auth(rw)); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.req("POST", "/api/v1/user/tokens", map[string]any{"name": "n", "scopes": []string{"repo:read"}}, auth(rw)); w.Code != 403 {
		t.Fatal("tokens must not create tokens", w.Code)
	}
	if w := e.req("GET", "/api/v1/user", nil, auth("cwh_pat_bogus")); w.Code != 401 {
		t.Fatal(w.Code)
	}

	// Token list never reveals secrets; revoke works.
	l := e.do("GET", "/api/v1/user/tokens", nil, cookie, "")
	if strings.Contains(l.Body.String(), read) {
		t.Fatal("secret leaked in list")
	}
	id := l.json()["tokens"].([]any)[0].(map[string]any)["id"].(string)
	if w := e.do("DELETE", "/api/v1/user/tokens/"+id, nil, cookie, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("DELETE", "/api/v1/user/tokens/"+id, nil, cookie, csrf); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/user/tokens", map[string]any{"name": "x", "scopes": []string{"nope"}}, cookie, csrf); w.Code != 422 {
		t.Fatal(w.Code)
	}

	// Update.
	if w := e.do("PATCH", "/api/v1/repos/boss/atlas-api", map[string]any{"visibility": "public", "description": "d2"}, cookie, csrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/boss/atlas-api", nil, "", ""); w.Code != 200 || w.json()["repo"].(map[string]any)["description"] != "d2" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestGitOverHTTP(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	for _, n := range []string{"atlas-api", "open-lib"} {
		vis := "private"
		if n == "open-lib" {
			vis = "public"
		}
		if w := e.do("POST", "/api/v1/repos", map[string]any{"name": n, "visibility": vis}, cookie, csrf); w.Code != 201 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	rw := e.newPAT(cookie, csrf, "rw", "repo:read", "repo:write")
	ro := e.newPAT(cookie, csrf, "ro", "repo:read")
	withAuth := func(secret, repo string) string {
		u, _ := url.Parse(srv.URL + "/boss/" + repo + ".git")
		if secret != "" {
			u.User = url.UserPassword("boss", secret)
		}
		return u.String()
	}

	work := t.TempDir()
	mustGit(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")

	// Push needs write scope.
	if out, err := gitIn(t, work, "push", withAuth(ro, "atlas-api"), "main"); err == nil || !strings.Contains(out, "403") {
		t.Fatalf("read-only token must not push: %v\n%s", err, out)
	}
	if out, err := gitIn(t, work, "push", withAuth("", "atlas-api"), "main"); err == nil {
		t.Fatalf("anonymous push must fail\n%s", out)
	}
	if out, err := gitIn(t, work, "push", withAuth("cwh_pat_"+strings.Repeat("x", 32), "atlas-api"), "main"); err == nil {
		t.Fatalf("bogus token must fail\n%s", out)
	}
	mustGit(t, work, "push", "-q", withAuth(rw, "atlas-api"), "main")

	// pushed_at, size, commit_index and Event bookkeeping.
	r := e.do("GET", "/api/v1/repos/boss/atlas-api", nil, cookie, "")
	repo := r.json()["repo"].(map[string]any)
	if repo["empty"] != false || repo["pushed_at"] == nil {
		t.Fatalf("pushed_at not set: %v", repo)
	}
	st, _ := openTestStore(t, e)
	rid := repo["id"].(string)
	if n, _ := st.Q().CountCommits(t.Context(), rid); n != 1 {
		t.Fatalf("commit_index has %d rows", n)
	}
	if n, _ := st.Q().CountEvents(t.Context(), "push", rid); n != 1 {
		t.Fatalf("push events: %d", n)
	}

	// Clone and fetch with tokens; private repo refuses anonymous with a challenge.
	clone := filepath.Join(t.TempDir(), "c")
	mustGit(t, filepath.Dir(clone), "clone", "-q", withAuth(ro, "atlas-api"), clone)
	if _, err := os.Stat(filepath.Join(clone, "main.go")); err != nil {
		t.Fatal(err)
	}
	if out, err := gitIn(t, filepath.Dir(clone), "clone", "-q", withAuth("", "atlas-api"), filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatalf("anonymous clone of private must fail\n%s", out)
	}
	// The token also works as the user name with an empty password (GitHub and Gitea style).
	req, _ := http.NewRequest("GET", srv.URL+"/boss/atlas-api.git/info/refs?service=git-upload-pack", nil)
	req.SetBasicAuth(ro, "")
	if r, err := http.DefaultClient.Do(req); err != nil || r.StatusCode != 200 {
		t.Fatalf("token as user name: %v %v", r, err)
	}
	req.SetBasicAuth("x", "cwh_pat_"+strings.Repeat("z", 32))
	if r, err := http.DefaultClient.Do(req); err != nil || r.StatusCode != 401 {
		t.Fatalf("bad token must be 401: %v %v", r, err)
	}
	resp, _ := http.Get(srv.URL + "/boss/atlas-api.git/info/refs?service=git-upload-pack")
	if resp.StatusCode != 401 || resp.Header.Get("WWW-Authenticate") == "" {
		t.Fatalf("private anon: %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/boss/nonexistent.git/info/refs?service=git-upload-pack")
	if resp.StatusCode != 401 {
		t.Fatalf("missing repo must look like a private one: %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/boss/atlas-api.git/info/refs")
	if resp.StatusCode != 403 {
		t.Fatalf("dumb http: %d", resp.StatusCode)
	}

	// Public repository: anonymous read yes, anonymous write no.
	mustGit(t, work, "push", "-q", withAuth(rw, "open-lib"), "main")
	mustGit(t, filepath.Dir(clone), "clone", "-q", withAuth("", "open-lib"), filepath.Join(t.TempDir(), "pub"))
	if out, err := gitIn(t, work, "push", withAuth("", "open-lib"), "main:refs/heads/x"); err == nil {
		t.Fatalf("anonymous push to public must fail\n%s", out)
	}

	// The data dir holds standard bare repositories fsck accepts.
	matches, _ := filepath.Glob(filepath.Join(e.dir, "repos", "*", "*.git"))
	if len(matches) != 2 {
		t.Fatalf("bare repos: %v", matches)
	}
	for _, m := range matches {
		mustGit(t, m, "fsck", "--strict")
	}
}

func openTestStore(t *testing.T, e *env) (*store.Store, error) {
	t.Helper()
	st, err := store.Open(t.Context(), "sqlite://"+filepath.Join(e.dir, "t.db"), 2)
	t.Cleanup(func() { _ = st.Close() })
	return st, err
}
