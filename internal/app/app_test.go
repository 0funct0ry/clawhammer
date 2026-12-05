package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/http/api"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type env struct {
	t   *testing.T
	h   http.Handler
	dir string
	cfg *config.Config
	dep *api.Deps
}

func newEnv(t *testing.T, registration string) *env { return newEnvWith(t, registration, nil) }

// newEnvWith is newEnv with a hook to adjust the configuration before the server is built.
func newEnvWith(t *testing.T, registration string, mutate func(*config.Config)) *env {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cfg, err := config.Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Server.DataDir = t.TempDir()
	cfg.Database.URL = "sqlite://" + filepath.Join(cfg.Server.DataDir, "t.db")
	cfg.Auth.Registration = registration
	if mutate != nil {
		mutate(cfg)
	}
	st, err := OpenStore(context.Background(), cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ui := fstest.MapFS{
		"index.html":    {Data: []byte("<html>spa</html>")},
		"assets/app.js": {Data: []byte("x")},
	}
	deps := NewDeps(BuildInfo{Version: "t1", Commit: "abc"}, cfg, st, nil)
	return &env{t: t, h: NewRouter(deps, nil, ui), dir: cfg.Server.DataDir, cfg: cfg, dep: deps}
}

type resp struct {
	*httptest.ResponseRecorder
}

func (e *env) do(method, path string, body any, cookie, csrf string) resp {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "cwh_session", Value: cookie})
	}
	if csrf != "" {
		req.Header.Set("X-Clawhammer-CSRF", csrf)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{w}
}

func (r resp) cookie() string {
	for _, c := range r.Result().Cookies() {
		if c.Name == "cwh_session" {
			return c.Value
		}
	}
	return ""
}

func (r resp) json() map[string]any {
	var m map[string]any
	_ = json.Unmarshal(r.Body.Bytes(), &m)
	return m
}

func (e *env) setup() (cookie, csrf string) {
	r := e.do("POST", "/api/v1/setup", map[string]string{"username": "boss", "email": "b@x.io", "password": "long enough pw", "public_url": "http://localhost:7420"}, "", "")
	if r.Code != 201 {
		e.t.Fatal(r.Code, r.Body.String())
	}
	return r.cookie(), r.json()["csrf"].(string)
}

func TestHealthzAlways200(t *testing.T) {
	e := newEnv(t, "invite")
	if w := e.do("GET", "/healthz", nil, "", ""); w.Code != 200 || w.Body.String() != "ok" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestSetupGating(t *testing.T) {
	e := newEnv(t, "invite")
	for _, p := range []string{"/api/v1/meta", "/api/v1/user", "/api/v1/users/boss"} {
		if w := e.do("GET", p, nil, "", ""); w.Code != 503 || w.json()["rule"] != "setup.required" {
			t.Fatalf("%s: %d %s", p, w.Code, w.Body.String())
		}
	}
	if w := e.do("GET", "/api/v1/setup/status", nil, "", ""); w.Code != 200 || w.json()["complete"] != false {
		t.Fatal(w.Body.String())
	}
	if w := e.do("GET", "/setup", nil, "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "spa") {
		t.Fatal("SPA must be served pre-setup so /setup renders", w.Code)
	}
	if w := e.do("GET", "/readyz", nil, "", ""); w.Code != 200 {
		t.Fatal("readyz", w.Code)
	}
	cookie, _ := e.setup()
	if cookie == "" {
		t.Fatal("setup must sign the admin in")
	}
	if w := e.do("POST", "/api/v1/setup", map[string]string{"username": "x", "email": "x@x.io", "password": "long enough pw"}, "", ""); w.Code != 409 {
		t.Fatal("second setup", w.Code)
	}
	if w := e.do("GET", "/api/v1/meta", nil, "", ""); w.Code != 200 || w.json()["registration"] != "invite" {
		t.Fatal(w.Body.String())
	}
}

func TestSignInOutAndCSRF(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	if w := e.do("GET", "/api/v1/user", nil, "", ""); w.Code != 401 {
		t.Fatal("anon /user", w.Code)
	}
	if w := e.do("GET", "/api/v1/user", nil, cookie, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := e.do("PATCH", "/api/v1/user", map[string]string{"display_name": "X", "email": "b@x.io"}, cookie, ""); w.Code != 403 || w.json()["rule"] != "auth.csrf" {
		t.Fatal("missing CSRF must be refused", w.Code, w.Body.String())
	}
	if w := e.do("PATCH", "/api/v1/user", map[string]string{"display_name": "X", "email": "b@x.io"}, cookie, csrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "boss", "password": "wrong"}, "", ""); w.Code != 401 {
		t.Fatal("bad password", w.Code)
	}
	r := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "B@x.io", "password": "long enough pw"}, "", "")
	if r.Code != 200 || r.cookie() == "" {
		t.Fatal(r.Code, r.Body.String())
	}
	c2, csrf2 := r.cookie(), r.json()["csrf"].(string)
	if w := e.do("POST", "/api/v1/auth/sign-out", nil, c2, csrf2); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("GET", "/api/v1/user", nil, c2, ""); w.Code != 401 {
		t.Fatal("session must be dead after sign-out", w.Code)
	}
}

