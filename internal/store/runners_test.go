package store

import (
	"context"
	"testing"
	"time"
)

func TestStandaloneRunnersAndRegistrationTokens(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q, now := s.Q(), time.Now().UTC().Truncate(time.Second)

		// registration token: single use, race-safe
		tok := &RegTokenRow{Scope: "repo", ScopeID: "r1", TokenHash: "h1", CreatedBy: "u", ExpiresAt: now.Add(time.Hour)}
		if err := q.InsertRegToken(ctx, tok, now); err != nil {
			t.Fatal(err)
		}
		got, err := q.RegTokenByHash(ctx, "h1")
		if err != nil || got.UsedAt != nil || !got.ExpiresAt.Equal(tok.ExpiresAt) {
			t.Fatalf("%+v %v", got, err)
		}
		if ok, _ := q.ConsumeRegToken(ctx, tok.ID, "runner1", now); !ok {
			t.Fatal("first use")
		}
		if ok, _ := q.ConsumeRegToken(ctx, tok.ID, "runner2", now); ok {
			t.Fatal("a token is single use")
		}
		if l, _ := q.RegTokensOfScope(ctx, "repo", "r1"); len(l) != 1 || l[0].RunnerID != "runner1" || l[0].UsedAt == nil {
			t.Fatalf("%+v", l)
		}

		mk := func(name, scope, scopeID string) *RunnerRow {
			r := &RunnerRow{Name: name, Executor: "docker", Labels: []string{"linux", "gpu"}, Version: "1", OS: "linux", Arch: "amd64", MaxConcurrency: 2, Status: RunnerOnline,
				Scope: scope, ScopeID: scopeID, TokenHash: "tok-" + name, CreatedBy: "u"}
			if err := q.InsertRunner(ctx, r, now); err != nil {
				t.Fatal(err)
			}
			return r
		}
		site, owner, repo := mk("site", "site", ""), mk("owner", "owner", "o1"), mk("repo", "repo", "r1")
		mk("other", "repo", "r2")
		if r, err := q.RunnerByTokenHash(ctx, "tok-owner"); err != nil || r.ID != owner.ID || r.Kind != "standalone" || r.Scope != "owner" || len(r.Labels) != 2 {
			t.Fatalf("%+v %v", r, err)
		}
		if _, err := q.RunnerByTokenHash(ctx, ""); err == nil {
			t.Fatal("an empty hash must never match (the embedded Runner has none)")
		}
		avail, _ := q.RunnersAvailableTo(ctx, "r1", "o1")
		if len(avail) != 3 {
			t.Fatalf("site + owner + repo only: %d", len(avail))
		}
		if l, _ := q.RunnersOfScope(ctx, "repo", "r1"); len(l) != 1 || l[0].ID != repo.ID {
			t.Fatal("scope list")
		}
		// liveness
		_ = q.RefreshRunner(ctx, site.ID, RunnerReport{Status: RunnerUnavailable, Detail: "docker is down", Version: "2", Labels: []string{"x"}, Executor: "shell", AllowShell: true, MaxConcurrency: 4, OS: "darwin", Arch: "arm64"}, now)
		r2, _ := q.RunnerByID(ctx, site.ID)
		if r2.Status != RunnerUnavailable || r2.StatusDetail != "docker is down" || r2.Version != "2" || len(r2.Labels) != 1 || r2.LastSeenAt == nil || r2.Executor != "shell" || !r2.AllowShell || r2.MaxConcurrency != 4 || r2.OS != "darwin" {
			t.Fatalf("%+v", r2)
		}
		on, _ := q.RunnerByID(ctx, owner.ID)
		on.LastSeenAt = &now
		if on.EffectiveStatus(now.Add(30*time.Second)) != RunnerOnline || on.EffectiveStatus(now.Add(2*time.Minute)) != RunnerOffline {
			t.Fatal("offline after 60 s without a claim")
		}
		_ = q.SetRunnerDisabled(ctx, owner.ID, true)
		on, _ = q.RunnerByID(ctx, owner.ID)
		if !on.Disabled || on.EffectiveStatus(now) != RunnerDisabled {
			t.Fatal("disabled")
		}
		_ = q.DeleteRunner(ctx, repo.ID)
		if _, err := q.RunnerByTokenHash(ctx, "tok-repo"); err == nil {
			t.Fatal("a removed Runner's token stops working")
		}
		_ = q.DeleteRegToken(ctx, tok.ID)
		if _, err := q.RegTokenByID(ctx, tok.ID); err == nil {
			t.Fatal("revoked")
		}
	})
}
