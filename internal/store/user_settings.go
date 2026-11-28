package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// SetProfileFields updates bio, website and location.
func (q *Q) SetProfileFields(ctx context.Context, id, bio, website, location string) error {
	_, err := q.exec(ctx, `UPDATE users SET bio = ?, website = ?, location = ? WHERE principal_id = ?`, bio, website, location, id)
	return err
}

// SetPrefs updates theme, tab size and diff view.
func (q *Q) SetPrefs(ctx context.Context, id, theme string, tabSize int, diffView string) error {
	_, err := q.exec(ctx, `UPDATE users SET theme = ?, tab_size = ?, diff_view = ? WHERE principal_id = ?`, theme, tabSize, diffView, id)
	return err
}

// SessionInfo is one row of a user's session list.
type SessionInfo struct {
	ID        string    `json:"id"`
	UA        string    `json:"ua"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// ListSessions lists a user's unexpired sessions, newest first.
func (q *Q) ListSessions(ctx context.Context, userID string, now time.Time) ([]SessionInfo, error) {
	rows, err := q.rows(ctx, `SELECT id, ua, ip, created_at, expires_at FROM sessions WHERE user_id = ? AND expires_at > ? ORDER BY created_at DESC`, userID, q.ts(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SessionInfo{}
	for rows.Next() {
		var s SessionInfo
		var c, e Time
		if err := rows.Scan(&s.ID, &s.UA, &s.IP, &c, &e); err != nil {
			return nil, err
		}
		s.CreatedAt, s.ExpiresAt = c.T, e.T
		out = append(out, s)
	}
	return out, rows.Err()
}

// DeleteSessionByID revokes one of the user's sessions; it reports whether one was removed.
func (q *Q) DeleteSessionByID(ctx context.Context, userID, id string) (bool, error) {
	res, err := q.exec(ctx, `DELETE FROM sessions WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// EmailRow is a secondary address.
type EmailRow struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Verified bool   `json:"verified"`
}

// ListEmails lists a user's secondary addresses.
func (q *Q) ListEmails(ctx context.Context, userID string) ([]EmailRow, error) {
	rows, err := q.rows(ctx, `SELECT id, email, verified_at IS NOT NULL FROM user_emails WHERE user_id = ? ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EmailRow{}
	for rows.Next() {
		var e EmailRow
		var v any
		if err := rows.Scan(&e.ID, &e.Email, &v); err != nil {
			return nil, err
		}
		e.Verified = v == true || v == int64(1)
		out = append(out, e)
	}
	return out, rows.Err()
}

// EmailTaken reports whether an address is already a primary or secondary address of anyone.
func (q *Q) EmailTaken(ctx context.Context, email string) (bool, error) {
	var n int
	err := q.row(ctx, `SELECT (SELECT COUNT(*) FROM users WHERE email = ?) + (SELECT COUNT(*) FROM user_emails WHERE email = ?)`, email, email).Scan(&n)
	return n > 0, err
}

// AddEmail stores an unverified secondary address with the hash of its verification token.
func (q *Q) AddEmail(ctx context.Context, id, userID, email, tokenHash string, now time.Time) error {
	if _, err := q.exec(ctx, `INSERT INTO user_emails (id, user_id, email, token_hash, created_at) VALUES (?, ?, ?, ?, ?)`, id, userID, email, tokenHash, q.ts(now)); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "email.taken", "that email is already registered")
		}
		return err
	}
	return nil
}

// VerifyEmail marks the address matching the token hash as verified.
func (q *Q) VerifyEmail(ctx context.Context, userID, tokenHash string, now time.Time) error {
	res, err := q.exec(ctx, `UPDATE user_emails SET verified_at = ?, token_hash = '' WHERE user_id = ? AND token_hash = ? AND token_hash <> ''`, q.ts(now), userID, tokenHash)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Err(domain.ErrNotFound, "email.bad_token", "that verification link is invalid or already used")
	}
	return nil
}

// EmailByID loads one secondary address of a user.
func (q *Q) EmailByID(ctx context.Context, userID, id string) (*EmailRow, error) {
	var e EmailRow
	var v any
	err := q.row(ctx, `SELECT id, email, verified_at IS NOT NULL FROM user_emails WHERE id = ? AND user_id = ?`, id, userID).Scan(&e.ID, &e.Email, &v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.ErrNotFound, "email.not_found", "no such email")
	}
	e.Verified = v == true || v == int64(1)
	return &e, err
}

// DeleteEmail removes a secondary address.
func (q *Q) DeleteEmail(ctx context.Context, userID, id string) error {
	_, err := q.exec(ctx, `DELETE FROM user_emails WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

// SwapPrimaryEmail makes secondary address `id` the primary one; the old primary becomes a verified secondary.
func (q *Q) SwapPrimaryEmail(ctx context.Context, userID, id, oldPrimary, newPrimary string, now time.Time) error {
	if _, err := q.exec(ctx, `DELETE FROM user_emails WHERE id = ? AND user_id = ?`, id, userID); err != nil {
		return err
	}
	if _, err := q.exec(ctx, `UPDATE users SET email = ? WHERE principal_id = ?`, newPrimary, userID); err != nil {
		return err
	}
	_, err := q.exec(ctx, `INSERT INTO user_emails (id, user_id, email, token_hash, verified_at, created_at) VALUES (?, ?, ?, '', ?, ?)`, domain.NewID(), userID, oldPrimary, q.ts(now), q.ts(now))
	return err
}

// SetAvatar stores an avatar as a data URL ("" clears it).
func (q *Q) SetAvatar(ctx context.Context, id, dataURL string) error {
	var v any
	if dataURL != "" {
		v = dataURL
	}
	_, err := q.exec(ctx, `UPDATE principals SET avatar_blob = ? WHERE id = ?`, v, id)
	return err
}

// Avatar returns the stored avatar data URL for a slug, or "".
func (q *Q) Avatar(ctx context.Context, slug string) (string, error) {
	var v sql.NullString
	err := q.row(ctx, `SELECT avatar_blob FROM principals WHERE slug = ?`, slug).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		err = q.row(ctx, `SELECT avatar_blob FROM orgs WHERE slug = ?`, slug).Scan(&v)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
	}
	return v.String, err
}

// DeleteUserAccount removes a user's principal (sessions, keys, tokens and emails cascade).
func (q *Q) DeleteUserAccount(ctx context.Context, id string) error {
	// Soft-deleted Repositories go with the account; their Git data is removed by the storage sweep.
	if _, err := q.exec(ctx, `DELETE FROM repos WHERE owner_id = ? AND deleted_at IS NOT NULL`, id); err != nil {
		return err
	}
	_, err := q.exec(ctx, `DELETE FROM principals WHERE id = ?`, id)
	return err
}

// CountReposOwnedBy counts live Repositories owned by a user or Organization.
func (q *Q) CountReposOwnedBy(ctx context.Context, ownerID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM repos WHERE owner_id = ? AND deleted_at IS NULL`, ownerID).Scan(&n)
	return n, err
}
