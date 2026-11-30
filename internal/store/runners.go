package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Runner statuses.
const (
	RunnerOnline      = "online"
	RunnerOffline     = "offline"
	RunnerDisabled    = "disabled"
	RunnerUnavailable = "unavailable"
)

// RunnerRow is a registered Runner.
type RunnerRow struct {
	ID, Name, Kind, Executor string
	Labels                   []string
	Version, OS, Arch        string
	MaxConcurrency           int
	AllowShell               bool
	Status, StatusDetail     string
	RegisteredAt             time.Time
	LastSeenAt               *time.Time
	// Scope is site, owner or repo (M14); ScopeID is the Owner or Repository id ("" for site).
	Scope, ScopeID string
	TokenHash      string
	Disabled       bool
	Protocol       int
	CreatedBy      string
}

// OfflineAfter is how long a standalone Runner may go without a claim before it shows as offline.
const OfflineAfter = 60 * time.Second

// EffectiveStatus is the status shown to users: disabled wins; a standalone Runner that has not
// polled for OfflineAfter is offline.
func (r *RunnerRow) EffectiveStatus(now time.Time) string {
	if r.Disabled {
		return RunnerDisabled
	}
	if r.Kind == "standalone" && r.Status == RunnerOnline && (r.LastSeenAt == nil || now.Sub(*r.LastSeenAt) > OfflineAfter) {
		return RunnerOffline
	}
	return r.Status
}

const runnerAll = `id, name, kind, executor, labels, version, os, arch, max_concurrency, allow_shell, status, status_detail, registered_at, last_seen_at, scope, scope_id, token_hash, disabled, protocol, created_by`

const runnerCols = `id, name, kind, executor, labels, version, os, arch, max_concurrency, allow_shell, status, status_detail, registered_at, last_seen_at`

func scanRunner(r scanner) (*RunnerRow, error) {
	var x RunnerRow
	var labels string
	var sh, dis int
	var reg Time
	var seen NullTime
	if err := r.Scan(&x.ID, &x.Name, &x.Kind, &x.Executor, &labels, &x.Version, &x.OS, &x.Arch, &x.MaxConcurrency, &sh, &x.Status, &x.StatusDetail, &reg, &seen,
		&x.Scope, &x.ScopeID, &x.TokenHash, &dis, &x.Protocol, &x.CreatedBy); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "runner.not_found", "runner not found")
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(labels), &x.Labels)
	x.AllowShell, x.RegisteredAt, x.LastSeenAt, x.Disabled = sh != 0, reg.T, seen.T, dis != 0
	return &x, nil
}

// UpsertEmbeddedRunner creates or updates the single embedded Runner row (stable across restarts).
func (q *Q) UpsertEmbeddedRunner(ctx context.Context, x *RunnerRow, now time.Time) error {
	labels, _ := json.Marshal(x.Labels)
	var id string
	err := q.row(ctx, `SELECT id FROM runners WHERE kind = 'embedded'`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		x.ID = domain.NewID()
		_, err = q.exec(ctx, `INSERT INTO runners (`+runnerCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			x.ID, x.Name, "embedded", x.Executor, string(labels), x.Version, x.OS, x.Arch, x.MaxConcurrency, Bool(x.AllowShell), x.Status, x.StatusDetail, q.ts(now), q.ts(now))
		return err
	}
	if err != nil {
		return err
	}
	x.ID = id
	_, err = q.exec(ctx, `UPDATE runners SET name=?, executor=?, labels=?, version=?, os=?, arch=?, max_concurrency=?, allow_shell=?, status=?, status_detail=?, last_seen_at=? WHERE id=?`,
		x.Name, x.Executor, string(labels), x.Version, x.OS, x.Arch, x.MaxConcurrency, Bool(x.AllowShell), x.Status, x.StatusDetail, q.ts(now), id)
	return err
}

