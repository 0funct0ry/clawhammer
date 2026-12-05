// Package token issues and authenticates Personal Access Tokens (SPEC §6.4).
package token

import (
	"context"
	"crypto/rand"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/auth"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// PATPrefix starts every Personal Access Token.
const PATPrefix = "cwh_pat_"

const base62 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// Service manages tokens.
type Service struct {
	Store *store.Store
	Now   func() time.Time
	// Agents is the site switch; with it off, Agent tokens never authenticate.
	Agents bool
}

// New returns a token Service.
func New(st *store.Store) *Service { return &Service{Store: st, Now: time.Now} }

// Generate returns a new PAT secret: cwh_pat_ followed by 32 base62 characters.
func Generate() (string, error) { return generate(PATPrefix) }

// GenerateAgent returns a new Agent token secret: cwh_agt_ followed by 32 base62 characters.
func GenerateAgent() (string, error) { return generate(domain.AgentTokenPrefix) }

func generate(prefix string) (string, error) {
	var b strings.Builder
	b.WriteString(prefix)
	max := big.NewInt(int64(len(base62)))
	for i := 0; i < 32; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(base62[n.Int64()])
	}
	return b.String(), nil
}

// Create issues a PAT for a User. The secret is returned once and never stored;
// only its SHA-256 and a display prefix are.
func (s *Service) Create(ctx context.Context, principalID, name string, scopes, repoIDs []string, expires *time.Time) (*domain.Token, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return nil, "", domain.Err(domain.ErrInvalid, "token.name", "give the token a name of up to 80 characters")
	}
	if len(scopes) == 0 {
		return nil, "", domain.Err(domain.ErrInvalid, "token.scopes", "choose at least one scope")
	}
	for _, sc := range scopes {
		if !slices.Contains(domain.AllScopes, sc) {
			return nil, "", domain.Err(domain.ErrInvalid, "token.scopes", "unknown scope "+sc)
		}
	}
	if expires != nil && !expires.After(s.Now()) {
		return nil, "", domain.Err(domain.ErrInvalid, "token.expires", "the expiry must be in the future")
	}
	return s.issue(ctx, principalID, domain.TokenPAT, PATPrefix, name, scopes, repoIDs, expires)
}

// CreateAgent issues an Agent token (cwh_agt_) for an Agent Principal; the Sponsor calls it through the agent service.
func (s *Service) CreateAgent(ctx context.Context, agentID, name string, scopes, repoIDs []string, expires *time.Time) (*domain.Token, string, error) {
	return s.issue(ctx, agentID, domain.TokenAgent, domain.AgentTokenPrefix, name, scopes, repoIDs, expires)
}

func (s *Service) issue(ctx context.Context, principalID, kind, prefix, name string, scopes, repoIDs []string, expires *time.Time) (*domain.Token, string, error) {
	secret, err := generate(prefix)
	if err != nil {
		return nil, "", err
	}
	t := &domain.Token{ID: domain.NewID(), PrincipalID: principalID, Kind: kind, Name: name,
		Prefix: secret[:len(prefix)+4], Scopes: scopes, RepoIDs: repoIDs, ExpiresAt: expires}
	now := s.Now()
	if err := s.Store.Q().CreateToken(ctx, t, auth.HashToken(secret), now); err != nil {
		return nil, "", err
	}
	t.CreatedAt = now
	return t, secret, nil
}

// List returns a User's tokens.
func (s *Service) List(ctx context.Context, principalID string) ([]*domain.Token, error) {
	return s.Store.Q().ListTokens(ctx, principalID)
}

// Revoke deletes one of the User's tokens.
func (s *Service) Revoke(ctx context.Context, principalID, id string) error {
	ok, err := s.Store.Q().DeleteToken(ctx, principalID, id)
	if err != nil {
		return err
	}
	if !ok {
		return domain.Err(domain.ErrNotFound, "token.not_found", "token not found")
	}
	return nil
}

var errBad = domain.Err(domain.ErrDenied, "auth.invalid_token", "invalid or expired token")

// Authenticate resolves a PAT secret to the token and its (enabled) User, and
// records last_used_at.
func (s *Service) Authenticate(ctx context.Context, secret string) (*domain.Token, *store.UserRow, error) {
	agent := strings.HasPrefix(secret, domain.AgentTokenPrefix)
	if !agent && !strings.HasPrefix(secret, PATPrefix) {
		return nil, nil, errBad
	}
	if agent && !s.Agents {
		return nil, nil, errBad
	}
	q := s.Store.Q()
	t, err := q.TokenByHash(ctx, auth.HashToken(secret))
	if err != nil {
		return nil, nil, errBad
	}
	now := s.Now()
	if t.ExpiresAt != nil && !t.ExpiresAt.After(now) {
		return nil, nil, errBad
	}
	if agent != (t.Kind == domain.TokenAgent) {
		return nil, nil, errBad
	}
	var u *store.UserRow
	var err2 error
	if agent {
		var ag *domain.Agent
		u, ag, err2 = q.AgentUser(ctx, t.PrincipalID, now)
		if err2 == nil && u.DisabledAt != nil && ag.PausedAt != nil {
			// A paused Agent is locked, not unknown: callers answer 423 agent.paused (SPEC §14.4).
			return nil, nil, domain.Err(domain.ErrLocked, "agent.paused", "Agent "+ag.Slug+" is paused; its Sponsor must resume it.")
		}
	} else {
		u, err2 = q.UserByID(ctx, t.PrincipalID)
	}
	if err2 != nil || u.DisabledAt != nil {
		return nil, nil, errBad
	}
	// Best effort, at most once a minute per token to avoid a write per request.
	if t.LastUsedAt == nil || now.Sub(*t.LastUsedAt) > time.Minute {
		_ = q.TouchToken(ctx, t.ID, now)
	}
	return t, u, nil
}
