// Package runners manages standalone Runners (M14 §10): registration tokens, token
// authentication, scopes, disabling and removal. The protocol itself lives in service/run.
package runners

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Token prefixes.
const (
	PrefixRegistration = "cwrt_"
	PrefixRunner       = "cwr_"
)

// Scopes.
const (
	ScopeSite  = "site"
	ScopeOwner = "owner"
	ScopeRepo  = "repo"
)

// Service manages Runners.
type Service struct {
	Store *store.Store
	Now   func() time.Time
	// TTL is how long a registration token lives (runners.registration_ttl, default 24 h).
	TTL time.Duration
	// Release ends a removed Runner's active Jobs (run.Service.ReleaseRunner); may be nil.
	Release func(ctx context.Context, runnerID, reason string) error
}

// New returns a Service.
func New(st *store.Store) *Service { return &Service{Store: st, Now: time.Now, TTL: 24 * time.Hour} }

// NewToken returns a fresh 32-byte token with the prefix and the SHA-256 hash that is stored.
func NewToken(prefix string) (plain, hash string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	plain = prefix + base64.RawURLEncoding.EncodeToString(b)
	return plain, HashToken(plain)
}

// HashToken is the stored form of a token.
func HashToken(plain string) string {
	h := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(h[:])
}

func invalid(code, msg string) error { return domain.Err(domain.ErrInvalid, code, msg) }

// CreateToken issues a single-use registration token for a scope; the plaintext is returned once.
func (s *Service) CreateToken(ctx context.Context, actorID, scope, scopeID string) (string, *store.RegTokenRow, error) {
	if scope != ScopeSite && scope != ScopeOwner && scope != ScopeRepo {
		return "", nil, invalid("runner.scope", "scope must be site, owner or repo")
	}
	if scope == ScopeSite {
		scopeID = ""
	}
	ttl := s.TTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	plain, hash := NewToken(PrefixRegistration)
	now := s.Now()
	row := &store.RegTokenRow{Scope: scope, ScopeID: scopeID, TokenHash: hash, CreatedBy: actorID, ExpiresAt: now.Add(ttl)}
	if err := s.Store.Q().InsertRegToken(ctx, row, now); err != nil {
		return "", nil, err
	}
	return plain, row, nil
}

// RegisterInput is what a Runner reports when registering.
type RegisterInput struct {
	Name, Executor, Version, OS, Arch string
	Labels                            []string
	MaxConcurrency, Protocol          int
	AllowShell                        bool
}

// ErrProtocol is returned for a Runner that speaks another protocol version.
func ErrProtocol() error {
	return domain.Err(domain.ErrInvalid, "runner.protocol_unsupported", fmt.Sprintf("this server speaks Runner protocol %d; update the Runner", proto.Version))
}

// Register consumes a registration token and creates the Runner. Every token problem (unknown,
// used, expired) is the same error so tokens cannot be probed.
func (s *Service) Register(ctx context.Context, plainToken string, in RegisterInput) (*store.RunnerRow, string, error) {
	denied := domain.Err(domain.ErrDenied, "runner.token_invalid", "the registration token is invalid, used or expired")
	if in.Protocol != proto.Version {
		return nil, "", ErrProtocol()
	}
	if !strings.HasPrefix(plainToken, PrefixRegistration) {
		return nil, "", denied
	}
	if in.Executor == "" {
		in.Executor = "docker"
	}
	if in.Executor != "docker" && in.Executor != "shell" {
		return nil, "", invalid("runner.executor", "executor must be docker or shell")
	}
	if in.MaxConcurrency < 1 || in.MaxConcurrency > 64 {
		in.MaxConcurrency = 1
	}
	in.Labels = cleanLabels(in.Labels)
	now := s.Now()
	var out *store.RunnerRow
	var runnerPlain string
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		hash := HashToken(plainToken)
		tok, err := q.RegTokenByHash(ctx, hash)
		if err != nil || subtle.ConstantTimeCompare([]byte(tok.TokenHash), []byte(hash)) != 1 || tok.UsedAt != nil || now.After(tok.ExpiresAt) {
			return denied
		}
		name := strings.TrimSpace(in.Name)
		if name == "" || len(name) > 100 {
			name = "runner"
		}
		existing, err := q.RunnersOfScope(ctx, tok.Scope, tok.ScopeID)
		if err != nil {
			return err
		}
		taken := map[string]bool{}
		for _, e := range existing {
			taken[e.Name] = true
		}
		final := name
		for i := 2; taken[final]; i++ {
			final = fmt.Sprintf("%s-%d", name, i)
		}
		plain, rhash := NewToken(PrefixRunner)
		row := &store.RunnerRow{Name: final, Executor: in.Executor, Labels: in.Labels, Version: in.Version, OS: in.OS, Arch: in.Arch, MaxConcurrency: in.MaxConcurrency,
			AllowShell: in.AllowShell, Status: store.RunnerOnline, Scope: tok.Scope, ScopeID: tok.ScopeID, TokenHash: rhash, Protocol: in.Protocol, CreatedBy: tok.CreatedBy}
		if err := q.InsertRunner(ctx, row, now); err != nil {
			return err
		}
		if ok, err := q.ConsumeRegToken(ctx, tok.ID, row.ID, now); err != nil || !ok {
			if err != nil {
				return err
			}
			return denied
		}
		out, runnerPlain = row, plain
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	return out, runnerPlain, nil
}

