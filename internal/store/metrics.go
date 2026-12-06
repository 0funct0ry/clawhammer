package store

import (
	"context"
	"time"
)

// StatusCount is a row count per status (or other label) value.
type StatusCount struct {
	Label string
	N     int64
}

func (q *Q) groupCount(ctx context.Context, query string, args ...any) ([]StatusCount, error) {
	rows, err := q.rows(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StatusCount
	for rows.Next() {
		var c StatusCount
		if err := rows.Scan(&c.Label, &c.N); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// RunStatusCounts counts Runs per status (metrics).
func (q *Q) RunStatusCounts(ctx context.Context) ([]StatusCount, error) {
	return q.groupCount(ctx, `SELECT status, COUNT(*) FROM runs GROUP BY status`)
}

// JobStatusCounts counts Jobs per status (metrics); "queued" is the queue depth.
func (q *Q) JobStatusCounts(ctx context.Context) ([]StatusCount, error) {
	return q.groupCount(ctx, `SELECT status, COUNT(*) FROM jobs GROUP BY status`)
}

// OldestQueuedJob returns when the longest-waiting queued Job was queued (zero when none waits).
func (q *Q) OldestQueuedJob(ctx context.Context) (time.Time, error) {
	var t Time
	var raw any
	if err := q.row(ctx, `SELECT MIN(queued_at) FROM jobs WHERE status = 'queued'`).Scan(&raw); err != nil {
		return time.Time{}, err
	}
	if raw == nil {
		return time.Time{}, nil
	}
	if err := t.Scan(raw); err != nil {
		return time.Time{}, err
	}
	return t.T, nil
}

// RunnersSeenSince counts Runners that sent a heartbeat after since.
func (q *Q) RunnersSeenSince(ctx context.Context, since time.Time) (int64, error) {
	var n int64
	err := q.row(ctx, `SELECT COUNT(*) FROM runners WHERE last_seen_at > ?`, q.ts(since)).Scan(&n)
	return n, err
}

// WebhookDeliveryCounts counts Webhook deliveries per status.
func (q *Q) WebhookDeliveryCounts(ctx context.Context) ([]StatusCount, error) {
	return q.groupCount(ctx, `SELECT status, COUNT(*) FROM webhook_deliveries GROUP BY status`)
}

// PolicyDenialCounts counts denied audit entries per rule.
func (q *Q) PolicyDenialCounts(ctx context.Context) ([]StatusCount, error) {
	return q.groupCount(ctx, `SELECT rule, COUNT(*) FROM audit_log WHERE decision = 'deny' GROUP BY rule`)
}

// ActiveLeaseCount counts Leases neither released nor expired at now.
func (q *Q) ActiveLeaseCount(ctx context.Context, now time.Time) (int64, error) {
	var n int64
	err := q.row(ctx, `SELECT COUNT(*) FROM leases WHERE released_at IS NULL AND expires_at > ?`, q.ts(now)).Scan(&n)
	return n, err
}

// TaskQueueDepth counts maintenance tasks waiting or running.
func (q *Q) TaskQueueDepth(ctx context.Context) (int64, error) {
	var n int64
	err := q.row(ctx, `SELECT COUNT(*) FROM tasks WHERE status IN ('queued','running')`).Scan(&n)
	return n, err
}

// ArtifactUsage totals available Artifacts and those already past their expiry.
type ArtifactUsage struct {
	Count, Bytes, ExpiredCount, ExpiredBytes int64
}

// ArtifactUsage reports Artifact storage use at now (admin Storage screen).
func (q *Q) ArtifactUsage(ctx context.Context, now time.Time) (ArtifactUsage, error) {
	var u ArtifactUsage
	err := q.row(ctx, `SELECT COUNT(*), COALESCE(SUM(size), 0),
 COALESCE(SUM(CASE WHEN expires_at IS NOT NULL AND expires_at <= ? THEN 1 ELSE 0 END), 0),
 COALESCE(SUM(CASE WHEN expires_at IS NOT NULL AND expires_at <= ? THEN size ELSE 0 END), 0)
 FROM artifacts WHERE status = 'available'`, q.ts(now), q.ts(now)).Scan(&u.Count, &u.Bytes, &u.ExpiredCount, &u.ExpiredBytes)
	return u, err
}
