package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/shell"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func (r *rig) newRunWith(executor, script string) *store.Run {
	pl := &plan.Plan{Stem: "ci", Pipeline: "ci", Matched: true, Jobs: []plan.JobPlan{{ID: "a", Key: "a", Name: "a", State: plan.StateQueued, Image: "alpine:3.20", Timeout: "1h"}}}
	p := &model.Pipeline{Jobs: model.OrderedMap[model.Job]{{Key: "a", Value: model.Job{Executor: executor, Steps: []model.Step{{Run: model.Expr(script)}}}}}}
	ev := plan.Event{Kind: plan.KindPush, Ref: "refs/heads/main", After: "abc", Actor: "d"}
	rn, err := r.svc.Create(r.ctx, run.CreateParams{Repo: r.repo, Pipeline: p, Plan: pl, Trigger: "push", SHA: "abc", Ref: "refs/heads/main", Event: ev})
	if err != nil {
		r.t.Fatal(err)
	}
	r.svc.Start(r.ctx)
	return rn
}

func TestShellExecutorRequiresAllowShell(t *testing.T) {
	r := newRig(t)
	a := &Agent{Cfg: Config{Enabled: true, Concurrency: 1, Executor: "shell", AllowShell: false, DataDir: t.TempDir()}, Server: r.be, Store: r.st}
	a.Start(r.ctx)
	rs, _ := r.st.Q().ListRunners(r.ctx)
	if len(rs) != 1 || rs[0].Status != store.RunnerUnavailable || rs[0].StatusDetail != `executor "shell" requires allow_shell = true` || rs[0].Executor != "shell" {
		t.Fatalf("%+v", rs)
	}
}

func shellAgent(t *testing.T, r *rig) *Agent {
	work := t.TempDir()
	sx, err := shell.New(shell.Config{AllowShell: true, WorkDir: work})
	if err != nil {
		t.Fatal(err)
	}
	sx.Checkout = func(_ context.Context, o client.CheckoutOptions) error {
		return os.WriteFile(filepath.Join(o.Dir, "f"), []byte("x"), 0o644)
	}
	return &Agent{Cfg: Config{Enabled: true, Concurrency: 1, Executor: "shell", AllowShell: true, Labels: []string{"linux"}, DataDir: work}, Server: r.be, Store: r.st,
		Heartbeat: 20 * time.Millisecond, Recheck: 50 * time.Millisecond, ClaimWait: 100 * time.Millisecond,
		Connect: func(context.Context) (Executor, string, error) { return sx, "arm64", nil }}
}

func TestShellOnlyRunnerRunsShellJobsAndSkipsContainerJobs(t *testing.T) {
	r := newRig(t)
	container := r.newRunWith("", "echo container")
	shellRun := r.newRunWith("shell", "echo from-the-host && test -f f")
	ctx, cancel := context.WithCancel(r.ctx)
	a := shellAgent(t, r)
	a.Start(ctx)
	done := r.waitRun(shellRun.Number, store.RunCompleted)
	if done.Conclusion != store.ConclSuccess {
		t.Fatalf("shell Run: %s", done.Conclusion)
	}
	// the container Job stays queued: a shell-only Runner is not eligible for it
	time.Sleep(300 * time.Millisecond)
	cr, _ := r.st.Q().RunByNumber(r.ctx, r.repo.ID, container.Number)
	if cr.Status == store.RunCompleted || cr.Status == store.RunRunning {
		t.Fatalf("container Job must not be claimed by a shell-only Runner: %s", cr.Status)
	}
	cancel()
	a.Wait()
	rs, _ := r.st.Q().ListRunners(r.ctx)
	if len(rs) != 1 || rs[0].Executor != "shell" || rs[0].Status != store.RunnerOnline {
		t.Fatalf("%+v", rs)
	}
}

func TestRouterSendsShellJobsToTheShellExecutor(t *testing.T) {
	var got []string
	mk := func(name string) *fakeExec {
		return &fakeExec{run: func(_ context.Context, p *proto.JobPayload, _ docker.Sink) proto.Result {
			got = append(got, name+":"+p.Executor)
			return proto.Result{Conclusion: "success"}
		}}
	}
	rt := router{container: mk("container"), shell: mk("shell")}
	rt.Run(context.Background(), &proto.JobPayload{Executor: "shell"}, nil)
	rt.Run(context.Background(), &proto.JobPayload{Executor: ""}, nil)
	rt.Run(context.Background(), &proto.JobPayload{Executor: "container"}, nil)
	if strings.Join(got, ",") != "shell:shell,container:,container:container" {
		t.Fatal(got)
	}
	if n, _ := rt.Sweep(context.Background(), func(string) bool { return false }); n != 0 {
		t.Fatal(n)
	}
}
