// Package eventstream turns outbox Events into the replayable, permission-filtered stream
// behind GET /api/v1/events (SPEC §17.2, M16 D4/D5).
package eventstream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/event"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ReplayCap bounds how many Events one connection start replays.
const ReplayCap = 1000

// HeartbeatEvery is the `: hb` interval of /events (the log stream keeps 15 s).
const HeartbeatEvery = 20 * time.Second

// ErrReplayExpired means Last-Event-ID or since= is older than the retained outbox (HTTP 410).
var ErrReplayExpired = errors.New("replay_expired")

// Service builds and filters the stream.
type Service struct {
	Store     *store.Store
	Access    *access.Service
	Bus       *bus.Bus
	ServerURL string
	Now       func() time.Time
	// AccessTTL is how long a per-connection access decision is cached (default 30 s).
	AccessTTL time.Duration
}

// Principal is who is listening. User nil means anonymous (never allowed by the HTTP layer).
type Principal struct {
	User  *store.UserRow
	Token *domain.Token
}

// Filter narrows a stream.
type Filter struct {
	Repos []string // owner/name
	Owner string
	Types []string // exact or "prefix*"
	Since time.Time
}

// Match reports whether typ passes the type filter.
func (f Filter) matchType(typ string) bool {
	if len(f.Types) == 0 {
		return true
	}
	for _, p := range f.Types {
		if p == "*" || p == typ {
			return true
		}
		if strings.HasSuffix(p, "*") && strings.HasPrefix(typ, strings.TrimSuffix(p, "*")) {
			return true
		}
		if ok, _ := path.Match(p, typ); ok {
			return true
		}
	}
	return false
}

type decision struct {
	allow bool
	at    time.Time
	repo  *domain.Repo
}

// Session is the per-connection state: caches and the last delivered seq.
type Session struct {
	s     *Service
	p     Principal
	f     Filter
	mu    sync.Mutex
	repos map[string]decision
	names map[string]string
	repoW map[string]bool // owner/name filter set
}

// NewSession prepares a connection.
func (s *Service) NewSession(p Principal, f Filter) *Session {
	ss := &Session{s: s, p: p, f: f, repos: map[string]decision{}, names: map[string]string{}, repoW: map[string]bool{}}
	for _, r := range f.Repos {
		ss.repoW[strings.ToLower(r)] = true
	}
	return ss
}

func (ss *Session) now() time.Time {
	if ss.s.Now != nil {
		return ss.s.Now()
	}
	return time.Now()
}

// Invalidate drops cached access decisions (membership or visibility changed).
func (ss *Session) Invalidate() {
	ss.mu.Lock()
	ss.repos = map[string]decision{}
	ss.mu.Unlock()
}

func (ss *Session) repoAccess(ctx context.Context, repoID string) (*domain.Repo, bool) {
	ttl := ss.s.AccessTTL
	if ttl == 0 {
		ttl = 30 * time.Second
	}
	ss.mu.Lock()
	d, ok := ss.repos[repoID]
	ss.mu.Unlock()
	if ok && ss.now().Sub(d.at) < ttl {
		return d.repo, d.allow
	}
	r, err := ss.s.Store.Q().RepoByID(ctx, repoID)
	allow := err == nil && ss.p.User != nil && ss.s.Access.Can(ctx, ss.p.User, r, access.Read)
	if allow && ss.p.Token != nil {
		allow = ss.p.Token.HasScope(domain.ScopeEvents) && ss.p.Token.AllowsRepo(repoID)
	}
	ss.mu.Lock()
	ss.repos[repoID] = decision{allow: allow, at: ss.now(), repo: r}
	ss.mu.Unlock()
	return r, allow
}

// Visible applies the D4 rules and the connection's filters; it returns the Repository when there is one.
func (ss *Session) Visible(ctx context.Context, e store.Event) (*domain.Repo, bool) {
	if ss.p.User == nil || !ss.f.matchType(e.Type) || event.AgentOnly(e.Type) {
		return nil, false
	}
	if e.RepoID == "" { // personal events: the owner only
		return nil, e.OwnerID != "" && e.OwnerID == ss.p.User.ID && ss.f.Owner == "" && len(ss.f.Repos) == 0
	}
	r, ok := ss.repoAccess(ctx, e.RepoID)
	if !ok {
		return nil, false
	}
	if ss.f.Owner != "" && !strings.EqualFold(r.Owner, ss.f.Owner) {
		return nil, false
	}
	if len(ss.repoW) > 0 && !ss.repoW[strings.ToLower(r.Owner+"/"+r.Name)] {
		return nil, false
	}
	return r, true
}

func (ss *Session) person(ctx context.Context, id string) event.Actor {
	if id == "" {
		return event.System
	}
	ss.mu.Lock()
	slug, ok := ss.names[id]
	ss.mu.Unlock()
	kind := "user"
	if !ok {
		p, err := ss.s.Store.Q().PrincipalByID(ctx, id)
		if err != nil {
			return event.System
		}
		slug, kind = p.Slug, p.Kind
		ss.mu.Lock()
		ss.names[id] = slug + "\x00" + kind
		ss.mu.Unlock()
		return event.Actor{Slug: slug, Kind: kind}
	}
	if i := strings.IndexByte(slug, 0); i >= 0 {
		slug, kind = slug[:i], slug[i+1:]
	}
	return event.Actor{Slug: slug, Kind: kind}
}

