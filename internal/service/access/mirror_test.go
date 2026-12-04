package access

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// A pull Mirror refuses writes with repo.mirror_readonly but stays readable; a Repository being
// migrated is visible only to its requester and site admins (M18).
func TestMirrorReadOnlyAndMigrationVisibility(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "a.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	q := st.Q()
	mk := func(name string, admin bool) *store.UserRow {
		id := domain.NewID()
		if err := q.CreateUser(ctx, id, name, name, name+"@x.io", "h", admin, now); err != nil {
			t.Fatal(err)
		}
		u, _ := q.UserByID(ctx, id)
		return u
	}
	root, owner, other := mk("root", true), mk("owner", false), mk("other", false)
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: owner.ID, Name: "x", Visibility: "public", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	a := New(st)

	r.IsMirror = true
	if d := a.Effective(ctx, Subject{User: owner}, r, Write); d.Allow || d.Rule != "repo.mirror_readonly" {
		t.Fatalf("owner write on a Mirror: %+v", d)
	}
	if d := a.Effective(ctx, Subject{User: owner}, r, Read); !d.Allow {
		t.Fatal("a Mirror stays readable")
	}
	if d := a.Effective(ctx, Subject{User: owner}, r, Admin); !d.Allow {
		t.Fatal("admins can still manage (convert) the Mirror")
	}
	r.IsMirror = false

	// migrating: only the requester (not necessarily the owner) and site admins see it
	m := &store.MigrationRow{ID: domain.NewID(), RequestedBy: other.ID, OwnerKind: "user", OwnerID: owner.ID, RepoID: r.ID, Provider: "git", SourceURL: "https://x/y", Visibility: "public", CreatedAt: now}
	if err := q.InsertMigration(ctx, m); err != nil {
		t.Fatal(err)
	}
	r.MigrationState = "migrating"
	for who, want := range map[*store.UserRow]bool{other: true, root: true, owner: false} {
		if got := a.Effective(ctx, Subject{User: who}, r, Read).Allow; got != want {
			t.Errorf("%s read while migrating = %v", who.Username, got)
		}
	}
	if a.Effective(ctx, Subject{}, r, Read).Allow {
		t.Fatal("anonymous must not see a migrating Repository")
	}
	if d := a.Effective(ctx, Subject{User: other}, r, Write); d.Allow {
		t.Fatal("writes are refused while migrating")
	}
}