// SetRunnerStatus updates a Runner's status and detail.
func (q *Q) SetRunnerStatus(ctx context.Context, id, status, detail string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE runners SET status=?, status_detail=?, last_seen_at=? WHERE id=?`, status, detail, q.ts(now), id)
	return err
}

// RunnerByID loads a Runner.
func (q *Q) RunnerByID(ctx context.Context, id string) (*RunnerRow, error) {
	return scanRunner(q.row(ctx, `SELECT `+runnerAll+` FROM runners WHERE id = ?`, id))
}

// ListRunners lists every Runner.
func (q *Q) ListRunners(ctx context.Context) ([]*RunnerRow, error) {
	rs, err := q.rows(ctx, `SELECT `+runnerAll+` FROM runners ORDER BY registered_at, id`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*RunnerRow
	for rs.Next() {
		x, err := scanRunner(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rs.Err()
}

// InsertRunner stores a standalone Runner (token_hash is the SHA-256 of its bearer token).
func (q *Q) InsertRunner(ctx context.Context, x *RunnerRow, now time.Time) error {
	if x.ID == "" {
		x.ID = domain.NewID()
	}
	labels, _ := json.Marshal(x.Labels)
	if x.Protocol == 0 {
		x.Protocol = 1
	}
	x.Kind = "standalone"
	_, err := q.exec(ctx, `INSERT INTO runners (`+runnerAll+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		x.ID, x.Name, x.Kind, x.Executor, string(labels), x.Version, x.OS, x.Arch, x.MaxConcurrency, Bool(x.AllowShell), x.Status, x.StatusDetail, q.ts(now), q.ts(now),
		x.Scope, x.ScopeID, x.TokenHash, Bool(x.Disabled), x.Protocol, x.CreatedBy)
	return err
}

// RunnerByTokenHash finds the Runner owning a bearer token.
func (q *Q) RunnerByTokenHash(ctx context.Context, hash string) (*RunnerRow, error) {
	if hash == "" {
		return nil, domain.Err(domain.ErrNotFound, "runner.not_found", "runner not found")
	}
	return scanRunner(q.row(ctx, `SELECT `+runnerAll+` FROM runners WHERE token_hash = ?`, hash))
}

// RunnerReport is what a Runner says about itself with each poll.
type RunnerReport struct {
	Status, Detail, Version, Executor, OS, Arch string
	Labels                                      []string
	AllowShell                                  bool
	MaxConcurrency                              int
}

// RefreshRunner records a poll: liveness plus the Runner's own report of its state and capabilities.
func (q *Q) RefreshRunner(ctx context.Context, id string, r RunnerReport, now time.Time) error {
	l, _ := json.Marshal(r.Labels)
	_, err := q.exec(ctx, `UPDATE runners SET status=?, status_detail=?, version=?, labels=?, executor=?, allow_shell=?, max_concurrency=?, os=?, arch=?, last_seen_at=? WHERE id=?`,
		r.Status, r.Detail, r.Version, string(l), r.Executor, Bool(r.AllowShell), r.MaxConcurrency, r.OS, r.Arch, q.ts(now), id)
	return err
}

// TouchRunner records liveness only.
func (q *Q) TouchRunner(ctx context.Context, id string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE runners SET last_seen_at=? WHERE id=?`, q.ts(now), id)
	return err
}

// SetRunnerDisabled disables or enables a Runner (it keeps its token but claims nothing).
func (q *Q) SetRunnerDisabled(ctx context.Context, id string, disabled bool) error {
	_, err := q.exec(ctx, `UPDATE runners SET disabled=? WHERE id=?`, Bool(disabled), id)
	return err
}

