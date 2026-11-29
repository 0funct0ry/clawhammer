package repo

import (
	"context"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ForkParams chooses where a fork goes. Zero values mean the actor's personal account and the parent's name.
type ForkParams struct {
	Owner             string
	Name              string
	DefaultBranchOnly bool
}

// Fork copies the Repository into the actor's account or an Organization they can create in
// (SPEC §7.1). A fork has the parent's visibility, shares no objects with it and does not copy
// Issues, Pull Requests, grants, protection or webhooks. There is one fork per owner per parent.
func (s *Service) Fork(ctx context.Context, actor *store.UserRow, parent *domain.Repo, p ForkParams) (*domain.Repo, error) {
	if !s.Can(ctx, actor, parent, Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	owner := strings.ToLower(strings.TrimSpace(p.Owner))
	if owner == "" {
		owner = actor.Username
	}
	kind, ownerID := domain.OwnerUser, actor.ID
	if owner != actor.Username {
		org, err := s.Store.Q().OrgBySlug(ctx, owner)
		if err != nil || !s.Access.CanCreate(ctx, actor, org) {
			return nil, domain.Err(domain.ErrDenied, "repo.owner_denied", "you cannot create Repositories in that account")
		}
		kind, ownerID = domain.OwnerOrg, org.ID
	}
	name := p.Name
	if name == "" {
		name = parent.Name
	}
	if err := domain.ValidateRepoName(name); err != nil {
		return nil, err
	}
	if ex, err := s.Store.Q().ForkOf(ctx, ownerID, parent.ID); err == nil {
		return nil, domain.Err(domain.ErrConflict, "repo.fork_exists", "you already have a fork: "+ex.Owner+"/"+ex.Name)
	}
	now := s.Now()
	f := &domain.Repo{ID: domain.NewID(), OwnerKind: kind, OwnerID: ownerID, Name: name,
		Description: parent.Description, Visibility: parent.Visibility, DefaultBranch: parent.DefaultBranch, ForkedFromID: parent.ID}
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.CreateRepo(ctx, f, now); err != nil {
			return err
		}
		if err := q.DeleteRepoRedirect(ctx, owner, name); err != nil {
			return err
		}
		for _, l := range domain.DefaultLabels {
			l.ID = domain.NewID()
			if err := q.CreateLabel(ctx, f.ID, &l); err != nil {
				return err
			}
		}
		if err := q.InsertEvent(ctx, "repo.created", ownerID, f.ID, actor.ID, map[string]any{"forked_from": parent.Owner + "/" + parent.Name}, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "repo.fork", Subject: parent.Owner + "/" + parent.Name + " -> " + owner + "/" + name, OrgID: orgIDOf(f)}, now)
	})
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*domain.Repo, error) {
		_ = s.Engine.Remove(f.OwnerID, f.ID)
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteRepoHard(ctx, f.ID) })
		return nil, err
	}
	if parent.Empty {
		if err := s.Engine.Init(f.OwnerID, f.ID, f.DefaultBranch); err != nil {
			return fail(err)
		}
	} else {
		if err := s.Engine.Fork(parent.OwnerID, parent.ID, f.OwnerID, f.ID, f.DefaultBranch, p.DefaultBranchOnly); err != nil {
			return fail(err)
		}
		branches, _, err := s.Engine.Reader(f.OwnerID, f.ID).Refs()
		if err != nil {
			return fail(err)
		}
		var tips []string
		for _, b := range branches {
			tips = append(tips, b.SHA)
		}
		if err := s.index(ctx, f, tips); err != nil {
			return fail(err)
		}
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.MarkPushed(ctx, f.ID, s.Engine.DiskSize(f.OwnerID, f.ID), now) }); err != nil {
			return fail(err)
		}
	}
	out, err := s.Store.Q().RepoByID(ctx, f.ID)
	if err == nil && !parent.Empty {
		s.PipelineReindex(ctx, out)
	}
	return out, err
}

// Forks lists the live forks of a Repository the actor can see.
func (s *Service) Forks(ctx context.Context, actor *store.UserRow, parent *domain.Repo) ([]*domain.Repo, error) {
	all, err := s.Store.Q().ListForks(ctx, parent.ID)
	if err != nil {
		return nil, err
	}
	var out []*domain.Repo
	for _, f := range all {
		if s.Access.Effective(ctx, access.Subject{User: actor}, f, access.Read).Allow {
			out = append(out, f)
		}
	}
	return out, nil
}
