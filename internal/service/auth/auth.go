package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// LockedError is returned while a key is locked out after repeated failures.
type LockedError struct{ RetryAfter time.Duration }

func (e *LockedError) Error() string {
	return fmt.Sprintf("too many failed attempts; try again in %d seconds", int(e.RetryAfter.Seconds())+1)
}

// Service owns sessions and sign-in.
type Service struct {
	Store      *store.Store
	Now        func() time.Time
	SessionTTL time.Duration

	ipLimit, acctLimit *Limiter
	dummyHash          string
}

// New builds the auth Service.
func New(s *store.Store, sessionTTL time.Duration) *Service {
	svc := &Service{Store: s, Now: time.Now, SessionTTL: sessionTTL}
	svc.SetClock(time.Now)
	svc.dummyHash, _ = HashPassword("not-a-real-password")
	return svc
}

// SetClock replaces the clock (tests) and rebuilds the limiters on it.
func (a *Service) SetClock(now func() time.Time) {
	a.Now = now
	a.ipLimit = NewLimiter(now, 20, 30*time.Second, time.Hour)
	a.acctLimit = NewLimiter(now, 5, 30*time.Second, time.Hour)
}

// Session is an authenticated web session.
type Session struct {
	ID   string
	User *store.UserRow
	CSRF string
}

func randToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken is the SHA-256 hex digest under which secrets are stored (§21.2).
func HashToken(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

// NewToken returns a random 32-byte token and its stored hash.
func NewToken() (token, hash string, err error) {
	token, err = randToken()
	return token, HashToken(token), err
}

var errBadCreds = domain.Err(domain.ErrDenied, "auth.invalid_credentials", "invalid username or password")

// SignIn verifies credentials and starts a session. It returns the cookie
// value and the session. Failures are rate limited per IP and per account.
func (a *Service) SignIn(ctx context.Context, login, password, ip, ua string) (string, *Session, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	ipKey, acctKey := "ip:"+ip, "acct:"+login
	for _, k := range []string{ipKey, acctKey} {
		lim := a.ipLimit
		if k == acctKey {
			lim = a.acctLimit
		}
		if d := lim.Check(k); d > 0 {
			return "", nil, &LockedError{RetryAfter: d}
		}
	}
	u, err := a.Store.Q().UserByLogin(ctx, login)
	hash := a.dummyHash
	if err == nil {
		hash = u.PasswordHash
	}
	ok := VerifyPassword(password, hash) && err == nil && u.DisabledAt == nil
	if !ok {
		a.ipLimit.Fail(ipKey)
		a.acctLimit.Fail(acctKey)
		_ = a.Store.Q().WriteAudit(ctx, store.AuditEntry{Action: "auth.sign_in", Subject: login, Deny: true, Rule: "auth.invalid_credentials", IP: ip}, a.Now())
		return "", nil, errBadCreds
	}
	a.acctLimit.Reset(acctKey)
	tok, hashTok, err := NewToken()
	if err != nil {
		return "", nil, err
	}
	csrf, err := randToken()
	if err != nil {
		return "", nil, err
	}
	now := a.Now()
	sid := domain.NewID()
	if err := a.Store.Q().CreateSession(ctx, sid, u.ID, hashTok, csrf, truncate(ua, 255), ip, now, now.Add(a.SessionTTL)); err != nil {
		return "", nil, err
	}
	return tok, &Session{ID: sid, User: u, CSRF: csrf}, nil
}

// StartSession creates a session for an already-verified user (setup, registration).
func (a *Service) StartSession(ctx context.Context, u *store.UserRow, ip, ua string) (string, *Session, error) {
	tok, hashTok, err := NewToken()
	if err != nil {
		return "", nil, err
	}
	csrf, err := randToken()
	if err != nil {
		return "", nil, err
	}
	now := a.Now()
	sid := domain.NewID()
	if err := a.Store.Q().CreateSession(ctx, sid, u.ID, hashTok, csrf, truncate(ua, 255), ip, now, now.Add(a.SessionTTL)); err != nil {
		return "", nil, err
	}
	return tok, &Session{ID: sid, User: u, CSRF: csrf}, nil
}

// Authenticate resolves a session cookie value to its user.
func (a *Service) Authenticate(ctx context.Context, token string) (*Session, error) {
	if token == "" {
		return nil, domain.Err(domain.ErrNotFound, "session.not_found", "not signed in")
	}
	q := a.Store.Q()
	s, err := q.SessionByHash(ctx, HashToken(token), a.Now())
	if err != nil {
		return nil, err
	}
	u, err := q.UserByID(ctx, s.UserID)
	if err != nil || u.DisabledAt != nil {
		return nil, domain.Err(domain.ErrNotFound, "session.not_found", "not signed in")
	}
	return &Session{ID: s.ID, User: u, CSRF: s.CSRF}, nil
}

// SignOut deletes the session behind a cookie value.
func (a *Service) SignOut(ctx context.Context, token string) error {
	return a.Store.Q().DeleteSession(ctx, HashToken(token))
}

// ChangePassword verifies the current password, sets a new one and signs out
// every other session.
func (a *Service) ChangePassword(ctx context.Context, userID, current, next, keepToken string, minLen int) error {
	if err := ValidatePassword(next, minLen); err != nil {
		return err
	}
	q := a.Store.Q()
	u, err := q.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	if !VerifyPassword(current, u.PasswordHash) {
		return domain.Err(domain.ErrDenied, "auth.invalid_credentials", "current password is incorrect")
	}
	h, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err := q.SetPassword(ctx, userID, h); err != nil {
		return err
	}
	return q.DeleteUserSessions(ctx, userID, HashToken(keepToken))
}

// ValidatePassword enforces auth.password_min (and a sane maximum).
func ValidatePassword(p string, minLen int) error {
	n := len([]rune(p))
	if n < minLen {
		return domain.Err(domain.ErrInvalid, "password.too_short", fmt.Sprintf("password must be at least %d characters", minLen))
	}
	if n > 256 {
		return domain.Err(domain.ErrInvalid, "password.too_long", "password must be at most 256 characters")
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
