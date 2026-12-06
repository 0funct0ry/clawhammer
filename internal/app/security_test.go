package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/config"
)

// TestSecurityHeadersAndCookies covers the XSS and session rows of SPEC §21.1: a strict CSP without inline
// scripts, nosniff, framing denied, and an HttpOnly SameSite session cookie.
func TestSecurityHeadersAndCookies(t *testing.T) {
	e := newEnv(t, "invite")
	e.setup()
	w := e.do("GET", "/", nil, "", "")
	csp := w.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'self'", "script-src 'self'", "frame-ancestors 'none'", "object-src 'none'"} {
		if !strings.Contains(csp, want) {
			t.Fatalf("CSP lacks %q: %s", want, csp)
		}
	}
	scriptSrc := csp[strings.Index(csp, "script-src"):]
	scriptSrc = scriptSrc[:strings.Index(scriptSrc, ";")]
	if strings.Contains(scriptSrc, "unsafe-inline") || strings.Contains(scriptSrc, "unsafe-eval") {
		t.Fatal("scripts must not allow inline or eval:", scriptSrc)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("missing nosniff / frame denial")
	}
	if w.Header().Get("Strict-Transport-Security") != "" {
		t.Fatal("HSTS must not be sent over plain HTTP deployments")
	}
	r := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "boss", "password": "long enough pw"}, "", "")
	for _, c := range r.Result().Cookies() {
		if c.Name == "cwh_session" && (!c.HttpOnly || c.SameSite != http.SameSiteLaxMode) {
			t.Fatalf("session cookie must be HttpOnly and SameSite=Lax: %+v", c)
		}
	}
}

func TestHSTSWhenServedOverHTTPS(t *testing.T) {
	e := newEnvWith(t, "invite", func(c *config.Config) { c.Server.URL = "https://git.example.com" })
	e.setup()
	w := e.do("GET", "/", nil, "", "")
	if !strings.Contains(w.Header().Get("Strict-Transport-Security"), "max-age=") {
		t.Fatal("HSTS expected for an https server URL")
	}
	for _, c := range e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "boss", "password": "long enough pw"}, "", "").Result().Cookies() {
		if c.Name == "cwh_session" && !c.Secure {
			t.Fatal("session cookie must be Secure over https")
		}
	}
}

// TestRawServesDangerousTypesSafely: SVG and HTML are never rendered inline from /raw/ (SPEC §21.1).
func TestRawServesDangerousTypesSafely(t *testing.T) {
	e := newEnv(t, "invite")
	boss, csrf := e.setup()
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "assets", "visibility": "public"}, boss, csrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	r, err := e.dep.Store.Q().RepoByPath(t.Context(), "boss", "assets")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"logo.svg": `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`, "page.html": "<script>alert(1)</script>"}
	if _, err := e.dep.Repos.Engine.Seed(r.OwnerID, r.ID, "main", files, "a", "a@x.io", "seed", time.Unix(1e9, 0)); err != nil {
		t.Fatal(err)
	}
	for name, wantCT := range map[string]string{"logo.svg": "image/svg+xml", "page.html": "text/plain"} {
		w := e.do("GET", "/boss/assets/raw/main/"+name, nil, "", "")
		if w.Code != 200 {
			t.Fatal(name, w.Code, w.Body.String())
		}
		if !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") && name == "logo.svg" {
			t.Fatal("SVG must be served as an attachment:", w.Header().Get("Content-Disposition"))
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
			t.Fatalf("%s: nosniff and a sandbox CSP are required: %v", name, w.Header())
		}
		if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, wantCT) {
			t.Fatalf("%s served as %q, want %q", name, ct, wantCT)
		}
	}
}

// TestCSRFRequiredForSessionWrites: a cookie-authenticated write without the CSRF header is refused.
func TestCSRFRequiredForSessionWrites(t *testing.T) {
	e := newEnv(t, "invite")
	boss, _ := e.setup()
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "x", "visibility": "public"}, boss, ""); w.Code != 403 {
		t.Fatalf("missing CSRF token must be refused, got %d", w.Code)
	}
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "x", "visibility": "public"}, boss, "wrong"); w.Code != 403 {
		t.Fatalf("wrong CSRF token must be refused, got %d", w.Code)
	}
}

// TestSignInLockout: repeated failures lock the account with 429 and Retry-After, even for the right password.
func TestSignInLockout(t *testing.T) {
	e := newEnv(t, "invite")
	e.setup()
	bad := map[string]string{"login": "boss", "password": "wrong password!"}
	for i := 0; i < 5; i++ {
		if w := e.do("POST", "/api/v1/auth/sign-in", bad, "", ""); w.Code != 401 {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	w := e.do("POST", "/api/v1/auth/sign-in", bad, "", "")
	if w.Code != 429 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "auth.rate_limited") {
		t.Fatalf("expected a lockout: %d %v %s", w.Code, w.Header(), w.Body.String())
	}
	if w := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "boss", "password": "long enough pw"}, "", ""); w.Code != 429 {
		t.Fatalf("the right password must not bypass the lockout: %d", w.Code)
	}
	// an unknown account name is throttled the same way, so lockout cannot reveal which names exist
	for i := 0; i < 6; i++ {
		e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "nobody", "password": "x"}, "", "")
	}
	if w := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "nobody", "password": "x"}, "", ""); w.Code != 429 {
		t.Fatalf("unknown account must lock too: %d", w.Code)
	}
}

var _ = httptest.NewRecorder
