package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestShellQueries(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		r, uid := newIssueRepo(t, s)
		q := s.Q()
		due := time.Now().Add(24 * time.Hour)
		if err := q.CreateMilestone(ctx, r.ID, &domain.Milestone{ID: domain.NewID(), Title: "v1", State: "open", DueOn: &due}, time.Now()); err != nil {
			t.Fatal(err)
		}
		if err := q.CreateMilestone(ctx, r.ID, &domain.Milestone{ID: domain.NewID(), Title: "v2", State: "open"}, time.Now()); err != nil {
			t.Fatal(err)
		}
		for _, sort := range []string{"closest", "furthest", "most", "least"} {
			ms, err := q.ListMilestonesAcross(ctx, MilestoneFilter{Sort: sort})
			if err != nil || len(ms) != 2 {
				t.Fatal(sort, len(ms), err)
			}
		}
		if ms, _ := q.ListMilestonesAcross(ctx, MilestoneFilter{Query: "V2"}); len(ms) != 1 {
			t.Fatalf("query: %d", len(ms))
		}
		for _, sort := range []string{"updated", "newest", "alpha"} {
			if rs, err := q.ExploreRepos(ctx, "atlas", sort, 10, 0); err != nil || len(rs) != 1 {
				t.Fatal(sort, len(rs), err)
			}
		}
		if us, err := q.ExploreUsers(ctx, "dan", "newest", 10, 0); err != nil || len(us) != 1 {
			t.Fatal(len(us), err)
		}
		if _, err := q.ExploreOrgs(ctx, "x", "newest", 10, 0); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertEvent(ctx, "repo.created", uid, r.ID, uid, map[string]any{}, time.Now()); err != nil {
			t.Fatal(err)
		}
		if evs, err := q.FeedEvents(ctx, []string{uid}, uid, false, 10, 0); err != nil || len(evs) != 1 || evs[0].Actor != "daniel" {
			t.Fatal(evs, err)
		}
		if evs, err := q.FeedEvents(ctx, nil, uid, true, 10, 0); err != nil || len(evs) != 1 {
			t.Fatal(evs, err)
		}
	})
}
