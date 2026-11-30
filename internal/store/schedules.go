package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// ScheduleRow is one `on.schedule` entry of a Pipeline registered for firing.
type ScheduleRow struct {
	ID, RepoID, PipelineID, Stem string
	EntryIndex                   int
	Cron, Timezone, Branch, Ref  string
	NextAt, LastFiredAt          *time.Time
	LastRunID                    string
}

const schedCols = `id, repo_id, pipeline_id, pipeline_stem, entry_index, cron, timezone, branch, ref, next_at, last_fired_at, last_run_id`

func scanSchedule(r scanner) (*ScheduleRow, error) {
	var s ScheduleRow
	var n, l NullTime
	if err := r.Scan(&s.ID, &s.RepoID, &s.PipelineID, &s.Stem, &s.EntryIndex, &s.Cron, &s.Timezone, &s.Branch, &s.Ref, &n, &l, &s.LastRunID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "schedule.not_found", "schedule entry not found")
		}
		return nil, err
	}
	s.NextAt, s.LastFiredAt = n.T, l.T
	return &s, nil
}

func (q *Q) scheduleList(ctx context.Context, where string, args ...any) ([]*ScheduleRow, error) {
	rows, err := q.rows(ctx, `SELECT `+schedCols+` FROM schedules WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ScheduleRow
	for rows.Next() {
		s, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SchedulesOfRepo lists a Repository's entries ordered by Pipeline and entry.
func (q *Q) SchedulesOfRepo(ctx context.Context, repoID string) ([]*ScheduleRow, error) {
	return q.scheduleList(ctx, `repo_id = ? ORDER BY pipeline_stem, entry_index`, repoID)
}

// ScheduleByEntry loads one entry.
func (q *Q) ScheduleByEntry(ctx context.Context, repoID, stem string, idx int) (*ScheduleRow, error) {
	return scanSchedule(q.row(ctx, `SELECT `+schedCols+` FROM schedules WHERE repo_id=? AND pipeline_stem=? AND entry_index=?`, repoID, stem, idx))
}

// DueSchedules lists entries whose next_at has passed, oldest first.
func (q *Q) DueSchedules(ctx context.Context, now time.Time, limit int) ([]*ScheduleRow, error) {
	return q.scheduleList(ctx, `next_at IS NOT NULL AND next_at <= ? ORDER BY next_at, id LIMIT ?`, q.ts(now), limit)
}

// SyncSchedules makes the Repository's rows for the given Pipeline stems equal to want. A row
// whose (cron, timezone, branch) is unchanged keeps its id and next_at; rows of those stems that
// are no longer wanted are deleted. Rows of other stems (e.g. invalid Pipelines) are untouched.
func (q *Q) SyncSchedules(ctx context.Context, repoID string, stems []string, want []*ScheduleRow) error {
	for _, stem := range stems {
		have, err := q.scheduleList(ctx, `repo_id = ? AND pipeline_stem = ?`, repoID, stem)
		if err != nil {
			return err
		}
		byIdx := map[int]*ScheduleRow{}
		for _, h := range have {
			byIdx[h.EntryIndex] = h
		}
		keep := map[int]bool{}
		for _, w := range want {
			if w.Stem != stem {
				continue
			}
			keep[w.EntryIndex] = true
			var next any
			if w.NextAt != nil {
				next = q.ts(*w.NextAt)
			}
			if h := byIdx[w.EntryIndex]; h != nil {
				if h.Cron == w.Cron && h.Timezone == w.Timezone && h.Branch == w.Branch {
					continue // unchanged: keep next_at
				}
				if _, err := q.exec(ctx, `UPDATE schedules SET cron=?, timezone=?, branch=?, ref=?, next_at=? WHERE id=?`, w.Cron, w.Timezone, w.Branch, w.Ref, next, h.ID); err != nil {
					return err
				}
				continue
			}
			w.ID = domain.NewID()
			if _, err := q.exec(ctx, `INSERT INTO schedules (`+schedCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
				w.ID, repoID, stem, stem, w.EntryIndex, w.Cron, w.Timezone, w.Branch, w.Ref, next, nil, ""); err != nil {
				return err
			}
		}
		for _, h := range have {
			if !keep[h.EntryIndex] {
				if _, err := q.exec(ctx, `DELETE FROM schedules WHERE id = ?`, h.ID); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// DeleteSchedulesExcept removes rows of Pipelines no longer in the index.
func (q *Q) DeleteSchedulesExcept(ctx context.Context, repoID string, stems []string) error {
	rows, err := q.SchedulesOfRepo(ctx, repoID)
	if err != nil {
		return err
	}
	live := map[string]bool{}
	for _, s := range stems {
		live[s] = true
	}
	for _, r := range rows {
		if !live[r.Stem] {
			if _, err := q.exec(ctx, `DELETE FROM schedules WHERE id = ?`, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// AdvanceSchedule records a firing (or a skip) and the next due time.
func (q *Q) AdvanceSchedule(ctx context.Context, id string, next time.Time, firedAt *time.Time, runID string) error {
	var n, f any
	if !next.IsZero() {
		n = q.ts(next)
	}
	if firedAt != nil {
		f = q.ts(*firedAt)
		_, err := q.exec(ctx, `UPDATE schedules SET next_at=?, last_fired_at=?, last_run_id=? WHERE id=?`, n, f, runID, id)
		return err
	}
	_, err := q.exec(ctx, `UPDATE schedules SET next_at=? WHERE id=?`, n, id)
	return err
}

// SetScheduleRun records the Run of a manual "Run now" without touching next_at.
func (q *Q) SetScheduleRun(ctx context.Context, id string, at time.Time, runID string) error {
	_, err := q.exec(ctx, `UPDATE schedules SET last_fired_at=?, last_run_id=? WHERE id=?`, q.ts(at), runID, id)
	return err
}
