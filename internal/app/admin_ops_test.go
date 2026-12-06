package app

import (
	"context"
	"strings"
	"testing"
)

func TestAdminSettingsTasksAndExport(t *testing.T) {
	e := newEnv(t, "open")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")

	// Settings: admin-only, validated, live.
	if w := e.do("GET", "/api/v1/admin/settings", nil, sarah, ""); w.Code != 403 {
		t.Fatal(w.Code)
	}
	s := e.do("GET", "/api/v1/admin/settings", nil, boss, "").json()
	if s["registration"] != "open" || s["org_creation"] != "everyone" {
		t.Fatal(s)
	}
	if w := e.do("PUT", "/api/v1/admin/settings", map[string]any{"registration": "bogus"}, boss, bcsrf); w.Code != 422 {
		t.Fatal("invalid registration", w.Code, w.Body.String())
	}
	w := e.do("PUT", "/api/v1/admin/settings", map[string]any{"registration": "closed", "org_creation": "admins", "agents_enabled": true}, boss, bcsrf)
	if w.Code != 200 || w.json()["registration"] != "closed" || w.json()["restart_required"] != true {
		t.Fatal(w.Code, w.Body.String())
	}
	if e.dep.Principal.RegistrationMode() != "closed" {
		t.Fatal("registration must change on the running server")
	}
	// Organization creation is now an admin-only action.
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, sarah, scsrf); w.Code != 403 || !strings.Contains(w.Body.String(), "org.creation_disabled") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, boss, bcsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}

	// Tasks: a task that finished cannot be cancelled; a failed one can be retried; purge needs the CI backend.
	t1 := e.do("POST", "/api/v1/admin/storage/purge", nil, boss, bcsrf)
	if t1.Code != 202 {
		t.Fatal(t1.Code, t1.Body.String())
	}
	e.dep.Maintenance.Wait()
	id := t1.json()["task"].(map[string]any)["id"].(string)
	if w := e.do("POST", "/api/v1/admin/tasks/"+id+"/cancel", nil, boss, bcsrf); w.Code != 409 {
		t.Fatal("finished task cannot be cancelled", w.Code, w.Body.String())
	}
	tasks := e.do("GET", "/api/v1/admin/tasks", nil, boss, "").json()["tasks"].([]any)
	if tasks[0].(map[string]any)["status"] != "failed" {
		t.Fatal("purge without a CI backend must fail", tasks[0])
	}
	e.dep.Maintenance.Purge = func(ctx context.Context) (int, error) { return 3, nil }
	r := e.do("POST", "/api/v1/admin/tasks/"+id+"/retry", nil, boss, bcsrf)
	if r.Code != 202 {
		t.Fatal(r.Code, r.Body.String())
	}
	e.dep.Maintenance.Wait()
	if w := e.do("POST", "/api/v1/admin/tasks/nope/retry", nil, boss, bcsrf); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/admin/tasks/"+r.json()["task"].(map[string]any)["id"].(string)+"/retry", nil, boss, bcsrf); w.Code != 409 {
		t.Fatal("a done task cannot be retried", w.Code)
	}

	// Storage shows artifact usage; stats show queue depth; audit export streams NDJSON and CSV.
	st := e.do("GET", "/api/v1/admin/storage", nil, boss, "").json()
	if _, ok := st["artifacts"]; !ok {
		t.Fatal(st)
	}
	if _, ok := e.do("GET", "/api/v1/admin/stats", nil, boss, "").json()["queue_depth"]; !ok {
		t.Fatal("stats must include queue_depth")
	}
	nd := e.do("GET", "/api/v1/admin/audit/export", nil, boss, "")
	if nd.Code != 200 || !strings.Contains(nd.Header().Get("Content-Disposition"), ".ndjson") || !strings.Contains(nd.Body.String(), "admin.settings.update") {
		t.Fatal(nd.Code, nd.Header(), nd.Body.String())
	}
	cs := e.do("GET", "/api/v1/admin/audit/export?format=csv", nil, boss, "")
	if !strings.HasPrefix(cs.Body.String(), "id,at,actor,") || !strings.Contains(cs.Body.String(), "admin.storage.purge") {
		t.Fatal(cs.Body.String())
	}
	if w := e.do("GET", "/api/v1/admin/audit/export", nil, sarah, ""); w.Code != 403 {
		t.Fatal(w.Code)
	}
}
