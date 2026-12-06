// Package maintenance runs the site administrator's background operations (repo.gc, ssh.resync, auth.sweep,
// storage.sweep) as tasks recorded in the tasks table, so the admin UI can show their status (M10.6).
package maintenance

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Task kinds.
const (
	RepoGC       = "repo.gc"
	SSHResync    = "ssh.resync"
	AuthSweep    = "auth.sweep"
	StorageSweep = "storage.sweep"
	// CommitBackfill fills commit_index for Repositories created before the table existed or imported by migration.
	CommitBackfill = "commit_index.backfill"
	// ArtifactsPurge deletes expired Artifacts and stale cache entries now instead of at the daily sweep.
	ArtifactsPurge = "artifacts.purge"
)

// Kinds lists the operations an administrator can start.
var Kinds = []string{RepoGC, SSHResync, AuthSweep, StorageSweep, CommitBackfill, ArtifactsPurge}

// Service starts and records maintenance tasks.
type Service struct {
	Store  *store.Store
	Engine *gitengine.Engine
	Now    func() time.Time
	Log    *slog.Logger
	// Maintain holds the repo.gc thresholds (git.prune_grace and pack/loose limits).
	Maintain gitengine.MaintainOptions
	// Indexer fills commit_index for the commits reachable from tips (repo.Service.IndexTips); nil disables the backfill.
	Indexer func(ctx context.Context, r *domain.Repo, tips []string) error
	// Purge removes expired Artifacts and stale caches and reports how many (set once the CI backend exists).
	Purge func(ctx context.Context) (int, error)

	mu      sync.Mutex
	cancels map[string]context.CancelFunc
	wg      sync.WaitGroup
}

// New returns a maintenance Service.
func New(st *store.Store, e *gitengine.Engine, log *slog.Logger) *Service {
	return &Service{Store: st, Engine: e, Now: time.Now, Log: log}
}

// Wait blocks until every started task has finished (used by tests and shutdown).
func (s *Service) Wait() { s.wg.Wait() }

// Start records a task and runs it in the background; the returned task is queued.
func (s *Service) Start(ctx context.Context, kind string) (*store.Task, error) {
	ok := false
	for _, k := range Kinds {
		ok = ok || k == kind
	}
	if !ok {
		return nil, domain.Err(domain.ErrInvalid, "task.kind", "unknown task kind; use repo.gc, ssh.resync, auth.sweep, storage.sweep, commit_index.backfill or artifacts.purge")
	}
	id := domain.NewID()
	if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.InsertTask(ctx, id, kind, s.Now()) }); err != nil {
		return nil, err
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.run(id, kind)
	}()
	return s.Store.Q().TaskByID(ctx, id)
}

// List returns recent tasks, newest first.
func (s *Service) List(ctx context.Context) ([]store.Task, error) {
	return s.Store.Q().ListTasks(ctx, 50)
}

func (s *Service) run(id, kind string) {
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if s.cancels == nil {
		s.cancels = map[string]context.CancelFunc{}
	}
	s.cancels[id] = cancel
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.cancels, id)
		s.mu.Unlock()
		cancel()
	}()
	set := func(status, result, errText string) {
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.UpdateTask(ctx, id, status, result, errText, s.Now()) }); err != nil && s.Log != nil {
			s.Log.Warn("maintenance: record task", "task", id, "err", err)
		}
	}
	set("running", "", "")
	msg, err := s.exec(ctx, kind)
	if ctx.Err() != nil {
		set("cancelled", "", "cancelled by an administrator")
		return
	}
	if err != nil {
		set("failed", "", err.Error())
		return
	}
	b, _ := json.Marshal(map[string]string{"message": msg})
	set("done", string(b), "")
}

