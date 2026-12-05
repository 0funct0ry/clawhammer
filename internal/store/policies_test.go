package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestPoliciesQuotaAndRunaway(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		sponsor := domain.NewID()
		if err := s.Q().CreateUser(ctx, sponsor, "ann", "", "a@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		a := &domain.Agent{ID: domain.NewID(), Slug: "scout", DisplayName: "scout", OwnerKind: domain.OwnerUser, OwnerID: sponsor,
			SponsorID: sponsor, Client: "custom", Capabilities: domain.DefaultCapabilities()}
		if err := s.Q().CreateAgent(ctx, a, now); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		if p, err := q.PolicyAt(ctx, "repo", "r1"); err != nil || p != nil {
			t.Fatalf("empty: %v %v", p, err)
		}
		if _, err := q.PutPolicy(ctx, "repo", "r1", []byte(`{"tier":"act"}`), 3, "ann", now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("create with stale version: %v", err)
		}
		if v, err := q.PutPolicy(ctx, "repo", "r1", []byte(`{"tier":"act"}`), 0, "ann", now); err != nil || v != 1 {
			t.Fatalf("create: %d %v", v, err)
		}
		if _, err := q.PutPolicy(ctx, "repo", "r1", []byte(`{"tier":"suggest"}`), 0, "ann", now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("create twice: %v", err)
		}
		if v, err := q.PutPolicy(ctx, "repo", "r1", []byte(`{"tier":"suggest"}`), 1, "ann", now); err != nil || v != 2 {
			t.Fatalf("update: %d %v", v, err)
		}
		if _, err := q.PutPolicy(ctx, "repo", "r1", []byte(`{}`), 1, "ann", now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("stale update: %v", err)
		}
		got, _ := q.PolicyAt(ctx, "repo", "r1")
		if got.Version != 2 || string(got.Document) != `{"tier":"suggest"}` {
			t.Fatalf("got %+v", got)
		}

		w := now.Truncate(time.Hour)
		for i := 0; i < 2; i++ {
			if err := q.AddQuotaUsage(ctx, a.ID, w, Usage{APICalls: 5, Pushes: 1}); err != nil {
				t.Fatal(err)
			}
		}
		if err := q.AddQuotaUsage(ctx, a.ID, w.Add(-3*time.Hour), Usage{APICalls: 100}); err != nil {
			t.Fatal(err)
		}
		u, err := q.QuotaSince(ctx, a.ID, w)
		if err != nil || u.APICalls != 10 || u.Pushes != 2 {
			t.Fatalf("usage %+v %v", u, err)
		}
		if u, _ = q.QuotaSince(ctx, a.ID, w.Add(-4*time.Hour)); u.APICalls != 110 {
			t.Fatalf("usage %+v", u)
		}

		for i := 1; i <= 3; i++ {
			n, err := q.RecordQuotaHit(ctx, a.ID, "quota.pushes", now, now.Add(-time.Hour))
			if err != nil || n != i {
				t.Fatalf("hit %d: %d %v", i, n, err)
			}
		}
		for i, want := range []int{1, 2, 3} {
			if n, err := q.RunawayStreak(ctx, a.ID, "fp", now); err != nil || n != want {
				t.Fatalf("streak %d: %d %v", i, n, err)
			}
		}
		if n, _ := q.RunawayStreak(ctx, a.ID, "other", now); n != 1 {
			t.Fatalf("different fingerprint: %d", n)
		}
		if n, _ := q.RunawayStreak(ctx, a.ID, "", now); n != 0 {
			t.Fatalf("success: %d", n)
		}
		if err := q.ResetRunaway(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
	})
}
