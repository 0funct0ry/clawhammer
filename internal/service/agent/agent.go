// Package agent manages Agent Principals and their Sponsors (SPEC §14.1, §14.2). Everything here is
// inert unless agents.enabled is true and the owner has Agents switched on.
package agent

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/sshkey"
	"github.com/0funct0ry/clawhammer/internal/service/token"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// DisabledMessage is printed by the CLI and returned as the 404 detail when Agents are off.
const DisabledMessage = "agent features are disabled on this instance"

// ErrDisabled answers every Agent operation when the site switch is off.
var ErrDisabled = domain.Err(domain.ErrNotFound, "feature.disabled", DisabledMessage)

// DefaultTokenScopes are given to an Agent token unless the Sponsor narrows them.
var DefaultTokenScopes = []string{domain.ScopeRepoRead, domain.ScopeRepoWrite, domain.ScopeIssuesWrite, domain.ScopeMCP}

// Service manages Agents.
type Service struct {
	Store   *store.Store
	Tokens  *token.Service
	Keys    *sshkey.Service
	Now     func() time.Time
	Enabled bool // agents.enabled (site switch)
}

// New returns an Agent Service.
func New(st *store.Store, tokens *token.Service, keys *sshkey.Service, enabled bool) *Service {
	return &Service{Store: st, Tokens: tokens, Keys: keys, Now: time.Now, Enabled: enabled}
}

// Owner names who an Agent belongs to: an Organization or a User's personal account.
type Owner struct {
	Kind string
	ID   string
	Slug string
}

// Input holds the creatable and editable fields. Nil/empty pointers leave a field unchanged on Edit.
type Input struct {
	Slug, Sponsor                                 string
	Client, Provider, Model, Description, Display *string
	Capabilities                                  []string
	CapabilitiesSet                               bool
}

func denied(rule, msg string) error { return domain.Err(domain.ErrDenied, rule, msg) }

func (s *Service) gate() error {
	if !s.Enabled {
		return ErrDisabled
	}
	return nil
}

// OwnerEnabled reports whether the owner has Agents switched on (site switch included).
func (s *Service) OwnerEnabled(ctx context.Context, o Owner) bool {
	return s.Enabled && s.Store.Q().OwnerAgentsEnabled(ctx, o.Kind, o.ID)
}

func (s *Service) ownerOf(ctx context.Context, a *domain.Agent) Owner {
	return Owner{Kind: a.OwnerKind, ID: a.OwnerID, Slug: a.Owner}
}

// CanManage reports whether the actor may manage the Agent (Sponsor, owner, site admin).
func (s *Service) CanManage(ctx context.Context, actor *store.UserRow, a *domain.Agent) bool {
	return s.canManage(ctx, actor, a)
}

// canManage: the Sponsor, the Organization's owners (or the account's User), and site admins.
func (s *Service) canManage(ctx context.Context, actor *store.UserRow, a *domain.Agent) bool {
	if actor == nil || actor.DisabledAt != nil || actor.IsAgent() {
		return false
	}
	if actor.IsSiteAdmin || actor.ID == a.SponsorID {
		return true
	}
	if a.OwnerKind == domain.OwnerUser {
		return a.OwnerID == actor.ID
	}
	role, err := s.Store.Q().OrgRole(ctx, a.OwnerID, actor.ID)
	return err == nil && role == domain.OrgOwner
}

// canView adds Organization members to those who manage.
func (s *Service) canView(ctx context.Context, actor *store.UserRow, a *domain.Agent) bool {
	if s.canManage(ctx, actor, a) {
		return true
	}
	if actor == nil || actor.DisabledAt != nil || a.OwnerKind != domain.OwnerOrg {
		return false
	}
	role, err := s.Store.Q().OrgRole(ctx, a.OwnerID, actor.ID)
	return err == nil && role != ""
}

