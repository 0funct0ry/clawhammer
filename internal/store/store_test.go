package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// forEachDialect runs fn on SQLite and, when CLAWHAMMER_TEST_POSTGRES_URL is
// set, on Postgres (a fresh schema per test).
func forEachDialect(t *testing.T, fn func(t *testing.T, s *Store)) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) {
		s, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		fn(t, s)
	})
	if pg := os.Getenv("CLAWHAMMER_TEST_POSTGRES_URL"); pg != "" {
		t.Run("postgres", func(t *testing.T) {
			s, err := Open(context.Background(), pg, 4)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = s.Close() })
			schema := "t_" + domain.NewID()
			if _, err := s.DB.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _, _ = s.DB.Exec(`DROP SCHEMA "` + schema + `" CASCADE`) })
			s.DB.SetMaxOpenConns(1) // keep search_path on one connection
			if _, err := s.DB.Exec(`SET search_path TO "` + schema + `"`); err != nil {
				t.Fatal(err)
			}
			fn(t, s)
		})
	}
}

func TestMigrateUpIdempotent(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if n, _ := s.Pending(ctx); n == 0 {
			t.Fatal("expected pending migrations")
		}
		applied, err := s.Up(ctx)
		if err != nil || len(applied) == 0 {
			t.Fatal(applied, err)
		}
		again, err := s.Up(ctx)
		if err != nil || len(again) != 0 {
			t.Fatal(again, err)
		}
		st, _ := s.MigrationStatus(ctx)
		for _, m := range st {
			if !m.Applied || m.AppliedAt.IsZero() {
				t.Fatalf("%+v", m)
			}
		}
	})
}

func TestUsersSessionsInvites(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		now := time.Now()
		if err := q.CreateUser(ctx, domain.NewID(), "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
			t.Fatal(err)
		}
		if err := q.CreateUser(ctx, domain.NewID(), "daniel", "", "e@x.io", "h", false, now); !isKind(err, domain.ErrConflict) {
			t.Fatal("dup username", err)
		}
		if err := q.CreateUser(ctx, domain.NewID(), "other", "", "d@x.io", "h", false, now); !isKind(err, domain.ErrConflict) {
			t.Fatal("dup email", err)
		}
		u, err := q.UserByLogin(ctx, "d@x.io")
		if err != nil || u.Username != "daniel" || !u.IsSiteAdmin {
			t.Fatal(u, err)
		}
		if n, _ := q.CountAdmins(ctx); n != 1 {
			t.Fatal(n)
		}
		if err := q.CreateSession(ctx, domain.NewID(), u.ID, "hash1", "csrf", "ua", "1.1.1.1", now, now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if _, err := q.SessionByHash(ctx, "hash1", now); err != nil {
			t.Fatal(err)
		}
		if _, err := q.SessionByHash(ctx, "hash1", now.Add(2*time.Hour)); !isKind(err, domain.ErrNotFound) {
			t.Fatal("expired", err)
		}
		if err := q.SetSetting(ctx, "k", "1"); err != nil {
			t.Fatal(err)
		}
		_ = q.SetSetting(ctx, "k", "2")
		if v, ok, _ := q.GetSetting(ctx, "k"); !ok || v != "2" {
			t.Fatal(v, ok)
		}
		if err := q.CreateInvite(ctx, "iv1", "ih", "", u.ID, now, now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if ok, _ := q.ConsumeInvite(ctx, "iv1", u.ID, now); !ok {
			t.Fatal("first consume")
		}
		if ok, _ := q.ConsumeInvite(ctx, "iv1", u.ID, now); ok {
			t.Fatal("second consume must fail")
		}
	})
}

func TestRebind(t *testing.T) {
	s := &Store{Dialect: Postgres}
	if got := s.Rebind("a = ? AND b = ?"); got != "a = $1 AND b = $2" {
		t.Fatal(got)
	}
}

func isKind(err error, kind error) bool {
	e, ok := err.(*domain.Error)
	return ok && e.Kind == kind
}
