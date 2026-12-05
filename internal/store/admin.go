package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// ListAllRepos lists every live Repository, newest first (site administration).
func (q *Q) ListAllRepos(ctx context.Context) ([]*domain.Repo, error) {
	rows, err := q.rows(ctx, repoSelect+` WHERE r.deleted_at IS NULL ORDER BY r.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.Repo{}
	for rows.Next() {
		r, err := scanRepo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// OrgMemberCounts maps Organization ID to its number of members.
func (q *Q) OrgMemberCounts(ctx context.Context) (map[string]int, error) {
	rows, err := q.rows(ctx, `SELECT org_id, COUNT(*) FROM org_members GROUP BY org_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// Counts holds instance-wide totals for the admin dashboard.
type Counts struct {
	Users, Orgs, Repos, Issues, Pulls, Sessions int
}

// InstanceCounts returns instance-wide totals.
func (q *Q) InstanceCounts(ctx context.Context, now time.Time) (Counts, error) {
	var c Counts
	err := q.row(ctx, `SELECT
 (SELECT COUNT(*) FROM users),
 (SELECT COUNT(*) FROM orgs),
 (SELECT COUNT(*) FROM repos WHERE deleted_at IS NULL),
 (SELECT COUNT(*) FROM issues WHERE kind = 'issue'),
 (SELECT COUNT(*) FROM issues WHERE kind = 'pr'),
 (SELECT COUNT(*) FROM sessions WHERE expires_at > ?)`, q.ts(now)).Scan(&c.Users, &c.Orgs, &c.Repos, &c.Issues, &c.Pulls, &c.Sessions)
	return c, err
}

// AuditRow is one audit_log entry with the actor's and Sponsor's names resolved.
type AuditRow struct {
	ID         string    `json:"id"`
	Actor      string    `json:"actor"`
	OnBehalfOf string    `json:"on_behalf_of,omitempty"`
	Action     string    `json:"action"`
	Subject    string    `json:"subject"`
	Decision   string    `json:"decision"`
	Rule       string    `json:"rule"`
	IP         string    `json:"ip"`
	At         time.Time `json:"at"`
}

const auditSelect = `SELECT a.id, COALESCE(p.slug, ''), COALESCE(bp.slug, ''), a.action, a.subject, a.decision, a.rule, a.ip, a.at
 FROM audit_log a LEFT JOIN principals p ON p.id = a.actor_id LEFT JOIN principals bp ON bp.id = a.on_behalf_of`

func (q *Q) auditQuery(ctx context.Context, f AuditFilter, scope string, scopeArgs []any, limit, offset int) ([]AuditRow, error) {
	cl, args := f.where(q)
	var parts []string
	var all []any
	if scope != "" {
		parts, all = append(parts, "("+scope+")"), append(all, scopeArgs...)
	}
	if cl != "" {
		parts, all = append(parts, cl), append(all, args...)
	}
	query := auditSelect
	if len(parts) > 0 {
		query += " WHERE " + strings.Join(parts, " AND ")
	}
	rows, err := q.rows(ctx, query+` ORDER BY a.at DESC, a.id DESC LIMIT ? OFFSET ?`, append(all, limit, offset)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditRow{}
	for rows.Next() {
		var r AuditRow
		var at Time
		if err := rows.Scan(&r.ID, &r.Actor, &r.OnBehalfOf, &r.Action, &r.Subject, &r.Decision, &r.Rule, &r.IP, &at); err != nil {
			return nil, err
		}
		r.At = at.T
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListAudit lists audit entries newest first, filtered, with a limit and offset.
func (q *Q) ListAudit(ctx context.Context, f AuditFilter, limit, offset int) ([]AuditRow, error) {
	return q.auditQuery(ctx, f, "", nil, limit, offset)
}

// ListAuditForOrg lists the audit entries of one Organization (and of its Repositories), newest first.
func (q *Q) ListAuditForOrg(ctx context.Context, orgID, slug string, f AuditFilter, limit, offset int) ([]AuditRow, error) {
	return q.auditQuery(ctx, f, `a.org_id = ? OR a.subject = ? OR a.subject LIKE ?`, []any{orgID, slug, slug + "/%"}, limit, offset)
}

// Task is a row of the tasks table (background maintenance work).
type Task struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	Result    string    `json:"result"`
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InsertTask records a queued task.
func (q *Q) InsertTask(ctx context.Context, id, kind string, now time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO tasks (id, kind, payload, status, run_at, created_at, updated_at) VALUES (?, ?, '{}', 'queued', ?, ?, ?)`, id, kind, q.ts(now), q.ts(now), q.ts(now))
	return err
}

// UpdateTask sets a task's status, result (stored in payload) and error.
func (q *Q) UpdateTask(ctx context.Context, id, status, result, errText string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE tasks SET status = ?, payload = ?, last_error = ?, attempts = attempts + 1, updated_at = ? WHERE id = ?`, status, result, errText, q.ts(now), id)
	return err
}

// ListTasks lists tasks of the given kinds, newest first.
func (q *Q) ListTasks(ctx context.Context, limit int) ([]Task, error) {
	rows, err := q.rows(ctx, `SELECT id, kind, status, payload, last_error, created_at, updated_at FROM tasks ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var t Task
		var c, u Time
		if err := rows.Scan(&t.ID, &t.Kind, &t.Status, &t.Result, &t.Error, &c, &u); err != nil {
			return nil, err
		}
		t.CreatedAt, t.UpdatedAt = c.T, u.T
		out = append(out, t)
	}
	return out, rows.Err()
}

// TaskByID loads one task.
func (q *Q) TaskByID(ctx context.Context, id string) (*Task, error) {
	var t Task
	var c, u Time
	err := q.row(ctx, `SELECT id, kind, status, payload, last_error, created_at, updated_at FROM tasks WHERE id = ?`, id).Scan(&t.ID, &t.Kind, &t.Status, &t.Result, &t.Error, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.ErrNotFound, "task.not_found", "no such task")
	}
	t.CreatedAt, t.UpdatedAt = c.T, u.T
	return &t, err
}

// SSHKeyCount counts stored SSH keys and how many have no fingerprint.
func (q *Q) SSHKeyCount(ctx context.Context) (total, missing int, err error) {
	err = q.row(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN fingerprint = '' THEN 1 ELSE 0 END), 0) FROM ssh_keys`).Scan(&total, &missing)
	return
}

// AllRepoKeys returns (owner ID, repository ID) of every Repository row, including soft-deleted ones, so
// storage sweeps never remove data a row still points at.
func (q *Q) AllRepoKeys(ctx context.Context) ([][2]string, error) {
	rows, err := q.rows(ctx, `SELECT owner_id, id FROM repos`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var k [2]string
		if err := rows.Scan(&k[0], &k[1]); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