// DeleteRunner removes a Runner (its token stops working at once).
func (q *Q) DeleteRunner(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM runners WHERE id = ?`, id)
	return err
}

func (q *Q) runnersWhere(ctx context.Context, where string, args ...any) ([]*RunnerRow, error) {
	rs, err := q.rows(ctx, `SELECT `+runnerAll+` FROM runners WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*RunnerRow
	for rs.Next() {
		x, err := scanRunner(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rs.Err()
}

// RunnersOfScope lists the Runners registered at exactly one scope.
func (q *Q) RunnersOfScope(ctx context.Context, scope, scopeID string) ([]*RunnerRow, error) {
	return q.runnersWhere(ctx, `scope = ? AND scope_id = ? ORDER BY registered_at, id`, scope, scopeID)
}

// RunnersAvailableTo lists every Runner that may take a Repository's Jobs: its own, its Owner's and the site's.
func (q *Q) RunnersAvailableTo(ctx context.Context, repoID, ownerID string) ([]*RunnerRow, error) {
	return q.runnersWhere(ctx, `(scope = 'site') OR (scope = 'owner' AND scope_id = ?) OR (scope = 'repo' AND scope_id = ?) ORDER BY registered_at, id`, ownerID, repoID)
}

// ActiveJobCountOfRunner counts a Runner's claimed and running Jobs.
func (q *Q) ActiveJobCountOfRunner(ctx context.Context, runnerID string) (n int, err error) {
	err = q.row(ctx, `SELECT COUNT(*) FROM jobs WHERE runner_id = ? AND status IN ('claimed','running')`, runnerID).Scan(&n)
	return
}

// ActiveJobsOfRunner lists a Runner's claimed and running Jobs.
func (q *Q) ActiveJobsOfRunner(ctx context.Context, runnerID string) ([]*Job, error) {
	return q.jobsWhere(ctx, `runner_id = ? AND status IN ('claimed','running') ORDER BY id`, runnerID)
}

// RegTokenRow is a Runner registration token (single use, with a TTL).
type RegTokenRow struct {
	ID, Scope, ScopeID, TokenHash, CreatedBy, RunnerID string
	CreatedAt, ExpiresAt                               time.Time
	UsedAt                                             *time.Time
}

const regCols = `id, scope, scope_id, token_hash, created_by, created_at, expires_at, used_at, runner_id`

func scanReg(r scanner) (*RegTokenRow, error) {
	var x RegTokenRow
	var c, e Time
	var u NullTime
	if err := r.Scan(&x.ID, &x.Scope, &x.ScopeID, &x.TokenHash, &x.CreatedBy, &c, &e, &u, &x.RunnerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "runner.token_not_found", "registration token not found")
		}
		return nil, err
	}
	x.CreatedAt, x.ExpiresAt, x.UsedAt = c.T, e.T, u.T
	return &x, nil
}

// InsertRegToken stores a registration token (only its hash).
func (q *Q) InsertRegToken(ctx context.Context, x *RegTokenRow, now time.Time) error {
	if x.ID == "" {
		x.ID = domain.NewID()
	}
	_, err := q.exec(ctx, `INSERT INTO runner_registration_tokens (`+regCols+`) VALUES (?,?,?,?,?,?,?,?,?)`,
		x.ID, x.Scope, x.ScopeID, x.TokenHash, x.CreatedBy, q.ts(now), q.ts(x.ExpiresAt), nil, "")
	return err
}

// RegTokenByHash finds a token by hash.
func (q *Q) RegTokenByHash(ctx context.Context, hash string) (*RegTokenRow, error) {
	return scanReg(q.row(ctx, `SELECT `+regCols+` FROM runner_registration_tokens WHERE token_hash = ?`, hash))
}

// ConsumeRegToken marks a token used; false when it was already used (single use, race-safe).
func (q *Q) ConsumeRegToken(ctx context.Context, id, runnerID string, now time.Time) (bool, error) {
	res, err := q.exec(ctx, `UPDATE runner_registration_tokens SET used_at=?, runner_id=? WHERE id=? AND used_at IS NULL`, q.ts(now), runnerID, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// RegTokensOfScope lists a scope's tokens, newest first.
func (q *Q) RegTokensOfScope(ctx context.Context, scope, scopeID string) ([]*RegTokenRow, error) {
	rs, err := q.rows(ctx, `SELECT `+regCols+` FROM runner_registration_tokens WHERE scope = ? AND scope_id = ? ORDER BY created_at DESC, id`, scope, scopeID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*RegTokenRow
	for rs.Next() {
		x, err := scanReg(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rs.Err()
}

// RegTokenByID loads a token.
func (q *Q) RegTokenByID(ctx context.Context, id string) (*RegTokenRow, error) {
	return scanReg(q.row(ctx, `SELECT `+regCols+` FROM runner_registration_tokens WHERE id = ?`, id))
}

// DeleteRegToken revokes a token.
func (q *Q) DeleteRegToken(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM runner_registration_tokens WHERE id = ?`, id)
	return err
}
