// Package access implements the effective-permission function (SPEC §6.5). Every surface
// (HTTP Git, SSH, REST, UI) asks this one package whether a Principal may act on a Repository.
package access

import (
	"context"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Actions checked by Effective.
const (
	Read  = "read"
	Write = "write"
	Admin = "admin"
)

// Role is a Repository role ordered by strength.
type Role int

// Roles from weakest to strongest.
const (
	None Role = iota
	RoleRead
	RoleWrite
	RoleAdmin
)

// ParseRole converts a role name.
func ParseRole(s string) Role {
	switch s {
	case domain.RoleRead:
		return RoleRead
	case domain.RoleWrite:
		return RoleWrite
	case domain.RoleAdmin:
		return RoleAdmin
	}
	return None
}

// Subject is who is acting: a User (nil = anonymous), optionally through a token, or a deploy key.
type Subject struct {
	User   *store.UserRow
	Token  *domain.Token
	Deploy *domain.SSHKey
}

// Decision is the outcome with the rule that produced a denial.
type Decision struct {
	Allow bool
	Rule  string
}

// Service evaluates permissions.
type Service struct{ Store *store.Store }

// New returns an access service.
func New(st *store.Store) *Service { return &Service{Store: st} }

func need(action string) (Role, string) {
	switch action {
	case Write:
		return RoleWrite, domain.ScopeRepoWrite
	case Admin:
		return RoleAdmin, domain.ScopeRepoAdmin
	}
	return RoleRead, domain.ScopeRepoRead
}

// RoleOf is the user's base role on the Repository: max of the visibility floor, direct grant,
// Team grants, and ownership. user may be nil (anonymous).
func (s *Service) RoleOf(ctx context.Context, user *store.UserRow, r *domain.Repo) Role {
	base := None
	switch r.Visibility {
	case domain.VisPublic:
		base = RoleRead
	case domain.VisInternal:
		if user != nil && !user.IsAgent() { // internal is not a grant for Agents (§6.5)
			base = RoleRead
		}
	}
	if user == nil || user.DisabledAt != nil {
		if user != nil {
			return None
		}
		return base
	}
	if user.IsSiteAdmin {
		return RoleAdmin
	}
	q := s.Store.Q()
	switch r.OwnerKind {
	case domain.OwnerUser:
		if r.OwnerID == user.ID {
			return RoleAdmin
		}
	case domain.OwnerOrg:
		if role, err := q.OrgRole(ctx, r.OwnerID, user.ID); err == nil && role == domain.OrgOwner {
			return RoleAdmin
		}
	}
	if roles, err := q.GrantRoles(ctx, r.ID, user.ID); err == nil {
		for _, g := range roles {
			if x := ParseRole(g); x > base {
				base = x
			}
		}
	}
	if user.IsAgent() {
		return s.capBySponsor(ctx, user, base, r)
	}
	return base
}

// capBySponsor limits an Agent's role to what its Sponsor has on the Repository (§6.5); an Agent
// whose Agent row or Sponsor is missing, or that is paused, has none.
func (s *Service) capBySponsor(ctx context.Context, agent *store.UserRow, base Role, r *domain.Repo) Role {
	a, err := s.Store.Q().AgentByID(ctx, agent.ID)
	if err != nil || a.Paused {
		return None
	}
	sponsor, err := s.Store.Q().UserByID(ctx, a.SponsorID)
	if err != nil {
		return None
	}
	if sr := s.RoleOf(ctx, sponsor, r); sr < base {
		return sr
	}
	return base
}

// Effective decides whether the subject may perform action on r. For an Agent it also checks the
// declared capabilities coarsely (read; any write capability for write; never admin) and writes the
// decision to audit_log: every deny, and every allowed write, with on_behalf_of = Sponsor.
func (s *Service) Effective(ctx context.Context, sub Subject, r *domain.Repo, action string) Decision {
	d := s.effective(ctx, sub, r, action)
	if sub.User != nil && sub.User.IsAgent() {
		d = s.agentCapability(ctx, sub.User, d, action, "")
		s.auditAgent(ctx, sub.User, r, action, d)
	}
	return d
}

// EffectiveCap is Effective for an Agent action that needs one specific capability (§14.2), for
// example CapPush on a Git push. For a User, or an action with no capability, it equals Effective.
func (s *Service) EffectiveCap(ctx context.Context, sub Subject, r *domain.Repo, action, capability string) Decision {
	d := s.effective(ctx, sub, r, action)
	if sub.User != nil && sub.User.IsAgent() {
		d = s.agentCapability(ctx, sub.User, d, action, capability)
		s.auditAgent(ctx, sub.User, r, action, d)
	}
	return d
}

func writeCaps() []string {
	return []string{domain.CapPush, domain.CapIssuesWrite, domain.CapIssuesComment, domain.CapPRsOpen, domain.CapPRsReview, domain.CapRunsTrigger, domain.CapMerge}
}

func (s *Service) agentCapability(ctx context.Context, u *store.UserRow, d Decision, action, capability string) Decision {
	if !d.Allow {
		return d
	}
	a, err := s.Store.Q().AgentByID(ctx, u.ID)
	if err != nil || a.Paused {
		return Decision{Rule: "agent.paused"}
	}
	switch {
	case action == Admin:
		return Decision{Rule: "agent.capability"} // Agents never administer a Repository
	case capability != "":
		if !a.Has(capability) {
			return Decision{Rule: "agent.capability"}
		}
	case action == Write:
		ok := false
		for _, c := range writeCaps() {
			ok = ok || a.Has(c)
		}
		if !ok {
			return Decision{Rule: "agent.capability"}
		}
	default:
		if !a.Has(domain.CapRead) {
			return Decision{Rule: "agent.capability"}
		}
	}
	return d
}

func (s *Service) auditAgent(ctx context.Context, u *store.UserRow, r *domain.Repo, action string, d Decision) {
	if d.Allow && action != Write {
		return
	}
	q := s.Store.Q()
	a, err := q.AgentByID(ctx, u.ID)
	if err != nil {
		return
	}
	rule := d.Rule
	_ = q.WriteAudit(ctx, store.AuditEntry{ActorID: u.ID, OnBehalfOf: a.SponsorID, Action: "repo." + action, Subject: r.Owner + "/" + r.Name,
		Rule: rule, Deny: !d.Allow, OrgID: orgOf(a)}, time.Now())
}

func orgOf(a *domain.Agent) string {
	if a.OwnerKind == domain.OwnerOrg {
		return a.OwnerID
	}
	return ""
}

func (s *Service) effective(ctx context.Context, sub Subject, r *domain.Repo, action string) Decision {
	min, scope := need(action)
	if sub.Deploy != nil {
		if sub.Deploy.RepoID != r.ID {
			return Decision{Rule: "access.not_found"}
		}
		if min == RoleAdmin {
			return Decision{Rule: "access.role"}
		}
		if min == RoleWrite {
			if r.IsArchived {
				return Decision{Rule: "access.archived"}
			}
			if sub.Deploy.ReadOnly {
				return Decision{Rule: "access.deploy_key_read_only"}
			}
		}
		return Decision{Allow: true}
	}
	if sub.User != nil && sub.User.DisabledAt != nil {
		return Decision{Rule: "access.disabled"}
	}
	if r.MigrationState != "" && r.MigrationState != "none" && !s.migrationVisible(ctx, sub.User, r) {
		return Decision{Rule: "access.not_found"} // a Repository being migrated is private to the requester and site admins
	}
	if sub.Token != nil && (!sub.Token.HasScope(scope) || !sub.Token.AllowsRepo(r.ID)) {
		return Decision{Rule: "access.token_scope"}
	}
	if min >= RoleWrite && r.IsArchived && action == Write {
		return Decision{Rule: "access.archived"}
	}
	if action == Write {
		if err := r.ReadOnlyErr(); err != nil {
			return Decision{Rule: err.(*domain.Error).Rule}
		}
	}
	if s.RoleOf(ctx, sub.User, r) < min {
		return Decision{Rule: "access.role"}
	}
	return Decision{Allow: true}
}

// Can is Effective for a plain User without a token.
func (s *Service) Can(ctx context.Context, user *store.UserRow, r *domain.Repo, action string) bool {
	return s.Effective(ctx, Subject{User: user}, r, action).Allow
}

// CanCreate reports whether the user may create Repositories under the Organization.
func (s *Service) CanCreate(ctx context.Context, user *store.UserRow, org *domain.Org) bool {
	if user == nil || user.DisabledAt != nil {
		return false
	}
	if user.IsSiteAdmin {
		return true
	}
	role, err := s.Store.Q().OrgRole(ctx, org.ID, user.ID)
	if err != nil || role == "" {
		return false
	}
	return role == domain.OrgOwner || org.MemberCreate
}

// migrationVisible reports whether u may see a Repository that a migration still owns: the user who
// requested it or a site admin.
func (s *Service) migrationVisible(ctx context.Context, u *store.UserRow, r *domain.Repo) bool {
	if u == nil {
		return false
	}
	if u.IsSiteAdmin {
		return true
	}
	m, err := s.Store.Q().MigrationOfRepo(ctx, r.ID)
	return err == nil && m.RequestedBy == u.ID
}
