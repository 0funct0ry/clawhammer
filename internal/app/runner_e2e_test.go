package app

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/runner/agent"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
)

// checkoutExec stands in for the container: it performs the real checkout with the Job's clone
// token against the running server, then "runs" the Steps by echoing them.
type checkoutExec struct {
	t     *testing.T
	files map[string]string
}

func (x *checkoutExec) Run(ctx context.Context, p *proto.JobPayload, s docker.Sink) proto.Result {
	dir := filepath.Join(x.t.TempDir(), "w")
	if err := client.Checkout(ctx, client.CheckoutOptions{URL: p.CloneURL, Token: p.CloneToken, Dir: dir, SHA: p.SHA, Ref: p.FetchRefspec, Depth: p.Depth}); err != nil {
		return proto.Result{Conclusion: "failure", Infrastructure: true, Reason: err.Error()}
	}
	for name := range x.files {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != x.files[name] {
			return proto.Result{Conclusion: "failure", Reason: "checkout content mismatch for " + name}
		}
	}
	for _, st := range p.Steps {
		s.Step(proto.StepUpdate{Idx: st.Idx, Status: "running"})
		s.Line(st.Idx, "stdout", st.Run)
		s.Step(proto.StepUpdate{Idx: st.Idx, Status: "completed", Conclusion: "success"})
	}
	return proto.Result{Conclusion: "success"}
}
func (x *checkoutExec) Sweep(context.Context, func(string) bool) (int, error) { return 0, nil }

func TestPushToGreenRunThroughTheEmbeddedRunner(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, "hello.txt", "hi", "", "", ck, csrf)
	putFile(t, e, base, ".clawhammer/pipeline.yaml", goodPipeline, "", "", ck, csrf)
	srv := httptest.NewServer(e.h)
	defer srv.Close()

	be := &runsvc.Backend{Service: e.dep.Runs, CloneBase: srv.URL, ServerURL: "http://example", Poll: 20 * time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &agent.Agent{Server: be, Store: e.dep.Store, Heartbeat: 50 * time.Millisecond, Recheck: time.Second, ClaimWait: 100 * time.Millisecond,
		Cfg: agent.Config{Enabled: true, Concurrency: 1, Executor: "docker", Labels: []string{"linux", "embedded"}},
		Connect: func(context.Context) (agent.Executor, string, error) {
			return &checkoutExec{t: t, files: map[string]string{"hello.txt": "hi"}}, "amd64", nil
		}}
	e.dep.Runs.Start(ctx)
	process(t, e)
	a.Start(ctx)
	var run map[string]any
	for i := 0; i < 300; i++ {
		rs := runsOf(e, base, ck)
		if len(rs) > 0 && rs[0].(map[string]any)["status"] == "completed" {
			run = rs[0].(map[string]any)
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if run == nil || run["conclusion"] != "success" {
		t.Fatalf("run did not go green: %v", run)
	}
	cancel()
	a.Wait()

	full := e.do("GET", base+"/runs/1", nil, ck, "").json()
	job := full["jobs"].([]any)[0].(map[string]any)
	if job["conclusion"] != "success" || job["steps"].([]any)[0].(map[string]any)["conclusion"] != "success" {
		t.Fatalf("%v", job)
	}
	txt := e.do("GET", "/api/v1/jobs/"+job["id"].(string)+"/logs.txt", nil, ck, "").Body.String()
	if txt != "##[group]echo hi\necho hi\n" {
		t.Fatalf("%q", txt)
	}
	// the clone token died with the Job
	if _, ok := e.dep.Runs.AuthenticateJobToken("cwj_whatever"); ok {
		t.Fatal("unknown token accepted")
	}
}

func TestRunnersAPIIsSiteAdminOnly(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, _ := e.signInAs(boss, bcsrf, "sarah")
	if w := e.do("GET", "/api/v1/runners", nil, sarah, ""); w.Code != 403 {
		t.Fatalf("non-admin: %d", w.Code)
	}
	if w := e.do("GET", "/api/v1/runners", nil, "", ""); w.Code != 401 {
		t.Fatalf("anonymous: %d", w.Code)
	}
	a := &agent.Agent{Server: &runsvc.Backend{Service: e.dep.Runs}, Cfg: agent.Config{Enabled: false, Concurrency: 1}}
	a.Start(context.Background())
	w := e.do("GET", "/api/v1/runners", nil, boss, "")
	rs := w.json()["runners"].([]any)
	if w.Code != 200 || len(rs) != 1 || rs[0].(map[string]any)["status"] != "disabled" || rs[0].(map[string]any)["kind"] != "embedded" {
		t.Fatal(w.Code, w.Body.String())
	}
}
