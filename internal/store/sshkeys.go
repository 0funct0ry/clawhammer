package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const sshKeySelect = `SELECT id, principal_id, repo_id, title, fingerprint, public_key, read_only, created_by, last_used_at, created_at FROM ssh_keys`

func scanSSHKey(r interface{ Scan(...any) error }) (*domain.SSHKey, error) {
	var k domain.SSHKey
	var pid, rid, by sql.NullString
	var ro int
	var last NullTime
	var created Time
	if err := r.Scan(&k.ID, &pid, &rid, &k.Title, &k.Fingerprint, &k.PublicKey, &ro, &by, &last, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "ssh_key.not_found", "SSH key not found")
		}
		return nil, err
	}
	k.PrincipalID, k.RepoID, k.CreatedBy = pid.String, rid.String, by.String
	k.ReadOnly = ro == 1
	k.LastUsedAt, k.CreatedAt = last.T, created.T
	if f := strings.Fields(k.PublicKey); len(f) > 0 {
		k.KeyType = f[0]
	}
	return &k, nil
}

// CreateSSHKey stores a key. A duplicate fingerprint returns domain.ErrConflict.
func (q *Q) CreateSSHKey(ctx context.Context, k *domain.SSHKey, now time.Time) error {
	var pid, rid, by any
	if k.PrincipalID != "" {
		pid = k.PrincipalID
	}
	if k.RepoID != "" {
		rid = k.RepoID
	}
	if k.CreatedBy != "" {
		by = k.CreatedBy
	}
	_, err := q.exec(ctx, `INSERT INTO ssh_keys (id, principal_id, repo_id, title, fingerprint, public_key, read_only, created_by, created_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, k.ID, pid, rid, k.Title, k.Fingerprint, k.PublicKey, Bool(k.ReadOnly), by, q.ts(now))
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "ssh_key.duplicate", "that SSH key is already registered")
	}
	return err
}

// SSHKeyByFingerprint loads a key by its SHA256 fingerprint.
func (q *Q) SSHKeyByFingerprint(ctx context.Context, fp string) (*domain.SSHKey, error) {
	return scanSSHKey(q.row(ctx, sshKeySelect+` WHERE fingerprint = ?`, fp))
}

func (q *Q) listSSHKeys(ctx context.Context, where string, arg string) ([]*domain.SSHKey, error) {
	rows, err := q.rows(ctx, sshKeySelect+` WHERE `+where+` = ? ORDER BY created_at DESC`, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.SSHKey
	for rows.Next() {
		k, err := scanSSHKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// ListSSHKeys lists a principal's own keys, newest first.
func (q *Q) ListSSHKeys(ctx context.Context, principalID string) ([]*domain.SSHKey, error) {
	return q.listSSHKeys(ctx, "principal_id", principalID)
}

// ListDeployKeys lists a Repository's deploy keys, newest first.
func (q *Q) ListDeployKeys(ctx context.Context, repoID string) ([]*domain.SSHKey, error) {
	return q.listSSHKeys(ctx, "repo_id", repoID)
}

// DeleteSSHKey removes a User's key. Returns false if none matched.
func (q *Q) DeleteSSHKey(ctx context.Context, principalID, id string) (bool, error) {
	return q.deleteSSHKey(ctx, `DELETE FROM ssh_keys WHERE id = ? AND principal_id = ?`, id, principalID)
}

// DeleteDeployKey removes a deploy key of a Repository. Returns false if none matched.
func (q *Q) DeleteDeployKey(ctx context.Context, repoID, id string) (bool, error) {
	return q.deleteSSHKey(ctx, `DELETE FROM ssh_keys WHERE id = ? AND repo_id = ?`, id, repoID)
}

func (q *Q) deleteSSHKey(ctx context.Context, query string, args ...any) (bool, error) {
	res, err := q.exec(ctx, query, args...)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// TouchSSHKey records last_used_at.
func (q *Q) TouchSSHKey(ctx context.Context, id string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE ssh_keys SET last_used_at = ? WHERE id = ?`, q.ts(now), id)
	return err
}

// CountSSHKeys counts a principal's keys.
func (q *Q) CountSSHKeys(ctx context.Context, principalID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM ssh_keys WHERE principal_id = ?`, principalID).Scan(&n)
	return n, err
}
