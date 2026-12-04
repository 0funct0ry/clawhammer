package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestReleasesStore(t *testing.T) {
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

		a := &ReleaseRow{RepoID: r.ID, Tag: "v1.0.0", Title: "one", AuthorID: uid, Draft: true}
		if err := q.InsertRelease(ctx, a, now); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertRelease(ctx, &ReleaseRow{RepoID: r.ID, Tag: "v1.0.0"}, now); !IsUniqueViolation(err) {
			t.Fatalf("one Release per tag: %v", err)
		}
		pub := now
		a.Draft, a.PublishedAt, a.LatestMode, a.TargetSHA = false, &pub, "pin", "abc"
		if err := q.UpdateRelease(ctx, a, now); err != nil {
			t.Fatal(err)
		}
		b := &ReleaseRow{RepoID: r.ID, Tag: "v1.1.0", Draft: false, PublishedAt: &pub}
		_ = q.InsertRelease(ctx, b, now)
		b.LatestMode = "pin"
		if err := q.UpdateRelease(ctx, b, now); !IsUniqueViolation(err) {
			t.Fatalf("at most one pin: %v", err)
		}
		_ = q.ClearPin(ctx, r.ID)
		if err := q.UpdateRelease(ctx, b, now); err != nil {
			t.Fatal(err)
		}
		got, err := q.ReleaseByTag(ctx, r.ID, "v1.0.0")
		if err != nil || got.Draft || got.TargetSHA != "abc" || got.PublishedAt == nil {
			t.Fatalf("%+v %v", got, err)
		}
		if _, err := q.ReleaseByTag(ctx, r.ID, "nope"); !isKind(err, domain.ErrNotFound) {
			t.Fatalf("not found: %v", err)
		}
		d := &ReleaseRow{RepoID: r.ID, Tag: "v2.0.0", Draft: true}
		_ = q.InsertRelease(ctx, d, now)
		pubN, draftN, _ := q.ReleaseCounts(ctx, r.ID)
		if pubN != 2 || draftN != 1 {
			t.Fatal(pubN, draftN)
		}
		if l, _ := q.ListReleases(ctx, r.ID, false, 0, 10); len(l) != 2 {
			t.Fatal("drafts hidden", len(l))
		}
		if l, _ := q.ListReleases(ctx, r.ID, true, 0, 10); len(l) != 3 || !l[0].Draft {
			t.Fatal("drafts first for writers")
		}
		if c, _ := q.LatestCandidates(ctx, r.ID); len(c) != 2 {
			t.Fatal("candidates", len(c))
		}

		as := &AssetRow{ReleaseID: a.ID, Name: "a.tgz", BlobKey: "releases/x/1"}
		if err := q.InsertAsset(ctx, as, now); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertAsset(ctx, &AssetRow{ReleaseID: a.ID, Name: "a.tgz", BlobKey: "releases/x/2"}, now); !IsUniqueViolation(err) {
			t.Fatal("unique name per release")
		}
		if l, _ := q.AssetsOfRelease(ctx, a.ID); len(l) != 0 {
			t.Fatal("uploading assets are not listed")
		}
		if st, _ := q.StaleUploads(ctx, now.Add(time.Minute), 10); len(st) != 1 {
			t.Fatal("stale")
		}
		_ = q.FinishAsset(ctx, as.ID, 42, "sha")
		_ = q.BumpDownloads(ctx, as.ID)
		_ = q.BumpDownloads(ctx, as.ID)
		g, _ := q.AssetByName(ctx, a.ID, "a.tgz")
		if g.State != AssetAvailable || g.Size != 42 || g.Downloads != 2 {
			t.Fatalf("%+v", g)
		}

		ar := &ArchiveRow{RepoID: r.ID, TreeSHA: "t", Format: "zip", PrefixHash: "p", BlobKey: "archives/x"}
		if err := q.ArchivePut(ctx, ar, now.Add(-48*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if err := q.ArchivePut(ctx, ar, now); !IsUniqueViolation(err) {
			t.Fatal("single entry per key")
		}
		if u, _ := q.ArchivesUnusedSince(ctx, now.Add(-time.Hour), 10); len(u) != 1 {
			t.Fatal("unused")
		}
		_ = q.ArchiveTouch(ctx, r.ID, "t", "zip", "p", true, now)
		if u, _ := q.ArchivesUnusedSince(ctx, now.Add(time.Hour), 10); len(u) != 0 {
			t.Fatal("pinned entries are never swept")
		}

		if keys, _ := q.ReleaseBlobKeysOfRepo(ctx, r.ID); len(keys) != 2 {
			t.Fatal(keys)
		}
		if err := q.DeleteRelease(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		if n, _ := q.CountAssets(ctx, a.ID); n != 0 {
			t.Fatal("assets cascade")
		}
	})
}
