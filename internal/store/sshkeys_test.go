package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestSSHKeys(t *testing.T) {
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
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "atlas", Visibility: "private", DefaultBranch: "main"}
		if err := q.CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		k := &domain.SSHKey{ID: domain.NewID(), PrincipalID: uid, Title: "laptop", Fingerprint: "SHA256:aaa", PublicKey: "ssh-ed25519 AAAA", ReadOnly: false}
		if err := q.CreateSSHKey(ctx, k, now); err != nil {
			t.Fatal(err)
		}
		dup := *k
		dup.ID = domain.NewID()
		if err := q.CreateSSHKey(ctx, &dup, now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("want conflict, got %v", err)
		}
		d := &domain.SSHKey{ID: domain.NewID(), RepoID: r.ID, Title: "ci", Fingerprint: "SHA256:bbb", PublicKey: "ssh-ed25519 BBBB", ReadOnly: true, CreatedBy: uid}
		if err := q.CreateSSHKey(ctx, d, now); err != nil {
			t.Fatal(err)
		}
		// Neither owner nor repository violates the CHECK constraint.
		if err := q.CreateSSHKey(ctx, &domain.SSHKey{ID: domain.NewID(), Title: "x", Fingerprint: "SHA256:ccc", PublicKey: "x y"}, now); err == nil {
			t.Fatal("a key with no owner must be rejected")
		}
		got, err := q.SSHKeyByFingerprint(ctx, "SHA256:bbb")
		if err != nil || !got.IsDeploy() || !got.ReadOnly || got.KeyType != "ssh-ed25519" || got.CreatedBy != uid {
			t.Fatalf("%+v %v", got, err)
		}
		if err := q.TouchSSHKey(ctx, got.ID, now); err != nil {
			t.Fatal(err)
		}
		got, _ = q.SSHKeyByFingerprint(ctx, "SHA256:bbb")
		if got.LastUsedAt == nil {
			t.Fatal("last_used_at not set")
		}
		mine, _ := q.ListSSHKeys(ctx, uid)
		deploy, _ := q.ListDeployKeys(ctx, r.ID)
		if len(mine) != 1 || len(deploy) != 1 || mine[0].IsDeploy() {
			t.Fatal(len(mine), len(deploy))
		}
		if n, _ := q.CountSSHKeys(ctx, uid); n != 1 {
			t.Fatal(n)
		}
		if ok, _ := q.DeleteSSHKey(ctx, uid, d.ID); ok {
			t.Fatal("a deploy key must not be deletable as a user key")
		}
		if ok, _ := q.DeleteDeployKey(ctx, r.ID, d.ID); !ok {
			t.Fatal("deploy key not deleted")
		}
		if ok, _ := q.DeleteSSHKey(ctx, uid, k.ID); !ok {
			t.Fatal("user key not deleted")
		}
	})
}
