package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestReposTokensCommits(t *testing.T) {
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
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "Atlas-API", Visibility: "private", DefaultBranch: "main"}
		if err := q.CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		dup := *r
		dup.ID = domain.NewID()
		dup.Name = "atlas-api" // case-insensitive uniqueness
		if err := q.CreateRepo(ctx, &dup, now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("want conflict, got %v", err)
		}
		got, err := q.RepoByPath(ctx, "daniel", "ATLAS-api")
		if err != nil || got.ID != r.ID || !got.Empty || got.Owner != "daniel" {
			t.Fatalf("%+v %v", got, err)
		}
		if err := q.MarkPushed(ctx, r.ID, 1234, now); err != nil {
			t.Fatal(err)
		}
		got, _ = q.RepoByID(ctx, r.ID)
		if got.Empty || got.SizeBytes != 1234 {
			t.Fatalf("%+v", got)
		}
		pub, _ := q.ListReposByOwner(ctx, uid, true, 10)
		all, _ := q.ListReposByOwner(ctx, uid, false, 10)
		if len(pub) != 0 || len(all) != 1 {
			t.Fatal(len(pub), len(all))
		}

		c := CommitRow{SHA: "abc", Generation: 1, CommittedAt: now}
		for i := 0; i < 2; i++ { // idempotent
			if err := q.UpsertCommit(ctx, r.ID, c); err != nil {
				t.Fatal(err)
			}
		}
		if n, _ := q.CountCommits(ctx, r.ID); n != 1 {
			t.Fatal(n)
		}
		if err := q.InsertEvent(ctx, "push", uid, r.ID, uid, map[string]string{"ref": "refs/heads/main"}, now); err != nil {
			t.Fatal(err)
		}

		tok := &domain.Token{ID: domain.NewID(), PrincipalID: uid, Kind: "pat", Name: "ci", Prefix: "cwh_pat_ab", Scopes: []string{"repo:read"}, RepoIDs: []string{r.ID}}
		if err := q.CreateToken(ctx, tok, "hash1", now); err != nil {
			t.Fatal(err)
		}
		gt, err := q.TokenByHash(ctx, "hash1")
		if err != nil || !gt.HasScope("repo:read") || gt.HasScope("repo:write") || !gt.AllowsRepo(r.ID) || gt.AllowsRepo("other") {
			t.Fatalf("%+v %v", gt, err)
		}
		_ = q.TouchToken(ctx, tok.ID, now)
		if ok, _ := q.DeleteToken(ctx, "someone-else", tok.ID); ok {
			t.Fatal("deleted another principal's token")
		}
		if ok, _ := q.DeleteToken(ctx, uid, tok.ID); !ok {
			t.Fatal("not deleted")
		}
	})
}
