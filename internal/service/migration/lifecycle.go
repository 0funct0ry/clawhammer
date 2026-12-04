package migration

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// visible loads a migration the actor may see: its requester or a site admin; others get not found.
func (s *Service) visible(ctx context.Context, actor *store.UserRow, id string) (*store.MigrationRow, error) {
	m, err := s.Store.Q().MigrationByID(ctx, id)
	if err != nil || actor == nil || (m.RequestedBy != actor.ID && !actor.IsSiteAdmin) {
		return nil, domain.Err(domain.ErrNotFound, "migration.not_found", "migration not found")
	}
	return m, nil
}

// Get returns one migration.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, id string) (*store.MigrationRow, error) {
	return s.visible(ctx, actor, id)
}

// ForRepo returns the newest migration of a Repository when the actor may see it.
func (s *Service) ForRepo(ctx context.Context, actor *store.UserRow, repoID string) (*store.MigrationRow, error) {
	m, err := s.Store.Q().MigrationOfRepo(ctx, repoID)
	if err != nil || actor == nil || (m.RequestedBy != actor.ID && !actor.IsSiteAdmin) {
		return nil, domain.Err(domain.ErrNotFound, "migration.not_found", "migration not found")
	}
	return m, nil
}

// List returns the actor's recent migrations (all of them for a site admin when all is set).
func (s *Service) List(ctx context.Context, actor *store.UserRow, all bool) ([]*store.MigrationRow, error) {
	if actor == nil {
		return nil, domain.Err(domain.ErrDenied, "auth.required", "sign in first")
	}
	who := actor.ID
	if all && actor.IsSiteAdmin {
		who = ""
	}
	return s.Store.Q().ListMigrations(ctx, who, 100)
}

// Cancel stops a queued or running migration. With deleteRepo the half-imported Repository is
// removed; otherwise it is kept and becomes a normal Repository. The credential is deleted.
func (s *Service) Cancel(ctx context.Context, actor *store.UserRow, id string, deleteRepo bool) error {
	m, err := s.visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if m.Status != store.MigQueued && m.Status != store.MigRunning {
		return domain.Err(domain.ErrConflict, "migration.not_active", "the migration is not queued or running")
	}
	now := s.Now()
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.FinishMigration(ctx, m.ID, store.MigCancelled, "", now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "migration.cancel", Subject: m.ID}, now)
	}); err != nil {
		return err
	}
	s.mu.Lock()
	cancel := s.cancels[m.ID]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	r, rerr := s.Store.Q().RepoByID(ctx, m.RepoID)
	if rerr != nil {
		return nil
	}
	s.dropCredential(ctx, m, r)
	if deleteRepo {
		return s.removeRepo(ctx, r)
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetRepoMigrationState(ctx, r.ID, "none") })
}

func (s *Service) removeRepo(ctx context.Context, r *domain.Repo) error {
	_ = s.Engine.Remove(r.OwnerID, r.ID)
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteRepoHard(ctx, r.ID) })
}

// Retry re-queues a failed migration; it resumes where the recorded items stop.
func (s *Service) Retry(ctx context.Context, actor *store.UserRow, id string) (*store.MigrationRow, error) {
	m, err := s.visible(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if m.Status != store.MigFailed {
		return nil, domain.Err(domain.ErrConflict, "migration.not_failed", "only a failed migration can be retried")
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.RequeueMigration(ctx, id); err != nil {
			return err
		}
		if err := q.SetRepoMigrationState(ctx, m.RepoID, "migrating"); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "migration.retry", Subject: m.ID}, s.Now())
	}); err != nil {
		return nil, err
	}
	s.kick()
	return s.Store.Q().MigrationByID(ctx, id)
}

// DeleteRecord removes a finished migration's record (the Repository is deleted separately).
func (s *Service) DeleteRecord(ctx context.Context, actor *store.UserRow, id string) error {
	m, err := s.visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if m.Status == store.MigQueued || m.Status == store.MigRunning {
		return domain.Err(domain.ErrConflict, "migration.active", "cancel the migration first")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		return q.DeleteMigration(ctx, id)
	})
}

// CancelForRepo is called when a Repository is deleted: it stops a running migration and drops
// its credential.
func (s *Service) CancelForRepo(ctx context.Context, repoID string) {
	m, err := s.Store.Q().MigrationOfRepo(ctx, repoID)
	if err != nil {
		return
	}
	s.mu.Lock()
	cancel := s.cancels[m.ID]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if m.Status == store.MigQueued || m.Status == store.MigRunning {
		_ = s.Store.Tx(ctx, func(q *store.Q) error {
			return q.FinishMigration(ctx, m.ID, store.MigCancelled, "repository deleted", s.Now())
		})
	}
}

// SweepCredentials deletes the credential of finished migrations: at once for completed and
// cancelled ones, after seven days for failed ones (they are kept so Retry works).
func (s *Service) SweepCredentials(ctx context.Context) int {
	ms, err := s.Store.Q().ListMigrations(ctx, "", 1000)
	if err != nil {
		return 0
	}
	n := 0
	for _, m := range ms {
		if m.CredentialSecretID == "" || m.Status == store.MigQueued || m.Status == store.MigRunning {
			continue
		}
		if m.Status == store.MigFailed && (m.FinishedAt == nil || s.Now().Sub(*m.FinishedAt) < credentialKeep) {
			continue
		}
		if r, err := s.Store.Q().RepoByID(ctx, m.RepoID); err == nil {
			s.dropCredential(ctx, m, r)
		} else {
			_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.SetMigrationCredential(ctx, m.ID, "") })
		}
		n++
	}
	return n
}