func (s *Service) audit(ctx context.Context, q *store.Q, actor *store.UserRow, a *domain.Agent, action string) error {
	e := store.AuditEntry{ActorID: actor.ID, Action: action, Subject: a.Slug, OnBehalfOf: ""}
	if a.OwnerKind == domain.OwnerOrg {
		e.OrgID = a.OwnerID
	}
	return q.WriteAudit(ctx, e, s.Now())
}

func normClient(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	if c == "" {
		return "custom"
	}
	return c
}

// Create makes an Agent owned by o and sponsored by a User. The actor must own the Organization
// (or be the account's User); the Sponsor must be a member of the Organization (or that User).
func (s *Service) Create(ctx context.Context, actor *store.UserRow, o Owner, in Input) (*domain.Agent, error) {
	if err := s.gate(); err != nil {
		return nil, err
	}
	if !s.Store.Q().OwnerAgentsEnabled(ctx, o.Kind, o.ID) {
		return nil, denied("agent.owner_disabled", "agents are switched off for this account")
	}
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	if err := domain.ValidateSlug(slug); err != nil {
		return nil, err
	}
	q := s.Store.Q()
	if o.Kind == domain.OwnerUser {
		if actor == nil || (actor.ID != o.ID && !actor.IsSiteAdmin) {
			return nil, denied("agent.owner_required", "you can only create Agents for your own account")
		}
	} else if role, _ := q.OrgRole(ctx, o.ID, actor.ID); role != domain.OrgOwner && !actor.IsSiteAdmin {
		return nil, denied("org.owner_required", "only Organization owners can create Agents")
	}
	if strings.TrimSpace(in.Sponsor) == "" {
		return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_required", "an Agent needs a Sponsor (a User)")
	}
	sponsor, err := q.UserByUsername(ctx, strings.ToLower(strings.TrimSpace(in.Sponsor)))
	if err != nil || sponsor.DisabledAt != nil {
		return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_invalid", "the Sponsor must be an active User")
	}
	if o.Kind == domain.OwnerUser && sponsor.ID != o.ID {
		return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_invalid", "a personal Agent is sponsored by its account's User")
	}
	if o.Kind == domain.OwnerOrg {
		if role, _ := q.OrgRole(ctx, o.ID, sponsor.ID); role == "" {
			return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_invalid", "the Sponsor must be a member or owner of the Organization")
		}
	}
	caps := domain.DefaultCapabilities()
	if in.CapabilitiesSet {
		if bad, ok := domain.ValidCapabilities(in.Capabilities); !ok {
			return nil, domain.Err(domain.ErrInvalid, "agent.capability_unknown", "unknown capability "+bad)
		}
		caps = dedupe(in.Capabilities)
	}
	a := &domain.Agent{ID: domain.NewID(), Slug: slug, DisplayName: slug, OwnerKind: o.Kind, OwnerID: o.ID, Owner: o.Slug,
		SponsorID: sponsor.ID, Sponsor: sponsor.Username, Client: "custom", Capabilities: caps}
	apply(a, in)
	now := s.Now()
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if used, err := q.SlugInUse(ctx, slug, now); err != nil {
			return err
		} else if used {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		if err := q.CreateAgent(ctx, a, now); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, a, "agent.create")
	})
	if err != nil {
		return nil, err
	}
	return q.AgentBySlug(ctx, slug)
}

func apply(a *domain.Agent, in Input) {
	if in.Client != nil {
		a.Client = normClient(*in.Client)
	}
	if in.Provider != nil {
		a.Provider = strings.TrimSpace(*in.Provider)
	}
	if in.Model != nil {
		a.Model = strings.TrimSpace(*in.Model)
	}
	if in.Description != nil {
		a.Description = strings.TrimSpace(*in.Description)
	}
	if in.Display != nil && strings.TrimSpace(*in.Display) != "" {
		a.DisplayName = strings.TrimSpace(*in.Display)
	}
}

