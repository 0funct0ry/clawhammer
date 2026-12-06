package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const planCols = `pl.id, pl.repo_id, pl.number, pl.revision, pl.status, pl.author_id, COALESCE(p.slug, ''), pl.doc, pl.decided_by, pl.decision_note, pl.auto_approved, pl.created_at, pl.decided_at`
const planFrom = ` FROM plans pl LEFT JOIN principals p ON p.id = pl.author_id `

func scanPlan(r scanner) (*domain.Plan, error) {
	var pl domain.Plan
	var doc string
	var auto int
	var created Time
	var decAny any
	if err := r.Scan(&pl.ID, &pl.RepoID, &pl.Number, &pl.Revision, &pl.Status, &pl.AuthorID, &pl.Author, &doc, &pl.DecidedBy, &pl.DecisionNote, &auto, &created, &decAny); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(doc), &pl.Doc); err != nil {
		return nil, err
	}
	pl.AutoApproved = auto != 0
	pl.CreatedAt = created.T
	if decAny != nil {
		var d Time
		if err := d.Scan(decAny); err != nil {
			return nil, err
		}
		t := d.T
		pl.DecidedAt = &t
	}
	return &pl, nil
}

// InsertPlan stores a new Plan revision.
func (q *Q) InsertPlan(ctx context.Context, pl *domain.Plan) error {
	doc, err := json.Marshal(pl.Doc)
	if err != nil {
		return err
	}
	auto := 0
	if pl.AutoApproved {
		auto = 1
	}
	var decided any
	if pl.DecidedAt != nil {
		decided = q.ts(*pl.DecidedAt)
	}
	_, err = q.exec(ctx, `INSERT INTO plans (id, repo_id, number, revision, status, author_id, doc, decided_by, decision_note, auto_approved, created_at, decided_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		pl.ID, pl.RepoID, pl.Number, pl.Revision, pl.Status, pl.AuthorID, string(doc), pl.DecidedBy, pl.DecisionNote, auto, q.ts(pl.CreatedAt), decided)
	return err
}

// GetPlan loads a Plan revision by ID in a Repository, or nil.
func (q *Q) GetPlan(ctx context.Context, repoID, id string) (*domain.Plan, error) {
	pl, err := scanPlan(q.row(ctx, `SELECT `+planCols+planFrom+`WHERE pl.repo_id = ? AND pl.id = ?`, repoID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return pl, err
}

// LatestPlan returns the newest revision for an Issue or PR number, or nil.
func (q *Q) LatestPlan(ctx context.Context, repoID string, number int) (*domain.Plan, error) {
	pl, err := scanPlan(q.row(ctx, `SELECT `+planCols+planFrom+`WHERE pl.repo_id = ? AND pl.number = ? ORDER BY pl.revision DESC LIMIT 1`, repoID, number))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return pl, err
}

// PlanRevisions lists every revision for a number, oldest first.
func (q *Q) PlanRevisions(ctx context.Context, repoID string, number int) ([]*domain.Plan, error) {
	return q.queryPlans(ctx, `WHERE pl.repo_id = ? AND pl.number = ? ORDER BY pl.revision`, repoID, number)
}

// PlansAwaitingDecision lists the latest-revision Plans still in the proposed state across the given Repositories.
func (q *Q) PlansAwaitingDecision(ctx context.Context, repoIDs []string) ([]*domain.Plan, error) {
	var out []*domain.Plan
	for _, id := range repoIDs {
		ps, err := q.queryPlans(ctx, `WHERE pl.repo_id = ? AND pl.status = 'proposed' ORDER BY pl.created_at DESC`, id)
		if err != nil {
			return nil, err
		}
		out = append(out, ps...)
	}
	return out, nil
}

// SetPlanStatus records a decision or supersession. It reports false when the Plan was not in fromStatus.
func (q *Q) SetPlanStatus(ctx context.Context, id, fromStatus, status, by, note string, auto bool, now time.Time) (bool, error) {
	a := 0
	if auto {
		a = 1
	}
	res, err := q.exec(ctx, `UPDATE plans SET status = ?, decided_by = ?, decision_note = ?, auto_approved = ?, decided_at = ? WHERE id = ? AND status = ?`,
		status, by, note, a, q.ts(now), id, fromStatus)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (q *Q) queryPlans(ctx context.Context, tail string, args ...any) ([]*domain.Plan, error) {
	rows, err := q.rows(ctx, `SELECT `+planCols+planFrom+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Plan
	for rows.Next() {
		pl, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, pl)
	}
	return out, rows.Err()
}
