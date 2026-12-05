package repo

import (
	"context"
	"strings"
	"time"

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

// principalID resolves a collaborator: a User, or an Agent when agent features are on.
func (s *Service) principalID(ctx context.Context, slug string) (string, error) {
	slug = strings.ToLower(slug)
	q := s.Store.Q()
	if u, err := q.UserByUsername(ctx, slug); err == nil {
		return u.ID, nil
	}
	if s.Agents {
		if a, err := q.AgentBySlug(ctx, slug); err == nil {
			return a.ID, nil
		}
	}
	return "", domain.UserNotFound(slug)
}

// AddCollaborator grants a user a direct role on a Repository.
func (s *Service) AddCollaborator(ctx context.Context, actor *store.UserRow, r *domain.Repo, username, role string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	if !validRole(role) {
		return domain.Err(domain.ErrInvalid, "access.role_invalid", "role must be read, write or admin")
	}
	id, err := s.principalID(ctx, username)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetGrant(ctx, r.ID, "principal", id, role) })
}

// RemoveCollaborator revokes a direct grant.
func (s *Service) RemoveCollaborator(ctx context.Context, actor *store.UserRow, r *domain.Repo, username string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	id, err := s.principalID(ctx, username)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteGrant(ctx, r.ID, "principal", id) })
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

// TransferTTL is how long a transfer request stays open.
const TransferTTL = 7 * 24 * time.Hour

// targetOf resolves a user or Organization slug to an owner kind and id.
func (s *Service) targetOf(ctx context.Context, target string) (kind, id, slug string, err error) {
	q := s.Store.Q()
	target = strings.ToLower(strings.TrimSpace(target))
	if u, e := q.UserByUsername(ctx, target); e == nil {
		return domain.OwnerUser, u.ID, u.Username, nil
	}
	if o, e := q.OrgBySlug(ctx, target); e == nil {
		return domain.OwnerOrg, o.ID, o.Slug, nil
	}
	return "", "", "", domain.Err(domain.ErrNotFound, "owner.not_found", "target account not found")
}

// canAccept reports whether the user may take a Repository on behalf of the target owner.
func (s *Service) canAccept(ctx context.Context, u *store.UserRow, kind, id string) bool {
	if u == nil || u.DisabledAt != nil {
		return false
	}
	if kind == domain.OwnerUser {
		return u.ID == id || u.IsSiteAdmin
	}
	o, err := s.Store.Q().OrgByID(ctx, id)
	return err == nil && s.Access.CanCreate(ctx, u, o)
}

// RequestTransfer asks to move the Repository to another Owner. Nothing moves until the target
// accepts. A site administrator passing force moves it immediately. It returns the moved
// Repository for a forced transfer and the pending request otherwise.
func (s *Service) RequestTransfer(ctx context.Context, actor *store.UserRow, r *domain.Repo, target, newName string, force bool) (*domain.Repo, *store.RepoTransfer, error) {
	if err := s.needAdmin(ctx, actor, r); err != nil {
		return nil, nil, err
	}
	kind, id, slug, err := s.targetOf(ctx, target)
	if err != nil {
		return nil, nil, err
	}
	if newName != "" {
		if err := domain.ValidateRepoName(newName); err != nil {
			return nil, nil, err
		}
	}
	if force {
		if !actor.IsSiteAdmin {
			return nil, nil, domain.Err(domain.ErrDenied, "repo.transfer_denied", "only site administrators can transfer immediately")
		}
		moved, err := s.moveNow(ctx, actor, r, kind, id, newName)
		return moved, nil, err
	}
	now := s.Now()
	t := &store.RepoTransfer{ID: domain.NewID(), RepoID: r.ID, FromOwner: r.Owner, ToKind: kind, ToID: id, ToSlug: slug,
		NewName: newName, RequestedBy: actor.ID, CreatedAt: now, ExpiresAt: now.Add(TransferTTL)}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if _, e := q.PendingTransfer(ctx, r.ID, now); e == nil {
			return domain.Err(domain.ErrConflict, "transfer.pending", "this Repository already has a pending transfer")
		}
		// An expired pending row would still hold the unique slot.
		if _, e := q.ExpireTransfers(ctx, now); e != nil {
			return e
		}
		if err := q.CreateTransfer(ctx, t); err != nil {
			return err
		}
		if err := q.InsertEvent(ctx, "repo.transfer_requested", r.OwnerID, r.ID, actor.ID, map[string]any{"to": slug}, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "repo.transfer_requested", Subject: r.Owner + "/" + r.Name + " -> " + slug, OrgID: orgIDOf(r)}, now)
	})
	if err != nil {
		return nil, nil, err
	}
	t.Repo, t.Status = r.Owner+"/"+r.Name, store.TransferPending
	return nil, t, nil
}

