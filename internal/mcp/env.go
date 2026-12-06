package mcp

import (
	"context"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"log/slog"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	"github.com/0funct0ry/clawhammer/internal/service/plan"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/pull"
	"github.com/0funct0ry/clawhammer/internal/service/release"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/review"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/service/trajectory"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Authenticator resolves a PAT secret (token.Service satisfies it).
type Authenticator interface {
	Authenticate(ctx context.Context, secret string) (*domain.Token, *store.UserRow, error)
}

// Guard is called before every write tool so Autonomy Policy, Leases and
// quotas (M21) can attach without touching tools. The default is a no-op.
type Guard interface {
	Before(ctx context.Context, p Principal, tool, repo string, args []byte) error
}

type noGuard struct{}

func (noGuard) Before(context.Context, Principal, string, string, []byte) error { return nil }

// Env is everything tools and the transport need from the rest of the server.
type Env struct {
	Cfg       config.MCP
	Tokens    Authenticator
	Guard     Guard
	Registry  *Registry
	Log       *slog.Logger
	ServerURL string
	Version   string
	Agents    bool
	// Policy serves policy_explain and enforces Autonomy Policies on API quotas; nil unless agents.enabled.
	Policy *policy.Service
	// Leases serves lease_* tools; nil unless agents.enabled.
	Leases *lease.Service
	// Plans and Trajectories serve plan_* and trajectory_upload; nil unless agents.enabled.
	Plans        *plan.Service
	Trajectories *trajectory.Service
	Repos        *repo.Service
	Browse       *browse.Service
	Issues       *issue.Service
	Pulls        *pull.Service
	Reviews      *review.Service
	Store        *store.Store
	Runs         *runsvc.Service
	Starter      *runsvc.Starter
	Pipelines    *pipelinesvc.Service
	Logs         *logs.Hub
	Releases     *release.Service
	Bus          *bus.Bus
	Now          func() time.Time

	limiter *limiter
}

// NewEnv fills defaults.
func NewEnv(e *Env) *Env {
	if e.Guard == nil {
		e.Guard = noGuard{}
	}
	if e.Now == nil {
		e.Now = time.Now
	}
	if e.Log == nil {
		e.Log = slog.Default()
	}
	e.limiter = &limiter{perMinute: e.Cfg.RateLimitPerMinute, now: e.Now, win: map[string]*window{}}
	return e
}

// limiter is a fixed-window per-token call counter.
type limiter struct {
	mu        sync.Mutex
	perMinute int
	now       func() time.Time
	win       map[string]*window
}

type window struct {
	start time.Time
	n     int
}

// allow reports whether key may call now, else the seconds to wait.
func (l *limiter) allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now()
	w := l.win[key]
	if w == nil || t.Sub(w.start) >= time.Minute {
		w = &window{start: t}
		l.win[key] = w
		if len(l.win) > 4096 { // bounded memory: drop stale windows
			for k, o := range l.win {
				if t.Sub(o.start) >= time.Minute {
					delete(l.win, k)
				}
			}
		}
	}
	w.n++
	if w.n > l.perMinute {
		return false, max(1, int((time.Minute - t.Sub(w.start)).Seconds()))
	}
	return true, 0
}