func (s *Service) exec(ctx context.Context, kind string) (string, error) {
	q := s.Store.Q()
	switch kind {
	case RepoGC:
		repos, err := q.ListAllRepos(ctx)
		if err != nil {
			return "", err
		}
		var before, after int64
		var failed []string
		for _, r := range repos {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			o := s.Maintain
			o.Now = s.Now()
			res, err := s.Engine.Maintain(r.OwnerID, r.ID, o)
			if err != nil {
				failed = append(failed, r.ID+": "+err.Error())
			}
			before += res.BytesBefore
			after += res.BytesAfter
		}
		if len(failed) > 0 {
			return "", fmt.Errorf("%d of %d repositories failed: %s", len(failed), len(repos), failed[0])
		}
		return fmt.Sprintf("maintained %d repositories (%d -> %d bytes)", len(repos), before, after), nil
	case ArtifactsPurge:
		if s.Purge == nil {
			return "", fmt.Errorf("artifact purge is not available")
		}
		n, err := s.Purge(ctx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("purged %d expired artifacts and cache entries", n), nil
	case CommitBackfill:
		if s.Indexer == nil {
			return "", fmt.Errorf("commit index backfill is not available")
		}
		repos, err := q.ListAllRepos(ctx)
		if err != nil {
			return "", err
		}
		for _, r := range repos {
			tips, err := s.Engine.Tips(r.OwnerID, r.ID)
			if err != nil {
				return "", err
			}
			if err := s.Indexer(ctx, r, tips); err != nil {
				return "", fmt.Errorf("%s: %w", r.ID, err)
			}
		}
		return fmt.Sprintf("indexed %d repositories", len(repos)), nil
	case AuthSweep:
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteExpiredSessions(ctx, s.Now()) }); err != nil {
			return "", err
		}
		return "removed expired sessions", nil
	case SSHResync:
		total, missing, err := q.SSHKeyCount(ctx)
		if err != nil {
			return "", err
		}
		if missing > 0 {
			return "", fmt.Errorf("%d of %d SSH keys have no fingerprint", missing, total)
		}
		return fmt.Sprintf("checked %d SSH keys", total), nil
	case StorageSweep:
		keys, err := q.AllRepoKeys(ctx)
		if err != nil {
			return "", err
		}
		known := map[[2]string]bool{}
		for _, k := range keys {
			known[k] = true
		}
		removed := 0
		for _, d := range s.Engine.Dirs() {
			if !known[d] {
				if err := s.Engine.Remove(d[0], d[1]); err != nil {
					return "", err
				}
				removed++
			}
		}
		return fmt.Sprintf("removed %d orphaned repository directories", removed), nil
	}
	return "", fmt.Errorf("unknown kind %q", kind)
}

// RunEvery starts a repo.gc task every interval until ctx ends (git.gc_interval, SPEC §7.6).
func (s *Service) RunEvery(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.Start(ctx, RepoGC); err != nil && s.Log != nil {
				s.Log.Warn("maintenance: scheduled repo.gc", "err", err)
			}
		}
	}
}

// Cancel stops a running task (its context is cancelled; it is recorded as cancelled).
func (s *Service) Cancel(ctx context.Context, id string) (*store.Task, error) {
	t, err := s.Store.Q().TaskByID(ctx, id)
	if err != nil {
		return nil, domain.Err(domain.ErrNotFound, "task.not_found", "no such task")
	}
	if t.Status != "queued" && t.Status != "running" {
		return nil, domain.Err(domain.ErrConflict, "task.not_cancellable", "only a queued or running task can be cancelled")
	}
	s.mu.Lock()
	cancel := s.cancels[id]
	s.mu.Unlock()
	if cancel == nil { // not running in this process (left over from a crash): just record it
		_ = s.Store.Tx(ctx, func(q *store.Q) error {
			return q.UpdateTask(ctx, id, "cancelled", "", "cancelled by an administrator", s.Now())
		})
	} else {
		cancel()
	}
	return t, nil
}

// Retry starts a new task of the same kind as a failed or cancelled one.
func (s *Service) Retry(ctx context.Context, id string) (*store.Task, error) {
	t, err := s.Store.Q().TaskByID(ctx, id)
	if err != nil {
		return nil, domain.Err(domain.ErrNotFound, "task.not_found", "no such task")
	}
	if t.Status != "failed" && t.Status != "cancelled" {
		return nil, domain.Err(domain.ErrConflict, "task.not_retryable", "only a failed or cancelled task can be retried")
	}
	return s.Start(ctx, t.Kind)
}
