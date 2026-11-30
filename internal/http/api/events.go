package api

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/http/sse"
	"github.com/0funct0ry/clawhammer/internal/service/eventstream"
)

// streamLimits enforces events.max_per_principal and a per-IP connect rate (M16 D5/D13).
type streamLimits struct {
	mu        sync.Mutex
	perPrin   int
	cur       map[string]int
	connects  map[string][]time.Time
	perMinute int
	now       func() time.Time
}

// NewStreamLimits returns limits allowing perPrincipal concurrent /events streams per Principal.
func NewStreamLimits(perPrincipal int) *streamLimits {
	if perPrincipal <= 0 {
		perPrincipal = 10
	}
	return &streamLimits{perPrin: perPrincipal, cur: map[string]int{}, connects: map[string][]time.Time{}, perMinute: 60, now: time.Now}
}

func (l *streamLimits) rate(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := l.now().Add(-time.Minute)
	kept := l.connects[ip][:0]
	for _, t := range l.connects[ip] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.perMinute {
		l.connects[ip] = kept
		return false
	}
	l.connects[ip] = append(kept, l.now())
	return true
}

func (l *streamLimits) acquire(principal string) (func(), bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cur[principal] >= l.perPrin {
		return nil, false
	}
	l.cur[principal]++
	return func() {
		l.mu.Lock()
		l.cur[principal]--
		l.mu.Unlock()
	}, true
}

// streamEvents is GET /api/v1/events: the permission-filtered, replayable Event stream.
func (d *Deps) streamEvents(c *gin.Context) {
	ctx := c.Request.Context()
	u := actor(c)
	if u == nil {
		Problem(c, http.StatusUnauthorized, "auth.required", "Sign in required", "the event stream needs a session or a token with the events:read scope")
		return
	}
	tok := viaToken(c)
	if !scopeOK(c, domain.ScopeEvents, "") {
		return
	}
	if !d.Streams.rate(c.ClientIP()) {
		c.Header("Retry-After", "5")
		Problem(c, http.StatusTooManyRequests, "sse.rate", "Too many connection attempts", "slow down and retry shortly")
		return
	}
	f := eventstream.Filter{Owner: c.Query("owner")}
	for _, r := range c.QueryArray("repo") {
		for _, p := range strings.Split(r, ",") {
			if p = strings.TrimSpace(p); p != "" {
				f.Repos = append(f.Repos, p)
			}
		}
	}
	for _, t := range strings.Split(c.Query("types"), ",") {
		if t = strings.TrimSpace(t); t != "" {
			f.Types = append(f.Types, t)
		}
	}
	if v := c.Query("since"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			Problem(c, http.StatusBadRequest, "events.since", "Invalid since", "since must be an RFC 3339 time")
			return
		}
		f.Since = t
	}
	last := c.GetHeader("Last-Event-ID")
	if last == "" { // browsers cannot set the header on a new EventSource
		last = c.Query("last_event_id")
	}
	if err := d.Events.Check(ctx, last, f.Since); err != nil {
		if errors.Is(err, eventstream.ErrReplayExpired) {
			c.JSON(http.StatusGone, gin.H{"reason": "replay_expired", "title": "Replay expired", "status": http.StatusGone, "rule": "events.replay_expired"})
			return
		}
		d.fail(c, err)
		return
	}
	release, ok := d.SSE.Acquire()
	if !ok {
		c.Header("Retry-After", "5")
		Problem(c, http.StatusServiceUnavailable, "sse.too_many", "Too many streams", "the server is at its limit of live streams; retry shortly")
		return
	}
	defer release()
	rel2, ok := d.Streams.acquire(u.ID)
	if !ok {
		Problem(c, http.StatusTooManyRequests, "sse.per_principal", "Too many streams", "you already have the maximum number of open event streams")
		return
	}
	defer rel2()
	w, ok := sse.New(c.Writer)
	if !ok {
		return
	}
	ss := d.Events.NewSession(eventstream.Principal{User: u, Token: tok}, f)
	_ = ss.Run(ctx, last, func(fr eventstream.Frame) error { return w.Event(fr.ID, fr.Name, fr.Data) }, w.Heartbeat)
}
