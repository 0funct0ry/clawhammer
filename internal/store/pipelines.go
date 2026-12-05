package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// PipelineRow is one indexed Pipeline file of a Repository's default branch.
type PipelineRow struct {
	ID            string
	RepoID        string
	Path          string
	Stem          string
	Name          string
	Format        string
	LastParsedSHA string
	BlobSHA       string
	LastError     string
	Triggers      string // JSON array of trigger kinds
	JobCount      int
	Errors        string // JSON array of diagnostics
	Warnings      string // JSON array of diagnostics
	ParsedAt      time.Time
	DeletedAt     *time.Time
}

const pipelineCols = `id, repo_id, path, stem, name, format, last_parsed_sha, blob_sha, last_error, triggers, job_count, errors, warnings, parsed_at, deleted_at`

func scanPipeline(r interface{ Scan(...any) error }) (*PipelineRow, error) {
	var p PipelineRow
	var parsed Time
	var del NullTime
	if err := r.Scan(&p.ID, &p.RepoID, &p.Path, &p.Stem, &p.Name, &p.Format, &p.LastParsedSHA, &p.BlobSHA, &p.LastError,
		&p.Triggers, &p.JobCount, &p.Errors, &p.Warnings, &parsed, &del); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "pipeline.not_found", "pipeline not found")
		}
		return nil, err
	}
	p.ParsedAt, p.DeletedAt = parsed.T, del.T
	return &p, nil
}

// UpsertPipeline inserts or updates the row for (repo, path) and revives it when it was hidden.
func (q *Q) UpsertPipeline(ctx context.Context, p *PipelineRow) error {
	if p.ID == "" {
		p.ID = domain.NewID()
	}
	_, err := q.exec(ctx, `INSERT INTO pipelines (`+pipelineCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)
 ON CONFLICT (repo_id, path) DO UPDATE SET stem = excluded.stem, name = excluded.name, format = excluded.format,
  last_parsed_sha = excluded.last_parsed_sha, blob_sha = excluded.blob_sha, last_error = excluded.last_error,
  triggers = excluded.triggers, job_count = excluded.job_count, errors = excluded.errors, warnings = excluded.warnings,
  parsed_at = excluded.parsed_at, deleted_at = NULL`,
		p.ID, p.RepoID, p.Path, p.Stem, p.Name, p.Format, p.LastParsedSHA, p.BlobSHA, p.LastError, p.Triggers, p.JobCount, p.Errors, p.Warnings, q.ts(p.ParsedAt))
	return err
}

// HidePipelinesExcept hides (soft-deletes) rows whose path is not in keep. Rows stay so
// Run history keeps valid references; a file that reappears revives its row.
func (q *Q) HidePipelinesExcept(ctx context.Context, repoID string, keep []string, now time.Time) error {
	query := `UPDATE pipelines SET deleted_at = ? WHERE repo_id = ? AND deleted_at IS NULL`
	args := []any{q.ts(now), repoID}
	if len(keep) > 0 {
		query += ` AND path NOT IN (` + strings.TrimSuffix(strings.Repeat("?,", len(keep)), ",") + `)`
		for _, k := range keep {
			args = append(args, k)
		}
	}
	_, err := q.exec(ctx, query, args...)
	return err
}

// ListPipelines lists the visible Pipelines of a Repository ordered by path.
func (q *Q) ListPipelines(ctx context.Context, repoID string) ([]*PipelineRow, error) {
	order := "path"
	if q.s.Dialect == Postgres {
		order = `path COLLATE "C"` // byte order, as SQLite does
	}
	rs, err := q.rows(ctx, `SELECT `+pipelineCols+` FROM pipelines WHERE repo_id = ? AND deleted_at IS NULL ORDER BY `+order, repoID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*PipelineRow
	for rs.Next() {
		p, err := scanPipeline(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rs.Err()
}

// PipelineByStem loads a visible Pipeline by its stem.
func (q *Q) PipelineByStem(ctx context.Context, repoID, stem string) (*PipelineRow, error) {
	return scanPipeline(q.row(ctx, `SELECT `+pipelineCols+` FROM pipelines WHERE repo_id = ? AND stem = ? AND deleted_at IS NULL ORDER BY path LIMIT 1`, repoID, stem))
}

// SetPipelineIndex records the default-branch commit the index reflects.
func (q *Q) SetPipelineIndex(ctx context.Context, repoID, sha string, now time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO pipeline_index (repo_id, sha, parsed_at) VALUES (?, ?, ?)
 ON CONFLICT (repo_id) DO UPDATE SET sha = excluded.sha, parsed_at = excluded.parsed_at`, repoID, sha, q.ts(now))
	return err
}

