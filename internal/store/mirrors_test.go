package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func mirrorFixture(t *testing.T, s *Store) (*Q, *domain.Repo, string, time.Time) {
	ctx := context.Background()
	if _, err := s.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q, now := s.Q(), time.Now().UTC().Truncate(time.Second)
	uid := domain.NewID()
	if err := q.CreateUser(ctx, uid, "mira", "Mira", "m@x.io", "h", true, now); err != nil {
		t.Fatal(err)
	}
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	return q, r, uid, now
}

func TestMirrorLimitsAndLifecycle(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		q, r, uid, now := mirrorFixture(t, s)
		mk := func(dir string) *MirrorRow {
			return &MirrorRow{ID: domain.NewID(), RepoID: r.ID, Direction: dir, Provider: "git", RemoteURL: "https://example.com/a.git", Enabled: true, Interval: 600, SyncOnPush: true, CreatedBy: uid, CreatedAt: now, UpdatedAt: now}
		}
		if err := q.InsertMirror(ctx, mk(MirrorPull)); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertMirror(ctx, mk(MirrorPull)); err == nil {
			t.Fatal("second pull mirror must be refused")
		}
		var push *MirrorRow
		for i := 0; i < MaxPushMirrors; i++ {
			push = mk(MirrorPush)
			if err := q.InsertMirror(ctx, push); err != nil {
				t.Fatal(i, err)
			}
		}
		if err := q.InsertMirror(ctx, mk(MirrorPush)); err == nil {
			t.Fatal("sixth push mirror must be refused")
		}
		// claim is exclusive
		if ok, _ := q.ClaimMirror(ctx, push.ID, now); !ok {
			t.Fatal("claim")
		}
		if ok, _ := q.ClaimMirror(ctx, push.ID, now); ok {
			t.Fatal("double claim")
		}
		next := now.Add(10 * time.Minute)
		if err := q.FinishMirrorSync(ctx, push.ID, false, "boom", "{}", time.Second, &next, now); err != nil {
			t.Fatal(err)
		}
		got, _ := q.MirrorByID(ctx, push.ID)
		if got.Status != MirrorFailed || got.ConsecutiveFailures != 1 || got.NextSyncAt == nil || got.LastSyncAt != nil {
			t.Fatalf("%+v", got)
		}
		if err := q.FinishMirrorSync(ctx, push.ID, true, "", "{}", time.Second, nil, now); err != nil {
			t.Fatal(err)
		}
		got, _ = q.MirrorByID(ctx, push.ID)
		if got.Status != MirrorIdle || got.ConsecutiveFailures != 0 || got.LastSyncAt == nil || got.NextSyncAt != nil {
			t.Fatalf("%+v", got)
		}
		// dirty push mirrors are due
		_ = q.MarkPushMirrorsDirty(ctx, r.ID, now)
		due, _ := q.DueMirrors(ctx, now, 50)
		if len(due) != MaxPushMirrors {
			t.Fatalf("due %d", len(due))
		}
	})
}

func TestMigrationQueueAndItems(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		q, r, uid, now := mirrorFixture(t, s)
		m := &MigrationRow{ID: domain.NewID(), RequestedBy: uid, OwnerKind: "user", OwnerID: uid, RepoID: r.ID, Provider: "github", SourceURL: "https://github.com/a/b", Visibility: "private", CreatedAt: now}
		if err := q.InsertMigration(ctx, m); err != nil {
			t.Fatal(err)
		}
		if n, _ := q.CountActiveMigrations(ctx, uid); n != 1 {
			t.Fatal(n)
		}
		c, err := q.ClaimMigration(ctx, now)
		if err != nil || c == nil || c.Status != MigRunning {
			t.Fatalf("%v %+v", err, c)
		}
		if c2, _ := q.ClaimMigration(ctx, now); c2 != nil {
			t.Fatal("nothing left to claim")
		}
		if n, _ := q.RequeueRunningMigrations(ctx); n != 1 {
			t.Fatal(n)
		}
		it := MigrationItem{MigrationID: m.ID, Kind: "issue", RemoteID: "42", LocalID: "x", RemoteNumber: 12}
		for i := 0; i < 2; i++ { // idempotent
			if err := q.PutMigrationItem(ctx, it); err != nil {
				t.Fatal(err)
			}
		}
		if n, _ := q.CountMigrationItems(ctx, m.ID, "issue"); n != 1 {
			t.Fatal(n)
		}
		if err := q.SetNextNumber(ctx, r.ID, 13); err != nil {
			t.Fatal(err)
		}
		if err := q.SetNextNumber(ctx, r.ID, 5); err != nil { // never lowers
			t.Fatal(err)
		}
		if n, err := q.NextNumber(ctx, r.ID); err != nil || n != 13 {
			t.Fatalf("%d %v", n, err)
		}
		if err := q.SetMigrationAuthor(ctx, m.ID, "octocat", uid); err != nil {
			t.Fatal(err)
		}
		if a, _ := q.MigrationAuthors(ctx, m.ID); a["octocat"] != uid {
			t.Fatal(a)
		}
		if err := q.SetRepoMigrationState(ctx, r.ID, "migrating"); err != nil {
			t.Fatal(err)
		}
		if st, _ := q.RepoMigrationState(ctx, r.ID); st != "migrating" {
			t.Fatal(st)
		}
	})
}
