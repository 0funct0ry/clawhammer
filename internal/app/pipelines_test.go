package app

import (
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/gitengine"
)

const goodPipeline = "version: 1\nname: ci\non:\n  push: {}\njobs:\n  a:\n    steps:\n      - run: echo hi\n"
const badPipeline = "version = 1\nbogus = true\n[jobs.a]\n[[jobs.a.steps]]\nrun = 'x'\n"

func putFile(t *testing.T, e *env, base, path, content, sha, branch, cookie, csrf string) string {
	t.Helper()
	body := map[string]any{"message": "edit " + path, "content": b64(content)}
	if sha != "" {
		body["sha"] = sha
	}
	if branch != "" {
		body["new_branch"] = branch
	}
	w := e.do("PUT", base+"/contents/"+path, body, cookie, csrf)
	if w.Code != 200 && w.Code != 201 {
		t.Fatal(path, w.Code, w.Body.String())
	}
	return w.json()["commit"].(string)
}

func pipelinesEnv(t *testing.T) (*env, string, string, string) {
	e := newEnv(t, "invite")
	e.dep.Pipelines.Sync = true // process inline so assertions are deterministic
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "site", "readme": true}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	return e, "/api/v1/repos/sarah/site", sarah, scsrf
}

func statusOf(e *env, base, sha, cookie string) map[string]any {
	return e.do("GET", base+"/commits/"+sha+"/statuses", nil, cookie, "").json()
}

func TestPipelineIndexAndStatus(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)

	// valid file: row appears, no status
	c1 := putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline, "", "", ck, csrf)
	list := e.do("GET", base+"/pipelines", nil, ck, "").json()["pipelines"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["valid"] != true || list[0].(map[string]any)["stem"] != "pipeline" {
		t.Fatalf("%v", list)
	}
	if st := statusOf(e, base, c1, ck); st["state"] != nil || len(st["statuses"].([]any)) != 0 {
		t.Fatalf("valid push must post nothing: %v", st)
	}

	// broken file: red status on that sha only; the row shows the error
	c2 := putFile(t, e, base, ".clawhammer/pipelines/bad.toml", badPipeline, "", "", ck, csrf)
	st := statusOf(e, base, c2, ck)
	if st["state"] != "failure" {
		t.Fatalf("%v", st)
	}
	s0 := st["statuses"].([]any)[0].(map[string]any)
	if s0["context"] != "clawhammer/pipelines" || s0["description"] != "Pipeline invalid: 1 error in bad.toml" || !strings.Contains(s0["target_url"].(string), "/sarah/site/runs/pipelines/bad") {
		t.Fatalf("%v", s0)
	}
	if st := statusOf(e, base, c1, ck); st["state"] != nil {
		t.Fatal("older commit stays clean")
	}
	list = e.do("GET", base+"/pipelines", nil, ck, "").json()["pipelines"].([]any)
	var bad map[string]any
	for _, p := range list {
		if p.(map[string]any)["stem"] == "bad" {
			bad = p.(map[string]any)
		}
	}
	if bad == nil || bad["valid"] != false || len(bad["errors"].([]any)) == 0 {
		t.Fatalf("%v", list)
	}
	// commit rows carry the status (one query per page)
	items := e.do("GET", base+"/commits", nil, ck, "").json()["items"].([]any)
	if items[0].(map[string]any)["status"] != "failure" || items[1].(map[string]any)["status"] != nil {
		t.Fatalf("%v", items[:2])
	}

	// fix: new commit is clean, row is clean
	gs := e.do("GET", base+"/contents/.clawhammer/pipelines/bad.toml", nil, ck, "").json()["sha"].(string)
	c3 := putFile(t, e, base, ".clawhammer/pipelines/bad.toml", "version = 1\n[[jobs.a.steps]]\nrun = 'x'\n", gs, "", ck, csrf)
	if st := statusOf(e, base, c3, ck); st["state"] != nil {
		t.Fatalf("%v", st)
	}
	for _, p := range e.do("GET", base+"/pipelines", nil, ck, "").json()["pipelines"].([]any) {
		if p.(map[string]any)["valid"] != true {
			t.Fatalf("%v", p)
		}
	}

	// non-default branch: status posted, index untouched
	gs2 := e.do("GET", base+"/contents/.clawhammer/pipelines/bad.toml", nil, ck, "").json()["sha"].(string)
	putFile(t, e, base, ".clawhammer/pipelines/bad.toml", badPipeline, gs2, "wip", ck, csrf)
	idx := e.do("GET", base+"/pipelines", nil, ck, "").json()["pipelines"].([]any)
	if len(idx) != 2 {
		t.Fatal(idx)
	}
	onBranch := e.do("GET", base+"/pipelines?ref=wip", nil, ck, "").json()["pipelines"].([]any)
	invalid := 0
	for _, p := range onBranch {
		if p.(map[string]any)["valid"] == false {
			invalid++
		}
	}
	if invalid != 1 {
		t.Fatalf("%v", onBranch)
	}
	if st := statusOf(e, base, "wip", ck); st["state"] != "failure" {
		t.Fatalf("branch push posts a status: %v", st)
	}
}

