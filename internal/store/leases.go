package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const leaseCols = `l.id, l.repo_id, l.holder_id, COALESCE(p.slug, ''), l.target_kind, l.target, l.purpose, l.acquired_at, l.expires_at, l.renew_count, l.released_at, l.released_reason`
const leaseFrom = ` FROM leases l LEFT JOIN principals p ON p.id = l.holder_id `

func scanLease(r scanner) (*domain.Lease, error) {
	var l domain.Lease
	var acq, exp Time
	var relT Time
	var relAny any
	if err := r.Scan(&l.ID, &l.RepoID, &l.HolderID, &l.Holder, &l.TargetKind, &l.Target, &l.Purpose, &acq, &exp, &l.RenewCount, &relAny, &l.ReleasedReason); err != nil {
		return nil, err
	}
	l.AcquiredAt, l.ExpiresAt = acq.T, exp.T
	if relAny != nil {
		if err := relT.Scan(relAny); err != nil {
			return nil, err
		}
		t := relT.T
		l.ReleasedAt = &t
	}
	return &l, nil
}

// InsertLease stores a new Lease.
func (q *Q) InsertLease(ctx context.Context, l *domain.Lease) error {
	_, err := q.exec(ctx, `INSERT INTO leases (id, repo_id, holder_id, target_kind, target, purpose, acquired_at, expires_at, renew_count) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		l.ID, l.RepoID, l.HolderID, l.TargetKind, l.Target, l.Purpose, q.ts(l.AcquiredAt), q.ts(l.ExpiresAt))
	return err
}

// GetLease loads a Lease by ID in a Repository, or nil.
func (q *Q) GetLease(ctx context.Context, repoID, id string) (*domain.Lease, error) {
	l, err := scanLease(q.row(ctx, `SELECT `+leaseCols+leaseFrom+`WHERE l.repo_id = ? AND l.id = ?`, repoID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return l, err
}

// ActiveLeases lists the Leases of a Repository that are held and unexpired at now.
func (q *Q) ActiveLeases(ctx context.Context, repoID string, now time.Time) ([]*domain.Lease, error) {
	return q.queryLeases(ctx, `WHERE l.repo_id = ? AND l.released_at IS NULL AND l.expires_at > ? ORDER BY l.acquired_at, l.id`, repoID, q.ts(now))
}

// RecentLeases lists active Leases first, then up to limit released or expired ones.
func (q *Q) RecentLeases(ctx context.Context, repoID string, limit int) ([]*domain.Lease, error) {
	return q.queryLeases(ctx, `WHERE l.repo_id = ? ORDER BY (CASE WHEN l.released_at IS NULL THEN 0 ELSE 1 END), l.acquired_at DESC, l.id LIMIT ?`, repoID, limit)
}

// HeldLeasesByHolder lists Leases not released (expired or not) held by a Principal, in any Repository.
func (q *Q) HeldLeasesByHolder(ctx context.Context, holderID string) ([]*domain.Lease, error) {
	return q.queryLeases(ctx, `WHERE l.holder_id = ? AND l.released_at IS NULL`, holderID)
}

// UnreleasedExpiredLeases lists Leases whose TTL passed and that were never released.
func (q *Q) UnreleasedExpiredLeases(ctx context.Context, now time.Time) ([]*domain.Lease, error) {
	return q.queryLeases(ctx, `WHERE l.released_at IS NULL AND l.expires_at <= ?`, q.ts(now))
}

// UnreleasedLeasesOn lists Leases not released on one target.
func (q *Q) UnreleasedLeasesOn(ctx context.Context, repoID, kind, target string) ([]*domain.Lease, error) {
	return q.queryLeases(ctx, `WHERE l.repo_id = ? AND l.target_kind = ? AND l.target = ? AND l.released_at IS NULL`, repoID, kind, target)
}

func (q *Q) queryLeases(ctx context.Context, tail string, args ...any) ([]*domain.Lease, error) {
	rows, err := q.rows(ctx, `SELECT `+leaseCols+leaseFrom+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Lease
	for rows.Next() {
		l, err := scanLease(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// RenewLease sets a new expiry and bumps the renew count of a held Lease.
func (q *Q) RenewLease(ctx context.Context, id string, expires time.Time) error {
	_, err := q.exec(ctx, `UPDATE leases SET expires_at = ?, renew_count = renew_count + 1 WHERE id = ? AND released_at IS NULL`, q.ts(expires), id)
	return err
}

// ReleaseLease marks a Lease released. It reports false when it was already released.
func (q *Q) ReleaseLease(ctx context.Context, id, reason string, now time.Time) (bool, error) {
	res, err := q.exec(ctx, `UPDATE leases SET released_at = ?, released_reason = ? WHERE id = ? AND released_at IS NULL`, q.ts(now), reason, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// IssueHasActiveLease reports whether the Issue number has an active Lease (for the lease:held filter tests).
func (q *Q) IssueHasActiveLease(ctx context.Context, repoID string, number int, now time.Time) (bool, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM leases WHERE repo_id = ? AND target_kind = 'issue' AND target = ? AND released_at IS NULL AND expires_at > ?`,
		repoID, itoa(number), q.ts(now)).Scan(&n)
	return n > 0, err
}
