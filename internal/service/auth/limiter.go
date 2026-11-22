package auth

import (
	"sync"
	"time"
)

// Limiter counts failures per key and locks a key with exponential backoff
// once it passes the threshold. State is in memory (resets on restart).
type Limiter struct {
	mu        sync.Mutex
	now       func() time.Time
	threshold int
	base, max time.Duration
	m         map[string]*entry
}

type entry struct {
	fails int
	until time.Time
}

// NewLimiter locks after `threshold` consecutive failures for base·2^(n-threshold), capped at max.
func NewLimiter(now func() time.Time, threshold int, base, max time.Duration) *Limiter {
	return &Limiter{now: now, threshold: threshold, base: base, max: max, m: map[string]*entry{}}
}

// Check returns how long key remains locked (0 when allowed).
func (l *Limiter) Check(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.m[key]; ok {
		if d := e.until.Sub(l.now()); d > 0 {
			return d
		}
	}
	return 0
}

// Fail records a failure.
func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.m[key]
	if e == nil {
		if len(l.m) > 10000 { // bound memory under a spray of keys
			l.m = map[string]*entry{}
		}
		e = &entry{}
		l.m[key] = e
	}
	e.fails++
	if e.fails >= l.threshold {
		d := l.base
		for i := l.threshold; i < e.fails && d < l.max; i++ {
			d *= 2
		}
		if d > l.max {
			d = l.max
		}
		e.until = l.now().Add(d)
	}
}

// Reset clears a key after a success.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}
