package run

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type env struct {
	t    *testing.T
	s    *Service
	repo *domain.Repo
	ctx  context.Context
	now  time.Time
}

func newEnv(t *testing.T) *env {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q := st.Q()
	now := time.Now()
	uid := domain.NewID()
	if err := q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
		t.Fatal(err)
	}
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, s: New(st), repo: r, ctx: ctx, now: now}
	e.s.Now = func() time.Time { return e.now }
	return e
}

// create makes a Run from jobs given as key → needs (a "!" prefix on the key marks when: always()).
func (e *env) create(group string, cancelPrev bool, jobs ...plan.JobPlan) *store.Run {
	e.t.Helper()
	pl := &plan.Plan{Stem: "ci", Pipeline: "ci", Event: "push", Matched: true, Jobs: jobs, Group: group, GroupCancel: cancelPrev}
	p := &model.Pipeline{}
	for _, j := range jobs {
		p.Jobs = append(p.Jobs, model.Entry[model.Job]{Key: j.Key, Value: model.Job{Steps: []model.Step{{Run: "echo hi"}}}})
	}
	r, err := e.s.Create(e.ctx, CreateParams{Repo: e.repo, Pipeline: p, Plan: pl, Trigger: "push", SHA: "abc", Ref: "refs/heads/main", ActorID: "u"})
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

func jp(key string, needs ...string) plan.JobPlan {
	return plan.JobPlan{ID: key, Key: key, Name: key, Check: "ci/" + key, State: plan.StateQueued, Needs: needs}
}

func (e *env) sched() {
	e.t.Helper()
	if err := e.s.Schedule(e.ctx); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) claim() *store.Job {
	e.t.Helper()
	e.sched()
	j, _, err := e.s.Claim(e.ctx, ClaimOptions{RunnerID: "r1", Labels: []string{"linux"}})
	if err != nil {
		e.t.Fatal(err)
	}
	return j
}

func (e *env) finish(j *store.Job, concl string) {
	e.t.Helper()
	if err := e.s.Complete(e.ctx, j.ID, proto.Result{Conclusion: concl}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) run(r *store.Run) *store.Run {
	x, err := e.s.Store.Q().RunByID(e.ctx, r.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return x
}

func (e *env) job(r *store.Run, key string) *store.Job {
	js, _ := e.s.Store.Q().JobsOfRun(e.ctx, r.ID)
	for _, j := range js {
		if j.Key == key {
			return j
		}
	}
	e.t.Fatal("no job", key)
	return nil
}

func TestHappyPathNeedsOrder(t *testing.T) {
	e := newEnv(t)
	r := e.create("", false, jp("build"), jp("test", "build"))
	j := e.claim()
	if j == nil || j.Key != "build" {
		t.Fatalf("first claim %v", j)
	}
	if e.claim() != nil {
		t.Fatal("test must wait for build")
	}
	if got := e.run(r); got.Status != store.RunRunning {
		t.Fatal(got.Status)
	}
	e.finish(j, store.ConclSuccess)
	j2 := e.claim()
	if j2 == nil || j2.Key != "test" {
		t.Fatal("test should follow build")
	}
	e.finish(j2, store.ConclSuccess)
	got := e.run(r)
	if got.Status != store.RunCompleted || got.Conclusion != store.ConclSuccess {
		t.Fatalf("%s/%s", got.Status, got.Conclusion)
	}
}

func TestFailureSkipsDownstreamUnlessAlways(t *testing.T) {
	e := newEnv(t)
	alw := jp("notify", "build")
	alw.When = "always()"
	r := e.create("", false, jp("build"), jp("test", "build"), alw)
	e.finish(e.claim(), store.ConclFailure)
	e.sched()
	if c := e.job(r, "test"); c.Conclusion != store.ConclSkipped {
		t.Fatalf("test: %s/%s", c.Status, c.Conclusion)
	}
	n := e.claim()
	if n == nil || n.Key != "notify" {
		t.Fatal("always() job must run after failure")
	}
	e.finish(n, store.ConclSuccess)
	if got := e.run(r); got.Conclusion != store.ConclFailure {
		t.Fatal(got.Conclusion)
	}
}

func TestCancelAndAlwaysDoesNotRun(t *testing.T) {
	e := newEnv(t)
	alw := jp("notify", "build")
	alw.When = "always()"
	r := e.create("", false, jp("build"), alw)
	j := e.claim()
	if _, err := e.s.Cancel(e.ctx, r.ID, "user"); err != nil {
		t.Fatal(err)
	}
	if hb, _ := e.s.Heartbeat(e.ctx, j.ID); !hb {
		t.Fatal("running job must be told to cancel")
	}
	e.finish(j, store.ConclCancelled)
	if got := e.run(r); got.Status != store.RunCompleted || got.Conclusion != store.ConclCancelled {
		t.Fatalf("%s/%s", got.Status, got.Conclusion)
	}
	if _, err := e.s.Cancel(e.ctx, r.ID, "x"); err == nil {
		t.Fatal("cancel of completed run must fail")
	}
}

func TestInfraRetryAndExhaustion(t *testing.T) {
	e := newEnv(t)
	r := e.create("", false, jp("build"))
	j := e.claim()
	if err := e.s.Complete(e.ctx, j.ID, proto.Result{Conclusion: store.ConclFailure, Infrastructure: true, Reason: "docker"}); err != nil {
		t.Fatal(err)
	}
	j = e.claim()
	if j == nil || j.Attempt != 2 {
		t.Fatalf("retry expected, got %+v", j)
	}
	if err := e.s.Complete(e.ctx, j.ID, proto.Result{Conclusion: store.ConclFailure, Infrastructure: true, Reason: "docker"}); err != nil {
		t.Fatal(err)
	}
	if c := e.job(r, "build"); c.Status != store.JobCompleted || c.Conclusion != store.ConclFailure {
		t.Fatalf("%s/%s", c.Status, c.Conclusion)
	}
	// idempotent complete
	if err := e.s.Complete(e.ctx, j.ID, proto.Result{Conclusion: store.ConclSuccess}); err != nil {
		t.Fatal(err)
	}
	if c := e.job(r, "build"); c.Conclusion != store.ConclFailure {
		t.Fatal("terminal job must not change")
	}
}

func TestHeartbeatLossAndTimeout(t *testing.T) {
	e := newEnv(t)
	r := e.create("", false, jp("a"), jp("b"))
	a := e.claim()
	b := e.claim()
	if err := e.s.StartJob(e.ctx, a.ID, 10*time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := e.s.StartJob(e.ctx, b.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(30 * time.Second)
	_, _ = e.s.Heartbeat(e.ctx, a.ID)
	e.now = e.now.Add(45 * time.Second) // b: 75s without heartbeat and past deadline; a: 45s
	e.sched()
	if c := e.job(r, "b"); c.Status != store.JobQueued || c.Attempt != 2 {
		t.Fatalf("b lost: %s attempt %d", c.Status, c.Attempt)
	}
	if c := e.job(r, "a"); c.Status != store.JobRunning {
		t.Fatalf("a: %s", c.Status)
	}
	// deadline: a's deadline is in 10 min; advance and keep it alive
	e.now = e.now.Add(11 * time.Minute)
	_, _ = e.s.Heartbeat(e.ctx, a.ID)
	e.sched()
	if hb, _ := e.s.Heartbeat(e.ctx, a.ID); !hb {
		t.Fatal("deadline must request cancel")
	}
	e.finish(a, store.ConclCancelled)
	if c := e.job(r, "a"); c.Conclusion != store.ConclTimedOut {
		t.Fatal(c.Conclusion)
	}
}

func TestConcurrencyGroups(t *testing.T) {
	e := newEnv(t)
	r1 := e.create("g", false, jp("a"))
	r2 := e.create("g", false, jp("a"))
	e.sched()
	if got := e.run(r2); got.QueuedReason != "waiting for #1" {
		t.Fatalf("reason %q", got.QueuedReason)
	}
	j := e.claim()
	if j.RunID != r1.ID || e.claim() != nil {
		t.Fatal("second run must serialise")
	}
	e.finish(j, store.ConclSuccess)
	if j2 := e.claim(); j2 == nil || j2.RunID != r2.ID {
		t.Fatal("second run should start once the first completes")
	}
	// cancel_previous
	e2 := newEnv(t)
	o := e2.create("p", true, jp("a"))
	e2.create("p", true, jp("a"))
	if got := e2.run(o); got.Status != store.RunCompleted || got.Conclusion != store.ConclCancelled || got.Reason != "superseded by #2" {
		t.Fatalf("%+v", got)
	}
}

func TestRerunFailedOnly(t *testing.T) {
	e := newEnv(t)
	r := e.create("", false, jp("build"), jp("test", "build"))
	e.finish(e.claim(), store.ConclSuccess)
	e.finish(e.claim(), store.ConclFailure)
	if _, err := e.s.Rerun(e.ctx, e.repo, 1, true, "u"); err != nil {
		t.Fatal(err)
	}
	nr, _ := e.s.Store.Q().RunByNumber(e.ctx, e.repo.ID, 2)
	if nr.RerunOfRunID != r.ID {
		t.Fatal("link")
	}
	b := e.job(nr, "build")
	if b.Status != store.JobCompleted || b.ReusedFromJobID == "" {
		t.Fatal("build should be reused")
	}
	j := e.claim()
	if j == nil || j.Key != "test" || j.RunID != nr.ID {
		t.Fatalf("only test should run: %+v", j)
	}
	e.finish(j, store.ConclSuccess)
	if got := e.run(nr); got.Conclusion != store.ConclSuccess {
		t.Fatal(got.Conclusion)
	}
	if _, err := e.s.Rerun(e.ctx, e.repo, 2, false, "u"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.Rerun(e.ctx, e.repo, 3, false, "u"); err == nil {
		t.Fatal("rerun of non-completed run must fail")
	}
}

func TestApprovalGateAndFloodGuard(t *testing.T) {
	e := newEnv(t)
	pl := &plan.Plan{Stem: "ci", Pipeline: "ci", Jobs: []plan.JobPlan{jp("a")}}
	r, err := e.s.Create(e.ctx, CreateParams{Repo: e.repo, Plan: pl, Trigger: "pr", SHA: "x", NeedsApproval: true})
	if err != nil {
		t.Fatal(err)
	}
	if e.claim() != nil {
		t.Fatal("unapproved run must not be claimable")
	}
	if _, err := e.s.Approve(e.ctx, r.ID, "u"); err != nil {
		t.Fatal(err)
	}
	if e.claim() == nil {
		t.Fatal("approved run should run")
	}
	e.s.MaxQueued = 1
	r2, _ := e.s.Create(e.ctx, CreateParams{Repo: e.repo, Plan: pl, Trigger: "push", SHA: "y"})
	if r2.Status != store.RunCompleted || r2.Reason != "too_many_queued" {
		t.Fatalf("%+v", r2)
	}
}

func TestConclusionOrdering(t *testing.T) {
	mk := func(c ...string) []*store.Job {
		var js []*store.Job
		for _, x := range c {
			js = append(js, &store.Job{Conclusion: x})
		}
		return js
	}
	cases := map[string][]string{
		store.ConclFailure:   {"success", "failure", "timed_out", "cancelled"},
		store.ConclTimedOut:  {"success", "timed_out", "cancelled"},
		store.ConclCancelled: {"success", "cancelled", "skipped"},
		store.ConclSuccess:   {"skipped", "success"},
		store.ConclSkipped:   {"skipped", "skipped"},
	}
	for want, in := range cases {
		if got := RunConclusion(mk(in...)); got != want {
			t.Errorf("%v → %s want %s", in, got, want)
		}
	}
}

func TestCancelRejectsUnapprovedAndRerunCountsAsApproval(t *testing.T) {
	e := newEnv(t)
	pl := &plan.Plan{Stem: "ci", Pipeline: "ci", Jobs: []plan.JobPlan{jp("a")}}
	r, _ := e.s.Create(e.ctx, CreateParams{Repo: e.repo, Plan: pl, Trigger: "pr", SHA: "x", NeedsApproval: true})
	if _, err := e.s.Rerun(e.ctx, e.repo, r.Number, false, "u"); err == nil {
		t.Fatal("a Run that never completed cannot be re-run")
	}
	got, err := e.s.Cancel(e.ctx, r.ID, "whatever")
	if err != nil || got.Reason != "rejected" || got.Conclusion != store.ConclCancelled {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := e.s.Rerun(e.ctx, e.repo, r.Number, false, "u"); err == nil {
		t.Fatal("a never-approved Run can only be approved, not re-run")
	}
	// an approved-then-completed fork Run re-runs without a new gate
	r2, _ := e.s.Create(e.ctx, CreateParams{Repo: e.repo, Plan: pl, Trigger: "pr", SHA: "y", NeedsApproval: true})
	if _, err := e.s.Approve(e.ctx, r2.ID, "boss"); err != nil {
		t.Fatal(err)
	}
	e.finish(e.claim(), store.ConclFailure)
	nr, err := e.s.Rerun(e.ctx, e.repo, r2.Number, false, "boss")
	if err != nil || nr.Approval != store.ApprovalApproved {
		t.Fatalf("%+v %v", nr, err)
	}
	if e.claim() == nil {
		t.Fatal("re-run should be claimable at once")
	}
}
