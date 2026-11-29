package agent

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type fakeExec struct {
	run   func(ctx context.Context, p *proto.JobPayload, s docker.Sink) proto.Result
	swept int
}

func (f *fakeExec) Run(ctx context.Context, p *proto.JobPayload, s docker.Sink) proto.Result {
	return f.run(ctx, p, s)
}
func (f *fakeExec) Sweep(context.Context, func(string) bool) (int, error) { f.swept++; return 0, nil }

type rig struct {
	t    *testing.T
	st   *store.Store
	svc  *run.Service
	be   *run.Backend
	hub  *logs.Hub
	repo *domain.Repo
	ctx  context.Context
}

func newRig(t *testing.T) *rig {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q, now, uid := st.Q(), time.Now(), domain.NewID()
	_ = q.CreateUser(ctx, uid, "d", "D", "d@x.io", "h", true, now)
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
	_ = q.CreateRepo(ctx, r, now)
	svc := run.New(st)
	hub := logs.NewHub(st, blob.NewLocal(t.TempDir()))
	svc.Logs = hub
	return &rig{t: t, st: st, svc: svc, be: &run.Backend{Service: svc, CloneBase: "http://127.0.0.1:1", ServerURL: "http://x", Poll: 20 * time.Millisecond}, hub: hub, repo: r, ctx: ctx}
}

func (r *rig) newRun() *store.Run {
	pl := &plan.Plan{Stem: "ci", Pipeline: "ci", Matched: true, Jobs: []plan.JobPlan{{ID: "a", Key: "a", Name: "a", State: plan.StateQueued, Image: "alpine:3.20", Timeout: "1h"}}}
	p := &model.Pipeline{Jobs: model.OrderedMap[model.Job]{{Key: "a", Value: model.Job{Steps: []model.Step{{Run: "echo ${ git.branch }"}}}}}}
	ev := plan.Event{Kind: plan.KindPush, Ref: "refs/heads/main", After: "abc", Actor: "d"}
	run, err := r.svc.Create(r.ctx, run.CreateParams{Repo: r.repo, Pipeline: p, Plan: pl, Trigger: "push", SHA: "abc", Ref: "refs/heads/main", Event: ev})
	if err != nil {
		r.t.Fatal(err)
	}
	r.svc.Start(r.ctx)
	return run
}

func (r *rig) agent(ex Executor, connErr error) *Agent {
	a := &Agent{Cfg: Config{Enabled: true, Concurrency: 1, Executor: "docker", Labels: []string{"linux", "embedded"}, Version: "t"}, Server: r.be, Store: r.st,
		Heartbeat: 20 * time.Millisecond, Recheck: 50 * time.Millisecond, ClaimWait: 100 * time.Millisecond,
		Connect: func(context.Context) (Executor, string, error) {
			if connErr != nil {
				return nil, "", connErr
			}
			return ex, "arm64", nil
		}}
	return a
}

func (r *rig) waitRun(n int, want string) *store.Run {
	r.t.Helper()
	for i := 0; i < 300; i++ {
		x, _ := r.st.Q().RunByNumber(r.ctx, r.repo.ID, n)
		if x != nil && x.Status == want {
			return x
		}
		time.Sleep(20 * time.Millisecond)
	}
	r.t.Fatalf("run %d never reached %s", n, want)
	return nil
}

