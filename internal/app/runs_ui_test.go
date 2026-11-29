package app

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/runner/agent"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
)

func TestGlobalRunsRespectVisibilityAndRunDetailCarriesTheSource(t *testing.T) {
	e := newEnv(t, "invite")
	e.dep.Pipelines.Sync = true
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	for _, spec := range []struct{ name, vis string }{{"open", "public"}, {"secret", "private"}} {
		if w := e.do("POST", "/api/v1/repos", map[string]any{"name": spec.name, "visibility": spec.vis, "readme": true}, sarah, scsrf); w.Code != 201 {
			t.Fatal(w.Code, w.Body.String())
		}
		putFile(t, e, "/api/v1/repos/sarah/"+spec.name, ".clawhammer/pipeline.yaml", manualPipeline, "", "", sarah, scsrf)
		if w := e.do("POST", "/api/v1/repos/sarah/"+spec.name+"/pipelines/pipeline/runs", map[string]any{}, sarah, scsrf); w.Code != 201 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	_ = tcsrf
	names := func(cookie string) []string {
		var out []string
		for _, x := range e.do("GET", "/api/v1/runs", nil, cookie, "").json()["runs"].([]any) {
			m := x.(map[string]any)
			out = append(out, m["owner"].(string)+"/"+m["repo"].(string))
		}
		return out
	}
	if got := names(sarah); len(got) != 2 {
		t.Fatalf("owner sees both: %v", got)
	}
	if got := names(tom); len(got) != 1 || got[0] != "sarah/open" {
		t.Fatalf("others see only readable Repositories: %v", got)
	}
	if w := e.do("GET", "/api/v1/runs", nil, "", ""); w.Code != 401 {
		t.Fatalf("global Runs need sign-in: %d", w.Code)
	}
	// filters
	if n := len(e.do("GET", "/api/v1/runs?status=completed", nil, sarah, "").json()["runs"].([]any)); n != 0 {
		t.Fatalf("status filter: %d", n)
	}
	// detail: frozen Pipeline source, path and format
	d := e.do("GET", "/api/v1/repos/sarah/open/runs/1", nil, tom, "").json()
	if d["source"] != manualPipeline || d["pipeline_path"] != ".clawhammer/pipeline.yaml" || d["pipeline_format"] != "yaml" || d["owner"] != "sarah" {
		t.Fatalf("%v", d)
	}
	// the Runner notice appears while no container runtime is reachable
	a := &agent.Agent{Server: &runsvc.Backend{Service: e.dep.Runs}, Cfg: agent.Config{Enabled: true, Concurrency: 1, Executor: "docker"},
		Connect: func(context.Context) (agent.Executor, string, error) {
			return nil, "", errString("No container runtime reachable at /var/run/docker.sock")
		}}
	a.Start(context.Background())
	for i := 0; i < 50; i++ {
		if n := e.do("GET", "/api/v1/repos/sarah/open/runs", nil, tom, "").json()["runner_notice"]; n != nil && n != "" {
			if n != "No container runtime reachable at /var/run/docker.sock" {
				t.Fatal(n)
			}
			return
		}
		sleepShort()
	}
	t.Fatal("runner notice missing")
}

type errString string

func (e errString) Error() string { return string(e) }

func sleepShort() { time.Sleep(20 * time.Millisecond) }
