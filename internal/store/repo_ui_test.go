package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestRepoUI(t *testing.T) {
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

		// stars are idempotent
		for i := 0; i < 2; i++ {
			if err := q.SetStar(ctx, uid, r.ID, true, now); err != nil {
				t.Fatal(err)
			}
		}
		if n, mine, _ := q.StarState(ctx, uid, r.ID); n != 1 || !mine {
			t.Fatal(n, mine)
		}
		if ids, _ := q.StarredRepoIDs(ctx, uid, 10); len(ids) != 1 {
			t.Fatal(ids)
		}
		_ = q.SetStar(ctx, uid, r.ID, false, now)
		if n, mine, _ := q.StarState(ctx, "", r.ID); n != 0 || mine {
			t.Fatal(n, mine)
		}

		// watches
		if err := q.SetWatch(ctx, uid, r.ID, "bogus", now); !isKind(err, domain.ErrInvalid) {
			t.Fatal(err)
		}
		_ = q.SetWatch(ctx, uid, r.ID, "all", now)
		_ = q.SetWatch(ctx, uid, r.ID, "participating", now)
		if n, m, _ := q.WatchState(ctx, uid, r.ID); n != 1 || m != "participating" {
			t.Fatal(n, m)
		}
		_ = q.SetWatch(ctx, uid, r.ID, "ignore", now)
		if n, m, _ := q.WatchState(ctx, uid, r.ID); n != 0 || m != "ignore" {
			t.Fatal(n, m)
		}
		_ = q.SetWatch(ctx, uid, r.ID, "", now)
		if _, m, _ := q.WatchState(ctx, uid, r.ID); m != "" {
			t.Fatal(m)
		}

		// topics and website
		tp, err := NormalizeTopics([]string{" Go ", "go", "git"})
		if err != nil || len(tp) != 2 || tp[0] != "git" {
			t.Fatal(tp, err)
		}
		if _, err := NormalizeTopics([]string{"a b"}); !isKind(err, domain.ErrInvalid) {
			t.Fatal(err)
		}
		_ = q.SetTopics(ctx, r.ID, tp)
		_ = q.SetTopics(ctx, r.ID, []string{"git"})
		if got, _ := q.Topics(ctx, r.ID); len(got) != 1 {
			t.Fatal(got)
		}
		_ = q.SetWebsite(ctx, r.ID, "https://x.io", now)
		if w, _ := q.Website(ctx, r.ID); w != "https://x.io" {
			t.Fatal(w)
		}

		// branch trash: 30-day window
		_ = q.TrashBranch(ctx, r.ID, "old", "abc", "daniel", now.Add(-40*24*time.Hour))
		_ = q.TrashBranch(ctx, r.ID, "feature", "def", "daniel", now)
		got, _ := q.TrashedBranches(ctx, r.ID, now.Add(-30*24*time.Hour))
		if len(got) != 1 || got[0].Name != "feature" {
			t.Fatal(got)
		}
		_ = q.PurgeBranchTrash(ctx, now.Add(-30*24*time.Hour))
		_ = q.UntrashBranch(ctx, r.ID, "feature")
		if got, _ := q.TrashedBranches(ctx, r.ID, now.Add(-100*24*time.Hour)); len(got) != 0 {
			t.Fatal(got)
		}

		// languages cache
		_ = q.PutLanguages(ctx, r.ID, "a1", `{"Go":10}`)
		_ = q.PutLanguages(ctx, r.ID, "a2", `{"Go":20}`)
		if sha, st, _ := q.Languages(ctx, r.ID); sha != "a2" || st != `{"Go":20}` {
			t.Fatal(sha, st)
		}
	})
}
