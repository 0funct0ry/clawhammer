package repo

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// DefaultRetention is how long a soft-deleted Repository can be restored.
const DefaultRetention = 7 * 24 * time.Hour

func (s *Service) needAdmin(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	return nil
}

// SetArchived archives or unarchives the Repository (admin only). An archived Repository is read-only everywhere.
func (s *Service) SetArchived(ctx context.Context, actor *store.UserRow, r *domain.Repo, archived bool) (*domain.Repo, error) {
	if err := s.needAdmin(ctx, actor, r); err != nil {
		return nil, err
	}
	if r.IsArchived == archived {
		return r, nil
	}
	typ, act := "repo.archived", "repo.archive"
	if !archived {
		typ, act = "repo.unarchived", "repo.unarchive"
	}
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		now := s.Now()
		if err := q.SetArchived(ctx, r.ID, archived, now); err != nil {
			return err
		}
		if err := q.InsertEvent(ctx, typ, r.OwnerID, r.ID, actor.ID, map[string]any{"repo": r.Owner + "/" + r.Name}, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: act, Subject: r.Owner + "/" + r.Name, OrgID: orgIDOf(r)}, now)
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().RepoByID(ctx, r.ID)
}

// SetTemplate turns the Repository's template flag on or off (admin only).
func (s *Service) SetTemplate(ctx context.Context, actor *store.UserRow, r *domain.Repo, on bool) (*domain.Repo, error) {
	if err := s.needAdmin(ctx, actor, r); err != nil {
		return nil, err
	}
	err := s.Store.Tx(ctx, func(q *store.Q) error { return q.SetTemplate(ctx, r.ID, on, s.Now()) })
	if err != nil {
		return nil, err
	}
	return s.Store.Q().RepoByID(ctx, r.ID)
}

// Restore brings a soft-deleted Repository back. Only site administrators may restore (SPEC §7.1).
func (s *Service) Restore(ctx context.Context, actor *store.UserRow, id string) (*domain.Repo, error) {
	if actor == nil || !actor.IsSiteAdmin {
		return nil, domain.Err(domain.ErrDenied, "repo.restore_admin_only", "only site administrators can restore a deleted Repository")
	}
	r, err := s.Store.Q().DeletedRepoByID(ctx, id)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.RestoreRepo(ctx, id, s.Now()); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "repo.restore", Subject: r.Owner + "/" + r.Name, OrgID: orgIDOf(r)}, s.Now())
	})
	if err != nil {
		return nil, err
	}
	out, err := s.Store.Q().RepoByID(ctx, id)
	if err == nil {
		s.PipelineReindex(ctx, out)
	}
	return out, err
}

// ListDeleted lists soft-deleted Repositories (site administrators).
func (s *Service) ListDeleted(ctx context.Context, actor *store.UserRow) ([]*domain.Repo, error) {
	if actor == nil || !actor.IsSiteAdmin {
		return nil, domain.Err(domain.ErrDenied, "repo.restore_admin_only", "only site administrators can list deleted Repositories")
	}
	return s.Store.Q().ListDeletedRepos(ctx)
}

// Purge permanently removes Repositories soft-deleted for longer than the retention period,
// detaching their forks, and returns how many it removed.
func (s *Service) Purge(ctx context.Context, retention time.Duration) (int, error) {
	if retention <= 0 {
		retention = DefaultRetention
	}
	rs, err := s.Store.Q().ExpiredDeletedRepos(ctx, s.Now().Add(-retention))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, r := range rs {
		err := s.Store.Tx(ctx, func(q *store.Q) error {
			if err := q.DetachForks(ctx, r.ID); err != nil {
				return err
			}
			if err := q.DeleteRepo(ctx, r.ID); err != nil {
				return err
			}
			return q.WriteAudit(ctx, store.AuditEntry{Action: "repo.purge", Subject: r.Owner + "/" + r.Name, OrgID: orgIDOf(r)}, s.Now())
		})
		if err != nil {
			return n, err
		}
		if err := s.Engine.Remove(r.OwnerID, r.ID); err != nil && s.Log != nil {
			s.Log.Warn("repo purge: remove git data", "repo", r.ID, "err", err)
		}
		n++
	}
	return n, nil
}

// templateMaxBytes caps the total size of a template's files copied into a new Repository.
const templateMaxBytes = 64 << 20

// templateContent loads a template Repository ("owner/name") the actor can read: its default
// branch's files and its own labels. Run history, Secrets, Issues and other branches never come along.
func (s *Service) templateContent(ctx context.Context, actor *store.UserRow, slug string) (*domain.Repo, map[string]string, []domain.Label, error) {
	owner, name, ok := strings.Cut(slug, "/")
	if !ok {
		return nil, nil, nil, domain.Err(domain.ErrInvalid, "repo.template", "the template must be owner/name")
	}
	t, err := s.Get(ctx, actor, owner, name)
	if err != nil {
		return nil, nil, nil, domain.Err(domain.ErrNotFound, "repo.template", "template Repository not found")
	}
	if !t.IsTemplate {
		return nil, nil, nil, domain.Err(domain.ErrInvalid, "repo.not_template", "that Repository is not a template")
	}
	if t.Empty {
		return nil, nil, nil, domain.Err(domain.ErrInvalid, "repo.template_empty", "the template has no commits")
	}
	rd := s.Engine.Reader(t.OwnerID, t.ID)
	sha, _, err := rd.ResolveRev("refs/heads/" + t.DefaultBranch)
	if err != nil {
		return nil, nil, nil, err
	}
	paths, err := rd.Files(sha, 50000)
	if err != nil {
		return nil, nil, nil, err
	}
	files := map[string]string{}
	var total int64
	for _, p := range paths {
		b, err := rd.Blob(sha, p, templateMaxBytes)
		if err != nil || b.Truncated {
			return nil, nil, nil, domain.Err(domain.ErrInvalid, "repo.template_too_large", "the template is too large to copy")
		}
		if total += b.Size; total > templateMaxBytes {
			return nil, nil, nil, domain.Err(domain.ErrInvalid, "repo.template_too_large", "the template is too large to copy")
		}
		files[p] = string(b.Content)
	}
	all, err := s.Store.Q().ListLabels(ctx, t.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	var labels []domain.Label
	for _, l := range all {
		if !l.Inherited {
			labels = append(labels, domain.Label{Name: l.Name, Color: l.Color, Description: l.Description})
		}
	}
	return t, files, labels, nil
}
