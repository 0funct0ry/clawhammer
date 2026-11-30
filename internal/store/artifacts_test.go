package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestArtifactsAndCachesStore(t *testing.T) {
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
		run := &Run{RepoID: r.ID, PipelineStem: "ci", Trigger: "push", SHA: "abc", Status: RunQueued, CreatedAt: now}
		if err := q.InsertRun(ctx, run, []*Job{{Key: "a", Status: JobQueued, QueuedAt: &now}}, nil); err != nil {
			t.Fatal(err)
		}
		jobs, _ := q.JobsOfRun(ctx, run.ID)
		exp := now.Add(-time.Hour)
		a := &ArtifactRow{RepoID: r.ID, RunID: run.ID, JobID: jobs[0].ID, Name: "dist", BlobKey: "artifacts/x", Size: 100, SHA256: "h", FileCount: 3, ExpiresAt: &exp}
		if err := q.InsertArtifact(ctx, a, now); err != nil {
			t.Fatal(err)
		}
		dup := &ArtifactRow{RepoID: r.ID, RunID: run.ID, JobID: jobs[0].ID, Name: "dist", BlobKey: "artifacts/y"}
		if err := q.InsertArtifact(ctx, dup, now); !IsUniqueViolation(err) {
			t.Fatalf("duplicate (job,name) must conflict: %v", err)
		}
		if n, _ := q.RepoArtifactBytes(ctx, r.ID); n != 100 {
			t.Fatal(n)
		}
		ex, _ := q.ExpiredArtifacts(ctx, now, 10)
		if len(ex) != 1 {
			t.Fatal("expired list")
		}
		_ = q.MarkArtifactExpired(ctx, a.ID)
		if n, _ := q.RepoArtifactBytes(ctx, r.ID); n != 0 {
			t.Fatal("expired artifacts leave the quota", n)
		}
		if got, _ := q.ArtifactsOfRun(ctx, run.ID); len(got) != 1 || got[0].Status != ArtifactExpired {
			t.Fatal("status")
		}

		c1 := &CacheRow{RepoID: r.ID, Scope: "refs/heads/main", Key: "go-abc", Version: "v1", Size: 10, BlobKey: "caches/1"}
		c2 := &CacheRow{RepoID: r.ID, Scope: "refs/heads/main", Key: "go-abd", Version: "v1", Size: 20, BlobKey: "caches/2"}
		if err := q.InsertCache(ctx, c1, now.Add(-time.Minute)); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertCache(ctx, c2, now); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertCache(ctx, &CacheRow{RepoID: r.ID, Scope: "refs/heads/main", Key: "go-abc", Version: "v1", BlobKey: "x"}, now); !IsUniqueViolation(err) {
			t.Fatal("concurrent save of the same entry must lose cleanly")
		}
		if got, err := q.FindCache(ctx, r.ID, "refs/heads/main", "go-abc", "v1"); err != nil || got.ID != c1.ID {
			t.Fatal(got, err)
		}
		if _, err := q.FindCache(ctx, r.ID, "refs/heads/main", "go-abc", "v2"); err == nil {
			t.Fatal("version must match")
		}
		if p, err := q.FindCachePrefix(ctx, r.ID, "refs/heads/main", "go-", "v1"); err != nil || p.ID != c2.ID {
			t.Fatal("prefix lookup returns the newest", p, err)
		}
		if _, err := q.FindCachePrefix(ctx, r.ID, "pr:3", "go-", "v1"); err == nil {
			t.Fatal("scopes are separate")
		}
		if n, _ := q.RepoCacheBytes(ctx, r.ID); n != 30 {
			t.Fatal(n)
		}
		_ = q.TouchCache(ctx, c1.ID, now.Add(time.Hour))
		if l, _ := q.ListCaches(ctx, r.ID); l[0].ID != c1.ID {
			t.Fatal("LRU order")
		}
		if st, _ := q.StaleCaches(ctx, now.Add(time.Minute), 10); len(st) != 1 || st[0].ID != c2.ID {
			t.Fatal("stale", st)
		}
		_ = q.SetJobCacheResults(ctx, jobs[0].ID, `[{"key":"k"}]`)
		if js, _ := q.JobCacheResults(ctx, jobs[0].ID); js != `[{"key":"k"}]` {
			t.Fatal(js)
		}
		_ = q.DeleteCacheRow(ctx, c1.ID)
		if _, err := q.CacheByID(ctx, r.ID, c1.ID); err == nil {
			t.Fatal("deleted")
		}
	})
}