// PipelineIndexSHA returns the commit the index reflects ("" when never indexed).
func (q *Q) PipelineIndexSHA(ctx context.Context, repoID string) (string, error) {
	var sha string
	err := q.row(ctx, `SELECT sha FROM pipeline_index WHERE repo_id = ?`, repoID).Scan(&sha)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return sha, err
}

// ReposWithoutPipelineIndex lists live Repositories that were never indexed, for the startup backfill.
func (q *Q) ReposWithoutPipelineIndex(ctx context.Context, limit int) ([]*domain.Repo, error) {
	rs, err := q.rows(ctx, repoSelect+` WHERE r.deleted_at IS NULL AND r.pushed_at IS NOT NULL AND NOT EXISTS (SELECT 1 FROM pipeline_index i WHERE i.repo_id = r.id) ORDER BY r.created_at, r.id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*domain.Repo
	for rs.Next() {
		r, err := scanRepo(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// Commit status states.
const (
	StatusPending = "pending"
	StatusSuccess = "success"
	StatusFailure = "failure"
	StatusError   = "error"
)

// CommitStatus is one status report on a commit; the latest row per (sha, context) wins.
type CommitStatus struct {
	ID          string    `json:"id"`
	SHA         string    `json:"sha"`
	Context     string    `json:"context"`
	State       string    `json:"state"`
	Description string    `json:"description"`
	TargetURL   string    `json:"target_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// InsertCommitStatus appends a status (description is cut to 140 characters).
func (q *Q) InsertCommitStatus(ctx context.Context, repoID string, s CommitStatus, creatorID string, now time.Time) error {
	if r := []rune(s.Description); len(r) > 140 {
		s.Description = string(r[:140])
	}
	var creator any
	if creatorID != "" {
		creator = creatorID
	}
	_, err := q.exec(ctx, `INSERT INTO commit_statuses (id, repo_id, sha, context, state, description, target_url, creator_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		domain.NewID(), repoID, s.SHA, s.Context, s.State, s.Description, s.TargetURL, creator, q.ts(now))
	return err
}

const latestStatus = `s.id = (SELECT s2.id FROM commit_statuses s2 WHERE s2.repo_id = s.repo_id AND s2.sha = s.sha AND s2.context = s.context ORDER BY s2.created_at DESC, s2.id DESC LIMIT 1)`

// LatestStatuses returns the newest status of every context on a commit.
func (q *Q) LatestStatuses(ctx context.Context, repoID, sha string) ([]CommitStatus, error) {
	rs, err := q.rows(ctx, `SELECT s.id, s.sha, s.context, s.state, s.description, s.target_url, s.created_at FROM commit_statuses s WHERE s.repo_id = ? AND s.sha = ? AND `+latestStatus+` ORDER BY s.context`, repoID, sha)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []CommitStatus{}
	for rs.Next() {
		var c CommitStatus
		var t Time
		if err := rs.Scan(&c.ID, &c.SHA, &c.Context, &c.State, &c.Description, &c.TargetURL, &t); err != nil {
			return nil, err
		}
		c.CreatedAt = t.T
		out = append(out, c)
	}
	return out, rs.Err()
}

// Rollup combines states: any failure or error is failure; else any pending is pending; else success; none is "".
func Rollup(states []string) string {
	res := ""
	for _, s := range states {
		switch s {
		case StatusFailure, StatusError:
			return StatusFailure
		case StatusPending:
			res = StatusPending
		case StatusSuccess:
			if res == "" {
				res = StatusSuccess
			}
		}
	}
	return res
}

// StatusRollups returns the rolled-up state per commit for a page of commits, in one query.
func (q *Q) StatusRollups(ctx context.Context, repoID string, shas []string) (map[string]string, error) {
	out := map[string]string{}
	if len(shas) == 0 {
		return out, nil
	}
	args := []any{repoID}
	for _, s := range shas {
		args = append(args, s)
	}
	rs, err := q.rows(ctx, `SELECT s.sha, s.state FROM commit_statuses s WHERE s.repo_id = ? AND s.sha IN (`+strings.TrimSuffix(strings.Repeat("?,", len(shas)), ",")+`) AND `+latestStatus, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	by := map[string][]string{}
	for rs.Next() {
		var sha, st string
		if err := rs.Scan(&sha, &st); err != nil {
			return nil, err
		}
		by[sha] = append(by[sha], st)
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	for sha, st := range by {
		out[sha] = Rollup(st)
	}
	return out, nil
}
