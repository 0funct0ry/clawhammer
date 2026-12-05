package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// agentSelect loads an Agent with its owner and Sponsor slugs and whether the Sponsor is disabled.
const agentSelect = `SELECT a.principal_id, p.slug, p.display_name, a.owner_kind, a.owner_id,
 CASE a.owner_kind WHEN 'org' THEN COALESCE((SELECT slug FROM orgs WHERE id = a.owner_id), '') ELSE COALESCE((SELECT slug FROM principals WHERE id = a.owner_id), '') END,
 a.sponsor_id, sp.slug, sp.disabled_at, a.provider, a.model, a.client, a.capabilities, a.description, a.paused_at, a.pause_reason, a.created_at, p.disabled_at
 FROM agents a JOIN principals p ON p.id = a.principal_id JOIN principals sp ON sp.id = a.sponsor_id`

func scanAgent(r interface{ Scan(...any) error }) (*domain.Agent, error) {
	var a domain.Agent
	var caps string
	var sponsorOff, paused, selfOff NullTime
	var created Time
	if err := r.Scan(&a.ID, &a.Slug, &a.DisplayName, &a.OwnerKind, &a.OwnerID, &a.Owner, &a.SponsorID, &a.Sponsor, &sponsorOff,
		&a.Provider, &a.Model, &a.Client, &caps, &a.Description, &paused, &a.PauseReason, &created, &selfOff); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "agent.not_found", "agent not found")
		}
		return nil, err
	}
	a.Capabilities = []string{}
	_ = json.Unmarshal([]byte(caps), &a.Capabilities)
	a.PausedAt = paused.T
	a.CreatedAt = created.T
	a.Paused = paused.T != nil || sponsorOff.T != nil || selfOff.T != nil
	return &a, nil
}

