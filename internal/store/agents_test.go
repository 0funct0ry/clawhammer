package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestAgentsLifecycleAndAudit(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		sponsor := domain.NewID()
		if err := s.Q().CreateUser(ctx, sponsor, "ann", "", "a@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		a := &domain.Agent{ID: domain.NewID(), Slug: "scout", DisplayName: "scout", OwnerKind: domain.OwnerUser, OwnerID: sponsor,
			SponsorID: sponsor, Client: "claude-code", Capabilities: domain.DefaultCapabilities()}
		if err := s.Q().CreateAgent(ctx, a, now); err != nil {
			t.Fatal(err)
		}
		dup := *a
		dup.ID = domain.NewID()
		if err := s.Q().CreateAgent(ctx, &dup, now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("duplicate slug: %v", err)
		}
		got, err := s.Q().AgentBySlug(ctx, "scout")
		if err != nil || got.Sponsor != "ann" || got.Owner != "ann" || got.Paused || got.Has(domain.CapMerge) || !got.Has(domain.CapPush) {
			t.Fatalf("agent %+v %v", got, err)
		}
		u, _, err := s.Q().AgentUser(ctx, a.ID, now)
		if err != nil || !u.IsAgent() || u.DisabledAt != nil {
			t.Fatalf("agent user %+v %v", u, err)
		}
		// Disabling the Sponsor pauses the Agent without touching its row.
		if _, err := s.Q().exec(ctx, `UPDATE principals SET disabled_at = ? WHERE id = ?`, s.Q().ts(now), sponsor); err != nil {
			t.Fatal(err)
		}
		if u, _, _ := s.Q().AgentUser(ctx, a.ID, now); u.DisabledAt == nil {
			t.Fatal("agent of a disabled sponsor must act as disabled")
		}
		_, _ = s.Q().exec(ctx, `UPDATE principals SET disabled_at = NULL WHERE id = ?`, sponsor)
		ids, err := s.Q().PauseAgentsOfSponsor(ctx, sponsor, "sponsor.disabled", now)
		if err != nil || len(ids) != 1 {
			t.Fatalf("pause %v %v", ids, err)
		}
		if g, _ := s.Q().AgentByID(ctx, a.ID); !g.Paused || g.PauseReason != "sponsor.disabled" {
			t.Fatalf("paused %+v", g)
		}
		_ = s.Q().SetAgentPaused(ctx, a.ID, nil, "")
		// Owner switch.
		if err := s.Q().SetUserAgentsEnabled(ctx, sponsor, false); err != nil {
			t.Fatal(err)
		}
		if u, _, _ := s.Q().AgentUser(ctx, a.ID, now); u.DisabledAt == nil {
			t.Fatal("owner switch off must disable the agent identity")
		}
		// Audit with on_behalf_of and filters.
		_ = s.Q().WriteAudit(ctx, AuditEntry{ActorID: a.ID, OnBehalfOf: sponsor, Action: "repo.push", Subject: "ann/x", Rule: "access.role", Deny: true}, now)
		_ = s.Q().WriteAudit(ctx, AuditEntry{ActorID: sponsor, Action: "token.create"}, now)
		rows, err := s.Q().ListAudit(ctx, AuditFilter{OnBehalfOf: "ann", Decision: "deny"}, 10, 0)
		if err != nil || len(rows) != 1 || rows[0].Actor != "scout" || rows[0].OnBehalfOf != "ann" {
			t.Fatalf("audit %+v %v", rows, err)
		}
		if rows, _ := s.Q().ListAudit(ctx, AuditFilter{}, 10, 0); len(rows) != 2 {
			t.Fatalf("unfiltered %d", len(rows))
		}
		if err := s.Q().DeleteAgent(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Q().AgentByID(ctx, a.ID); !isKind(err, domain.ErrNotFound) {
			t.Fatalf("after delete: %v", err)
		}
	})
}
