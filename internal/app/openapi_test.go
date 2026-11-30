package app

import (
	"sort"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/http/api"
)

// TestOpenAPICompleteness walks the router: every /api/v1 route has a registry row and every row a route.
func TestOpenAPICompleteness(t *testing.T) {
	e := newEnv(t, "invite")
	r := NewRouter(e.dep, nil, nil)
	routes := map[string]bool{}
	for _, ro := range r.Routes() {
		if !strings.HasPrefix(ro.Path, "/api/v1") {
			continue
		}
		p := strings.TrimPrefix(ro.Path, "/api/v1")
		var segs []string
		for _, s := range strings.Split(p, "/") {
			if strings.HasPrefix(s, ":") {
				s = "{" + s[1:] + "}"
			}
			segs = append(segs, s)
		}
		routes[ro.Method+" "+strings.Join(segs, "/")] = true
	}
	rows := map[string]bool{}
	for _, o := range api.Ops() {
		rows[o.Method+" "+o.Path] = true
	}
	var missing, stale []string
	for k := range routes {
		if !rows[k] {
			missing = append(missing, k)
		}
	}
	for k := range rows {
		if !routes[k] {
			stale = append(stale, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(stale)
	if len(missing) > 0 {
		t.Errorf("routes without an OpenAPI row (add them to internal/http/api/openapi_ops.go):\n%s", strings.Join(missing, "\n"))
	}
	if len(stale) > 0 {
		t.Errorf("OpenAPI rows without a route:\n%s", strings.Join(stale, "\n"))
	}
}

func TestOpenAPIServed(t *testing.T) {
	e := newEnv(t, "invite")
	boss, _ := e.setup()
	r := e.do("GET", "/api/v1/openapi.json", nil, boss, "")
	if r.Code != 200 || r.json()["openapi"] != "3.1.0" {
		t.Fatal(r.Code, r.Body.String()[:200])
	}
}

func TestIdempotencyKey(t *testing.T) {
	e := newEnv(t, "invite")
	boss, csrf := e.setup()
	post := func(key string, body map[string]any) resp {
		return e.req("POST", "/api/v1/repos", body, map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": csrf, "Idempotency-Key": key, "Content-Type": "application/json"})
	}
	first := post("k1", map[string]any{"name": "atlas"})
	if first.Code != 201 {
		t.Fatal(first.Code, first.Body.String())
	}
	again := post("k1", map[string]any{"name": "atlas"})
	if again.Code != 201 || again.Header().Get("Idempotent-Replay") != "true" || again.Body.String() != first.Body.String() {
		t.Fatalf("replay: %d %q %s", again.Code, again.Header().Get("Idempotent-Replay"), again.Body.String())
	}
	if m := post("k1", map[string]any{"name": "other"}); m.Code != 422 || m.json()["rule"] != "idempotency.mismatch" {
		t.Fatalf("mismatch: %d %s", m.Code, m.Body.String())
	}
	// without the header the same request is refused as a duplicate (not replayed)
	if dup := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas"}, boss, csrf); dup.Code == 201 {
		t.Fatal("no key must not replay")
	}
	// a failed request (4xx) is stored too; a 5xx is not (covered by IdempotencyForget)
	if r := post("k2", map[string]any{"name": "atlas"}); r.Code != 409 && r.Code != 422 && r.Code != 400 {
		t.Fatalf("duplicate name: %d", r.Code)
	}
}

func TestIssueETagIfMatch(t *testing.T) {
	e := newEnv(t, "invite")
	boss, csrf := e.setup()
	e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas"}, boss, csrf)
	e.do("POST", "/api/v1/repos/boss/atlas/issues", map[string]any{"title": "Bug"}, boss, csrf)
	get := e.do("GET", "/api/v1/repos/boss/atlas/issues/1", nil, boss, "")
	tag := get.Header().Get("ETag")
	if tag == "" {
		t.Fatal("GET carries an ETag")
	}
	hdr := func(m string) map[string]string {
		return map[string]string{"Cookie": "cwh_session=" + boss, "X-Clawhammer-CSRF": csrf, "If-Match": m, "Content-Type": "application/json"}
	}
	if r := e.req("PATCH", "/api/v1/repos/boss/atlas/issues/1", map[string]any{"title": "New"}, hdr(tag)); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.req("PATCH", "/api/v1/repos/boss/atlas/issues/1", map[string]any{"title": "Newer"}, hdr(tag)); r.Code != 412 || r.json()["rule"] != "issue.stale" {
		t.Fatalf("stale If-Match: %d %s", r.Code, r.Body.String())
	}
}
