package app

import (
	"context"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const manualPipeline = "version: 1\nname: ci\njobs:\n  a:\n    steps:\n      - run: echo hi\n"

func TestManualDispatchLogsAndAuthorization(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", manualPipeline, "", "", ck, csrf)

	// not manual-capable / unknown ref are 422
	if w := e.do("POST", base+"/pipelines/pipeline/runs", map[string]any{"ref": "nope"}, ck, csrf); w.Code != 422 {
		t.Fatal(w.Code, w.Body.String())
	}
	w := e.do("POST", base+"/pipelines/pipeline/runs", map[string]any{}, ck, csrf)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	run := w.json()
	if run["number"] != float64(1) || run["status"] != "queued" || run["trigger"] != "manual" {
		t.Fatalf("%v", run)
	}

	// play the Runner
	ctx := context.Background()
	if err := e.dep.Runs.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	j, _, err := e.dep.Runs.Claim(ctx, runClaim())
	if err != nil || j == nil {
		t.Fatal(err, j)
	}
	if err := e.dep.Runs.StartJob(ctx, j.ID, 0); err != nil {
		t.Fatal(err)
	}
	e.dep.Logs.Append(j.ID, 1, -1, "stdout", "pulling image")
	e.dep.Logs.Append(j.ID, 1, 0, "stdout", "\x1b[32mhello\x1b[0m")
	e.dep.Logs.Append(j.ID, 1, 0, "stderr", "oops")
	if err := e.dep.Runs.StepUpdate(ctx, j.ID, proto.StepUpdate{Idx: 0, Status: store.StepCompleted, Conclusion: store.ConclSuccess}); err != nil {
		t.Fatal(err)
	}
	if err := e.dep.Runs.Complete(ctx, j.ID, proto.Result{Conclusion: store.ConclSuccess}); err != nil {
		t.Fatal(err)
	}

	got := e.do("GET", base+"/runs/1", nil, ck, "").json()
	if got["status"] != "completed" || got["conclusion"] != "success" || len(got["jobs"].([]any)) != 1 {
		t.Fatalf("%v", got)
	}
	jobs := "/api/v1/jobs/" + j.ID
	page := e.do("GET", jobs+"/logs?after=1&limit=10", nil, ck, "").json()
	if lines := page["lines"].([]any); len(lines) != 2 || page["complete"] != true || page["next"] != float64(3) {
		t.Fatalf("%v", page)
	}
	txt := e.do("GET", jobs+"/logs.txt", nil, ck, "").Body.String()
	if txt != "##[group]Set up job\npulling image\n##[group]echo hi\nhello\noops\n" {
		t.Fatalf("%q", txt)
	}
	if raw := e.do("GET", jobs+"/logs.txt?ansi=1", nil, ck, "").Body.String(); !strings.Contains(raw, "\x1b[32m") {
		t.Fatal("ansi=1 must keep escapes")
	}
	// SSE on a completed Job: replay after Last-Event-ID, then end
	sse := e.do("GET", jobs+"/logs?follow=1&after=2", nil, ck, "").Body.String()
	if !strings.Contains(sse, "id: 3\nevent: line") || strings.Contains(sse, "id: 2\n") || !strings.HasSuffix(sse, "\n\n") || !strings.Contains(sse, "event: end") {
		t.Fatalf("%q", sse)
	}

	// unauthenticated viewers of a public repo can read; cancel needs write
	if w := e.do("POST", base+"/runs/1/cancel", nil, "", ""); w.Code == 200 {
		t.Fatal("anonymous cancel must fail")
	}
	if w := e.do("POST", base+"/runs/1/cancel", nil, ck, csrf); w.Code != 409 {
		t.Fatalf("cancel of completed run: %d", w.Code)
	}
	if w := e.do("POST", base+"/runs/1/rerun", map[string]any{"failed_only": false}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
}

func runClaim() runsvc.ClaimOptions {
	return runsvc.ClaimOptions{RunnerID: "r1", Labels: []string{"linux"}}
}
