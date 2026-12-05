package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// PolicyAt loads the policy document stored at a scope, or nil when none is set.
func (q *Q) PolicyAt(ctx context.Context, scopeKind, scopeID string) (*domain.StoredPolicy, error) {
	var p domain.StoredPolicy
	var doc string
	var at Time
	err := q.row(ctx, `SELECT id, scope_kind, scope_id, document, version, updated_by, updated_at FROM policies WHERE scope_kind = ? AND scope_id = ?`,
		scopeKind, scopeID).Scan(&p.ID, &p.ScopeKind, &p.ScopeID, &doc, &p.Version, &p.UpdatedBy, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Document = []byte(doc)
	p.UpdatedAt = at.T
	return &p, nil
}

// PutPolicy stores the document at a scope. ifMatch is the version the caller read (0 creates);
// a mismatch is a conflict. It returns the new version.
func (q *Q) PutPolicy(ctx context.Context, scopeKind, scopeID string, document []byte, ifMatch int, by string, now time.Time) (int, error) {
	cur, err := q.PolicyAt(ctx, scopeKind, scopeID)
	if err != nil {
		return 0, err
	}
	if cur == nil {
		if ifMatch != 0 {
			return 0, domain.Err(domain.ErrConflict, "policy.version_conflict", "the policy changed since you loaded it")
		}
		if _, err := q.exec(ctx, `INSERT INTO policies (id, scope_kind, scope_id, document, version, updated_by, updated_at) VALUES (?, ?, ?, ?, 1, ?, ?)`,
			domain.NewID(), scopeKind, scopeID, string(document), by, q.ts(now)); err != nil {
			if IsUniqueViolation(err) {
				return 0, domain.Err(domain.ErrConflict, "policy.version_conflict", "the policy changed since you loaded it")
			}
			return 0, err
		}
		return 1, nil
	}
	if ifMatch != cur.Version {
		return 0, domain.Err(domain.ErrConflict, "policy.version_conflict", "the policy changed since you loaded it")
	}
	res, err := q.exec(ctx, `UPDATE policies SET document = ?, version = version + 1, updated_by = ?, updated_at = ? WHERE id = ? AND version = ?`,
		string(document), by, q.ts(now), cur.ID, cur.Version)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, domain.Err(domain.ErrConflict, "policy.version_conflict", "the policy changed since you loaded it")
	}
	return cur.Version + 1, nil
}

// Usage is the quota consumption of an Agent over a span of windows.
type Usage struct {
	APICalls      int `json:"api_calls"`
	RunnerSeconds int `json:"runner_seconds"`
	Pushes        int `json:"pushes"`
}

// AddQuotaUsage adds to the Agent's counters in the window starting at windowStart (a bucket start).
func (q *Q) AddQuotaUsage(ctx context.Context, agentID string, windowStart time.Time, u Usage) error {
	res, err := q.exec(ctx, `UPDATE quota_usage SET api_calls = api_calls + ?, runner_seconds = runner_seconds + ?, pushes = pushes + ? WHERE agent_id = ? AND window_start = ?`,
		u.APICalls, u.RunnerSeconds, u.Pushes, agentID, q.ts(windowStart))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = q.exec(ctx, `INSERT INTO quota_usage (agent_id, window_start, api_calls, runner_seconds, pushes) VALUES (?, ?, ?, ?, ?)`,
		agentID, q.ts(windowStart), u.APICalls, u.RunnerSeconds, u.Pushes)
	if err != nil && IsUniqueViolation(err) { // concurrent creator: add to its row
		return q.AddQuotaUsage(ctx, agentID, windowStart, u)
	}
	return err
}

// QuotaSince sums the Agent's usage over windows starting at or after since.
func (q *Q) QuotaSince(ctx context.Context, agentID string, since time.Time) (Usage, error) {
	var u Usage
	err := q.row(ctx, `SELECT COALESCE(SUM(api_calls), 0), COALESCE(SUM(runner_seconds), 0), COALESCE(SUM(pushes), 0) FROM quota_usage WHERE agent_id = ? AND window_start >= ?`,
		agentID, q.ts(since)).Scan(&u.APICalls, &u.RunnerSeconds, &u.Pushes)
	return u, err
}

// RecordQuotaHit notes that the Agent hit a quota and returns how many hits it has had since the cutoff.
func (q *Q) RecordQuotaHit(ctx context.Context, agentID, rule string, now, since time.Time) (int, error) {
	if _, err := q.exec(ctx, `INSERT INTO quota_hits (agent_id, rule, at) VALUES (?, ?, ?)`, agentID, rule, q.ts(now)); err != nil {
		return 0, err
	}
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM quota_hits WHERE agent_id = ? AND at >= ?`, agentID, q.ts(since)).Scan(&n)
	return n, err
}

// RunawayStreak records a Run failure fingerprint and returns the current streak of identical fingerprints.
// An empty fingerprint (a success) resets the streak.
func (q *Q) RunawayStreak(ctx context.Context, agentID, fingerprint string, now time.Time) (int, error) {
	var fp string
	var n int
	err := q.row(ctx, `SELECT fingerprint, streak FROM runaway_state WHERE agent_id = ?`, agentID).Scan(&fp, &n)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		return 0, err
	}
	switch {
	case fingerprint == "":
		n = 0
	case !missing && fp == fingerprint:
		n++
	default:
		n = 1
	}
	if missing {
		_, err = q.exec(ctx, `INSERT INTO runaway_state (agent_id, fingerprint, streak, updated_at) VALUES (?, ?, ?, ?)`, agentID, fingerprint, n, q.ts(now))
	} else {
		_, err = q.exec(ctx, `UPDATE runaway_state SET fingerprint = ?, streak = ?, updated_at = ? WHERE agent_id = ?`, fingerprint, n, q.ts(now), agentID)
	}
	return n, err
}

// ResetRunaway clears the Agent's failure streak and quota hits (on resume).
func (q *Q) ResetRunaway(ctx context.Context, agentID string) error {
	if _, err := q.exec(ctx, `DELETE FROM runaway_state WHERE agent_id = ?`, agentID); err != nil {
		return err
	}
	_, err := q.exec(ctx, `DELETE FROM quota_hits WHERE agent_id = ?`, agentID)
	return err
}

// OpenPRsAuthoredBy counts the open Pull Requests an Agent authored, across Repositories.
func (q *Q) OpenPRsAuthoredBy(ctx context.Context, agentID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM issues WHERE kind = 'pr' AND state = 'open' AND author_id = ?`, agentID).Scan(&n)
	return n, err
}

// ActiveRunsTriggeredBy counts the queued and running Runs an Agent triggered.
func (q *Q) ActiveRunsTriggeredBy(ctx context.Context, agentID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM runs WHERE trigger_actor_id = ? AND status IN ('queued', 'running')`, agentID).Scan(&n)
	return n, err
}