func TestSignInLockout429(t *testing.T) {
	e := newEnv(t, "invite")
	e.setup()
	var last resp
	for i := 0; i < 6; i++ {
		last = e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "boss", "password": "bad"}, "", "")
	}
	if last.Code != 429 || last.Header().Get("Retry-After") == "" {
		t.Fatal(last.Code, last.Header())
	}
}

func TestInviteRegisterAndProfile(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	body := map[string]string{"username": "bob", "email": "bob@x.io", "password": "long enough pw"}
	if w := e.do("POST", "/api/v1/auth/register", body, "", ""); w.Code != 403 {
		t.Fatal("register without invite", w.Code)
	}
	if w := e.do("POST", "/api/v1/admin/invites", nil, "", ""); w.Code != 401 {
		t.Fatal("anon invite", w.Code)
	}
	r := e.do("POST", "/api/v1/admin/invites", map[string]string{}, cookie, csrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	tok := r.json()["token"].(string)
	if !strings.HasPrefix(r.json()["url"].(string), "http://localhost:7420/register?invite=") {
		t.Fatal(r.json()["url"])
	}
	if w := e.do("GET", "/api/v1/auth/invite?token="+tok, nil, "", ""); w.json()["valid"] != true {
		t.Fatal("invite should be valid")
	}
	body["invite"] = tok
	rr := e.do("POST", "/api/v1/auth/register", body, "", "")
	if rr.Code != 201 || rr.cookie() == "" {
		t.Fatal(rr.Code, rr.Body.String())
	}
	if w := e.do("POST", "/api/v1/admin/invites", map[string]string{}, rr.cookie(), rr.json()["csrf"].(string)); w.Code != 403 {
		t.Fatal("non-admin must not create invites", w.Code)
	}
	p := e.do("GET", "/api/v1/users/bob", nil, "", "")
	user := p.json()["user"].(map[string]any)
	if p.Code != 200 || user["username"] != "bob" || user["email"] != nil {
		t.Fatal("public profile must hide email", p.Body.String())
	}
	if w := e.do("GET", "/api/v1/users/nobody", nil, "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestMasterKeyAndDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d")
	if err := EnsureDataDir(dir); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, MasterKeyFile)
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 || fi.Size() != 32 {
		t.Fatal(fi, err)
	}
	before, _ := os.ReadFile(p)
	if err := EnsureDataDir(dir); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(before, after) {
		t.Fatal("master.key was overwritten")
	}
	for _, s := range []string{"repos", "blobs", "ssh", "tmp"} {
		if _, err := os.Stat(filepath.Join(dir, s)); err != nil {
			t.Fatal(s, err)
		}
	}
}

func TestSPAFallbackAndAssets(t *testing.T) {
	e := newEnv(t, "invite")
	e.setup()
	if w := e.do("GET", "/acme/atlas-api/issues/4", nil, "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "spa") {
		t.Fatal("fallback", w.Code)
	}
	if w := e.do("GET", "/assets/app.js", nil, "", ""); w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatal(w.Header())
	}
	if w := e.do("GET", "/api/v1/nope", nil, "", ""); w.Code != http.StatusNotFound {
		t.Fatal("api 404", w.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	e := newEnv(t, "invite")
	h := e.do("GET", "/healthz", nil, "", "").Header()
	if !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'self'") || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal(h)
	}
}

func TestNoUI(t *testing.T) {
	e := newEnv(t, "invite")
	e.h = NewRouter(NewDeps(BuildInfo{}, mustCfg(t), e.mustStore(), nil), nil, nil)
	if w := e.do("GET", "/", nil, "", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatal(w.Code)
	}
}

func mustCfg(t *testing.T) *config.Config {
	t.Helper()
	c, err := config.Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (e *env) mustStore() *store.Store {
	st, err := OpenStore(context.Background(), &config.Config{Server: config.Server{DataDir: e.dir}, Database: config.Database{URL: "sqlite://" + filepath.Join(e.dir, "t.db"), MaxOpen: 2}}, true)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = st.Close() })
	return st
}
