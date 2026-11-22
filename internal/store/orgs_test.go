package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestOrgsTeamsGrantsAndRedirects(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		u1, u2 := domain.NewID(), domain.NewID()
		for i, id := range []string{u1, u2} {
			if err := s.Q().CreateUser(ctx, id, []string{"ann", "bob"}[i], "", []string{"a@x.io", "b@x.io"}[i], "h", false, now); err != nil {
				t.Fatal(err)
			}
		}
		o := &domain.Org{ID: domain.NewID(), Slug: "acme", MemberCreate: true}
		if err := s.Tx(ctx, func(q *Q) error { return q.CreateOrg(ctx, o, u1, now) }); err != nil {
			t.Fatal(err)
		}
		if err := s.Tx(ctx, func(q *Q) error { return q.CreateOrg(ctx, &domain.Org{ID: domain.NewID(), Slug: "acme"}, u1, now) }); !isKind(err, domain.ErrConflict) {
			t.Fatalf("duplicate slug: %v", err)
		}
		if used, _ := s.Q().SlugInUse(ctx, "acme", now); !used {
			t.Fatal("org slug must be in use")
		}
		if err := s.Q().CreateUser(ctx, domain.NewID(), "acme", "", "c@x.io", "h", false, now); !isKind(err, domain.ErrConflict) {
			t.Fatalf("user named like org: %v", err)
		}
		_ = s.Q().SetOrgMember(ctx, o.ID, u2, domain.OrgMember, now)
		team := &domain.Team{ID: domain.NewID(), OrgID: o.ID, Slug: "be", Name: "be", DefaultRole: "write"}
		if err := s.Q().CreateTeam(ctx, team, now); err != nil {
			t.Fatal(err)
		}
		_ = s.Q().AddTeamMember(ctx, team.ID, u2)
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: domain.OwnerOrg, OwnerID: o.ID, Name: "Atlas", Visibility: "private", DefaultBranch: "main"}
		if err := s.Q().CreateRepo(ctx, r, now); err != nil {
			t.Fatal(err)
		}
		_ = s.Q().SetGrant(ctx, r.ID, "team", team.ID, "write")
		roles, _ := s.Q().GrantRoles(ctx, r.ID, u2)
		if len(roles) != 1 || roles[0] != "write" {
			t.Fatalf("team grant roles %v", roles)
		}
		got, err := s.Q().RepoByPath(ctx, "acme", "atlas")
		if err != nil || got.Owner != "acme" {
			t.Fatalf("%v %v", got, err)
		}
		// Removing a member drops Team membership and direct grants.
		if err := s.Tx(ctx, func(q *Q) error { return q.RemoveOrgMember(ctx, o.ID, u2) }); err != nil {
			t.Fatal(err)
		}
		if roles, _ := s.Q().GrantRoles(ctx, r.ID, u2); len(roles) != 0 {
			t.Fatalf("grants after removal %v", roles)
		}
		// Redirects expire.
		_ = s.Q().AddSlugRedirect(ctx, "old", domain.OwnerOrg, o.ID, now.Add(time.Hour))
		if _, _, ok, _ := s.Q().SlugRedirect(ctx, "old", now); !ok {
			t.Fatal("live redirect")
		}
		if _, _, ok, _ := s.Q().SlugRedirect(ctx, "old", now.Add(2*time.Hour)); ok {
			t.Fatal("expired redirect must not resolve")
		}
	})
}

func TestSearchUsersPrefixAndEscaping(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC()
		for i, n := range []string{"alice", "alan", "bob", "a_b"} {
			if err := s.Q().CreateUser(ctx, domain.NewID(), n, "", n+"@x.io", "h", false, now); err != nil {
				t.Fatal(i, err)
			}
		}
		got, _ := s.Q().SearchUsers(ctx, "al", 8)
		if len(got) != 2 || got[0].Username != "alan" {
			t.Fatalf("prefix search: %+v", got)
		}
		if got, _ := s.Q().SearchUsers(ctx, "a_", 8); len(got) != 1 || got[0].Username != "a_b" {
			t.Fatalf("underscore must not act as a wildcard: %+v", got)
		}
		if got, _ := s.Q().SearchUsers(ctx, "%", 8); len(got) != 0 {
			t.Fatalf("percent must not match everything: %+v", got)
		}
	})
}