func TestEmbeddedRunnerRunsAJobEndToEnd(t *testing.T) {
	r := newRig(t)
	var got *proto.JobPayload
	ex := &fakeExec{run: func(_ context.Context, p *proto.JobPayload, s docker.Sink) proto.Result {
		got = p
		s.Line(-1, "stdout", "set up")
		s.Step(proto.StepUpdate{Idx: 0, Status: "running"})
		s.Line(0, "stdout", "hello")
		s.Step(proto.StepUpdate{Idx: 0, Status: "completed", Conclusion: "success"})
		return proto.Result{Conclusion: "success"}
	}}
	run := r.newRun()
	ctx, cancel := context.WithCancel(r.ctx)
	a := r.agent(ex, nil)
	a.Start(ctx)
	done := r.waitRun(run.Number, store.RunCompleted)
	cancel()
	a.Wait()
	if done.Conclusion != store.ConclSuccess {
		t.Fatal(done.Conclusion)
	}
	if got.Steps[0].Run != "echo main" || got.Image != "alpine:3.20" || got.CloneToken == "" || got.RepoOwner == "" {
		t.Fatalf("payload not rendered: %+v", got)
	}
	jobs, _ := r.st.Q().JobsOfRun(r.ctx, run.ID)
	ls, _ := r.hub.Read(r.ctx, jobs[0].ID, 1, 0, 10)
	if len(ls) != 2 || ls[1].Text != "hello" || ls[1].Step != 0 {
		t.Fatalf("%+v", ls)
	}
	steps, _ := r.st.Q().StepsOfJob(r.ctx, jobs[0].ID)
	if steps[0].Conclusion != "success" {
		t.Fatalf("%+v", steps[0])
	}
	rn, _ := r.st.Q().ListRunners(r.ctx)
	if len(rn) != 1 || rn[0].Status != store.RunnerOnline || rn[0].Kind != "embedded" || !contains(rn[0].Labels, "arm64") || !contains(rn[0].Labels, "linux") {
		t.Fatalf("%+v", rn)
	}
	if ex.swept == 0 {
		t.Fatal("the sweeper runs at start")
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestUnavailableRuntimeKeepsJobsQueuedAndRecovers(t *testing.T) {
	r := newRig(t)
	run := r.newRun()
	ctx, cancel := context.WithCancel(r.ctx)
	defer cancel()
	var mu sync.Mutex
	up := false
	a := r.agent(nil, nil)
	a.Connect = func(context.Context) (Executor, string, error) {
		mu.Lock()
		defer mu.Unlock()
		if !up {
			return nil, "", errors.New("No container runtime reachable at /var/run/docker.sock")
		}
		return &fakeExec{run: func(context.Context, *proto.JobPayload, docker.Sink) proto.Result {
			return proto.Result{Conclusion: "success"}
		}}, "amd64", nil
	}
	a.Start(ctx)
	time.Sleep(200 * time.Millisecond)
	rn, _ := r.st.Q().ListRunners(r.ctx)
	if len(rn) != 1 || rn[0].Status != store.RunnerUnavailable || rn[0].StatusDetail == "" {
		t.Fatalf("%+v", rn)
	}
	if x, _ := r.st.Q().RunByNumber(r.ctx, r.repo.ID, run.Number); x.Status == store.RunCompleted {
		t.Fatal("Jobs must stay queued without a runtime")
	}
	mu.Lock()
	up = true
	mu.Unlock()
	r.waitRun(run.Number, store.RunCompleted)
	if rn, _ = r.st.Q().ListRunners(r.ctx); rn[0].Status != store.RunnerOnline {
		t.Fatalf("%+v", rn[0])
	}
	cancel()
	a.Wait()
}

func TestDisabledAndShellExecutorRegisterWithoutRunning(t *testing.T) {
	r := newRig(t)
	a := r.agent(nil, nil)
	a.Cfg.Enabled = false
	a.Start(r.ctx)
	if rn, _ := r.st.Q().ListRunners(r.ctx); rn[0].Status != store.RunnerDisabled {
		t.Fatalf("%+v", rn[0])
	}
	b := r.agent(nil, nil)
	b.Cfg.Executor = "shell"
	b.Start(r.ctx)
	if rn, _ := r.st.Q().ListRunners(r.ctx); rn[0].Status != store.RunnerUnavailable {
		t.Fatalf("%+v", rn[0])
	}
}

func TestCancelRequestStopsTheJob(t *testing.T) {
	r := newRig(t)
	ex := &fakeExec{run: func(ctx context.Context, p *proto.JobPayload, s docker.Sink) proto.Result {
		<-ctx.Done()
		return proto.Result{Conclusion: "cancelled"}
	}}
	run := r.newRun()
	ctx, cancel := context.WithCancel(r.ctx)
	a := r.agent(ex, nil)
	a.Start(ctx)
	for i := 0; i < 200; i++ {
		if j, _ := r.st.Q().JobsOfRun(r.ctx, run.ID); len(j) > 0 && j[0].Status == store.JobRunning {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := r.svc.Cancel(r.ctx, run.ID, "user"); err != nil {
		t.Fatal(err)
	}
	done := r.waitRun(run.Number, store.RunCompleted)
	if done.Conclusion != store.ConclCancelled {
		t.Fatal(done.Conclusion)
	}
	cancel()
	a.Wait()
}

func TestShutdownRequeuesRunningJobs(t *testing.T) {
	r := newRig(t)
	started := make(chan struct{}, 1)
	ex := &fakeExec{run: func(ctx context.Context, p *proto.JobPayload, s docker.Sink) proto.Result {
		started <- struct{}{}
		<-ctx.Done()
		return proto.Result{Conclusion: "cancelled"}
	}}
	run := r.newRun()
	ctx, cancel := context.WithCancel(r.ctx)
	a := r.agent(ex, nil)
	a.Start(ctx)
	<-started
	cancel() // graceful shutdown
	a.Wait()
	jobs, _ := r.st.Q().JobsOfRun(r.ctx, run.ID)
	if jobs[0].Status != store.JobQueued || jobs[0].Attempt != 2 {
		t.Fatalf("a running Job must go back to the queue: %s attempt %d", jobs[0].Status, jobs[0].Attempt)
	}
}