func dedupe(in []string) []string {
	out := []string{}
	for _, c := range in {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// Get loads an Agent the actor may see; anything else is a uniform not-found.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, slug string) (*domain.Agent, error) {
	if err := s.gate(); err != nil {
		return nil, err
	}
	a, err := s.Store.Q().AgentBySlug(ctx, strings.ToLower(slug))
	if err != nil || !s.Store.Q().OwnerAgentsEnabled(ctx, a.OwnerKind, a.OwnerID) && !s.canManage(ctx, actor, a) {
		return nil, domain.Err(domain.ErrNotFound, "agent.not_found", "agent not found")
	}
	if !s.canView(ctx, actor, a) {
		return nil, domain.Err(domain.ErrNotFound, "agent.not_found", "agent not found")
	}
	return a, nil
}

// List returns the Agents of an owner the actor may see.
func (s *Service) List(ctx context.Context, actor *store.UserRow, o Owner) ([]*domain.Agent, error) {
	if err := s.gate(); err != nil {
		return nil, err
	}
	all, err := s.Store.Q().ListAgents(ctx, o.Kind, o.ID)
	if err != nil {
		return nil, err
	}
	out := []*domain.Agent{}
	for _, a := range all {
		if s.canView(ctx, actor, a) {
			out = append(out, a)
		}
	}
	return out, nil
}

// ListSponsored returns the Agents the User sponsors.
func (s *Service) ListSponsored(ctx context.Context, actor *store.UserRow) ([]*domain.Agent, error) {
	if err := s.gate(); err != nil {
		return nil, err
	}
	return s.Store.Q().ListAgentsBySponsor(ctx, actor.ID)
}

func (s *Service) manage(ctx context.Context, actor *store.UserRow, slug string) (*domain.Agent, error) {
	a, err := s.Get(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	if !s.canManage(ctx, actor, a) {
		return nil, denied("agent.sponsor_required", "only the Sponsor, an Organization owner or a site admin can do this")
	}
	return a, nil
}

// Edit changes an Agent's fields, capabilities or Sponsor.
func (s *Service) Edit(ctx context.Context, actor *store.UserRow, slug string, in Input) (*domain.Agent, error) {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	apply(a, in)
	if in.CapabilitiesSet {
		if bad, ok := domain.ValidCapabilities(in.Capabilities); !ok {
			return nil, domain.Err(domain.ErrInvalid, "agent.capability_unknown", "unknown capability "+bad)
		}
		a.Capabilities = dedupe(in.Capabilities)
	}
	q := s.Store.Q()
	if in.Sponsor != "" && strings.ToLower(in.Sponsor) != a.Sponsor {
		sp, err := q.UserByUsername(ctx, strings.ToLower(in.Sponsor))
		if err != nil || sp.DisabledAt != nil {
			return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_invalid", "the Sponsor must be an active User")
		}
		if a.OwnerKind == domain.OwnerOrg {
			if role, _ := q.OrgRole(ctx, a.OwnerID, sp.ID); role == "" {
				return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_invalid", "the Sponsor must be a member or owner of the Organization")
			}
		} else if sp.ID != a.OwnerID {
			return nil, domain.Err(domain.ErrInvalid, "agent.sponsor_invalid", "a personal Agent is sponsored by its account's User")
		}
		a.SponsorID = sp.ID
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateAgent(ctx, a); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, a, "agent.edit")
	})
	if err != nil {
		return nil, err
	}
	return q.AgentBySlug(ctx, a.Slug)
}

// Pause stops an Agent from acting until it is resumed.
func (s *Service) Pause(ctx context.Context, actor *store.UserRow, slug, reason string) (*domain.Agent, error) {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	now := s.Now()
	if reason = strings.TrimSpace(reason); reason == "" {
		reason = "paused by sponsor"
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SetAgentPaused(ctx, a.ID, &now, reason); err != nil {
			return err
		}
		if err := s.audit(ctx, q, actor, a, "agent.pause"); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "agent.paused", a.OwnerID, "", actor.ID, map[string]any{"agent": a.Slug, "reason": reason, "by": actor.Username}, now)
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().AgentByID(ctx, a.ID)
}

