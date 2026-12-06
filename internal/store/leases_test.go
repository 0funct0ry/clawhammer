package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestLeasesStore(t *testing.T) {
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
		l := &domain.Lease{ID: domain.NewID(), RepoID: repoID, HolderID: uid, TargetKind: domain.LeaseIssue, Target: "42", Purpose: "fix", AcquiredAt: now, ExpiresAt: now.Add(time.Hour)}
		if err := q.InsertLease(ctx, l); err != nil {
			t.Fatal(err)
		}
		old := &domain.Lease{ID: domain.NewID(), RepoID: repoID, HolderID: uid, TargetKind: domain.LeasePath, Target: "a/**", AcquiredAt: now.Add(-2 * time.Hour), ExpiresAt: now.Add(-time.Hour)}
		if err := q.InsertLease(ctx, old); err != nil {
			t.Fatal(err)
		}
		act, err := q.ActiveLeases(ctx, repoID, now)
		if err != nil || len(act) != 1 || act[0].Holder != "ann" || act[0].Target != "42" {
			t.Fatalf("active: %+v %v", act, err)
		}
		exp, _ := q.UnreleasedExpiredLeases(ctx, now)
		if len(exp) != 1 || exp[0].ID != old.ID {
			t.Fatalf("expired: %+v", exp)
		}
		if err := q.RenewLease(ctx, l.ID, now.Add(2*time.Hour)); err != nil {
			t.Fatal(err)
		}
		g, _ := q.GetLease(ctx, repoID, l.ID)
		if g.RenewCount != 1 || !g.ExpiresAt.Equal(now.Add(2*time.Hour)) || g.ReleasedAt != nil {
			t.Fatalf("renewed: %+v", g)
		}
		if ok, err := q.ReleaseLease(ctx, old.ID, "expired", now); err != nil || !ok {
			t.Fatalf("release: %v %v", ok, err)
		}
		if ok, _ := q.ReleaseLease(ctx, old.ID, "expired", now); ok {
			t.Fatal("double release")
		}
		g, _ = q.GetLease(ctx, repoID, old.ID)
		if g.ReleasedAt == nil || g.ReleasedReason != "expired" {
			t.Fatalf("released: %+v", g)
		}
		if h, _ := q.HeldLeasesByHolder(ctx, uid); len(h) != 1 {
			t.Fatalf("held: %d", len(h))
		}
	})
}
