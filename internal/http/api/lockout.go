package api

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

// Lockout is the sign-in throttle of SPEC §21.1 (credential stuffing): failures are counted per client IP and per
// account name, and after Free consecutive failures the key is locked for a delay that doubles with every further
// failure (Base, 2*Base, ... capped at Max). A success clears the account and IP counters. State is in memory, so a
// restart resets it; counts expire after Window without failures.
type Lockout struct {
	Free   int
	Base   time.Duration
	Max    time.Duration
	Window time.Duration
	Now    func() time.Time

	mu sync.Mutex
	m  map[string]*lockState
}

type lockState struct {
	fails int
	until time.Time
	last  time.Time
}

// NewLockout returns a Lockout with 5 free attempts, a 30 s first lock, a 15 min cap and a 1 h memory.
func NewLockout() *Lockout {
	return &Lockout{Free: 5, Base: 30 * time.Second, Max: 15 * time.Minute, Window: time.Hour, Now: time.Now, m: map[string]*lockState{}}
}

func keys(ip, account string) []string {
	return []string{"ip:" + ip, "acct:" + strings.ToLower(strings.TrimSpace(account))}
}

// Check returns how long the caller must still wait (0 when it may try).
func (l *Lockout) Check(ip, account string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.Now()
	var wait time.Duration
	for _, k := range keys(ip, account) {
		if s := l.m[k]; s != nil && s.until.After(now) && s.until.Sub(now) > wait {
			wait = s.until.Sub(now)
		}
	}
	return wait
}

// Fail records a failed attempt and applies the lock once the free attempts are used up.
func (l *Lockout) Fail(ip, account string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.Now()
	l.prune(now)
	for _, k := range keys(ip, account) {
		s := l.m[k]
		if s == nil {
			s = &lockState{}
			l.m[k] = s
		}
		s.fails++
		s.last = now
		if over := s.fails - l.Free; over >= 0 {
			d := l.Base
			for i := 0; i < over && d < l.Max; i++ {
				d *= 2
			}
			if d > l.Max {
				d = l.Max
			}
			s.until = now.Add(d)
		}
	}
}

// Succeed clears the counters of the account and the IP.
func (l *Lockout) Succeed(ip, account string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys(ip, account) {
		delete(l.m, k)
	}
}

func (l *Lockout) prune(now time.Time) {
	if len(l.m) < 1024 {
		return
	}
	for k, s := range l.m {
		if now.Sub(s.last) > l.Window && !s.until.After(now) {
			delete(l.m, k)
		}
	}
}

// retryAfter formats a wait for the Retry-After header (whole seconds, at least 1).
func retryAfter(d time.Duration) string {
	s := int(d.Seconds() + 0.999)
	if s < 1 {
		s = 1
	}
	return strconv.Itoa(s)
}
