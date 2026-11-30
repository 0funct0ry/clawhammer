package store

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// FailureRow is one stored finding (M15).
type FailureRow struct {
	ID, RepoID, RunID, JobID, StepID string
	Attempt                          int
	Tool, Kind, Severity, Test       string
	Path                             string
	Line, Col, EndLine               int
	Rule, Message, Excerpt           string
	Occurrences, StepIndex           int
	LogFirst, LogLast                int
	Fingerprint                      string
	FirstSeenRun                     int
	Ord                              int
	CreatedAt                        time.Time
}

const failCols = `id, repo_id, run_id, job_id, step_id, attempt, tool, kind, severity, test, path, line, col, end_line, rule, message, excerpt, occurrences, step_index, log_first, log_last, fingerprint, first_seen_run, ord, created_at`

func scanFailure(r scanner) (*FailureRow, error) {
	var f FailureRow
	var c Time
	if err := r.Scan(&f.ID, &f.RepoID, &f.RunID, &f.JobID, &f.StepID, &f.Attempt, &f.Tool, &f.Kind, &f.Severity, &f.Test,
		&f.Path, &f.Line, &f.Col, &f.EndLine, &f.Rule, &f.Message, &f.Excerpt, &f.Occurrences, &f.StepIndex,
		&f.LogFirst, &f.LogLast, &f.Fingerprint, &f.FirstSeenRun, &f.Ord, &c); err != nil {
		return nil, err
	}
	f.CreatedAt = c.T
	return &f, nil
}

// ReplaceJobFailures deletes a Job's findings and inserts the new set (only the final attempt is kept).
func (q *Q) ReplaceJobFailures(ctx context.Context, jobID string, rows []*FailureRow, now time.Time) error {
	if _, err := q.exec(ctx, `DELETE FROM failures WHERE job_id = ?`, jobID); err != nil {
		return err
	}
	for i, f := range rows {
		if f.ID == "" {
			f.ID = domain.NewID()
		}
		f.JobID, f.CreatedAt, f.Ord = jobID, now, i
		if f.Occurrences < 1 {
			f.Occurrences = 1
		}
		if _, err := q.exec(ctx, `INSERT INTO failures (`+failCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			f.ID, f.RepoID, f.RunID, f.JobID, f.StepID, f.Attempt, f.Tool, f.Kind, f.Severity, f.Test, f.Path,
			f.Line, f.Col, f.EndLine, f.Rule, f.Message, f.Excerpt, f.Occurrences, f.StepIndex, f.LogFirst, f.LogLast,
			f.Fingerprint, f.FirstSeenRun, f.Ord, q.ts(now)); err != nil {
			return err
		}
	}
	return nil
}

func (q *Q) failureList(ctx context.Context, where string, args ...any) ([]*FailureRow, error) {
	rows, err := q.rows(ctx, `SELECT `+failCols+` FROM failures WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*FailureRow
	for rows.Next() {
		f, err := scanFailure(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// FailuresOfRun lists a Run's findings in storage order.
func (q *Q) FailuresOfRun(ctx context.Context, runID string) ([]*FailureRow, error) {
	return q.failureList(ctx, `run_id = ? ORDER BY job_id, ord`, runID)
}

// FailuresOfJob lists one Job's findings in storage order.
func (q *Q) FailuresOfJob(ctx context.Context, jobID string) ([]*FailureRow, error) {
	return q.failureList(ctx, `job_id = ? ORDER BY ord`, jobID)
}

// FailuresOfRuns lists findings that have a path for several Runs (the PR Files view).
func (q *Q) FailuresOfRuns(ctx context.Context, runIDs []string, pathPrefix string) ([]*FailureRow, error) {
	if len(runIDs) == 0 {
		return nil, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(runIDs)), ",")
	args := make([]any, 0, len(runIDs)+1)
	for _, id := range runIDs {
		args = append(args, id)
	}
	where := `run_id IN (` + ph + `) AND path <> ''`
	if pathPrefix != "" {
		where += ` AND path LIKE ?`
		args = append(args, strings.NewReplacer(`%`, ``, `_`, ``).Replace(pathPrefix)+"%")
	}
	return q.failureList(ctx, where+` ORDER BY run_id, job_id, ord`, args...)
}

// FirstSeenRuns returns, per fingerprint, the earliest Run number of the same Repository and Pipeline stem
// (not before since, same head repository) whose findings contain it. One query for the whole Job.
func (q *Q) FirstSeenRuns(ctx context.Context, repoID, stem, headRepoID string, fps []string, since time.Time) (map[string]int, error) {
	out := map[string]int{}
	if len(fps) == 0 {
		return out, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(fps)), ",")
	args := []any{repoID, stem, headRepoID, q.ts(since)}
	for _, f := range fps {
		args = append(args, f)
	}
	rows, err := q.rows(ctx, `SELECT f.fingerprint, MIN(r.number) FROM failures f JOIN runs r ON r.id = f.run_id
 WHERE f.repo_id = ? AND r.pipeline_stem = ? AND r.head_repo_id = ? AND f.created_at >= ? AND f.fingerprint IN (`+ph+`)
 GROUP BY f.fingerprint`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var fp string
		var n int
		if err := rows.Scan(&fp, &n); err != nil {
			return nil, err
		}
		out[fp] = n
	}
	return out, rows.Err()
}
