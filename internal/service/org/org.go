// Package org is the Organization service: Organizations, members and Teams (SPEC §6).
package org

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const redirectTTL = 90 * 24 * time.Hour

// SettingOrgCreation is the site setting that says who may create Organizations.
const SettingOrgCreation = "orgs.creation" // "anyone" (default) | "admins"

// Service manages Organizations and Teams.
type Service struct {
	Store  *store.Store
	Access *access.Service
	Now    func() time.Time
}

// New returns an Organization service.
func New(st *store.Store) *Service {
	return &Service{Store: st, Access: access.New(st), Now: time.Now}
}

// audit appends an Organization audit row inside a transaction.
func (s *Service) audit(ctx context.Context, q *store.Q, actor *store.UserRow, o *domain.Org, action, subject string) error {
	id := ""
	if actor != nil {
		id = actor.ID
	}
	return q.WriteAudit(ctx, store.AuditEntry{ActorID: id, Action: action, Subject: subject, OrgID: o.ID}, s.Now())
}

func denied(msg string) error { return domain.Err(domain.ErrDenied, "org.owner_required", msg) }

// IsOwner reports whether the user may manage the Organization.
func (s *Service) IsOwner(ctx context.Context, u *store.UserRow, o *domain.Org) bool {
	if u == nil || u.DisabledAt != nil {
		return false
	}
	if u.IsSiteAdmin {
		return true
	}
	role, err := s.Store.Q().OrgRole(ctx, o.ID, u.ID)
	return err == nil && role == domain.OrgOwner
}

// Create makes an Organization with the actor as its first owner.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, slug, displayName, description string) (*domain.Org, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if err := domain.ValidateSlug(slug); err != nil {
		return nil, err
	}
	if v, _, _ := s.Store.Q().GetSetting(ctx, SettingOrgCreation); v == "admins" && !actor.IsSiteAdmin {
		return nil, domain.Err(domain.ErrDenied, "org.creation_disabled", "only site admins can create Organizations")
	}
	o := &domain.Org{ID: domain.NewID(), Slug: slug, DisplayName: strings.TrimSpace(displayName),
		Description: strings.TrimSpace(description), MemberCreate: true, AgentsEnabled: true}
	if o.DisplayName == "" {
		o.DisplayName = slug
	}
	now := s.Now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if used, err := q.SlugInUse(ctx, slug, now); err != nil {
			return err
		} else if used {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		return q.CreateOrg(ctx, o, actor.ID, now)
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().OrgByID(ctx, o.ID)
}

// Get loads an Organization by slug (old slugs redirect for 90 days; the returned bool says so).
func (s *Service) Get(ctx context.Context, slug string) (*domain.Org, bool, error) {
	slug = strings.ToLower(slug)
	q := s.Store.Q()
	o, err := q.OrgBySlug(ctx, slug)
	if err == nil {
		return o, false, nil
	}
	if kind, id, ok, e := q.SlugRedirect(ctx, slug, s.Now()); e == nil && ok && kind == domain.OwnerOrg {
		if o, e := q.OrgByID(ctx, id); e == nil {
			return o, true, nil
		}
	}
	return nil, false, err
}

// ListForUser lists the Organizations a user belongs to.
func (s *Service) ListForUser(ctx context.Context, u *store.UserRow) ([]*domain.Org, error) {
	o, err := s.Store.Q().ListOrgsForUser(ctx, u.ID)
	if o == nil {
		o = []*domain.Org{}
	}
	return o, err
}

// ListAll lists every Organization (site admins).
func (s *Service) ListAll(ctx context.Context) ([]*domain.Org, error) {
	o, err := s.Store.Q().ListOrgs(ctx)
	if o == nil {
		o = []*domain.Org{}
	}
	return o, err
}

