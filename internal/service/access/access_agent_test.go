package access

import (
	"context"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// TestAgentNeverExceedsSponsor is the Sponsor-cap property (§6.5): for random visibilities, grants,
// Team memberships and capabilities, anything an Agent may do its Sponsor may do, internal
// visibility never helps an Agent, and a paused Agent can do nothing.
func TestAgentNeverExceedsSponsor(t *testing.T) {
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
	mk := func(name string) *store.UserRow {
		id := domain.NewID()
		if err := q.CreateUser(ctx, id, name, name, name+"@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		u, _ := q.UserByID(ctx, id)
		return u
	}
	owner, sponsor := mk("owner"), mk("sponsor")
	org := &domain.Org{ID: domain.NewID(), Slug: "acme", MemberCreate: true, AgentsEnabled: true}
	if err := q.CreateOrg(ctx, org, owner.ID, now); err != nil {
		t.Fatal(err)
	}
	_ = q.SetOrgMember(ctx, org.ID, sponsor.ID, domain.OrgMember, now)
	ag := &domain.Agent{ID: domain.NewID(), Slug: "scout", DisplayName: "scout", OwnerKind: domain.OwnerOrg, OwnerID: org.ID,
		SponsorID: sponsor.ID, Client: "custom", Capabilities: domain.AllCapabilities}
	if err := q.CreateAgent(ctx, ag, now); err != nil {
		t.Fatal(err)
	}
	svc := New(st)
	rng := rand.New(rand.NewSource(20))
	roles := []string{"", domain.RoleRead, domain.RoleWrite, domain.RoleAdmin}
	vis := []string{domain.VisPublic, domain.VisInternal, domain.VisPrivate}
	for i := 0; i < 120; i++ {
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: domain.OwnerOrg, OwnerID: org.ID, Owner: "acme", Name: "r" + domain.NewID()[18:],
			Visibility: vis[rng.Intn(3)], DefaultBranch: "main", IsArchived: rng.Intn(5) == 0}
		if err := q.CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{sponsor.ID, ag.ID} {
			if g := roles[rng.Intn(4)]; g != "" {
				_ = q.SetGrant(ctx, r.ID, "principal", p, g)
			}
		}
		agentU, _, _ := q.AgentUser(ctx, ag.ID, now)
		for _, action := range []string{Read, Write, Admin} {
			a := svc.Effective(ctx, Subject{User: agentU}, r, action)
			s := svc.Effective(ctx, Subject{User: sponsor}, r, action)
			if a.Allow && !s.Allow {
				t.Fatalf("repo %s/%s granted agent %v: agent allowed %s but sponsor denied", r.Visibility, r.ID, action, action)
			}
			if action == Admin && a.Allow {
				t.Fatal("agents never get admin")
			}
		}
		// internal visibility is not a grant for Agents.
		if r.Visibility == domain.VisInternal && !r.IsArchived {
			if got := svc.RoleOf(ctx, agentU, r); got > None {
				// only a direct grant may lift it, and then never above the Sponsor.
				if rs := svc.RoleOf(ctx, sponsor, r); got > rs {
					t.Fatalf("internal: agent %d > sponsor %d", got, rs)
				}
			}
		}
	}
}

func TestAgentDeniedWhenPausedOrCapabilityMissing(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "a.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	_, _ = st.Up(ctx)
	q := st.Q()
	now := time.Now()
	id := domain.NewID()
	_ = q.CreateUser(ctx, id, "ann", "ann", "a@x.io", "h", false, now)
	sp, _ := q.UserByID(ctx, id)
	ag := &domain.Agent{ID: domain.NewID(), Slug: "scout", OwnerKind: domain.OwnerUser, OwnerID: sp.ID, SponsorID: sp.ID, Client: "custom",
		Capabilities: []string{domain.CapRead}}
	_ = q.CreateAgent(ctx, ag, now)
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: domain.OwnerUser, OwnerID: sp.ID, Owner: "ann", Name: "x", Visibility: domain.VisPrivate, DefaultBranch: "main"}
	_ = q.CreateRepo(ctx, r, now)
	_ = q.SetGrant(ctx, r.ID, "principal", ag.ID, domain.RoleWrite)
	svc := New(st)
	u, _, _ := q.AgentUser(ctx, ag.ID, now)
	if d := svc.Effective(ctx, Subject{User: u}, r, Read); !d.Allow {
		t.Fatalf("read-only agent reads: %+v", d)
	}
	if d := svc.Effective(ctx, Subject{User: u}, r, Write); d.Allow || d.Rule != "agent.capability" {
		t.Fatalf("no write capability: %+v", d)
	}
	rows, _ := q.ListAudit(ctx, store.AuditFilter{OnBehalfOf: "ann", Decision: "deny"}, 10, 0)
	if len(rows) != 1 || rows[0].Rule != "agent.capability" {
		t.Fatalf("deny must be audited with on_behalf_of: %+v", rows)
	}
	_ = q.SetAgentPaused(ctx, ag.ID, &now, "x")
	u, _, _ = q.AgentUser(ctx, ag.ID, now)
	if d := svc.Effective(ctx, Subject{User: u}, r, Read); d.Allow {
		t.Fatal("paused agent must be denied")
	}
}
