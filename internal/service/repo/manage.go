package repo

import (
	"context"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func validRole(role string) bool { return access.ParseRole(role) != access.None }

// Grants lists direct and Team grants on r (admin only).
func (s *Service) Grants(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]domain.Grant, error) {
	if !s.Can(ctx, actor, r, Admin) {
		return nil, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	g, err := s.Store.Q().ListGrants(ctx, r.ID)
	if g == nil {
		g = []domain.Grant{}
	}
	return g, err
}

// AddCollaborator grants a user a direct role on a Repository.
func (s *Service) AddCollaborator(ctx context.Context, actor *store.UserRow, r *domain.Repo, username, role string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	if !validRole(role) {
		return domain.Err(domain.ErrInvalid, "access.role_invalid", "role must be read, write or admin")
	}
	u, err := s.Store.Q().UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return domain.UserNotFound(username)
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetGrant(ctx, r.ID, "principal", u.ID, role) })
}

// RemoveCollaborator revokes a direct grant.
func (s *Service) RemoveCollaborator(ctx context.Context, actor *store.UserRow, r *domain.Repo, username string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	u, err := s.Store.Q().UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return domain.UserNotFound(username)
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteGrant(ctx, r.ID, "principal", u.ID) })
}

// GrantTeam gives a Team of the owning Organization a role on the Repository.
func (s *Service) GrantTeam(ctx context.Context, actor *store.UserRow, r *domain.Repo, team, role string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	if r.OwnerKind != domain.OwnerOrg {
		return domain.Err(domain.ErrInvalid, "team.org_only", "Teams exist only in Organizations")
	}
	q := s.Store.Q()
	t, err := q.TeamBySlug(ctx, r.OwnerID, strings.ToLower(team))
	if err != nil {
		return err
	}
	if role == "" {
		role = t.DefaultRole
	}
	if !validRole(role) {
		return domain.Err(domain.ErrInvalid, "access.role_invalid", "role must be read, write or admin")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetGrant(ctx, r.ID, "team", t.ID, role) })
}

// RevokeTeam removes a Team grant.
func (s *Service) RevokeTeam(ctx context.Context, actor *store.UserRow, r *domain.Repo, team string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	t, err := s.Store.Q().TeamBySlug(ctx, r.OwnerID, strings.ToLower(team))
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteGrant(ctx, r.ID, "team", t.ID) })
}

// Rename changes the Repository name; the old name redirects for 90 days.
func (s *Service) Rename(ctx context.Context, actor *store.UserRow, r *domain.Repo, newName string) (*domain.Repo, error) {
	if !s.Can(ctx, actor, r, Admin) {
		return nil, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	if err := domain.ValidateRepoName(newName); err != nil {
		return nil, err
	}
	now := s.Now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.MoveRepo(ctx, r.ID, r.OwnerKind, r.OwnerID, newName, now); err != nil {
			return err
		}
		return q.AddRepoRedirect(ctx, r.Owner, r.Name, r.ID, now.Add(redirectTTL))
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().RepoByID(ctx, r.ID)
}

// Transfer moves the Repository to another Owner (a user slug or an Organization slug). The
// actor needs admin on the Repository and the right to create Repositories at the target.
func (s *Service) Transfer(ctx context.Context, actor *store.UserRow, r *domain.Repo, target, newName string) (*domain.Repo, error) {
	if !s.Can(ctx, actor, r, Admin) {
		return nil, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	q := s.Store.Q()
	target = strings.ToLower(strings.TrimSpace(target))
	kind, id := "", ""
	if u, err := q.UserByUsername(ctx, target); err == nil {
		if u.ID != actor.ID && !actor.IsSiteAdmin {
			return nil, domain.Err(domain.ErrDenied, "repo.transfer_denied", "you cannot transfer Repositories to another user's account")
		}
		kind, id = domain.OwnerUser, u.ID
	} else if o, err := q.OrgBySlug(ctx, target); err == nil {
		if !s.Access.CanCreate(ctx, actor, o) {
			return nil, domain.Err(domain.ErrDenied, "repo.transfer_denied", "you cannot create Repositories in that Organization")
		}
		kind, id = domain.OwnerOrg, o.ID
	} else {
		return nil, domain.Err(domain.ErrNotFound, "owner.not_found", "target account not found")
	}
	name := r.Name
	if newName != "" {
		if err := domain.ValidateRepoName(newName); err != nil {
			return nil, err
		}
		name = newName
	}
	now := s.Now()
	oldOwnerID, oldOwner, oldName := r.OwnerID, r.Owner, r.Name
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.MoveRepo(ctx, r.ID, kind, id, name, now); err != nil {
			return err
		}
		// Grants held by the old Owner's Teams and members no longer apply.
		if kind != r.OwnerKind || id != r.OwnerID {
			if _, err := q.ClearGrants(ctx, r.ID); err != nil {
				return err
			}
		}
		return q.AddRepoRedirect(ctx, oldOwner, oldName, r.ID, now.Add(redirectTTL))
	})
	if err != nil {
		return nil, err
	}
	if err := s.Engine.Move(oldOwnerID, id, r.ID); err != nil {
		// Roll the database back so the row never points at a missing directory.
		_ = s.Store.Tx(ctx, func(q *store.Q) error {
			return q.MoveRepo(ctx, r.ID, r.OwnerKind, oldOwnerID, oldName, s.Now())
		})
		return nil, err
	}
	return s.Store.Q().RepoByID(ctx, r.ID)
}

// Delete permanently removes the Repository (database rows and the Git data on disk). It needs admin rights and is audited.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteRepo(ctx, r.ID); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "repo.delete", Subject: r.Owner + "/" + r.Name, OrgID: orgIDOf(r)}, s.Now())
	})
	if err != nil {
		return err
	}
	if err := s.Engine.Remove(r.OwnerID, r.ID); err != nil && s.Log != nil {
		s.Log.Warn("repo delete: remove git data", "repo", r.ID, "err", err)
	}
	return nil
}

// Features returns the Repository's feature switches.
func (s *Service) Features(ctx context.Context, r *domain.Repo) (domain.RepoFeatures, error) {
	return s.Store.Q().RepoFeaturesFor(ctx, r.ID)
}

// SetFeatures changes the feature switches (admin only).
func (s *Service) SetFeatures(ctx context.Context, actor *store.UserRow, r *domain.Repo, f domain.RepoFeatures) (domain.RepoFeatures, error) {
	if !s.Can(ctx, actor, r, Admin) {
		return f, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	return f, s.Store.Tx(ctx, func(q *store.Q) error { return q.SetRepoFeatures(ctx, r.ID, f) })
}

// orgIDOf is the owning Organization's id for audit rows ("" for a personal Repository).
func orgIDOf(r *domain.Repo) string {
	if r.OwnerKind == domain.OwnerOrg {
		return r.OwnerID
	}
	return ""
}
