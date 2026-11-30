package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestFailuresAPI(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", manualPipeline, "", "", ck, csrf)
	if w := e.do("POST", base+"/pipelines/pipeline/runs", map[string]any{}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	ctx := context.Background()
	q := e.dep.Store.Q()
	repo, _ := q.RepoByPath(ctx, "sarah", "site")
	run, _ := q.RunByNumber(ctx, repo.ID, 1)
	jobs, _ := q.JobsOfRun(ctx, run.ID)
	if _, err := e.dep.Store.DB.ExecContext(ctx, `UPDATE jobs SET status = 'completed', conclusion = 'failure' WHERE id = ?`, jobs[0].ID); err != nil {
		t.Fatal(err)
	}
	mk := func(sev, path, fp string, first int) *store.FailureRow {
		return &store.FailureRow{RepoID: repo.ID, RunID: run.ID, Attempt: 1, Tool: "eslint", Kind: "lint", Severity: sev, Path: path, Line: 3, Message: "m " + fp, Fingerprint: fp, FirstSeenRun: first, StepIndex: -1}
	}
	if err := q.ReplaceJobFailures(ctx, jobs[0].ID, []*store.FailureRow{mk("error", "a/x.js", "e:1", 1), mk("warning", "b/y.js", "e:2", 0), mk("note", "", "e:3", 1)}, time.Now()); err != nil {
		t.Fatal(err)
	}
	w := e.do("GET", base+"/runs/1/failures", nil, ck, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"schema":"clawhammer.failures/v1"`) || !strings.Contains(w.Header().Get("Cache-Control"), "private") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	tag := w.Header().Get("ETag")
	if tag == "" {
		t.Fatal("etag")
	}
	n := func(path string) int {
		j := e.do("GET", base+path, nil, ck, "").json()
		return int(j["summary"].(map[string]any)["errors"].(float64)) + int(j["summary"].(map[string]any)["warnings"].(float64))*10 + int(j["summary"].(map[string]any)["notes"].(float64))*100
	}
	if got := n("/runs/1/failures"); got != 111 {
		t.Fatal(got)
	}
	if got := n("/runs/1/failures?severity=warning"); got != 11 {
		t.Fatal(got)
	}
	if got := n("/runs/1/failures?path=a/"); got != 1 {
		t.Fatal(got)
	}
	if got := n("/runs/1/failures?new=true"); got != 101 {
		t.Fatal(got)
	}
	if got := n("/runs/1/failures?limit=1"); got != 1 {
		t.Fatal(got)
	}
	if got := n("/runs/1/failures?job=" + jobs[0].Key); got != 111 {
		t.Fatal(got)
	}
	if got := n("/runs/1/failures?job=nope"); got != 0 {
		t.Fatal(got)
	}
	if c := e.do("GET", base+"/runs/1/failures?severity=bogus", nil, ck, "").Code; c != 400 {
		t.Fatal(c)
	}
	s := e.do("GET", base+"/runs/1/failures?format=sarif", nil, ck, "")
	if s.Code != 200 || !strings.Contains(s.Body.String(), `"version":"2.1.0"`) || !strings.Contains(s.Body.String(), `clawhammer/v1`) {
		t.Fatalf("%d %s", s.Code, s.Body.String())
	}
	if c := e.do("GET", base+"/runs/99/failures", nil, ck, "").Code; c != 404 {
		t.Fatal(c)
	}
	if c := e.do("GET", base+"/runs/"+run.ID+"/failures", nil, ck, "").Code; c != 200 {
		t.Fatal("ULID form", c)
	}
	if c := e.do("GET", base+"/jobs/"+jobs[0].ID+"/failures", nil, ck, "").Code; c != 200 {
		t.Fatal("job", c)
	}
	if tag2 := e.do("GET", base+"/runs/1/failures", nil, ck, "").Header().Get("ETag"); tag2 != tag {
		t.Fatal("etag must be stable")
	}
}
