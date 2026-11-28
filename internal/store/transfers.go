package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Transfer statuses.
const (
	TransferPending   = "pending"
	TransferAccepted  = "accepted"
	TransferRejected  = "rejected"
	TransferCancelled = "cancelled"
	TransferExpired   = "expired"
)

// RepoTransfer is a request to move a Repository to another Owner; nothing moves until it is accepted.
type RepoTransfer struct {
	ID          string     `json:"id"`
	RepoID      string     `json:"repo_id"`
	Repo        string     `json:"repo"` // current owner/name
	FromOwner   string     `json:"from_owner"`
	ToKind      string     `json:"to_kind"`
	ToID        string     `json:"to_id"`
	ToSlug      string     `json:"to"`
	NewName     string     `json:"new_name,omitempty"`
	RequestedBy string     `json:"requested_by"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

const transferSelect = `SELECT t.id, t.repo_id, COALESCE(p.slug, o.slug) || '/' || r.name, t.from_owner, t.to_kind, t.to_id, t.to_slug, t.new_name,
 t.requested_by, t.status, t.created_at, t.expires_at, t.resolved_at
 FROM repo_transfers t JOIN repos r ON r.id = t.repo_id
 LEFT JOIN principals p ON r.owner_kind = 'user' AND p.id = r.owner_id
 LEFT JOIN orgs o ON r.owner_kind = 'org' AND o.id = r.owner_id`

func scanTransfer(r interface{ Scan(...any) error }) (*RepoTransfer, error) {
	var t RepoTransfer
	var created, expires Time
	var resolved NullTime
	if err := r.Scan(&t.ID, &t.RepoID, &t.Repo, &t.FromOwner, &t.ToKind, &t.ToID, &t.ToSlug, &t.NewName,
		&t.RequestedBy, &t.Status, &created, &expires, &resolved); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "transfer.not_found", "no pending transfer")
		}
		return nil, err
	}
	t.CreatedAt, t.ExpiresAt, t.ResolvedAt = created.T, expires.T, resolved.T
	return &t, nil
}

// CreateTransfer inserts a pending request; a second pending request for the Repository conflicts.
func (q *Q) CreateTransfer(ctx context.Context, t *RepoTransfer) error {
	_, err := q.exec(ctx, `INSERT INTO repo_transfers (id, repo_id, from_owner, to_kind, to_id, to_slug, new_name, requested_by, status, created_at, expires_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?)`, t.ID, t.RepoID, t.FromOwner, t.ToKind, t.ToID, t.ToSlug, t.NewName, t.RequestedBy, q.ts(t.CreatedAt), q.ts(t.ExpiresAt))
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "transfer.pending", "this Repository already has a pending transfer")
	}
	return err
}

// PendingTransfer loads the live pending request of a Repository.
func (q *Q) PendingTransfer(ctx context.Context, repoID string, now time.Time) (*RepoTransfer, error) {
	return scanTransfer(q.row(ctx, transferSelect+` WHERE t.repo_id = ? AND t.status = 'pending' AND t.expires_at > ?`, repoID, q.ts(now)))
}

// IncomingTransfers lists pending requests addressed to any of the given owner ids.
func (q *Q) IncomingTransfers(ctx context.Context, toIDs []string, now time.Time) ([]*RepoTransfer, error) {
	var out []*RepoTransfer
	for _, id := range toIDs {
		rs, err := q.rows(ctx, transferSelect+` WHERE t.to_id = ? AND t.status = 'pending' AND t.expires_at > ? ORDER BY t.created_at`, id, q.ts(now))
		if err != nil {
			return nil, err
		}
		for rs.Next() {
			t, err := scanTransfer(rs)
			if err != nil {
				rs.Close()
				return nil, err
			}
			out = append(out, t)
		}
		if err := rs.Err(); err != nil {
			rs.Close()
			return nil, err
		}
		rs.Close()
	}
	return out, nil
}

// ResolveTransfer sets the final status of a pending request.
func (q *Q) ResolveTransfer(ctx context.Context, id, status string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE repo_transfers SET status = ?, resolved_at = ? WHERE id = ? AND status = 'pending'`, status, q.ts(now), id)
	return err
}

// ExpireTransfers closes pending requests past their expiry and returns how many.
func (q *Q) ExpireTransfers(ctx context.Context, now time.Time) (int64, error) {
	res, err := q.exec(ctx, `UPDATE repo_transfers SET status = 'expired', resolved_at = ? WHERE status = 'pending' AND expires_at <= ?`, q.ts(now), q.ts(now))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteRepoRedirect drops a redirect so a new Repository can take the old name.
func (q *Q) DeleteRepoRedirect(ctx context.Context, ownerSlug, name string) error {
	_, err := q.exec(ctx, `DELETE FROM repo_redirects WHERE owner_slug = ? AND name = ?`, ownerSlug, lower(name))
	return err
}
