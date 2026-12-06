package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const trajCols = `id, repo_id, pr_number, run_number, agent, client, model, started_at, uploaded_by, summary, bytes, created_at`

// ReplaceTrajectory stores a Trajectory, replacing any earlier one on the same PR or Run.
func (q *Q) ReplaceTrajectory(ctx context.Context, t *domain.Trajectory) error {
	sum, err := json.Marshal(t.Summary)
	if err != nil {
		return err
	}
	steps, err := json.Marshal(t.Steps)
	if err != nil {
		return err
	}
	if t.PRNumber > 0 {
		if _, err := q.exec(ctx, `DELETE FROM trajectories WHERE repo_id = ? AND pr_number = ?`, t.RepoID, t.PRNumber); err != nil {
			return err
		}
	}
	if t.RunNumber > 0 {
		if _, err := q.exec(ctx, `DELETE FROM trajectories WHERE repo_id = ? AND run_number = ?`, t.RepoID, t.RunNumber); err != nil {
			return err
		}
	}
	var started any
	if t.StartedAt != nil {
		started = q.ts(*t.StartedAt)
	}
	_, err = q.exec(ctx, `INSERT INTO trajectories (id, repo_id, pr_number, run_number, agent, client, model, started_at, uploaded_by, summary, steps, bytes, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.RepoID, t.PRNumber, t.RunNumber, t.Agent, t.Client, t.Model, started, t.UploadedBy, string(sum), string(steps), t.Bytes, q.ts(t.CreatedAt))
	return err
}

// TrajectoryFor loads the Trajectory attached to a PR (pr>0) or a Run (run>0), with its steps, or nil.
func (q *Q) TrajectoryFor(ctx context.Context, repoID string, pr, run int) (*domain.Trajectory, error) {
	col, n := "pr_number", pr
	if run > 0 {
		col, n = "run_number", run
	}
	var steps string
	row := q.row(ctx, `SELECT `+trajCols+`, steps FROM trajectories WHERE repo_id = ? AND `+col+` = ?`, repoID, n)
	var t domain.Trajectory
	var sum string
	var created Time
	var startAny any
	err := row.Scan(&t.ID, &t.RepoID, &t.PRNumber, &t.RunNumber, &t.Agent, &t.Client, &t.Model, &startAny, &t.UploadedBy, &sum, &t.Bytes, &created, &steps)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(sum), &t.Summary); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(steps), &t.Steps); err != nil {
		return nil, err
	}
	t.CreatedAt = created.T
	if startAny != nil {
		var s Time
		if err := s.Scan(startAny); err != nil {
			return nil, err
		}
		v := s.T
		t.StartedAt = &v
	}
	return &t, nil
}
