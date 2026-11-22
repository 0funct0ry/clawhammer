package access

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// TestMatrix checks visibility × principal × grant × token scope × archived exhaustively
// against an independently written expectation.
func TestMatrix(t *testing.T) {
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
	siteAdmin, ownerU := mk("root", true), mk("owner", false)
	orgOwner, member, teamer, collab, stranger := mk("oo", false), mk("mem", false), mk("tm", false), mk("co", false), mk("str", false)
	disabled := mk("dis", false)
	at := now
	_ = q.SetDisabled(ctx, disabled.ID, &at)
	disabled, _ = q.UserByID(ctx, disabled.ID)

	org := &domain.Org{ID: domain.NewID(), Slug: "acme", MemberCreate: true}
	if err := q.CreateOrg(ctx, org, orgOwner.ID, now); err != nil {
		t.Fatal(err)
	}
	_ = q.SetOrgMember(ctx, org.ID, member.ID, domain.OrgMember, now)
	_ = q.SetOrgMember(ctx, org.ID, teamer.ID, domain.OrgMember, now)
	team := &domain.Team{ID: domain.NewID(), OrgID: org.ID, Slug: "be", Name: "be", DefaultRole: "read"}
	_ = q.CreateTeam(ctx, team, now)
	_ = q.AddTeamMember(ctx, team.ID, teamer.ID)

	svc := New(st)
	type repoCase struct{ owner string } // "user" or "org"
	for _, rc := range []repoCase{{"user"}, {"org"}} {
		for _, vis := range []string{domain.VisPublic, domain.VisInternal, domain.VisPrivate} {
			for _, archived := range []bool{false, true} {
				r := &domain.Repo{ID: domain.NewID(), Name: "r" + domain.NewID()[20:], Visibility: vis, DefaultBranch: "main", IsArchived: archived}
				if rc.owner == "user" {
					r.OwnerKind, r.OwnerID = domain.OwnerUser, ownerU.ID
				} else {
					r.OwnerKind, r.OwnerID = domain.OwnerOrg, org.ID
				}
				if err := q.CreateRepo(ctx, r, now); err != nil {
					t.Fatal(err)
				}
				_ = q.SetGrant(ctx, r.ID, "principal", collab.ID, domain.RoleWrite)
				if rc.owner == "org" {
					_ = q.SetGrant(ctx, r.ID, "team", team.ID, domain.RoleRead)
				}
				// want[role] for each actor: highest of floor, grants, ownership.
				floor := 0
				if vis == domain.VisPublic {
					floor = 1
				}
				type actor struct {
					name string
					u    *store.UserRow
					role int
				}
				internalFloor := floor
				if vis == domain.VisInternal {
					internalFloor = 1
				}
				ownerRole, orgOwnerRole, teamRole := internalFloor, internalFloor, internalFloor
				if rc.owner == "user" {
					ownerRole = 3
				} else {
					orgOwnerRole = 3
					if teamRole < 1 {
						teamRole = 1
					}
				}
				collabRole := 2
				actors := []actor{
					{"anon", nil, floor},
					{"site admin", siteAdmin, 3},
					{"owner", ownerU, ownerRole},
					{"org owner", orgOwner, orgOwnerRole},
					{"org member", member, internalFloor},
					{"team member", teamer, teamRole},
					{"collaborator", collab, collabRole},
					{"stranger", stranger, internalFloor},
					{"disabled", disabled, 0},
				}
				for _, a := range actors {
					for _, act := range []struct {
						name string
						min  int
					}{{Read, 1}, {Write, 2}, {Admin, 3}} {
						want := a.role >= act.min
						if act.name == Write && archived {
							want = false
						}
						if got := svc.Can(ctx, a.u, r, act.name); got != want {
							t.Errorf("%s repo vis=%s archived=%v %s %s: got %v want %v", rc.owner, vis, archived, a.name, act.name, got, want)
						}
						// Token scope and restriction narrow the result, never widen it.
						for _, scopes := range [][]string{{domain.ScopeRepoRead}, {domain.ScopeRepoWrite}, {domain.ScopeRepoAdmin}} {
							tok := &domain.Token{Scopes: scopes}
							need := map[string]string{Read: domain.ScopeRepoRead, Write: domain.ScopeRepoWrite, Admin: domain.ScopeRepoAdmin}[act.name]
							w := want && tok.HasScope(need)
							if a.u == nil {
								continue
							}
							if got := svc.Effective(ctx, Subject{User: a.u, Token: tok}, r, act.name).Allow; got != w {
								t.Errorf("token %v %s %s on %s/%s: got %v want %v", scopes, a.name, act.name, rc.owner, vis, got, w)
							}
						}
						restricted := &domain.Token{Scopes: []string{domain.ScopeAdmin}, RepoIDs: []string{"other"}}
						if a.u != nil && svc.Effective(ctx, Subject{User: a.u, Token: restricted}, r, act.name).Allow {
							t.Errorf("repo-restricted token must be refused (%s)", a.name)
						}
					}
				}
				// Deploy keys: scoped to one Repository, read-only by default, never admin.
				ro := &domain.SSHKey{RepoID: r.ID, ReadOnly: true}
				rw := &domain.SSHKey{RepoID: r.ID}
				foreign := &domain.SSHKey{RepoID: "x"}
				if !svc.Effective(ctx, Subject{Deploy: ro}, r, Read).Allow || svc.Effective(ctx, Subject{Deploy: ro}, r, Write).Allow {
					t.Error("read-only deploy key")
				}
				if svc.Effective(ctx, Subject{Deploy: rw}, r, Write).Allow == archived {
					t.Error("writable deploy key vs archived")
				}
				if svc.Effective(ctx, Subject{Deploy: rw}, r, Admin).Allow || svc.Effective(ctx, Subject{Deploy: foreign}, r, Read).Allow {
					t.Error("deploy key scope")
				}
			}
		}
	}
}
