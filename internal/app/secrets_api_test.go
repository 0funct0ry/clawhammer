package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestSecretsAndVariablesAPI(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)

	if w := e.do("PUT", base+"/secrets/TOKEN", map[string]any{"value": "hunter2-plaintext"}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("PUT", base+"/secrets/short", map[string]any{"value": "hunter2-plaintext"}, ck, csrf); w.Code != 422 {
		t.Fatalf("bad name: %d %s", w.Code, w.Body.String())
	}
	if w := e.do("PUT", base+"/secrets/TINY", map[string]any{"value": "ab"}, ck, csrf); w.Code != 200 || !strings.Contains(w.Body.String(), "too_short_to_mask") {
		t.Fatalf("warning: %d %s", w.Code, w.Body.String())
	}
	w := e.do("GET", base+"/secrets", nil, ck, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), "hunter2") || !strings.Contains(w.Body.String(), `"TOKEN"`) {
		t.Fatalf("list must show names and never values: %d %s", w.Code, w.Body.String())
	}
	// anonymous callers get nothing
	if w := e.do("GET", base+"/secrets", nil, "", ""); w.Code == 200 {
		t.Fatal("anonymous list must be refused")
	}
	if w := e.do("PUT", base+"/variables/REGION", map[string]any{"value": "eu-west"}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", base+"/variables/REGION", nil, ck, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "eu-west") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	// personal scope
	if w := e.do("PUT", "/api/v1/user/secrets/MY_KEY", map[string]any{"value": "personal-secret"}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("DELETE", base+"/secrets/TOKEN", nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("DELETE", base+"/secrets/TOKEN", nil, ck, csrf); w.Code != 404 {
		t.Fatalf("second delete: %d", w.Code)
	}
	// audit rows carry names, never values
	rows, err := e.dep.Store.Q().ListAudit(context.Background(), store.AuditFilter{}, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, r := range rows {
		if strings.Contains(r.Subject, "hunter2") || strings.Contains(r.Rule, "hunter2") {
			t.Fatal("value in audit log")
		}
		seen = seen || r.Action == "secret.set"
	}
	if !seen {
		t.Fatal("secret.set not audited")
	}
}

func TestMasterKeyRefusesWrongLength(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureDataDir(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMasterKey(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, MasterKeyFile), []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMasterKey(dir); err == nil {
		t.Fatal("wrong-length master.key must be refused")
	}
	_ = os.Remove(filepath.Join(dir, MasterKeyFile))
	if _, err := LoadMasterKey(dir); err == nil {
		t.Fatal("missing master.key must be refused")
	}
}