// PendingTransfer returns the open request for a Repository (a Repository admin or the target may look).
func (s *Service) PendingTransfer(ctx context.Context, actor *store.UserRow, r *domain.Repo) (*store.RepoTransfer, error) {
	t, err := s.Store.Q().PendingTransfer(ctx, r.ID, s.Now())
	if err != nil {
		return nil, err
	}
	if !s.Can(ctx, actor, r, Admin) && !s.canAccept(ctx, actor, t.ToKind, t.ToID) {
		return nil, domain.Err(domain.ErrNotFound, "transfer.not_found", "no pending transfer")
	}
	return t, nil
}

// IncomingTransfers lists the open requests addressed to the user or to Organizations they can create in.
func (s *Service) IncomingTransfers(ctx context.Context, actor *store.UserRow) ([]*store.RepoTransfer, error) {
	ids := []string{actor.ID}
	orgs, err := s.Store.Q().ListOrgsForUser(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	for _, o := range orgs {
		if s.Access.CanCreate(ctx, actor, o) {
			ids = append(ids, o.ID)
		}
	}
	return s.Store.Q().IncomingTransfers(ctx, ids, s.Now())
}

// AcceptTransfer performs a pending transfer. The actor must be able to create Repositories at the target.
// The name and archive state are re-checked now: a name collision is a conflict.
func (s *Service) AcceptTransfer(ctx context.Context, actor *store.UserRow, r *domain.Repo) (*domain.Repo, error) {
	now := s.Now()
	t, err := s.Store.Q().PendingTransfer(ctx, r.ID, now)
	if err != nil {
		return nil, err
	}
	if !s.canAccept(ctx, actor, t.ToKind, t.ToID) {
		return nil, domain.Err(domain.ErrDenied, "repo.transfer_denied", "you cannot accept Repositories for that account")
	}
	moved, err := s.moveNow(ctx, actor, r, t.ToKind, t.ToID, t.NewName)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.ResolveTransfer(ctx, t.ID, store.TransferAccepted, now); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "repo.transfer_accepted", moved.OwnerID, moved.ID, actor.ID, map[string]any{"from": t.FromOwner}, now)
	})
	return moved, err
}

// RejectTransfer closes the request: the target rejects it, or the requester or a Repository admin cancels it.
func (s *Service) RejectTransfer(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	now := s.Now()
	t, err := s.Store.Q().PendingTransfer(ctx, r.ID, now)
	if err != nil {
		return err
	}
	status, event := store.TransferCancelled, ""
	switch {
	case s.Can(ctx, actor, r, Admin):
	case s.canAccept(ctx, actor, t.ToKind, t.ToID):
		status, event = store.TransferRejected, "repo.transfer_rejected"
	default:
		return domain.Err(domain.ErrNotFound, "transfer.not_found", "no pending transfer")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.ResolveTransfer(ctx, t.ID, status, now); err != nil {
			return err
		}
		if event == "" {
			return nil
		}
		return q.InsertEvent(ctx, event, r.OwnerID, r.ID, actor.ID, map[string]any{"to": t.ToSlug}, now)
	})
}

// ExpireTransfers closes requests past their expiry.
func (s *Service) ExpireTransfers(ctx context.Context) (int64, error) {
	return s.Store.Q().ExpireTransfers(ctx, s.Now())
}

// moveNow moves the Repository to the target owner without asking: grants are cleared, the old
// path redirects for 90 days and the Git directory follows the new owner id.
func (s *Service) moveNow(ctx context.Context, actor *store.UserRow, r *domain.Repo, kind, id, newName string) (*domain.Repo, error) {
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
		if err := q.AddRepoRedirect(ctx, oldOwner, oldName, r.ID, now.Add(redirectTTL)); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "repo.transfer", Subject: oldOwner + "/" + oldName + " -> " + name, OrgID: orgIDOf(r)}, now)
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

// Delete soft-deletes the Repository: it disappears everywhere and the name stays reserved
// until Purge removes it after the retention period (SPEC §7.1). It needs admin rights and is audited.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SoftDeleteRepo(ctx, r.ID, s.Now()); err != nil {
			return err
		}
		if err := q.InsertEvent(ctx, "repo.deleted", r.OwnerID, r.ID, actor.ID, map[string]any{"repo": r.Owner + "/" + r.Name}, s.Now()); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "repo.delete", Subject: r.Owner + "/" + r.Name, OrgID: orgIDOf(r)}, s.Now())
	})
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
	old, _ := s.Store.Q().RepoFeaturesFor(ctx, r.ID)
	if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.SetRepoFeatures(ctx, r.ID, f) }); err != nil {
		return f, err
	}
	if f.Pipelines && !old.Pipelines {
		s.PipelineReindex(ctx, r)
	}
	return f, nil
}

// orgIDOf is the owning Organization's id for audit rows ("" for a personal Repository).
func orgIDOf(r *domain.Repo) string {
	if r.OwnerKind == domain.OwnerOrg {
		return r.OwnerID
	}
	return ""
}
