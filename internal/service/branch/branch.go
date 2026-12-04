// Package branch creates, renames, deletes and restores branches on behalf of a user, honouring
// protection rules (SPEC §10). Deleted branches stay restorable for 30 days.
package branch

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// RestoreWindow is how long a deleted branch can be restored.
const RestoreWindow = 30 * 24 * time.Hour

const zero = "0000000000000000000000000000000000000000"

// Service manages branches.
type Service struct {
	Repos   *repo.Service
	Protect *protect.Service
	Store   *store.Store
	Engine  *gitengine.Engine
	Now     func() time.Time
}

// New returns a branch service.
func New(repos *repo.Service, p *protect.Service) *Service {
	return &Service{Repos: repos, Protect: p, Store: repos.Store, Engine: repos.Engine, Now: time.Now}
}

func (s *Service) writer(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if r.IsArchived {
		return domain.Err(domain.ErrDenied, "repo.archived", "this Repository is archived")
	}
	if err := r.ReadOnlyErr(); err != nil {
		return err
	}
	if !s.Repos.Can(ctx, actor, r, repo.Write) {
		return domain.Err(domain.ErrDenied, "repo.write_required", "you need write access to this Repository")
	}
	return nil
}

func (s *Service) tip(r *domain.Repo, name string) (string, bool) {
	sha, kind, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev("refs/heads/" + name)
	if err != nil || sha == "" || (kind != "" && kind != "commit" && kind != "branch") {
		return "", false
	}
	return sha, true
}

func (s *Service) checkProtect(ctx context.Context, r *domain.Repo, actor *store.UserRow, name, op string) error {
	if s.Protect == nil {
		return nil
	}
	return s.Protect.CheckBranchOp(ctx, r, actor.ID, name, op)
}

// Create makes branch name from the commit-ish from (default branch when empty).
func (s *Service) Create(ctx context.Context, actor *store.UserRow, r *domain.Repo, name, from string) (string, error) {
	if err := s.writer(ctx, actor, r); err != nil {
		return "", err
	}
	if !repo.ValidBranch(name) {
		return "", domain.Err(domain.ErrInvalid, "branch.invalid_name", "invalid branch name")
	}
	if from == "" {
		from = r.DefaultBranch
	}
	if _, ok := s.tip(r, name); ok {
		return "", domain.Err(domain.ErrConflict, "branch.exists", "a branch with that name already exists")
	}
	sha, _, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev(from)
	if err != nil || sha == "" {
		return "", domain.Err(domain.ErrNotFound, "repo.ref_not_found", "the source ref does not exist")
	}
	if err := s.checkProtect(ctx, r, actor, name, "create"); err != nil {
		return "", err
	}
	if err := s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+name, "", sha); err != nil {
		return "", err
	}
	s.moved(ctx, r, actor, gitengine.Command{Ref: "refs/heads/" + name, Old: zero, New: sha})
	_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.UntrashBranch(ctx, r.ID, name) })
	return sha, nil
}

// Delete removes a branch and keeps its tip restorable. The default branch cannot be deleted.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo, name string) error {
	if err := s.writer(ctx, actor, r); err != nil {
		return err
	}
	if name == r.DefaultBranch {
		return domain.Err(domain.ErrConflict, "branch.default", "the default branch cannot be deleted")
	}
	sha, ok := s.tip(r, name)
	if !ok {
		return domain.Err(domain.ErrNotFound, "repo.ref_not_found", "branch not found")
	}
	if err := s.checkProtect(ctx, r, actor, name, "delete"); err != nil {
		return err
	}
	if err := s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+name, sha, ""); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.TrashBranch(ctx, r.ID, name, sha, actor.Username, s.Now()) })
}

// Restore recreates a branch deleted less than RestoreWindow ago.
func (s *Service) Restore(ctx context.Context, actor *store.UserRow, r *domain.Repo, name string) error {
	if err := s.writer(ctx, actor, r); err != nil {
		return err
	}
	q := s.Store.Q()
	list, err := q.TrashedBranches(ctx, r.ID, s.Now().Add(-RestoreWindow))
	if err != nil {
		return err
	}
	var sha string
	for _, b := range list {
		if b.Name == name {
			sha = b.SHA
		}
	}
	if sha == "" {
		return domain.Err(domain.ErrNotFound, "branch.not_restorable", "no restorable branch with that name")
	}
	if _, exists := s.tip(r, name); exists {
		return domain.Err(domain.ErrConflict, "branch.exists", "a branch with that name already exists")
	}
	if err := s.checkProtect(ctx, r, actor, name, "create"); err != nil {
		return err
	}
	if err := s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+name, "", sha); err != nil {
		return err
	}
	s.moved(ctx, r, actor, gitengine.Command{Ref: "refs/heads/" + name, Old: zero, New: sha})
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.UntrashBranch(ctx, r.ID, name) })
}

// Trashed lists restorable branches.
func (s *Service) Trashed(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]store.TrashedBranch, error) {
	if !s.Repos.Can(ctx, actor, r, repo.Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.PurgeBranchTrash(ctx, s.Now().Add(-RestoreWindow)) })
	out, err := s.Store.Q().TrashedBranches(ctx, r.ID, s.Now().Add(-RestoreWindow))
	if out == nil {
		out = []store.TrashedBranch{}
	}
	return out, err
}

// Rename moves a branch to a new name, in one ref update pair, and follows open Pull Requests.
// The default branch cannot be renamed here (change it in Repository settings).
func (s *Service) Rename(ctx context.Context, actor *store.UserRow, r *domain.Repo, old, name string) error {
	if err := s.writer(ctx, actor, r); err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if !repo.ValidBranch(name) {
		return domain.Err(domain.ErrInvalid, "branch.invalid_name", "invalid branch name")
	}
	if old == r.DefaultBranch {
		return domain.Err(domain.ErrConflict, "branch.default", "the default branch cannot be renamed; change the default branch first")
	}
	sha, ok := s.tip(r, old)
	if !ok {
		return domain.Err(domain.ErrNotFound, "repo.ref_not_found", "branch not found")
	}
	if _, exists := s.tip(r, name); exists {
		return domain.Err(domain.ErrConflict, "branch.exists", "a branch with that name already exists")
	}
	if err := s.checkProtect(ctx, r, actor, old, "delete"); err != nil {
		return err
	}
	if err := s.checkProtect(ctx, r, actor, name, "create"); err != nil {
		return err
	}
	if err := s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+name, "", sha); err != nil {
		return err
	}
	if err := s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+old, sha, ""); err != nil {
		_ = s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+name, sha, "") // roll back
		return err
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.RenamePullRefs(ctx, r.ID, old, name) }); err != nil {
		return err
	}
	s.Repos.PipelineRefsMoved(ctx, r, []gitengine.Command{{Ref: "refs/heads/" + name, Old: zero, New: sha}})
	return nil
}

func (s *Service) moved(ctx context.Context, r *domain.Repo, actor *store.UserRow, c gitengine.Command) {
	s.Repos.PushAccepted(ctx, r, actor.ID, []gitengine.Command{c})
}
