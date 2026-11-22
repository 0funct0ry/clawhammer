package sshkey

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func line(t *testing.T, pub any, comment string) string {
	t.Helper()
	k, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k))) + " " + comment
}

func TestParsePolicy(t *testing.T) {
	ed, _, _ := ed25519.GenerateKey(rand.Reader)
	ec, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	rsa2k, _ := rsa.GenerateKey(rand.Reader, 2048)
	rsa3k, _ := rsa.GenerateKey(rand.Reader, 3072)
	edLine := line(t, ed, "me@laptop")
	cases := []struct {
		name, in string
		ok       bool
	}{
		{"ed25519", edLine, true},
		{"ecdsa", line(t, &ec.PublicKey, "c"), true},
		{"rsa3072", line(t, &rsa3k.PublicKey, "r"), true},
		{"rsa2048 too small", line(t, &rsa2k.PublicKey, "r"), false},
		{"empty", "", false},
		{"garbage", "ssh-ed25519 notbase64", false},
		{"options refused", `command="rm -rf /" ` + edLine, false},
		{"two lines", edLine + "\n" + edLine, false},
		{"private key", "-----BEGIN OPENSSH PRIVATE KEY-----", false},
	}
	for _, c := range cases {
		p, err := Parse(c.in)
		if (err == nil) != c.ok {
			t.Errorf("%s: err=%v", c.name, err)
		}
		if err == nil && (!strings.HasPrefix(p.Fingerprint, "SHA256:") || strings.Contains(p.Line, " me@")) {
			t.Errorf("%s: %+v", c.name, p)
		}
	}
}

func TestServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "a.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q := st.Q()
	now := time.Now()
	uid, other := domain.NewID(), domain.NewID()
	_ = q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", false, now)
	_ = q.CreateUser(ctx, other, "tom", "Tom", "t@x.io", "h", false, now)
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "atlas", Visibility: "private", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	owner, _ := q.UserByID(ctx, uid)
	stranger, _ := q.UserByID(ctx, other)

	svc := New(st)
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	l := line(t, pub, "me@laptop")
	k, err := svc.Add(ctx, uid, "", l)
	if err != nil || k.Title != "me@laptop" || k.ReadOnly {
		t.Fatalf("%+v %v", k, err)
	}
	if _, err := svc.Add(ctx, other, "dup", l); err == nil {
		t.Fatal("the same key on two accounts must be refused")
	}
	id, err := svc.Authenticate(ctx, mustKey(t, l))
	if err != nil || id.Owner == nil || id.Owner.Username != "daniel" {
		t.Fatalf("%+v %v", id, err)
	}

	dpub, _, _ := ed25519.GenerateKey(rand.Reader)
	dl := line(t, dpub, "ci")
	if _, err := svc.AddDeploy(ctx, stranger, r, "ci", dl, true); err == nil {
		t.Fatal("a non-admin must not add deploy keys")
	}
	dk, err := svc.AddDeploy(ctx, owner, r, "ci", dl, true)
	if err != nil || !dk.ReadOnly || !dk.IsDeploy() {
		t.Fatalf("%+v %v", dk, err)
	}
	did, err := svc.Authenticate(ctx, mustKey(t, dl))
	if err != nil || did.Owner != nil || did.Key.RepoID != r.ID {
		t.Fatalf("%+v %v", did, err)
	}
	if ks, _ := svc.ListDeploy(ctx, owner, r); len(ks) != 1 {
		t.Fatal(len(ks))
	}
	if _, err := svc.ListDeploy(ctx, stranger, r); err == nil {
		t.Fatal("a non-admin must not list deploy keys")
	}
	if err := svc.RemoveDeploy(ctx, owner, r, dk.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, mustKey(t, dl)); err == nil {
		t.Fatal("a removed key must stop working")
	}

	// A disabled User's key stops working.
	if _, err := st.DB.ExecContext(ctx, `UPDATE principals SET disabled_at = ? WHERE id = ?`, now.UTC().Format(time.RFC3339Nano), uid); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, mustKey(t, l)); err == nil {
		t.Fatal("a disabled user's key must be refused")
	}
	_ = repo.Read
}

func mustKey(t *testing.T, line string) ssh.PublicKey {
	t.Helper()
	k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	return k
}
