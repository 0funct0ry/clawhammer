package app

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

const checksPipeline = "version: 1\nname: ci\non:\n  push: {}\n  pull_request: {}\njobs:\n  a:\n    steps:\n      - run: echo hi\n"

// drain plays the Runner: every claimable Job completes with the given conclusion.
func drain(t *testing.T, e *env, concl string) int {
	t.Helper()
	ctx := context.Background()
	n := 0
	for {
		if err := e.dep.Runs.Schedule(ctx); err != nil {
			t.Fatal(err)
		}
		j, _, err := e.dep.Runs.Claim(ctx, runClaim())
		if err != nil {
			t.Fatal(err)
		}
		if j == nil {
			return n
		}
		if err := e.dep.Runs.StartJob(ctx, j.ID, 0); err != nil {
			t.Fatal(err)
		}
		if err := e.dep.Runs.Complete(ctx, j.ID, proto.Result{Conclusion: concl}); err != nil {
			t.Fatal(err)
		}
		n++
	}
}

func checkReq(e *env, base, ck string, n string) (met bool, text string) {
	st := e.do("GET", base+"/pulls/"+n+"/status", nil, ck, "").json()
	for _, r := range st["requirements"].([]any) {
		m := r.(map[string]any)
		if m["code"] == "protection.checks" {
			return m["met"] == true, m["text"].(string)
		}
	}
	return false, "<no checks requirement>"
}

func TestRequiredChecksGateMergesAndAutoMergeFires(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", checksPipeline, "", "", ck, csrf)
	process(t, e)
	drain(t, e, "success")
	if w := e.do("POST", base+"/protection", map[string]any{"pattern": "main", "rules": map[string]any{"required_checks": []string{"pipeline/a"}}}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}

	// PR 1: pending → failure blocks → re-run failed Jobs only → green → merge allowed
	putFile(t, e, base, "f1.txt", "1", "", "feat1", ck, csrf)
	if w := e.do("POST", base+"/pulls", map[string]any{"head": "feat1", "title": "One"}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	e.dep.Pulls.Wait()
	if met, text := checkReq(e, base, ck, "1"); met || text != "Waiting for pipeline/a" {
		t.Fatalf("no Run yet: %v %q", met, text)
	}
	process(t, e)
	if met, text := checkReq(e, base, ck, "1"); met || text != "Waiting for pipeline/a" {
		t.Fatalf("queued Run is pending: %v %q", met, text)
	}
	if w := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "merge"}, ck, csrf); w.Code == 200 {
		t.Fatal("merge must wait for the required check")
	}
	drain(t, e, "failure")
	if met, text := checkReq(e, base, ck, "1"); met || text != "pipeline/a failed" {
		t.Fatalf("failed check: %v %q", met, text)
	}
	if w := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "merge"}, ck, csrf); w.Code == 200 {
		t.Fatal("a failed required check must block the merge")
	}
	// commit status posted per (sha, Pipeline)
	chk := e.do("GET", base+"/pulls/1/checks", nil, ck, "").json()
	runs := chk["pipelines"].([]any)
	if len(runs) != 1 || runs[0].(map[string]any)["conclusion"] != "failure" {
		t.Fatalf("%v", chk)
	}
	req := chk["required"].([]any)
	if len(req) != 1 || req[0].(map[string]any)["state"] != "failed" || req[0].(map[string]any)["link"] == "" {
		t.Fatalf("%v", req)
	}
	sha := chk["sha"].(string)
	st := statusOf(e, base, sha, ck)
	if st["state"] != "failure" {
		t.Fatalf("commit status: %v", st)
	}
	s0 := st["statuses"].([]any)[0].(map[string]any)
	if s0["context"] != "clawhammer/pipeline" || s0["description"] != "1 Job failed" {
		t.Fatalf("%v", s0)
	}
	// the rollup shows up on the PR list, the PR, its commits and the branch list
	pl := e.do("GET", base+"/pulls", nil, ck, "").json()["issues"].([]any)
	if pl[0].(map[string]any)["pull"].(map[string]any)["check_state"] != "failure" {
		t.Fatalf("PR list: %v", pl[0])
	}
	if det := e.do("GET", base+"/pulls/1", nil, ck, "").json(); det["pull"].(map[string]any)["check_state"] != "failure" {
		t.Fatalf("PR detail: %v", det["pull"])
	}
	cmp := e.do("GET", base+"/pulls/1/compare", nil, ck, "").json()["commits"].([]any)
	if len(cmp) == 0 || cmp[0].(map[string]any)["status"] != "failure" {
		t.Fatalf("PR commits: %v", cmp)
	}
	found := false
	for _, b := range e.do("GET", base+"/refs/branches", nil, ck, "").json()["items"].([]any) {
		if m := b.(map[string]any); m["name"] == "feat1" {
			found = m["status"] == "failure"
		}
	}
	if !found {
		t.Fatal("branch list lacks the status")
	}
	// re-run only the failed Jobs of the latest Run
	latest := int(runs[0].(map[string]any)["number"].(float64))
	if w := e.do("POST", base+"/runs/"+itoaN(latest)+"/rerun", map[string]any{"failed_only": true}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if met, _ := checkReq(e, base, ck, "1"); met {
		t.Fatal("the re-run is pending: latest Run wins")
	}
	drain(t, e, "success")
	if met, text := checkReq(e, base, ck, "1"); !met || text != "pipeline/a passed" {
		t.Fatalf("green after re-run: %v %q", met, text)
	}
	if w := e.do("POST", base+"/pulls/1/merge", map[string]any{"strategy": "merge"}, ck, csrf); w.Code != 200 {
		t.Fatalf("merge should be allowed: %d %s", w.Code, w.Body.String())
	}

	// PR 2: armed auto-merge fires when the Run completes
	putFile(t, e, base, "f2.txt", "2", "", "feat2", ck, csrf)
	if w := e.do("POST", base+"/pulls", map[string]any{"head": "feat2", "title": "Two"}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	e.dep.Pulls.Wait()
	process(t, e)
	if w := e.do("PUT", base+"/pulls/2/auto-merge", map[string]any{"strategy": "merge"}, ck, csrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	drain(t, e, "success")
	for i := 0; i < 100; i++ {
		d := e.do("GET", base+"/pulls/2", nil, ck, "").json()
		if d["state"] == "merged" || (d["pull"] != nil && d["pull"].(map[string]any)["merged_at"] != nil) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("auto-merge did not fire after the check went green")
}

func itoaN(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}
