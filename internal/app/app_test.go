package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func do(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	ui := fstest.MapFS{
		"index.html":    {Data: []byte("<html>spa</html>")},
		"assets/app.js": {Data: []byte("x")},
	}
	w := httptest.NewRecorder()
	NewRouter(BuildInfo{Version: "t1", Commit: "abc"}, ui).ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestHealthz(t *testing.T) {
	if w := do(t, "/healthz"); w.Code != 200 || w.Body.String() != "ok" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestMeta(t *testing.T) {
	w := do(t, "/api/v1/meta")
	var m struct {
		Version  string
		Features struct{ Agents bool }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || m.Version != "t1" || m.Features.Agents {
		t.Fatal(err, w.Body.String())
	}
}

func TestSPAFallbackAndAssets(t *testing.T) {
	if w := do(t, "/acme/atlas-api/issues/4"); w.Code != 200 || !strings.Contains(w.Body.String(), "spa") {
		t.Fatal("fallback", w.Code)
	}
	if w := do(t, "/assets/app.js"); w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatal(w.Header())
	}
	if w := do(t, "/api/v1/nope"); w.Code != http.StatusNotFound {
		t.Fatal("api 404", w.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := do(t, "/").Header()
	if !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'self'") || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal(h)
	}
}

func TestNoUI(t *testing.T) {
	w := httptest.NewRecorder()
	NewRouter(BuildInfo{}, nil).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