func cleanLabels(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range in {
		l = strings.TrimSpace(l)
		if l == "" || len(l) > 64 || seen[l] || len(out) >= 32 {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	return out
}

// Authenticate resolves a bearer token to its Runner.
func (s *Service) Authenticate(ctx context.Context, plain string) (*store.RunnerRow, error) {
	if !strings.HasPrefix(plain, PrefixRunner) {
		return nil, domain.Err(domain.ErrDenied, "runner.token_invalid", "invalid Runner token")
	}
	r, err := s.Store.Q().RunnerByTokenHash(ctx, HashToken(plain))
	if err != nil {
		return nil, domain.Err(domain.ErrDenied, "runner.token_invalid", "invalid Runner token")
	}
	return r, nil
}

// Remove deletes a Runner: its token stops working immediately and its Jobs are requeued as
// infrastructure failures. The embedded Runner cannot be removed (disable it instead).
func (s *Service) Remove(ctx context.Context, id string) error {
	r, err := s.Store.Q().RunnerByID(ctx, id)
	if err != nil {
		return err
	}
	if r.Kind == "embedded" {
		return domain.Err(domain.ErrConflict, "runner.embedded", "the embedded Runner cannot be removed; disable it instead")
	}
	if err := s.Store.Q().DeleteRunner(ctx, id); err != nil {
		return err
	}
	if s.Release != nil {
		return s.Release(ctx, id, "Runner removed")
	}
	return nil
}

// SetDisabled disables or enables a Runner.
func (s *Service) SetDisabled(ctx context.Context, id string, disabled bool) error {
	if _, err := s.Store.Q().RunnerByID(ctx, id); err != nil {
		return err
	}
	return s.Store.Q().SetRunnerDisabled(ctx, id, disabled)
}

// RefreshInput is a Runner's self-report with a poll.
type RefreshInput struct {
	Status, Detail, Version, Executor, OS, Arch string
	Labels                                      []string
	AllowShell                                  bool
	MaxConcurrency                              int
}

// Refresh records a poll with the Runner's self-reported state and capabilities. Fields the Runner
// leaves empty keep their stored value. A Runner declares its own executor and allow_shell: it is
// the machine's owner who decides whether Jobs may run on that host.
func (s *Service) Refresh(ctx context.Context, r *store.RunnerRow, in RefreshInput) error {
	rep := store.RunnerReport{Status: in.Status, Detail: in.Detail, Version: in.Version, Executor: in.Executor, OS: in.OS, Arch: in.Arch, Labels: in.Labels,
		AllowShell: in.AllowShell, MaxConcurrency: in.MaxConcurrency}
	if rep.Status != store.RunnerOnline && rep.Status != store.RunnerUnavailable {
		rep.Status = store.RunnerOnline
	}
	if rep.Labels == nil {
		rep.Labels = r.Labels
	}
	rep.Labels = cleanLabels(rep.Labels)
	if rep.Version == "" {
		rep.Version = r.Version
	}
	if rep.Executor != "docker" && rep.Executor != "shell" {
		rep.Executor, rep.AllowShell = r.Executor, r.AllowShell
	}
	if rep.OS == "" {
		rep.OS = r.OS
	}
	if rep.Arch == "" {
		rep.Arch = r.Arch
	}
	if rep.MaxConcurrency < 1 || rep.MaxConcurrency > 64 {
		rep.MaxConcurrency = r.MaxConcurrency
	}
	return s.Store.Q().RefreshRunner(ctx, r.ID, rep, s.Now())
}
