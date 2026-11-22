package principal

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func newSvc(t *testing.T, mode string) *Service {
	t.Helper()
	ctx := context.Background()
	s, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "p.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if _, err := s.Up(ctx); err != nil {
		t.Fatal(err)
	}
	return New(s, mode, 10)
}

func kind(err error, k error) bool { return errors.Is(err, k) }

func TestSetupOnceAndAtomic(t *testing.T) {
	svc := newSvc(t, "invite")
	ctx := context.Background()
	if done, _ := svc.SetupComplete(ctx); done {
		t.Fatal("fresh instance must not be set up")
	}
	if _, err := svc.CompleteSetup(ctx, "boss", "a@x.io", "short", ""); !kind(err, domain.ErrInvalid) {
		t.Fatal("weak password accepted", err)
	}
	if done, _ := svc.SetupComplete(ctx); done {
		t.Fatal("failed setup must not complete")
	}
	u, err := svc.CompleteSetup(ctx, "Boss", "a@x.io", "long enough pw", "https://git.example.com/")
	if err != nil || !u.IsSiteAdmin || u.Username != "boss" {
		t.Fatal(u, err)
	}
	if svc.PublicURL(ctx) != "https://git.example.com" {
		t.Fatal(svc.PublicURL(ctx))
	}
	if _, err := svc.CompleteSetup(ctx, "again", "b@x.io", "long enough pw", ""); !kind(err, domain.ErrConflict) {
		t.Fatal("second setup must conflict", err)
	}
}

func TestReservedAndTakenSlugs(t *testing.T) {
	svc := newSvc(t, "invite")
	ctx := context.Background()
	admin, _ := svc.CompleteSetup(ctx, "boss", "a@x.io", "long enough pw", "")
	if _, err := svc.AdminCreateUser(ctx, admin.ID, "settings", "s@x.io", "long enough pw", false); !kind(err, domain.ErrInvalid) {
		t.Fatal("reserved slug accepted", err)
	}
	if _, err := svc.AdminCreateUser(ctx, admin.ID, "boss", "z@x.io", "long enough pw", false); !kind(err, domain.ErrConflict) {
		t.Fatal("duplicate slug accepted", err)
	}
}

func TestRegistrationModes(t *testing.T) {
	ctx := context.Background()
	for _, mode := range []string{"open", "invite", "closed"} {
		svc := newSvc(t, mode)
		admin, _ := svc.CompleteSetup(ctx, "boss", "a@x.io", "long enough pw", "")
		_, err := svc.Register(ctx, "bob", "b@x.io", "long enough pw", "")
		switch mode {
		case "open":
			if err != nil {
				t.Fatal(mode, err)
			}
		default:
			if !kind(err, domain.ErrDenied) {
				t.Fatal(mode, "should deny without invite", err)
			}
		}
		if mode == "invite" {
			tok, _, err := svc.CreateInvite(ctx, admin.ID, "")
			if err != nil {
				t.Fatal(err)
			}
			if !svc.InviteValid(ctx, tok) {
				t.Fatal("fresh invite invalid")
			}
			if _, err := svc.Register(ctx, "bob", "b@x.io", "long enough pw", tok); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Register(ctx, "carol", "c@x.io", "long enough pw", tok); !kind(err, domain.ErrDenied) {
				t.Fatal("invite reuse must fail", err)
			}
		}
	}
}

func TestInviteExpiryAndEmailBinding(t *testing.T) {
	svc := newSvc(t, "invite")
	ctx := context.Background()
	admin, _ := svc.CompleteSetup(ctx, "boss", "a@x.io", "long enough pw", "")
	tok, _, _ := svc.CreateInvite(ctx, admin.ID, "only@x.io")
	if _, err := svc.Register(ctx, "bob", "other@x.io", "long enough pw", tok); !kind(err, domain.ErrDenied) {
		t.Fatal("email mismatch accepted", err)
	}
	svc.Now = func() time.Time { return time.Now().Add(InviteTTL + time.Hour) }
	if _, err := svc.Register(ctx, "bob", "only@x.io", "long enough pw", tok); !kind(err, domain.ErrDenied) {
		t.Fatal("expired invite accepted", err)
	}
}

func TestDisableAndPromote(t *testing.T) {
	svc := newSvc(t, "open")
	ctx := context.Background()
	admin, _ := svc.CompleteSetup(ctx, "boss", "a@x.io", "long enough pw", "")
	if err := svc.SetDisabled(ctx, admin.ID, "boss", true); !kind(err, domain.ErrConflict) {
		t.Fatal("last admin disabled", err)
	}
	_, _ = svc.Register(ctx, "bob", "b@x.io", "long enough pw", "")
	if err := svc.Promote(ctx, admin.ID, "bob"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetDisabled(ctx, admin.ID, "boss", true); err != nil {
		t.Fatal(err)
	}
	us, _ := svc.ListUsers(ctx)
	if len(us) != 2 || us[0].DisabledAt == nil {
		t.Fatalf("%+v", us)
	}
}

func TestUpdateProfile(t *testing.T) {
	svc := newSvc(t, "open")
	ctx := context.Background()
	u, _ := svc.CompleteSetup(ctx, "boss", "a@x.io", "long enough pw", "")
	got, err := svc.UpdateProfile(ctx, u.ID, "  The Admin ", "NEW@x.io")
	if err != nil || got.DisplayName != "The Admin" || got.Email != "new@x.io" {
		t.Fatal(got, err)
	}
}