// Update changes display name, description and settings (owners only).
func (s *Service) Update(ctx context.Context, actor *store.UserRow, o *domain.Org, displayName, description, website, location *string, memberCreate *bool) (*domain.Org, error) {
	if !s.IsOwner(ctx, actor, o) {
		return nil, denied("only Organization owners can change settings")
	}
	if displayName != nil {
		o.DisplayName = strings.TrimSpace(*displayName)
	}
	if description != nil {
		o.Description = strings.TrimSpace(*description)
	}
	if website != nil {
		w := strings.TrimSpace(*website)
		if len(w) > 200 {
			return nil, domain.Err(domain.ErrInvalid, "org.website", "the website must be 200 characters or fewer")
		}
		if w != "" && !strings.HasPrefix(w, "http://") && !strings.HasPrefix(w, "https://") {
			return nil, domain.Err(domain.ErrInvalid, "org.website", "the website must start with http:// or https://")
		}
		o.Website = w
	}
	if location != nil {
		l := strings.TrimSpace(*location)
		if len(l) > 100 {
			return nil, domain.Err(domain.ErrInvalid, "org.location", "the location must be 100 characters or fewer")
		}
		o.Location = l
	}
	if memberCreate != nil {
		o.MemberCreate = *memberCreate
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateOrg(ctx, o); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.update", o.Slug)
	}); err != nil {
		return nil, err
	}
	return s.Store.Q().OrgByID(ctx, o.ID)
}

// Rename changes the slug; the old one redirects for 90 days.
func (s *Service) Rename(ctx context.Context, actor *store.UserRow, o *domain.Org, newSlug string) (*domain.Org, error) {
	if !s.IsOwner(ctx, actor, o) {
		return nil, denied("only Organization owners can rename it")
	}
	newSlug = strings.ToLower(strings.TrimSpace(newSlug))
	if err := domain.ValidateSlug(newSlug); err != nil {
		return nil, err
	}
	now := s.Now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if used, err := q.SlugInUse(ctx, newSlug, now); err != nil {
			return err
		} else if used {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		if err := q.RenameOrg(ctx, o.ID, o.Slug, newSlug, now.Add(redirectTTL)); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.rename", o.Slug+" -> "+newSlug)
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().OrgByID(ctx, o.ID)
}

// Delete removes an empty Organization (owners only).
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, o *domain.Org) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can delete it")
	}
	n, err := s.Store.Q().CountOrgRepos(ctx, o.ID)
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.Err(domain.ErrConflict, "org.not_empty", "transfer or delete its Repositories first")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteOrg(ctx, o.ID); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.delete", o.Slug)
	})
}

// IsMember reports whether the user belongs to the Organization (any role).
func (s *Service) IsMember(ctx context.Context, u *store.UserRow, o *domain.Org) bool {
	if u == nil {
		return false
	}
	role, err := s.Store.Q().OrgRole(ctx, o.ID, u.ID)
	return err == nil && role != ""
}

// Members lists members; visible to members and site admins.
func (s *Service) Members(ctx context.Context, actor *store.UserRow, o *domain.Org) ([]domain.OrgMemberRow, error) {
	if !s.IsMember(ctx, actor, o) && (actor == nil || !actor.IsSiteAdmin) {
		return nil, domain.Err(domain.ErrNotFound, "org.not_found", "organization not found")
	}
	m, err := s.Store.Q().ListOrgMembers(ctx, o.ID)
	if m == nil {
		m = []domain.OrgMemberRow{}
	}
	return m, err
}

