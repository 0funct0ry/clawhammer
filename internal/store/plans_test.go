package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestPlansAndTrajectoriesStore(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		uid := domain.NewID()
		if err := s.Q().CreateUser(ctx, uid, "ann", "", "a@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		repoID := domain.NewID()
		r := &domain.Repo{ID: repoID, OwnerKind: domain.OwnerUser, OwnerID: uid, Name: "app", Visibility: "private", DefaultBranch: "main"}
		if err := s.Q().CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		doc := domain.PlanDoc{Summary: "fix", Files: []domain.PlanFile{{Path: "a.go", Change: "modify"}}, EstimatedChangedLines: 4}
		p1 := &domain.Plan{ID: domain.NewID(), RepoID: repoID, Number: 42, Revision: 1, Status: domain.PlanProposed, AuthorID: uid, Doc: doc, CreatedAt: now}
		if err := q.InsertPlan(ctx, p1); err != nil {
			t.Fatal(err)
		}
		ok, err := q.SetPlanStatus(ctx, p1.ID, domain.PlanProposed, domain.PlanChangesRequested, "ann", "narrow it", false, now)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		if ok, _ := q.SetPlanStatus(ctx, p1.ID, domain.PlanProposed, domain.PlanApproved, "ann", "", false, now); ok {
			t.Fatal("second decision from stale status must fail")
		}
		p2 := &domain.Plan{ID: domain.NewID(), RepoID: repoID, Number: 42, Revision: 2, Status: domain.PlanProposed, AuthorID: uid, Doc: doc, CreatedAt: now.Add(time.Second)}
		if err := q.InsertPlan(ctx, p2); err != nil {
			t.Fatal(err)
		}
		l, _ := q.LatestPlan(ctx, repoID, 42)
		if l == nil || l.Revision != 2 || l.Author != "ann" || l.Doc.Files[0].Path != "a.go" {
			t.Fatalf("latest: %+v", l)
		}
		if revs, _ := q.PlanRevisions(ctx, repoID, 42); len(revs) != 2 || revs[0].DecisionNote != "narrow it" || revs[0].DecidedAt == nil {
			t.Fatalf("revisions: %+v", revs)
		}
		if aw, _ := q.PlansAwaitingDecision(ctx, []string{repoID}); len(aw) != 1 || aw[0].ID != p2.ID {
			t.Fatalf("awaiting: %+v", aw)
		}
		if n, _ := q.LatestPlan(ctx, repoID, 7); n != nil {
			t.Fatal("want nil for unknown number")
		}

		tr := &domain.Trajectory{ID: domain.NewID(), RepoID: repoID, PRNumber: 5, Agent: "scout", UploadedBy: uid, CreatedAt: now,
			Summary: domain.TrajectorySummary{Steps: 1}, Steps: []domain.TrajectoryStep{{T: 1, Kind: "note", Title: "hi"}}}
		if err := q.ReplaceTrajectory(ctx, tr); err != nil {
			t.Fatal(err)
		}
		tr2 := *tr
		tr2.ID = domain.NewID()
		tr2.Agent = "scout2"
		if err := q.ReplaceTrajectory(ctx, &tr2); err != nil {
			t.Fatal(err)
		}
		g, err := q.TrajectoryFor(ctx, repoID, 5, 0)
		if err != nil || g == nil || g.Agent != "scout2" || len(g.Steps) != 1 || g.Summary.Steps != 1 {
			t.Fatalf("trajectory: %+v %v", g, err)
		}
		if g, _ := q.TrajectoryFor(ctx, repoID, 6, 0); g != nil {
			t.Fatal("want nil")
		}
	})
}
