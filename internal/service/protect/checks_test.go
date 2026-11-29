package protect

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func checksRig(t *testing.T) (*Service, *domain.Repo, func(created time.Time, status, approval string, jobs ...*store.Job) *store.Run) {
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
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Owner: "d", Name: "demo", Visibility: "public", DefaultBranch: "main"}
	_ = q.CreateRepo(ctx, r, now)
	mk := func(created time.Time, status, approval string, jobs ...*store.Job) *store.Run {
		run := &store.Run{RepoID: r.ID, PipelineStem: "ci", Trigger: "push", SHA: "abc", Status: status, Approval: approval, CreatedAt: created}
		if err := q.InsertRun(ctx, run, jobs, nil); err != nil {
			t.Fatal(err)
		}
		return run
	}
	return &Service{Store: st}, r, mk
}

func job(key, concl string) *store.Job {
	return &store.Job{Key: key, InstanceID: key + concl, Status: store.JobCompleted, Conclusion: concl}
}

func TestEvalCheckTable(t *testing.T) {
	s, r, mk := checksRig(t)
	ctx := context.Background()
	now := time.Now()
	state := func(check string) string { return s.EvalCheck(ctx, r, "abc", check).State }
	text := func(check string) string { return s.EvalCheck(ctx, r, "abc", check).Text }

	if state("ci/test") != CheckPending || text("ci/test") != "Waiting for ci/test" {
		t.Fatal("missing Run is pending")
	}
	mk(now, store.RunRunning, store.ApprovalNone, &store.Job{Key: "test", InstanceID: "t", Status: store.JobRunning})
	if state("ci/test") != CheckPending {
		t.Fatal("running Run is pending")
	}
	mk(now.Add(time.Second), store.RunCompleted, store.ApprovalNone, job("test", "success"), job("lint", "skipped"), job("mx", "success"), job("mx", "failure"))
	for check, want := range map[string]string{"ci/test": CheckSuccess, "ci/lint": CheckSuccess, "ci/mx": CheckFailed, "ci/nope": CheckFailed} {
		if got := state(check); got != want {
			t.Errorf("%s: %s want %s", check, got, want)
		}
	}
	if text("ci/nope") != "No Job nope in Pipeline ci" {
		t.Fatal(text("ci/nope"))
	}
	if l := s.EvalCheck(ctx, r, "abc", "ci/mx").Link; l == "" {
		t.Fatal("failed rows link to the Job")
	}
	// the latest Run wins: a newer queued Run turns a green check pending again
	mk(now.Add(2*time.Second), store.RunQueued, store.ApprovalNone, &store.Job{Key: "test", InstanceID: "t2", Status: store.JobBlocked})
	if state("ci/test") != CheckPending {
		t.Fatal("latest Run wins")
	}
	// ...and a green re-run turns it green
	mk(now.Add(3*time.Second), store.RunCompleted, store.ApprovalNone, job("test", "success"))
	if state("ci/test") != CheckSuccess {
		t.Fatal("re-run turns green")
	}
	// Runs awaiting approval are pending
	mk(now.Add(4*time.Second), store.RunQueued, store.ApprovalRequired, &store.Job{Key: "test", InstanceID: "t3", Status: store.JobBlocked})
	if got := s.EvalCheck(ctx, r, "abc", "ci/test"); got.State != CheckPending || got.Text != "Waiting for approval to run ci/test" {
		t.Fatalf("%+v", got)
	}
	// timed_out and cancelled are failures
	mk(now.Add(5*time.Second), store.RunCompleted, store.ApprovalNone, job("test", "timed_out"))
	if state("ci/test") != CheckFailed {
		t.Fatal("timed_out fails the check")
	}
	mk(now.Add(6*time.Second), store.RunCompleted, store.ApprovalNone, job("test", "cancelled"))
	if state("ci/test") != CheckFailed {
		t.Fatal("cancelled fails the check")
	}
	reqs := s.CheckRequirements(ctx, r, "abc", []string{"ci/test", "ci/lint"})
	if len(reqs) != 2 || reqs[0].Code != "protection.checks" || reqs[0].Met {
		t.Fatalf("one merge-box row per check, sorted: %+v", reqs)
	}
}