func TestPipelineDetailAndPlan(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline+"  b:\n    needs: [a]\n    steps:\n      - run: y\n", "", "", ck, csrf)
	d := e.do("GET", base+"/pipelines/pipeline", nil, ck, "").json()
	if d["name"] != "ci" || !strings.Contains(d["source"].(string), "echo hi") || d["model"] == nil {
		t.Fatalf("%v", d)
	}
	g := d["graph"].(map[string]any)
	if len(g["nodes"].([]any)) != 2 || len(g["edges"].([]any)) != 1 || g["nodes"].([]any)[1].(map[string]any)["depth"] != float64(1) {
		t.Fatalf("%v", g)
	}
	if w := e.do("GET", base+"/pipelines/nope", nil, ck, ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	w := e.do("POST", base+"/pipelines/pipeline/plan", map[string]any{"event": "push", "ref": "main"}, ck, csrf)
	if w.Code != 200 || w.json()["matched"] != true || len(w.json()["jobs"].([]any)) != 2 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = e.do("POST", base+"/pipelines/pipeline/plan", map[string]any{"event": "manual", "inputs": map[string]string{"x": "1"}}, ck, csrf)
	if w.Code != 422 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", base+"/pipelines/pipeline/plan", map[string]any{"event": "pull_request"}, "", ""); w.Code != 401 {
		t.Fatal("plan needs sign-in", w.Code)
	}
}

func TestPipelineFeatureSwitchOff(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	if w := e.do("PUT", base+"/features", map[string]any{"issues": true, "pulls": true, "releases": true, "pipelines": false}, ck, csrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	before := e.dep.Pipelines.Parsed()
	c := putFile(t, e, base, ".clawhammer/pipeline.yaml", "bad: [", "", "", ck, csrf)
	if e.dep.Pipelines.Parsed() != before {
		t.Fatal("no work while the feature is off")
	}
	if w := e.do("GET", base+"/pipelines", nil, ck, ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if st := statusOf(e, base, c, ck); st["state"] != nil {
		t.Fatalf("no status while off: %v", st)
	}
	// switching on reindexes
	e.do("PUT", base+"/features", map[string]any{"issues": true, "pulls": true, "releases": true, "pipelines": true}, ck, csrf)
	list := e.do("GET", base+"/pipelines", nil, ck, "").json()["pipelines"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["valid"] != false {
		t.Fatalf("%v", list)
	}
}

func TestPipelinePrivateRepoAndCoalescing(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	c := putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline, "", "", ck, csrf)
	e.do("PATCH", base, map[string]any{"visibility": "private"}, ck, csrf)
	if w := e.do("GET", base+"/pipelines", nil, "", ""); w.Code != 404 {
		t.Fatalf("private repo hides pipelines: %d", w.Code)
	}
	// coalescing: a burst of 20 moves of one ref parses at most twice
	e.dep.Pipelines.Sync = false
	r, err := e.dep.Repos.Resolve(t.Context(), "sarah", "site")
	if err != nil {
		t.Fatal(err)
	}
	before := e.dep.Pipelines.Parsed()
	for i := 0; i < 20; i++ {
		e.dep.Pipelines.RefsMoved(t.Context(), r, []gitengine.Command{{Ref: "refs/heads/main", Old: strings.Repeat("0", 40), New: c}})
	}
	e.dep.Pipelines.RunPending(t.Context())
	if n := e.dep.Pipelines.Parsed() - before; n > 2 || n < 1 {
		t.Fatalf("parsed %d times", n)
	}
}

func TestPipelineBackfill(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline, "", "", ck, csrf)
	// wipe the index to simulate a pre-M12 repository
	if _, err := e.dep.Store.DB.Exec(`DELETE FROM pipelines`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dep.Store.DB.Exec(`DELETE FROM pipeline_index`); err != nil {
		t.Fatal(err)
	}
	n, err := e.dep.Pipelines.Backfill(t.Context())
	if err != nil || n < 1 {
		t.Fatal(n, err)
	}
	var cnt int
	_ = e.dep.Store.DB.QueryRow(`SELECT COUNT(*) FROM pipelines`).Scan(&cnt)
	if cnt != 1 {
		t.Fatal(cnt)
	}
}
