package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSiteAdministration(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	for _, p := range []string{"/stats", "/orgs", "/repos", "/storage", "/config", "/audit", "/tasks"} {
		if w := e.do("GET", "/api/v1/admin"+p, nil, sarah, ""); w.Code != 403 {
			t.Fatal("non-admin must be refused", p, w.Code)
		}
	}
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "public"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}

	st := e.do("GET", "/api/v1/admin/stats", nil, boss, "").json()
	if st["users"].(float64) != 2 || st["repos"].(float64) != 1 || st["orgs"].(float64) != 1 || st["db"] != "sqlite" {
		t.Fatal(st)
	}
	if w := e.do("GET", "/api/v1/admin/orgs", nil, boss, ""); len(w.json()["orgs"].([]any)) != 1 {
		t.Fatal(w.Body.String())
	}
	w := e.do("GET", "/api/v1/admin/repos?q=atl&sort=size", nil, boss, "")
	if w.json()["total"].(float64) != 1 || w.json()["repos"].([]any)[0].(map[string]any)["owner"] != "sarah" {
		t.Fatal(w.Body.String())
	}
	cfg := e.do("GET", "/api/v1/admin/config", nil, boss, "").json()["config"].(map[string]any)
	if _, ok := cfg["server"]; !ok {
		t.Fatal("config must use file keys", cfg)
	}

	// storage.sweep removes a directory no Repository row points at, and keeps real ones.
	orphan := filepath.Join(e.dir, "repos", "ghost-owner", "ghost-repo.git")
	if err := os.MkdirAll(orphan, 0o755); err != nil {
		t.Fatal(err)
	}
	if n := e.do("GET", "/api/v1/admin/storage", nil, boss, "").json()["orphans"].(float64); n != 1 {
		t.Fatal("orphans", n)
	}
	if w := e.do("POST", "/api/v1/admin/tasks", map[string]any{"kind": "bogus"}, boss, bcsrf); w.Code != 422 {
		t.Fatal(w.Code)
	}
	for _, k := range []string{"storage.sweep", "repo.gc", "auth.sweep", "ssh.resync", "commit_index.backfill"} {
		if w := e.do("POST", "/api/v1/admin/tasks", map[string]any{"kind": k}, boss, bcsrf); w.Code != 202 {
			t.Fatal(k, w.Code, w.Body.String())
		}
	}
	e.dep.Maintenance.Wait()
	tasks := e.do("GET", "/api/v1/admin/tasks", nil, boss, "").json()["tasks"].([]any)
	if len(tasks) != 5 {
		t.Fatal(len(tasks))
	}
	for _, x := range tasks {
		if s := x.(map[string]any)["status"]; s != "done" {
			t.Fatal("task must finish", x)
		}
	}
	// admin repo check passes on a healthy Repository and names the problem on a damaged one.
	var chk strings.Builder
	if err := RepoCheck(context.Background(), e.cfg, e.dep.Store, "sarah/atlas", &chk); err != nil || !strings.Contains(chk.String(), "ok") {
		t.Fatal(err, chk.String())
	}
	if err := RepoCheck(context.Background(), e.cfg, e.dep.Store, "sarah/nope", &chk); err == nil {
		t.Fatal("unknown repository must fail")
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Fatal("orphan directory must be removed")
	}
	if n := e.do("GET", "/api/v1/admin/stats", nil, boss, "").json()["repos"].(float64); n != 1 {
		t.Fatal("real repository must survive the sweep")
	}
	if w := e.do("GET", "/api/v1/repos/sarah/atlas", nil, sarah, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}

	// Audit log lists the task starts; an admin can delete any repository.
	if w := e.do("GET", "/api/v1/admin/audit", nil, boss, ""); len(w.json()["entries"].([]any)) < 4 {
		t.Fatal(w.Body.String())
	}
	if w := e.do("DELETE", "/api/v1/admin/repos/sarah/atlas", nil, boss, bcsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
}
