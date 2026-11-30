package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// IdempotencyRecord is a stored POST outcome keyed by (principal, Idempotency-Key).
type IdempotencyRecord struct {
	BodyHash string
	Status   int // 0 = still running
	Response string
	Header   string // content type
}

// IdempotencyBegin reserves (principal, key). When a live record already exists it is returned with existed=true;
// records older than ttl are replaced.
func (q *Q) IdempotencyBegin(ctx context.Context, principalID, key, method, path, bodyHash string, now time.Time, ttl time.Duration) (rec IdempotencyRecord, existed bool, err error) {
	if _, err = q.exec(ctx, `DELETE FROM idempotency_keys WHERE principal_id = ? AND key = ? AND created_at < ?`, principalID, key, q.ts(now.Add(-ttl))); err != nil {
		return
	}
	err = q.row(ctx, `SELECT body_hash, status, response FROM idempotency_keys WHERE principal_id = ? AND key = ?`, principalID, key).Scan(&rec.BodyHash, &rec.Status, &rec.Response)
	if err == nil {
		return rec, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return
	}
	r, err := q.exec(ctx, `INSERT INTO idempotency_keys (principal_id, key, method, path, body_hash, status, response, created_at) VALUES (?,?,?,?,?,0,'',?) ON CONFLICT DO NOTHING`,
		principalID, key, method, path, bodyHash, q.ts(now))
	if err != nil {
		return
	}
	if n, _ := r.RowsAffected(); n == 0 { // lost a race with a concurrent identical request
		return IdempotencyRecord{BodyHash: bodyHash}, true, nil
	}
	return rec, false, nil
}

// IdempotencyFinish stores the outcome (status, content type and body) of a reserved key.
func (q *Q) IdempotencyFinish(ctx context.Context, principalID, key string, status int, contentType, body string) error {
	_, err := q.exec(ctx, `UPDATE idempotency_keys SET status = ?, response = ? WHERE principal_id = ? AND key = ?`, status, contentType+"\n"+body, principalID, key)
	return err
}

// IdempotencyForget removes a reservation (the request failed in a way that must stay retryable).
func (q *Q) IdempotencyForget(ctx context.Context, principalID, key string) error {
	_, err := q.exec(ctx, `DELETE FROM idempotency_keys WHERE principal_id = ? AND key = ?`, principalID, key)
	return err
}

// SweepIdempotency deletes records older than cutoff.
func (q *Q) SweepIdempotency(ctx context.Context, cutoff time.Time) (int64, error) {
	r, err := q.exec(ctx, `DELETE FROM idempotency_keys WHERE created_at < ?`, q.ts(cutoff))
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
