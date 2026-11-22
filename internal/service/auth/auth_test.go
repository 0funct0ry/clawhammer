package auth

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func newSvc(t *testing.T) (*Service, *store.Store, *time.Time) {
	t.Helper()
	ctx := context.Background()
	s, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "a.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if _, err := s.Up(ctx); err != nil {
		t.Fatal(err)
	}
	h, _ := HashPassword("correct horse")
	if err := s.Q().CreateUser(ctx, domain.NewID(), "daniel", "Daniel", "d@x.io", h, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	clock := time.Now()
	svc := New(s, time.Hour)
	svc.SetClock(func() time.Time { return clock })
	return svc, s, &clock
}

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("s3cret-pass")
	if err != nil || !VerifyPassword("s3cret-pass", h) || VerifyPassword("wrong", h) {
		t.Fatal("round trip failed")
	}
	if VerifyPassword("x", "garbage") {
		t.Fatal("garbage hash verified")
	}
}

func TestSessionLifecycleAndExpiry(t *testing.T) {
	svc, _, clock := newSvc(t)
	ctx := context.Background()
	tok, sess, err := svc.SignIn(ctx, "D@x.io", "correct horse", "1.1.1.1", "ua")
	if err != nil || sess.CSRF == "" {
		t.Fatal(err)
	}
	got, err := svc.Authenticate(ctx, tok)
	if err != nil || got.User.Username != "daniel" {
		t.Fatal(got, err)
	}
	*clock = clock.Add(2 * time.Hour)
	if _, err := svc.Authenticate(ctx, tok); err == nil {
		t.Fatal("expired session accepted")
	}
	*clock = clock.Add(-2 * time.Hour)
	_ = svc.SignOut(ctx, tok)
	if _, err := svc.Authenticate(ctx, tok); err == nil {
		t.Fatal("signed-out session accepted")
	}
}

func TestLockoutBackoffPerAccountAndIP(t *testing.T) {
	svc, _, clock := newSvc(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if _, _, err := svc.SignIn(ctx, "daniel", "bad", "9.9.9.9", ""); !errors.Is(err, domain.ErrDenied) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	var le *LockedError
	if _, _, err := svc.SignIn(ctx, "daniel", "correct horse", "8.8.8.8", ""); !errors.As(err, &le) {
		t.Fatalf("account should be locked even from another IP: %v", err)
	}
	*clock = clock.Add(31 * time.Second)
	if _, _, err := svc.SignIn(ctx, "daniel", "bad", "8.8.8.8", ""); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("lock should have expired")
	}
	// second lock is longer (exponential): 60s
	*clock = clock.Add(31 * time.Second)
	if _, _, err := svc.SignIn(ctx, "daniel", "correct horse", "8.8.8.8", ""); !errors.As(err, &le) {
		t.Fatal("still locked after 31s of a 60s lock")
	}
	*clock = clock.Add(31 * time.Second)
	if _, _, err := svc.SignIn(ctx, "daniel", "correct horse", "8.8.8.8", ""); err != nil {
		t.Fatal(err)
	}
}

func TestIPLimiterAcrossAccounts(t *testing.T) {
	svc, _, _ := newSvc(t)
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		_, _, _ = svc.SignIn(ctx, "user"+string(rune('a'+i)), "bad", "7.7.7.7", "")
	}
	var le *LockedError
	if _, _, err := svc.SignIn(ctx, "daniel", "correct horse", "7.7.7.7", ""); !errors.As(err, &le) {
		t.Fatal("IP should be locked")
	}
}

func TestChangePasswordSignsOutOthers(t *testing.T) {
	svc, _, _ := newSvc(t)
	ctx := context.Background()
	t1, s, _ := svc.SignIn(ctx, "daniel", "correct horse", "1.1.1.1", "")
	t2, _, _ := svc.SignIn(ctx, "daniel", "correct horse", "1.1.1.1", "")
	if err := svc.ChangePassword(ctx, s.User.ID, "nope", "new password 1", t1, 10); err == nil {
		t.Fatal("wrong current password accepted")
	}
	if err := svc.ChangePassword(ctx, s.User.ID, "correct horse", "short", t1, 10); err == nil {
		t.Fatal("short password accepted")
	}
	if err := svc.ChangePassword(ctx, s.User.ID, "correct horse", "new password 1", t1, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, t1); err != nil {
		t.Fatal("current session must survive")
	}
	if _, err := svc.Authenticate(ctx, t2); err == nil {
		t.Fatal("other session must be revoked")
	}
}
