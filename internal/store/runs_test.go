package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestRunsJobsClaim(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		now := time.Now()
		uid := domain.NewID()
		if err := q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
			t.Fatal(err)
		}
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
		if err := q.CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		mk := func(ev string) *Run {
			return &Run{RepoID: r.ID, PipelineStem: "ci", Trigger: "push", TriggerEventID: ev, SHA: "abc", Status: RunQueued, CreatedAt: now}
		}
		run := mk("e1")
		jobs := []*Job{{Key: "a", Status: JobQueued, QueuedAt: &now}, {Key: "b", Status: JobBlocked}}
		if err := q.InsertRun(ctx, run, jobs, []*Step{{JobID: "", Idx: 0, Status: StepPending}}[:0]); err != nil {
			t.Fatal(err)
		}
		run2 := mk("e2")
		if err := q.InsertRun(ctx, run2, nil, nil); err != nil || run2.Number != 2 {
			t.Fatal(err, run2.Number)
		}
		if err := q.InsertRun(ctx, mk("e1"), nil, nil); !IsUniqueViolation(err) {
			t.Fatalf("want unique violation, got %v", err)
		}
		got, err := q.RunByNumber(ctx, r.ID, 1)
		if err != nil || got.ID != run.ID {
			t.Fatal(err)
		}
		js, _ := q.JobsOfRun(ctx, run.ID)
		if len(js) != 2 || js[0].Key != "a" || js[1].Key != "b" {
			t.Fatalf("order %v", js)
		}
		ok1, _ := q.ClaimJob(ctx, js[0].ID, "r1", now)
		ok2, _ := q.ClaimJob(ctx, js[0].ID, "r2", now)
		if !ok1 || ok2 {
			t.Fatal("claim must be exclusive", ok1, ok2)
		}
		list, _ := q.ListRuns(ctx, RunFilter{RepoID: r.ID})
		if len(list) != 2 || list[0].Number != 2 {
			t.Fatal("list order")
		}
	})
}