// Envelope builds the public envelope for e.
func (ss *Session) Envelope(ctx context.Context, e store.Event, r *domain.Repo) event.Envelope {
	return BuildEnvelope(ctx, ss.s, e, r, ss.person(ctx, e.ActorID))
}

// BuildEnvelope is shared with webhook delivery.
func BuildEnvelope(ctx context.Context, s *Service, e store.Event, r *domain.Repo, actor event.Actor) event.Envelope {
	env := event.Envelope{ID: e.ID, Type: e.Type, Version: event.Version, At: e.CreatedAt.UTC(), Actor: actor,
		Data: event.Truncate(json.RawMessage(e.Payload))}
	if r != nil {
		env.Owner, env.Repo = r.Owner, r.Owner+"/"+r.Name
		env.URL = strings.TrimRight(s.ServerURL, "/") + "/" + env.Repo
		var d struct {
			Number int `json:"number"`
		}
		_ = json.Unmarshal([]byte(e.Payload), &d)
		switch {
		case d.Number > 0 && strings.HasPrefix(e.Type, "run."), d.Number > 0 && strings.HasPrefix(e.Type, "job."):
			env.URL += fmt.Sprintf("/runs/%d", d.Number)
		case d.Number > 0 && (strings.HasPrefix(e.Type, "pull.") || strings.HasPrefix(e.Type, "review")):
			env.URL += fmt.Sprintf("/pulls/%d", d.Number)
		case d.Number > 0:
			env.URL += fmt.Sprintf("/issues/%d", d.Number)
		}
	} else if e.OwnerID != "" {
		if p, err := s.Store.Q().PrincipalByID(ctx, e.OwnerID); err == nil {
			env.Owner = p.Slug
		}
	}
	return env
}

// Frame is one SSE frame the transport writes.
type Frame struct {
	ID, Name string
	Data     any
}

// Reset is the payload of `event: reset`.
type Reset struct {
	Reason string `json:"reason"`
}

// startSeq resolves where replay begins: (cursor, replay?).
func (s *Service) startSeq(ctx context.Context, lastID string, since time.Time) (int64, bool, error) {
	q := s.Store.Q()
	switch {
	case lastID != "":
		seq, ok, err := q.EventSeqByID(ctx, lastID)
		if err != nil {
			return 0, false, err
		}
		if !ok {
			return 0, false, ErrReplayExpired
		}
		return seq, true, nil
	case !since.IsZero():
		if oldest, _ := q.OldestEventSeq(ctx); oldest > 0 {
			first, err := q.FirstEventSeqSince(ctx, since)
			if err != nil {
				return 0, false, err
			}
			if first == 0 {
				return s.Bus.Last(), false, nil
			}
			return first - 1, true, nil
		}
		return 0, false, nil
	}
	return 0, false, nil
}

// Check validates the resume point before the HTTP layer commits to a 200.
func (s *Service) Check(ctx context.Context, lastID string, since time.Time) error {
	_, _, err := s.startSeq(ctx, lastID, since)
	return err
}

// Run streams until ctx ends, the subscriber is dropped (after a `reset`), or send fails.
// Replay and live Events are merged by seq: nothing is lost and nothing is sent twice.
func (ss *Session) Run(ctx context.Context, lastID string, send func(Frame) error, heartbeat func() error) error {
	s := ss.s
	sub := s.Bus.Subscribe()
	defer sub.Close()
	cursor, replay, err := s.startSeq(ctx, lastID, ss.f.Since)
	if err != nil {
		return err
	}
	if !replay {
		cursor = s.Bus.Last()
	}
	emit := func(e store.Event) error {
		r, ok := ss.Visible(ctx, e)
		if !ok {
			return nil
		}
		env := ss.Envelope(ctx, e, r)
		return send(Frame{ID: e.ID, Name: e.Type, Data: env})
	}
	if replay {
		sent := 0
		for sent < ReplayCap {
			evs, err := s.Store.Q().EventsSinceSeq(ctx, cursor, 200)
			if err != nil {
				return err
			}
			if len(evs) == 0 {
				break
			}
			for _, e := range evs {
				if sent >= ReplayCap {
					break
				}
				cursor = e.Seq
				sent++
				if err := emit(e); err != nil {
					return err
				}
			}
		}
		if more, _ := s.Store.Q().EventsSinceSeq(ctx, cursor, 1); len(more) > 0 && s.Bus.Last() > cursor && sent >= ReplayCap {
			// replay window exceeded: the client refetches, then continues live
			if err := send(Frame{Name: "reset", Data: Reset{Reason: "replay_truncated"}}); err != nil {
				return err
			}
			cursor = s.Bus.Last()
		}
	}
	hb := time.NewTicker(HeartbeatEvery)
	defer hb.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-hb.C:
			if err := heartbeat(); err != nil {
				return err
			}
		case e, ok := <-sub.C:
			if !ok {
				if sub.Dropped() {
					_ = send(Frame{Name: "reset", Data: Reset{Reason: "slow_consumer"}})
				}
				return nil
			}
			if e.Seq <= cursor {
				continue
			}
			// anything between cursor and e.Seq (committed while we replayed) is read from the store
			if e.Seq > cursor+1 {
				gap, err := s.Store.Q().EventsSinceSeq(ctx, cursor, int(e.Seq-cursor))
				if err != nil {
					return err
				}
				for _, g := range gap {
					if g.Seq >= e.Seq {
						break
					}
					cursor = g.Seq
					if err := emit(g); err != nil {
						return err
					}
				}
			}
			cursor = e.Seq
			if err := emit(e); err != nil {
				return err
			}
		}
	}
}
