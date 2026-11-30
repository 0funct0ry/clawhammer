package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestFailuresStore(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q, now := s.Q(), time.Now()
		uid := domain.NewID()
		_ = q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now)
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
		_ = q.CreateRepo(ctx, r, now)
		mk := func() (*Run, []*Job) {
			run := &Run{RepoID: r.ID, PipelineStem: "ci", Trigger: "push", SHA: "abc", Status: RunQueued, CreatedAt: now}
			if err := q.InsertRun(ctx, run, []*Job{{Key: "a", Status: JobQueued, QueuedAt: &now}}, nil); err != nil {
				t.Fatal(err)
			}
			jobs, _ := q.JobsOfRun(ctx, run.ID)
			return run, jobs
		}
		r1, j1 := mk()
		r2, j2 := mk()
		row := func(run *Run, fp string) *FailureRow {
			return &FailureRow{RepoID: r.ID, RunID: run.ID, Attempt: 1, Tool: "go-test", Severity: "error", Fingerprint: fp, Path: "a_test.go", Line: 3}
		}
		if err := q.ReplaceJobFailures(ctx, j1[0].ID, []*FailureRow{row(r1, "x"), row(r1, "y")}, now); err != nil {
			t.Fatal(err)
		}
		if err := q.ReplaceJobFailures(ctx, j2[0].ID, []*FailureRow{row(r2, "x")}, now); err != nil {
			t.Fatal(err)
		}
		got, _ := q.FailuresOfRun(ctx, r1.ID)
		if len(got) != 2 || got[0].Fingerprint != "x" {
			t.Fatalf("%+v", got)
		}
		m, err := q.FirstSeenRuns(ctx, r.ID, "ci", "", []string{"x", "y", "z"}, now.Add(-time.Hour))
		if err != nil || m["x"] != r1.Number || m["y"] != r1.Number || len(m) != 2 {
			t.Fatalf("%v %v", m, err)
		}
		if m, _ := q.FirstSeenRuns(ctx, r.ID, "other", "", []string{"x"}, now.Add(-time.Hour)); len(m) != 0 {
			t.Fatal("pipeline isolation")
		}
		// retry replaces
		_ = q.ReplaceJobFailures(ctx, j1[0].ID, []*FailureRow{row(r1, "z")}, now)
		if got, _ := q.FailuresOfJob(ctx, j1[0].ID); len(got) != 1 || got[0].Fingerprint != "z" {
			t.Fatal("replace")
		}
		if got, _ := q.FailuresOfRuns(ctx, []string{r1.ID, r2.ID}, "a_"); len(got) != 2 {
			t.Fatal(len(got))
		}
	})
}