// Resume lets a paused Agent act again. An Agent whose Sponsor is disabled stays paused until the
// Sponsor is replaced or re-enabled.
func (s *Service) Resume(ctx context.Context, actor *store.UserRow, slug string) (*domain.Agent, error) {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SetAgentPaused(ctx, a.ID, nil, ""); err != nil {
			return err
		}
		if err := q.ResetRunaway(ctx, a.ID); err != nil { // a fresh start for the runaway guard
			return err
		}
		if err := s.audit(ctx, q, actor, a, "agent.resume"); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "agent.resumed", a.OwnerID, "", actor.ID, map[string]any{"agent": a.Slug, "by": actor.Username}, s.Now())
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().AgentByID(ctx, a.ID)
}

// Delete removes an Agent, its tokens and keys.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, slug string) error {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := s.audit(ctx, q, actor, a, "agent.delete"); err != nil {
			return err
		}
		return q.DeleteAgent(ctx, a.ID)
	})
}

// CreateToken issues an Agent token (shown once). Scopes default to DefaultTokenScopes.
func (s *Service) CreateToken(ctx context.Context, actor *store.UserRow, slug, name string, scopes, repoIDs []string, expires *time.Time) (*domain.Token, string, error) {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return nil, "", err
	}
	if len(scopes) == 0 {
		scopes = DefaultTokenScopes
	}
	if slices.Contains(scopes, domain.ScopeAdmin) || slices.Contains(scopes, domain.ScopeOrgAdmin) {
		return nil, "", domain.Err(domain.ErrInvalid, "token.scopes", "Agent tokens cannot carry admin scopes")
	}
	t, secret, err := s.Tokens.CreateAgent(ctx, a.ID, name, scopes, repoIDs, expires)
	if err != nil {
		return nil, "", err
	}
	return t, secret, s.audit(ctx, s.Store.Q(), actor, a, "agent.token.create")
}

// ListTokens lists an Agent's tokens (Sponsors and owners only).
func (s *Service) ListTokens(ctx context.Context, actor *store.UserRow, slug string) ([]*domain.Token, error) {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	return s.Tokens.List(ctx, a.ID)
}

// RevokeToken deletes one of the Agent's tokens.
func (s *Service) RevokeToken(ctx context.Context, actor *store.UserRow, slug, id string) error {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return err
	}
	if err := s.Tokens.Revoke(ctx, a.ID, id); err != nil {
		return err
	}
	return s.audit(ctx, s.Store.Q(), actor, a, "agent.token.revoke")
}

// AddSSHKey registers an SSH public key for the Agent. Only its Sponsor may.
func (s *Service) AddSSHKey(ctx context.Context, actor *store.UserRow, slug, title, line string) (*domain.SSHKey, error) {
	a, err := s.manage(ctx, actor, slug)
	if err != nil {
		return nil, err
	}
	if actor.ID != a.SponsorID && !actor.IsSiteAdmin {
		return nil, denied("agent.sponsor_required", "only the Sponsor can add SSH keys for an Agent")
	}
	k, err := s.Keys.Add(ctx, a.ID, title, line)
	if err != nil {
		return nil, err
	}
	return k, s.audit(ctx, s.Store.Q(), actor, a, "agent.ssh_key.add")
}

// SetOwnerEnabled flips the Agent switch of an Organization (owners) or a User's account.
func (s *Service) SetOwnerEnabled(ctx context.Context, actor *store.UserRow, o Owner, on bool) error {
	if err := s.gate(); err != nil {
		return err
	}
	q := s.Store.Q()
	if o.Kind == domain.OwnerOrg {
		if role, _ := q.OrgRole(ctx, o.ID, actor.ID); role != domain.OrgOwner && !actor.IsSiteAdmin {
			return denied("org.owner_required", "only Organization owners can change this")
		}
		return q.SetOrgAgentsEnabled(ctx, o.ID, on)
	}
	if actor.ID != o.ID && !actor.IsSiteAdmin {
		return denied("agent.owner_required", "you can only change your own account")
	}
	return q.SetUserAgentsEnabled(ctx, o.ID, on)
}
