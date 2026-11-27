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
)

// Kinds lists the operations an administrator can start.
var Kinds = []string{RepoGC, SSHResync, AuthSweep, StorageSweep}

// Service starts and records maintenance tasks.
type Service struct {
	Store  *store.Store
	Engine *gitengine.Engine
	Now    func() time.Time
	Log    *slog.Logger
	wg     sync.WaitGroup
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
		return nil, domain.Err(domain.ErrInvalid, "task.kind", "unknown task kind; use repo.gc, ssh.resync, auth.sweep or storage.sweep")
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
	ctx := context.Background()
	set := func(status, result, errText string) {
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.UpdateTask(ctx, id, status, result, errText, s.Now()) }); err != nil && s.Log != nil {
			s.Log.Warn("maintenance: record task", "task", id, "err", err)
		}
	}
	set("running", "", "")
	msg, err := s.exec(ctx, kind)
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
		for _, r := range repos {
			s.Engine.SweepStale(r.OwnerID, r.ID)
		}
		return fmt.Sprintf("cleaned %d repositories", len(repos)), nil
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