// SetMember adds a member or changes their role (owners only). Demoting the last owner fails.
func (s *Service) SetMember(ctx context.Context, actor *store.UserRow, o *domain.Org, username, role string) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can manage members")
	}
	if role == "" {
		role = domain.OrgMember
	}
	if role != domain.OrgOwner && role != domain.OrgMember {
		return domain.Err(domain.ErrInvalid, "org.role_invalid", "role must be owner or member")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		u, err := q.UserByUsername(ctx, strings.ToLower(username))
		if err != nil {
			return domain.UserNotFound(username)
		}
		cur, err := q.OrgRole(ctx, o.ID, u.ID)
		if err != nil {
			return err
		}
		if cur == domain.OrgOwner && role != domain.OrgOwner {
			if n, err := q.CountOrgOwners(ctx, o.ID); err != nil {
				return err
			} else if n <= 1 {
				return domain.Err(domain.ErrConflict, "org.last_owner", "an Organization needs at least one owner")
			}
		}
		if err := q.SetOrgMember(ctx, o.ID, u.ID, role, s.Now()); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.member.set", u.Username+" as "+role)
	})
}

// RemoveMember removes a member (owners, or the member themself). The last owner cannot leave.
func (s *Service) RemoveMember(ctx context.Context, actor *store.UserRow, o *domain.Org, username string) error {
	username = strings.ToLower(username)
	if !s.IsOwner(ctx, actor, o) && (actor == nil || actor.Username != username) {
		return denied("only Organization owners can remove other members")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		u, err := q.UserByUsername(ctx, username)
		if err != nil {
			return err
		}
		cur, err := q.OrgRole(ctx, o.ID, u.ID)
		if err != nil {
			return err
		}
		if cur == "" {
			return domain.Err(domain.ErrNotFound, "org.member_not_found", "that user is not a member")
		}
		if cur == domain.OrgOwner {
			if n, err := q.CountOrgOwners(ctx, o.ID); err != nil {
				return err
			} else if n <= 1 {
				return domain.Err(domain.ErrConflict, "org.last_owner", "an Organization needs at least one owner")
			}
		}
		if err := q.RemoveOrgMember(ctx, o.ID, u.ID); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.member.remove", u.Username)
	})
}

// TransferOwnership makes newOwner an owner and demotes the actor to member.
func (s *Service) TransferOwnership(ctx context.Context, actor *store.UserRow, o *domain.Org, newOwner string) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can transfer ownership")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		u, err := q.UserByUsername(ctx, strings.ToLower(newOwner))
		if err != nil {
			return domain.UserNotFound(newOwner)
		}
		if err := q.SetOrgMember(ctx, o.ID, u.ID, domain.OrgOwner, s.Now()); err != nil {
			return err
		}
		if u.ID != actor.ID {
			if role, _ := q.OrgRole(ctx, o.ID, actor.ID); role == domain.OrgOwner {
				return q.SetOrgMember(ctx, o.ID, actor.ID, domain.OrgMember, s.Now())
			}
		}
		return nil
	})
}

// ---- teams ----

// Teams lists Teams (visible to members).
func (s *Service) Teams(ctx context.Context, actor *store.UserRow, o *domain.Org) ([]*domain.Team, error) {
	if !s.IsMember(ctx, actor, o) && (actor == nil || !actor.IsSiteAdmin) {
		return nil, domain.Err(domain.ErrNotFound, "org.not_found", "organization not found")
	}
	t, err := s.Store.Q().ListTeams(ctx, o.ID)
	if t == nil {
		t = []*domain.Team{}
	}
	return t, err
}

// CreateTeam adds a Team (owners only).
func (s *Service) CreateTeam(ctx context.Context, actor *store.UserRow, o *domain.Org, slug, name, defaultRole string) (*domain.Team, error) {
	if !s.IsOwner(ctx, actor, o) {
		return nil, denied("only Organization owners can create Teams")
	}
	slug = strings.ToLower(strings.TrimSpace(slug))
	if err := domain.ValidateTeamSlug(slug); err != nil {
		return nil, err
	}
	if defaultRole == "" {
		defaultRole = domain.RoleRead
	}
	if access.ParseRole(defaultRole) == access.None {
		return nil, domain.Err(domain.ErrInvalid, "access.role_invalid", "role must be read, write or admin")
	}
	if name = strings.TrimSpace(name); name == "" {
		name = slug
	}
	t := &domain.Team{ID: domain.NewID(), OrgID: o.ID, Slug: slug, Name: name, DefaultRole: defaultRole}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.CreateTeam(ctx, t, s.Now()); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.team.create", slug)
	}); err != nil {
		return nil, err
	}
	return s.Store.Q().TeamBySlug(ctx, o.ID, slug)
}

