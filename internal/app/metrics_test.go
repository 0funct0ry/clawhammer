package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/config"
)

func TestMetricsEndpoint(t *testing.T) {
	e := newEnvWith(t, "invite", func(c *config.Config) { c.Metrics.Enabled, c.Metrics.Token = true, "s3cret" })
	e.setup()
	if w := e.do("GET", "/metrics", nil, "", ""); w.Code != 401 {
		t.Fatal("token required", w.Code)
	}
	w := e.doHeader("GET", "/metrics", map[string]string{"Authorization": "Bearer s3cret"})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{"clawhammer_http_requests_total{", "clawhammer_http_request_duration_seconds_bucket", "clawhammer_queue_depth 0", "clawhammer_db_open_connections", "go_goroutines", "# TYPE clawhammer_runners_online gauge"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	if w := e.do("GET", "/readyz", nil, "", ""); w.Code != 200 {
		t.Fatal("readyz", w.Code, w.Body.String())
	}
}

func TestMetricsCanBeDisabled(t *testing.T) {
	e := newEnvWith(t, "invite", func(c *config.Config) { c.Metrics.Enabled = false })
	e.setup()
	if w := e.do("GET", "/metrics", nil, "", ""); w.Code == 200 && strings.Contains(w.Body.String(), "clawhammer_") {
		t.Fatal("metrics must be off when metrics.enabled is false")
	}
}

func (e *env) doHeader(method, path string, h map[string]string) resp {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range h {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{w}
}

var _ = http.StatusOK
