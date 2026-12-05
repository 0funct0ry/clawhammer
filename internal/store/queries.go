package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// UserRow is a user joined with its principal, including the password hash.
type UserRow struct {
	domain.User
	PasswordHash string
}

const userSelect = `SELECT p.id, p.slug, p.display_name, u.email, u.is_site_admin, p.created_at, p.disabled_at, u.password_hash, u.bio, u.website, u.location, u.theme, u.tab_size, u.diff_view
 FROM principals p JOIN users u ON u.principal_id = p.id`

func scanUser(r interface{ Scan(...any) error }) (*UserRow, error) {
	var u UserRow
	var admin int
	var created Time
	var disabled NullTime
	if err := r.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Email, &admin, &created, &disabled, &u.PasswordHash, &u.Bio, &u.Website, &u.Location, &u.Theme, &u.TabSize, &u.DiffView); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "user.not_found", "user not found")
		}
		return nil, err
	}
	u.IsSiteAdmin = admin == 1
	u.CreatedAt = created.T
	u.DisabledAt = disabled.T
	return &u, nil
}

// CreateUser inserts a principal and user row. Username and email conflicts
// return domain.ErrConflict.
func (q *Q) CreateUser(ctx context.Context, id, username, displayName, email, hash string, admin bool, now time.Time) error {
	// Users and Organizations share one slug namespace, including 90-day redirects.
	var taken int
	if err := q.row(ctx, `SELECT (SELECT COUNT(*) FROM orgs WHERE slug = ?) + (SELECT COUNT(*) FROM slug_redirects WHERE slug = ? AND expires_at > ?)`,
		username, username, q.ts(now)).Scan(&taken); err != nil {
		return err
	}
	if taken > 0 {
		return domain.Err(domain.ErrConflict, "slug.taken", "that username is already taken")
	}
	if _, err := q.exec(ctx, `INSERT INTO principals (id, kind, slug, display_name, created_at) VALUES (?, 'user', ?, ?, ?)`,
		id, username, displayName, q.ts(now)); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "slug.taken", "that username is already taken")
		}
		return err
	}
	if _, err := q.exec(ctx, `INSERT INTO users (principal_id, email, password_hash, is_site_admin) VALUES (?, ?, ?, ?)`,
		id, email, hash, Bool(admin)); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "email.taken", "that email is already registered")
		}
		return err
	}
	return nil
}

// UserByID loads a user by principal ID.
func (q *Q) UserByID(ctx context.Context, id string) (*UserRow, error) {
	return scanUser(q.row(ctx, userSelect+` WHERE p.id = ?`, id))
}

// UserByUsername loads a user by slug.
func (q *Q) UserByUsername(ctx context.Context, username string) (*UserRow, error) {
	return scanUser(q.row(ctx, userSelect+` WHERE p.slug = ?`, username))
}

// UserByLogin loads a user by username or email (both lower-case).
func (q *Q) UserByLogin(ctx context.Context, login string) (*UserRow, error) {
	return scanUser(q.row(ctx, userSelect+` WHERE p.slug = ? OR u.email = ?`, login, login))
}

// ListUsers returns all users, oldest first.
func (q *Q) ListUsers(ctx context.Context) ([]*UserRow, error) {
	rows, err := q.rows(ctx, userSelect+` ORDER BY p.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*UserRow
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CountAdmins returns the number of site admins.
func (q *Q) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM users WHERE is_site_admin = 1`).Scan(&n)
	return n, err
}

// UpdateProfile sets display name and email.
func (q *Q) UpdateProfile(ctx context.Context, id, displayName, email string) error {
	if _, err := q.exec(ctx, `UPDATE principals SET display_name = ? WHERE id = ?`, displayName, id); err != nil {
		return err
	}
	if _, err := q.exec(ctx, `UPDATE users SET email = ? WHERE principal_id = ?`, email, id); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "email.taken", "that email is already registered")
		}
		return err
	}
	return nil
}

// SetPassword replaces a password hash.
func (q *Q) SetPassword(ctx context.Context, id, hash string) error {
	_, err := q.exec(ctx, `UPDATE users SET password_hash = ? WHERE principal_id = ?`, hash, id)
	return err
}

// SetAdmin sets the site-admin flag.
func (q *Q) SetAdmin(ctx context.Context, id string, admin bool) error {
	_, err := q.exec(ctx, `UPDATE users SET is_site_admin = ? WHERE principal_id = ?`, Bool(admin), id)
	return err
}

// SetDisabled disables (now) or re-enables (nil) a principal.
func (q *Q) SetDisabled(ctx context.Context, id string, at *time.Time) error {
	_, err := q.exec(ctx, `UPDATE principals SET disabled_at = ? WHERE id = ?`, q.tsPtr(at), id)
	return err
}

// Session is a stored web session (the cookie value itself is never stored).
type Session struct {
	ID, UserID, CSRF string
	ExpiresAt        time.Time
}