// Team loads a Team (visible to members).
func (s *Service) Team(ctx context.Context, actor *store.UserRow, o *domain.Org, slug string) (*domain.Team, error) {
	if !s.IsMember(ctx, actor, o) && (actor == nil || !actor.IsSiteAdmin) {
		return nil, domain.Err(domain.ErrNotFound, "org.not_found", "organization not found")
	}
	return s.Store.Q().TeamBySlug(ctx, o.ID, strings.ToLower(slug))
}

// DeleteTeam removes a Team (owners only).
func (s *Service) DeleteTeam(ctx context.Context, actor *store.UserRow, o *domain.Org, slug string) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can delete Teams")
	}
	t, err := s.Store.Q().TeamBySlug(ctx, o.ID, strings.ToLower(slug))
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteTeam(ctx, t.ID); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.team.delete", t.Slug)
	})
}

// TeamMembers lists a Team's members.
func (s *Service) TeamMembers(ctx context.Context, actor *store.UserRow, o *domain.Org, slug string) ([]domain.OrgMemberRow, error) {
	t, err := s.Team(ctx, actor, o, slug)
	if err != nil {
		return nil, err
	}
	m, err := s.Store.Q().ListTeamMembers(ctx, t.ID)
	if m == nil {
		m = []domain.OrgMemberRow{}
	}
	return m, err
}

// AddTeamMember adds an Organization member to a Team (owners only).
func (s *Service) AddTeamMember(ctx context.Context, actor *store.UserRow, o *domain.Org, slug, username string) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can manage Team members")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		t, err := q.TeamBySlug(ctx, o.ID, strings.ToLower(slug))
		if err != nil {
			return err
		}
		u, err := q.UserByUsername(ctx, strings.ToLower(username))
		if err != nil {
			return domain.UserNotFound(username)
		}
		if role, err := q.OrgRole(ctx, o.ID, u.ID); err != nil {
			return err
		} else if role == "" {
			return domain.Err(domain.ErrInvalid, "team.not_org_member", "add the user to the Organization first")
		}
		return q.AddTeamMember(ctx, t.ID, u.ID)
	})
}

// RemoveTeamMember removes a user from a Team (owners only).
func (s *Service) RemoveTeamMember(ctx context.Context, actor *store.UserRow, o *domain.Org, slug, username string) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can manage Team members")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		t, err := q.TeamBySlug(ctx, o.ID, strings.ToLower(slug))
		if err != nil {
			return err
		}
		u, err := q.UserByUsername(ctx, strings.ToLower(username))
		if err != nil {
			return domain.UserNotFound(username)
		}
		return q.RemoveTeamMember(ctx, t.ID, u.ID)
	})
}

// SetAvatar stores an uploaded PNG, JPEG or GIF as the Organization avatar (empty data clears it; owners only).
func (s *Service) SetAvatar(ctx context.Context, actor *store.UserRow, o *domain.Org, data []byte) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can change the avatar")
	}
	url, err := domain.AvatarDataURL(data)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SetOrgAvatar(ctx, o.ID, url); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, o, "org.avatar", o.Slug)
	})
}

// AuditLog lists the Organization's audit entries (owners only).
func (s *Service) AuditLog(ctx context.Context, actor *store.UserRow, o *domain.Org, f store.AuditFilter, limit, offset int) ([]store.AuditRow, error) {
	if !s.IsOwner(ctx, actor, o) {
		return nil, denied("only Organization owners can read the audit log")
	}
	return s.Store.Q().ListAuditForOrg(ctx, o.ID, o.Slug, f, limit, offset)
}
