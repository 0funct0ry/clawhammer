package store

import (
	"context"
	"database/sql"
	"time"
)

// Event is one outbox row as read by the bus, SSE, Webhooks and notifications (M16).
type Event struct {
	Seq        int64
	ID, Type   string
	OwnerID    string
	RepoID     string
	ActorID    string
	Payload    string
	Visibility string
	CreatedAt  time.Time
}

const eventCols = `seq, id, type, owner_id, repo_id, actor_id, payload, visibility, created_at`

func scanEvents(rs *sql.Rows) ([]Event, error) {
	defer rs.Close()
	var out []Event
	for rs.Next() {
		var e Event
		var owner, repo, actor sql.NullString
		var ts Time
		if err := rs.Scan(&e.Seq, &e.ID, &e.Type, &owner, &repo, &actor, &e.Payload, &e.Visibility, &ts); err != nil {
			return nil, err
		}
		e.OwnerID, e.RepoID, e.ActorID, e.CreatedAt = owner.String, repo.String, actor.String, ts.T
		out = append(out, e)
	}
	return out, rs.Err()
}

// EventsSinceSeq returns Events with seq > after, oldest first.
func (q *Q) EventsSinceSeq(ctx context.Context, after int64, limit int) ([]Event, error) {
	rs, err := q.rows(ctx, `SELECT `+eventCols+` FROM events WHERE seq > ? ORDER BY seq LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	return scanEvents(rs)
}

// EventSeqByID returns the seq of an Event id; ok is false when it is unknown (e.g. swept).
func (q *Q) EventSeqByID(ctx context.Context, id string) (int64, bool, error) {
	var seq int64
	err := q.row(ctx, `SELECT seq FROM events WHERE id = ?`, id).Scan(&seq)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	return seq, err == nil, err
}

// OldestEventSeq returns the lowest retained seq (0 when the outbox is empty).
func (q *Q) OldestEventSeq(ctx context.Context) (int64, error) {
	var n sql.NullInt64
	err := q.row(ctx, `SELECT MIN(seq) FROM events`).Scan(&n)
	return n.Int64, err
}

// MaxEventSeq returns the highest seq (0 when empty).
func (q *Q) MaxEventSeq(ctx context.Context) (int64, error) {
	var n sql.NullInt64
	err := q.row(ctx, `SELECT MAX(seq) FROM events`).Scan(&n)
	return n.Int64, err
}

// FirstEventSeqSince returns the lowest seq with created_at >= t (0 when none).
func (q *Q) FirstEventSeqSince(ctx context.Context, t time.Time) (int64, error) {
	var n sql.NullInt64
	err := q.row(ctx, `SELECT MIN(seq) FROM events WHERE created_at >= ?`, q.ts(t)).Scan(&n)
	return n.Int64, err
}

// SweepEvents deletes Events older than cutoff and returns how many went.
func (q *Q) SweepEvents(ctx context.Context, cutoff time.Time) (int64, error) {
	r, err := q.exec(ctx, `DELETE FROM events WHERE created_at < ?`, q.ts(cutoff))
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