// CreateAgent inserts the Agent's principal row and its agents row.
func (q *Q) CreateAgent(ctx context.Context, a *domain.Agent, now time.Time) error {
	if _, err := q.exec(ctx, `INSERT INTO principals (id, kind, slug, display_name, created_at) VALUES (?, 'agent', ?, ?, ?)`,
		a.ID, a.Slug, a.DisplayName, q.ts(now)); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		return err
	}
	caps, _ := json.Marshal(a.Capabilities)
	_, err := q.exec(ctx, `INSERT INTO agents (principal_id, owner_kind, owner_id, sponsor_id, provider, model, client, capabilities, description, created_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, a.ID, a.OwnerKind, a.OwnerID, a.SponsorID, a.Provider, a.Model, a.Client, string(caps), a.Description, q.ts(now))
	return err
}

// AgentByID loads an Agent by principal id.
func (q *Q) AgentByID(ctx context.Context, id string) (*domain.Agent, error) {
	return scanAgent(q.row(ctx, agentSelect+` WHERE a.principal_id = ?`, id))
}

// AgentBySlug loads an Agent by slug.
func (q *Q) AgentBySlug(ctx context.Context, slug string) (*domain.Agent, error) {
	return scanAgent(q.row(ctx, agentSelect+` WHERE p.slug = ?`, slug))
}

// ListAgents lists the Agents of an owner (empty ownerKind lists all), oldest first.
func (q *Q) ListAgents(ctx context.Context, ownerKind, ownerID string) ([]*domain.Agent, error) {
	query, args := agentSelect, []any{}
	if ownerKind != "" {
		query += ` WHERE a.owner_kind = ? AND a.owner_id = ?`
		args = append(args, ownerKind, ownerID)
	}
	return q.collectAgents(ctx, query+` ORDER BY a.created_at, a.principal_id`, args...)
}

// ListAgentsBySponsor lists the Agents a User sponsors.
func (q *Q) ListAgentsBySponsor(ctx context.Context, sponsorID string) ([]*domain.Agent, error) {
	return q.collectAgents(ctx, agentSelect+` WHERE a.sponsor_id = ? ORDER BY a.created_at, a.principal_id`, sponsorID)
}

func (q *Q) collectAgents(ctx context.Context, query string, args ...any) ([]*domain.Agent, error) {
	rows, err := q.rows(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.Agent{}
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// UpdateAgent saves the editable fields.
func (q *Q) UpdateAgent(ctx context.Context, a *domain.Agent) error {
	caps, _ := json.Marshal(a.Capabilities)
	if _, err := q.exec(ctx, `UPDATE principals SET display_name = ? WHERE id = ?`, a.DisplayName, a.ID); err != nil {
		return err
	}
	_, err := q.exec(ctx, `UPDATE agents SET sponsor_id = ?, provider = ?, model = ?, client = ?, capabilities = ?, description = ? WHERE principal_id = ?`,
		a.SponsorID, a.Provider, a.Model, a.Client, string(caps), a.Description, a.ID)
	return err
}

// SetAgentPaused pauses (at != nil) or resumes (nil) an Agent.
func (q *Q) SetAgentPaused(ctx context.Context, id string, at *time.Time, reason string) error {
	_, err := q.exec(ctx, `UPDATE agents SET paused_at = ?, pause_reason = ? WHERE principal_id = ?`, q.tsPtr(at), reason, id)
	return err
}

// DeleteAgent removes an Agent and its principal row with tokens, keys and grants.
func (q *Q) DeleteAgent(ctx context.Context, id string) error {
	for _, stmt := range []string{
		`DELETE FROM repo_access WHERE subject_kind = 'principal' AND subject_id = ?`,
		`DELETE FROM team_members WHERE principal_id = ?`,
		`DELETE FROM org_members WHERE principal_id = ?`,
		`DELETE FROM ssh_keys WHERE principal_id = ?`,
		`DELETE FROM tokens WHERE principal_id = ?`,
		`DELETE FROM agents WHERE principal_id = ?`,
		`DELETE FROM principals WHERE id = ? AND kind = 'agent'`,
	} {
		if _, err := q.exec(ctx, stmt, id); err != nil {
			return err
		}
	}
	return nil
}

// OwnerAgentsEnabled reports the owner-level Agent switch (default on).
func (q *Q) OwnerAgentsEnabled(ctx context.Context, ownerKind, ownerID string) bool {
	if ownerKind == domain.OwnerOrg {
		var settings string
		if err := q.row(ctx, `SELECT settings FROM orgs WHERE id = ?`, ownerID).Scan(&settings); err != nil {
			return false
		}
		var m struct {
			AgentsEnabled *bool `json:"agents_enabled"`
		}
		return !(json.Unmarshal([]byte(settings), &m) == nil && m.AgentsEnabled != nil && !*m.AgentsEnabled)
	}
	v, ok, _ := q.GetSetting(ctx, "user."+ownerID+".agents_enabled")
	return !ok || v != "false"
}

// SetUserAgentsEnabled stores a User's account-level Agent switch.
func (q *Q) SetUserAgentsEnabled(ctx context.Context, userID string, on bool) error {
	v := "true"
	if !on {
		v = "false"
	}
	return q.SetSetting(ctx, "user."+userID+".agents_enabled", v)
}

// SetOrgAgentsEnabled stores an Organization's Agent switch inside its settings JSON.
func (q *Q) SetOrgAgentsEnabled(ctx context.Context, orgID string, on bool) error {
	var settings string
	if err := q.row(ctx, `SELECT settings FROM orgs WHERE id = ?`, orgID).Scan(&settings); err != nil {
		return err
	}
	m := map[string]any{}
	_ = json.Unmarshal([]byte(settings), &m)
	m["agents_enabled"] = on
	b, _ := json.Marshal(m)
	_, err := q.exec(ctx, `UPDATE orgs SET settings = ? WHERE id = ?`, string(b), orgID)
	return err
}

// PauseAgentsOfSponsor pauses every live Agent sponsored by the User and returns their ids.
func (q *Q) PauseAgentsOfSponsor(ctx context.Context, sponsorID, reason string, now time.Time) ([]string, error) {
	rows, err := q.rows(ctx, `SELECT principal_id FROM agents WHERE sponsor_id = ? AND paused_at IS NULL`, sponsorID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		t := now
		if err := q.SetAgentPaused(ctx, id, &t, reason); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// AgentUser returns the acting identity for an Agent: a UserRow of kind "agent" whose DisabledAt is set
// when the Agent is paused, its Sponsor is disabled, or its owner has Agents switched off. Every existing
// "disabled" check therefore denies it without a special case.
func (q *Q) AgentUser(ctx context.Context, id string, now time.Time) (*UserRow, *domain.Agent, error) {
	a, err := q.AgentByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	u := &UserRow{}
	u.ID, u.Username, u.DisplayName, u.Kind, u.CreatedAt = a.ID, a.Slug, a.DisplayName, domain.KindAgent, a.CreatedAt
	if a.Paused || !q.OwnerAgentsEnabled(ctx, a.OwnerKind, a.OwnerID) {
		t := now
		u.DisabledAt = &t
	}
	return u, a, nil
}

// AuditFilter narrows the audit viewers.
type AuditFilter struct {
	Actor, Action, Decision, Rule, OnBehalfOf string
	SubjectPrefix                             string
	Since, Until                              *time.Time
}

func (f AuditFilter) where(q *Q) (string, []any) {
	var cl []string
	var args []any
	add := func(c string, a any) { cl, args = append(cl, c), append(args, a) }
	if f.Actor != "" {
		add(`p.slug = ?`, f.Actor)
	}
	if f.Action != "" {
		add(`a.action LIKE ?`, f.Action+"%")
	}
	if f.SubjectPrefix != "" {
		add(`a.subject LIKE ?`, f.SubjectPrefix+"%")
	}
	if f.Decision != "" {
		add(`a.decision = ?`, f.Decision)
	}
	if f.Rule != "" {
		add(`a.rule = ?`, f.Rule)
	}
	if f.OnBehalfOf != "" {
		add(`bp.slug = ?`, f.OnBehalfOf)
	}
	if f.Since != nil {
		add(`a.at >= ?`, q.ts(*f.Since))
	}
	if f.Until != nil {
		add(`a.at <= ?`, q.ts(*f.Until))
	}
	return strings.Join(cl, " AND "), args
}
