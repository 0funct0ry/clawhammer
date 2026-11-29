package app

import (
	"context"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const prPipeline = "version: 1\nname: ci\non:\n  pull_request: {}\njobs:\n  a:\n    steps:\n      - run: echo hi\n"

func runsOf(e *env, base, ck string) []any {
	return e.do("GET", base+"/runs", nil, ck, "").json()["runs"].([]any)
}

func process(t *testing.T, e *env) {
	t.Helper()
	e.dep.Runs.Triggers.Lag = 0
	if err := e.dep.Runs.Triggers.Process(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestTriggersPushUncoalescedSkipAndReprocess(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline, "", "", ck, csrf)
	process(t, e)
	putFile(t, e, base, "a.txt", "1", "", "", ck, csrf)
	putFile(t, e, base, "b.txt", "2", "", "", ck, csrf)
	process(t, e)
	rs := runsOf(e, base, ck)
	if len(rs) != 3 {
		t.Fatalf("every push is its own Run, got %d", len(rs))
	}
	first := rs[len(rs)-1].(map[string]any)
	if first["trigger"] != "push" || first["pipeline"] != "pipeline" || first["status"] != "queued" || first["title"] == "" {
		t.Fatalf("%v", first)
	}

	// reprocessing from the start creates nothing new (unique trigger_event_id + pipeline)
	if err := e.dep.Store.Q().SetSetting(context.Background(), run.CursorKey, ""); err != nil {
		t.Fatal(err)
	}
	process(t, e)
	if n := len(runsOf(e, base, ck)); n != 3 {
		t.Fatalf("reprocess duplicated Runs: %d", n)
	}

	// skip markers, any case (each marker on a new file)
	for i, msg := range []string{"x [skip ci]", "x [CI SKIP]", "x [no ci]", "x [skip clawhammer]", "x [clawhammer skip]"} {
		w := e.do("PUT", base+"/contents/skip"+string(rune('0'+i))+".txt", map[string]any{"message": msg, "content": b64(msg)}, ck, csrf)
		if w.Code != 200 && w.Code != 201 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	process(t, e)
	if n := len(runsOf(e, base, ck)); n != 3 {
		t.Fatalf("skip marker still created a Run: %d", n)
	}
}

func TestSkipMarkers(t *testing.T) {
	for _, s := range []string{"[skip ci]", "[CI SKIP]", "[no ci]", "[skip clawhammer]", "[clawhammer skip]", "fix thing [Skip CI] now"} {
		if !run.Skipped(s) {
			t.Errorf("%q must skip", s)
		}
	}
	if run.Skipped("skip ci") || run.Skipped("ci") {
		t.Error("bare words must not skip")
	}
}

func TestTriggersPullRequestsAndForkGate(t *testing.T) {
	e := newEnv(t, "invite")
	e.dep.Pipelines.Sync = true
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "site", "visibility": "public", "readme": true}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	base := "/api/v1/repos/sarah/site"
	putFile(t, e, base, ".clawhammer/pipeline.yaml", prPipeline, "", "", sarah, scsrf)
	process(t, e)
	if n := len(runsOf(e, base, sarah)); n != 0 {
		t.Fatalf("a pull_request-only Pipeline must not run on push: %d", n)
	}
	// same-repository PR runs immediately
	putFile(t, e, base, "f.txt", "x", "", "feat", sarah, scsrf)
	if w := e.do("POST", base+"/pulls", map[string]any{"head": "feat", "title": "Add f"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	e.dep.Pulls.Wait()
	process(t, e)
	rs := runsOf(e, base, sarah)
	if len(rs) != 1 {
		t.Fatalf("PR run expected, got %d", len(rs))
	}
	pr := rs[0].(map[string]any)
	if pr["trigger"] != "pr" || pr["approval"] != "none" || pr["title"] != "Add f" {
		t.Fatalf("%v", pr)
	}

	// a fork PR by a user without write waits for approval
	if w := e.do("POST", base+"/fork", nil, tom, tcsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	g := e.do("GET", "/api/v1/repos/tom/site/contents/README.md", nil, tom, "").json()["sha"].(string)
	if w := e.do("PUT", "/api/v1/repos/tom/site/contents/README.md", map[string]any{"message": "Improve", "content": b64("# hi\n"), "sha": g, "new_branch": "tom-1"}, tom, tcsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", base+"/pulls", map[string]any{"title": "From fork", "head": "tom-1", "head_repo": "tom/site", "base": "main"}, tom, tcsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	e.dep.Pulls.Wait()
	process(t, e)
	rs = runsOf(e, base, sarah)
	if len(rs) != 2 {
		t.Fatalf("fork PR Run expected, got %d", len(rs))
	}
	fork := rs[0].(map[string]any)
	if fork["approval"] != "required" || fork["queued_reason"] != "waiting for approval" {
		t.Fatalf("%v", fork)
	}
	ctx := context.Background()
	_ = e.dep.Runs.Schedule(ctx)
	if j, _, _ := e.dep.Runs.Claim(ctx, runClaim()); j != nil && j.RunID == fork["id"] {
		t.Fatal("unapproved fork Run must not be claimable")
	}
	if w := e.do("POST", base+"/runs/2/approve", nil, tom, tcsrf); w.Code == 200 {
		t.Fatal("a user without write must not approve")
	}
	if w := e.do("POST", base+"/runs/2/approve", nil, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	_ = e.dep.Runs.Schedule(ctx)
	if j, _, _ := e.dep.Runs.Claim(ctx, runClaim()); j == nil {
		t.Fatal("approved fork Run should be claimable")
	}
}

func TestTriggersFloodGuardAndTags(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	c1 := putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline, "", "", ck, csrf)
	process(t, e)
	if n := len(runsOf(e, base, ck)); n != 1 {
		t.Fatal(n)
	}
	// one push touching six refs: only the first 3 trigger
	ctx := context.Background()
	r, err := e.dep.Repos.Resolve(ctx, "sarah", "site")
	if err != nil {
		t.Fatal(err)
	}
	now := e.dep.Runs.Now()
	err = e.dep.Store.Tx(ctx, func(q *store.Q) error {
		for _, ref := range []string{"refs/heads/b1", "refs/heads/b2", "refs/tags/v1", "refs/heads/b3", "refs/tags/v2", "refs/heads/b4"} {
			if err := q.InsertEvent(ctx, "push", r.OwnerID, r.ID, r.OwnerID, map[string]string{"ref": ref, "before": "0000000000000000000000000000000000000000", "after": c1}, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	process(t, e)
	rs := runsOf(e, base, ck)
	if len(rs) != 4 {
		t.Fatalf("expected 1 + 3 Runs, got %d", len(rs))
	}
	tags := 0
	for _, x := range rs {
		if x.(map[string]any)["trigger"] == "tag" {
			tags++
		}
	}
	if tags != 1 {
		t.Fatalf("exactly one of the first three refs is a tag, got %d", tags)
	}
}
