package app

import (
	"strings"
	"testing"
)

func TestPipelineSchemaEndpoint(t *testing.T) {
	e := newEnv(t, "invite")
	w := e.do("GET", "/api/v1/schema/pipeline.json", nil, "", "")
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	etag := w.Header().Get("ETag")
	if etag == "" || w.Header().Get("Cache-Control") != "public, max-age=3600" {
		t.Fatalf("headers: %v", w.Header())
	}
}

func TestPipelineValidateEndpoint(t *testing.T) {
	e := newEnv(t, "invite")
	body := map[string]any{"files": []map[string]string{{"path": ".clawhammer/pipeline.yaml", "content": "version: 1\njobs:\n  a:\n    needs: [b]\n    steps: [{run: x}]\n"}}}
	cookie, csrf := e.setup()
	if w := e.do("POST", "/api/v1/pipelines/validate", body, "", ""); w.Code != 401 {
		t.Fatalf("anonymous must be refused, got %d", w.Code)
	}
	w := e.do("POST", "/api/v1/pipelines/validate", body, cookie, csrf)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	fs := w.json()["files"].([]any)
	f := fs[0].(map[string]any)
	errs := f["errors"].([]any)
	if f["ok"] != false || len(errs) != 1 || errs[0].(map[string]any)["code"] != "job.needs.unknown" {
		t.Fatal(f)
	}
	big := map[string]any{"files": []map[string]string{{"path": "a.yaml", "content": strings.Repeat("a", 300<<10)}}}
	if w := e.do("POST", "/api/v1/pipelines/validate", big, cookie, csrf); w.Code != 413 {
		t.Fatalf("size limit: %d", w.Code)
	}
	if w := e.do("POST", "/api/v1/pipelines/validate", map[string]any{"files": []any{}}, cookie, csrf); w.Code != 422 {
		t.Fatalf("empty: %d", w.Code)
	}
}
