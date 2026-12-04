package mirror

import (
	"context"
	"net/url"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const (
	// TickEvery is how often the scheduler looks for due Mirrors.
	TickEvery = 30 * time.Second
	// PushDebounce is how long after a push to the Repository its push Mirrors wait, so a burst
	// of pushes becomes one sync.
	PushDebounce = 30 * time.Second
	dueBatch     = 200
)

// sched is the scheduler state: at most Cfg.MaxConcurrent syncs at once and one per remote host.
type sched struct {
	mu    sync.Mutex
	hosts map[string]bool
	n     int
	wg    sync.WaitGroup
}

// hostOf is the serialisation key of a remote.
func hostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return raw
}

// Boot makes the Mirror table consistent after a restart: a sync that was running is abandoned
// (status back to idle) and a push Mirror that was waiting out its debounce becomes due.
func (s *Service) Boot(ctx context.Context) error {
	now := s.Now()
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.ResetSyncingMirrors(ctx); err != nil {
			return err
		}
		return q.DueDirtyAtBoot(ctx, now)
	})
}

// Tick starts the syncs that are due, within the concurrency and per-host limits, and returns
// how many it started. Syncs run in the background: Wait blocks until they finish.
func (s *Service) Tick(ctx context.Context) (int, error) {
	due, err := s.Store.Q().DueMirrors(ctx, s.Now(), dueBatch)
	if err != nil {
		return 0, err
	}
	limit := s.Cfg.MaxConcurrent
	if limit <= 0 {
		limit = 2
	}
	started := 0
	for _, m := range due {
		host := hostOf(m.RemoteURL)
		s.sched.mu.Lock()
		if s.sched.n >= limit || s.sched.hosts[host] {
			s.sched.mu.Unlock()
			continue
		}
		s.sched.n++
		s.sched.hosts[host] = true
		s.sched.wg.Add(1)
		s.sched.mu.Unlock()
		started++
		go func(id string) {
			defer func() {
				s.sched.mu.Lock()
				s.sched.n--
				delete(s.sched.hosts, host)
				s.sched.mu.Unlock()
				s.sched.wg.Done()
			}()
			if err := s.SyncOne(ctx, id); err != nil && s.Log != nil {
				s.Log.Error("mirror sync", "mirror", id, "err", err)
			}
		}(m.ID)
	}
	return started, nil
}

// Wait blocks until every sync started by Tick has finished.
func (s *Service) Wait() { s.sched.wg.Wait() }

// Run is the scheduler: Boot, the push-debounce consumer, then Tick every TickEvery until ctx ends.
func (s *Service) Run(ctx context.Context, b *bus.Bus) {
	if err := s.Boot(ctx); err != nil && s.Log != nil {
		s.Log.Error("mirror boot", "err", err)
	}
	if b != nil {
		s.watchPushes(ctx, b)
	}
	every := s.TickEvery
	if every <= 0 {
		every = TickEvery
	}
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		if _, err := s.Tick(ctx); err != nil && s.Log != nil {
			s.Log.Error("mirror tick", "err", err)
		}
		select {
		case <-ctx.Done():
			s.Wait()
			return
		case <-tk.C:
		}
	}
}

// watchPushes marks a Repository's push Mirrors dirty when a branch or tag changes.
func (s *Service) watchPushes(ctx context.Context, b *bus.Bus) {
	sub := b.Subscribe()
	go func() {
		defer func() { sub.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-sub.C:
				if !ok {
					if sub.Dropped() {
						sub = b.Subscribe()
						continue
					}
					return
				}
				s.OnEvent(ctx, e)
			}
		}
	}()
}

// OnEvent handles one Event: a push or tag change schedules the Repository's push Mirrors after
// the debounce.
func (s *Service) OnEvent(ctx context.Context, e store.Event) {
	switch e.Type {
	case "push", "tag.created", "tag.deleted":
	default:
		return
	}
	if e.RepoID == "" {
		return
	}
	d := s.Debounce
	if d <= 0 {
		d = PushDebounce
	}
	at := s.Now().Add(d)
	if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.MarkPushMirrorsDirty(ctx, e.RepoID, at) }); err != nil && s.Log != nil {
		s.Log.Error("mirror debounce", "repo", e.RepoID, "err", err)
	}
}