// CreateSession stores a session keyed by the SHA-256 of its cookie value.
func (q *Q) CreateSession(ctx context.Context, id, userID, hash, csrf, ua, ip string, now, expires time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO sessions (id, user_id, hash, csrf, expires_at, created_at, ua, ip) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, hash, csrf, q.ts(expires), q.ts(now), ua, ip)
	return err
}

// SessionByHash loads a session; expired sessions are returned as not found.
func (q *Q) SessionByHash(ctx context.Context, hash string, now time.Time) (*Session, error) {
	var s Session
	var exp Time
	err := q.row(ctx, `SELECT id, user_id, csrf, expires_at FROM sessions WHERE hash = ?`, hash).Scan(&s.ID, &s.UserID, &s.CSRF, &exp)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !exp.T.After(now)) {
		return nil, domain.Err(domain.ErrNotFound, "session.not_found", "no such session")
	}
	s.ExpiresAt = exp.T
	return &s, err
}

// DeleteSession removes one session by hash.
func (q *Q) DeleteSession(ctx context.Context, hash string) error {
	_, err := q.exec(ctx, `DELETE FROM sessions WHERE hash = ?`, hash)
	return err
}

// DeleteUserSessions removes every session of a user, optionally keeping one hash.
func (q *Q) DeleteUserSessions(ctx context.Context, userID, keepHash string) error {
	_, err := q.exec(ctx, `DELETE FROM sessions WHERE user_id = ? AND hash <> ?`, userID, keepHash)
	return err
}

// DeleteExpiredSessions removes expired sessions.
func (q *Q) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := q.exec(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, q.ts(now))
	return err
}

// GetSetting reads a setting; ok is false when unset.
func (q *Q) GetSetting(ctx context.Context, key string) (val string, ok bool, err error) {
	err = q.row(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return val, err == nil, err
}

// SetSetting upserts a setting.
func (q *Q) SetSetting(ctx context.Context, key, val string) error {
	_, err := q.exec(ctx, `INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, val)
	return err
}

// Invite is a registration invite.
type Invite struct {
	ID, Email, CreatedBy string
	CreatedAt, ExpiresAt time.Time
	UsedAt               *time.Time
}

// CreateInvite stores an invite keyed by the SHA-256 of its token.
func (q *Q) CreateInvite(ctx context.Context, id, hash, email, createdBy string, now, expires time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO invites (id, hash, email, created_by, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, hash, email, createdBy, q.ts(now), q.ts(expires))
	return err
}

// InviteByHash loads an invite.
func (q *Q) InviteByHash(ctx context.Context, hash string) (*Invite, error) {
	var iv Invite
	var c, e Time
	var used NullTime
	err := q.row(ctx, `SELECT id, email, created_by, created_at, expires_at, used_at FROM invites WHERE hash = ?`, hash).
		Scan(&iv.ID, &iv.Email, &iv.CreatedBy, &c, &e, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.ErrNotFound, "invite.not_found", "invalid invite")
	}
	iv.CreatedAt, iv.ExpiresAt, iv.UsedAt = c.T, e.T, used.T
	return &iv, err
}

// ListInvites returns all invites, newest first.
func (q *Q) ListInvites(ctx context.Context) ([]Invite, error) {
	rows, err := q.rows(ctx, `SELECT id, email, created_by, created_at, expires_at, used_at FROM invites ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invite
	for rows.Next() {
		var iv Invite
		var c, e Time
		var used NullTime
		if err := rows.Scan(&iv.ID, &iv.Email, &iv.CreatedBy, &c, &e, &used); err != nil {
			return nil, err
		}
		iv.CreatedAt, iv.ExpiresAt, iv.UsedAt = c.T, e.T, used.T
		out = append(out, iv)
	}
	return out, rows.Err()
}

// ConsumeInvite marks an unused invite as used; false means it was already used.
func (q *Q) ConsumeInvite(ctx context.Context, id, userID string, now time.Time) (bool, error) {
	res, err := q.exec(ctx, `UPDATE invites SET used_at = ?, used_by = ? WHERE id = ? AND used_at IS NULL`, q.ts(now), userID, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// DeleteInvite revokes an invite.
func (q *Q) DeleteInvite(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM invites WHERE id = ?`, id)
	return err
}

// AuditEntry is one audit_log row to write.
type AuditEntry struct {
	ActorID, Action, Subject, Rule, IP, OrgID string
	OnBehalfOf                                string // the Sponsor, for an Agent's action
	Deny                                      bool
}

// WriteAudit appends to audit_log.
func (q *Q) WriteAudit(ctx context.Context, e AuditEntry, now time.Time) error {
	dec := "allow"
	if e.Deny {
		dec = "deny"
	}
	var actor any
	if e.ActorID != "" {
		actor = e.ActorID
	}
	var org any
	if e.OrgID != "" {
		org = e.OrgID
	}
	var behalf any
	if e.OnBehalfOf != "" {
		behalf = e.OnBehalfOf
	}
	_, err := q.exec(ctx, `INSERT INTO audit_log (id, actor_id, on_behalf_of, action, subject, decision, rule, ip, at, org_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		domain.NewID(), actor, behalf, e.Action, e.Subject, dec, e.Rule, e.IP, q.ts(now), org)
	return err
}
