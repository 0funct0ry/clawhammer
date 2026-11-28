package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestCommitAuthorsFeedContributions(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		now := time.Now().UTC()
		uid := domain.NewID()
		if err := q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
			t.Fatal(err)
		}
		// A verified secondary address counts; an unverified one does not.
		if err := q.AddEmail(ctx, domain.NewID(), uid, "d@work.io", "tok", now); err != nil {
			t.Fatal(err)
		}
		if err := q.VerifyEmail(ctx, uid, "tok", now); err != nil {
			t.Fatal(err)
		}
		if err := q.AddEmail(ctx, domain.NewID(), uid, "d@pending.io", "tok2", now); err != nil {
			t.Fatal(err)
		}
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
		if err := q.CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		up := func(sha, email string) {
			t.Helper()
			if err := q.UpsertCommit(ctx, r.ID, CommitRow{SHA: sha, Generation: 1, CommittedAt: now, AuthorEmail: email, AuthorAt: now}); err != nil {
				t.Fatal(err)
			}
		}
		up("a1", "d@x.io")
		up("a2", "d@work.io")
		up("a3", "d@pending.io")
		up("a4", "stranger@x.io")

		// A legacy row (no author) is not "known", then a later walk fills it in.
		if _, err := q.exec(ctx, `INSERT INTO commit_index (repo_id, sha, parents, generation, committed_at) VALUES (?, 'old', '', 1, ?)`, r.ID, q.ts(now)); err != nil {
			t.Fatal(err)
		}
		if _, ok, _ := q.CommitGeneration(ctx, r.ID, "old"); ok {
			t.Fatal("a row without an author must be walked again")
		}
		up("old", "d@x.io")
		if _, ok, _ := q.CommitGeneration(ctx, r.ID, "old"); !ok {
			t.Fatal("backfill must fill the author")
		}
		up("old", "someone-else@x.io") // a filled row is never overwritten

		m, err := q.Contributions(ctx, uid, now.AddDate(0, 0, -7), false)
		if err != nil {
			t.Fatal(err)
		}
		c := m[now.Format("2006-01-02")]
		if c == nil || c.Commits != 3 {
			t.Fatalf("want 3 commits (primary, verified secondary, backfilled), got %+v", c)
		}
	})
}
