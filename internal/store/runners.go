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
}

const runnerCols = `id, name, kind, executor, labels, version, os, arch, max_concurrency, allow_shell, status, status_detail, registered_at, last_seen_at`

func scanRunner(r scanner) (*RunnerRow, error) {
	var x RunnerRow
	var labels string
	var sh int
	var reg Time
	var seen NullTime
	if err := r.Scan(&x.ID, &x.Name, &x.Kind, &x.Executor, &labels, &x.Version, &x.OS, &x.Arch, &x.MaxConcurrency, &sh, &x.Status, &x.StatusDetail, &reg, &seen); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "runner.not_found", "runner not found")
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(labels), &x.Labels)
	x.AllowShell, x.RegisteredAt, x.LastSeenAt = sh != 0, reg.T, seen.T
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
	return scanRunner(q.row(ctx, `SELECT `+runnerCols+` FROM runners WHERE id = ?`, id))
}

// ListRunners lists every Runner.
func (q *Q) ListRunners(ctx context.Context) ([]*RunnerRow, error) {
	rs, err := q.rows(ctx, `SELECT `+runnerCols+` FROM runners ORDER BY registered_at, id`)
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
