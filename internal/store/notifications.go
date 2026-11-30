package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Notification is one inbox row: one per (principal, subject), updated in place (M16 D9).
type Notification struct {
	ID, PrincipalID, RepoID            string
	SubjectKind, SubjectID, SubjectRef string
	Reason, Title, URL, State          string
	Pinned                             bool
	EventID, ActorID                   string
	CreatedAt, UpdatedAt               time.Time
	RepoName                           string // owner/name, filled by listings
	ActorSlug                          string
}

const notifSelect = `SELECT n.id, n.principal_id, n.repo_id, n.subject_kind, n.subject_id, n.subject_ref, n.reason, n.title, n.url, n.state, n.pinned, n.event_id, n.actor_id, n.created_at, n.updated_at,
 COALESCE(r.name, ''), COALESCE(a.slug, '') FROM notifications n LEFT JOIN repos r ON r.id = n.repo_id LEFT JOIN principals a ON a.id = n.actor_id`

func scanNotification(r interface{ Scan(...any) error }) (*Notification, error) {
	var n Notification
	var pin int
	var c, u Time
	var repoName string
	if err := r.Scan(&n.ID, &n.PrincipalID, &n.RepoID, &n.SubjectKind, &n.SubjectID, &n.SubjectRef, &n.Reason, &n.Title, &n.URL, &n.State, &pin, &n.EventID, &n.ActorID, &c, &u, &repoName, &n.ActorSlug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "notification.not_found", "notification not found")
		}
		return nil, err
	}
	n.Pinned, n.CreatedAt, n.UpdatedAt, n.RepoName = pin != 0, c.T, u.T, repoName
	return &n, nil
}

// UpsertNotification records activity: a new row, or the existing (principal, subject) row updated,
// re-marked unread and given the new reason/title. A repeat of the same event id is a no-op.
// It reports whether anything changed.
func (q *Q) UpsertNotification(ctx context.Context, n *Notification) (bool, error) {
	var id, ev string
	err := q.row(ctx, `SELECT id, event_id FROM notifications WHERE principal_id = ? AND subject_kind = ? AND subject_id = ?`, n.PrincipalID, n.SubjectKind, n.SubjectID).Scan(&id, &ev)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = q.exec(ctx, `INSERT INTO notifications (id, principal_id, repo_id, subject_kind, subject_id, subject_ref, reason, title, url, state, pinned, event_id, actor_id, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,'unread',0,?,?,?,?)`, n.ID, n.PrincipalID, n.RepoID, n.SubjectKind, n.SubjectID, n.SubjectRef, n.Reason, n.Title, n.URL, n.EventID, n.ActorID, q.ts(n.CreatedAt), q.ts(n.CreatedAt))
		return err == nil, err
	case err != nil:
		return false, err
	case ev == n.EventID && n.EventID != "":
		return false, nil
	}
	_, err = q.exec(ctx, `UPDATE notifications SET reason = ?, title = ?, url = ?, state = 'unread', event_id = ?, actor_id = ?, updated_at = ? WHERE id = ?`,
		n.Reason, n.Title, n.URL, n.EventID, n.ActorID, q.ts(n.CreatedAt), id)
	return err == nil, err
}

// NotificationFilter narrows listings and bulk updates.
type NotificationFilter struct {
	PrincipalID, State, Reason, RepoID string
	Before                             time.Time
	Limit                              int
}

func (f NotificationFilter) where(q *Q) (string, []any) {
	w, a := ` WHERE n.principal_id = ?`, []any{f.PrincipalID}
	switch f.State {
	case "":
	case "all":
		w += ` AND n.state <> 'done'`
	default:
		w += ` AND n.state = ?`
		a = append(a, f.State)
	}
	if f.Reason != "" {
		w += ` AND n.reason = ?`
		a = append(a, f.Reason)
	}
	if f.RepoID != "" {
		w += ` AND n.repo_id = ?`
		a = append(a, f.RepoID)
	}
	if !f.Before.IsZero() {
		w += ` AND n.updated_at < ?`
		a = append(a, q.ts(f.Before))
	}
	return w, a
}

// ListNotifications lists newest activity first (pinned rows are not special in the query: the UI groups them).
func (q *Q) ListNotifications(ctx context.Context, f NotificationFilter) ([]*Notification, error) {
	w, a := f.where(q)
	if f.Limit <= 0 {
		f.Limit = 30
	}
	rs, err := q.rows(ctx, notifSelect+w+` ORDER BY n.updated_at DESC, n.id DESC LIMIT ?`, append(a, f.Limit)...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Notification
	for rs.Next() {
		n, err := scanNotification(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rs.Err()
}

// CountUnread counts a principal's unread notifications.
func (q *Q) CountUnread(ctx context.Context, principalID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM notifications WHERE principal_id = ? AND state = 'unread'`, principalID).Scan(&n)
	return n, err
}

// NotificationByID loads one row.
func (q *Q) NotificationByID(ctx context.Context, id string) (*Notification, error) {
	return scanNotification(q.row(ctx, notifSelect+` WHERE n.id = ?`, id))
}

// PatchNotification changes state and/or pinned of one row.
func (q *Q) PatchNotification(ctx context.Context, id string, state *string, pinned *bool, now time.Time) error {
	if state != nil {
		if _, err := q.exec(ctx, `UPDATE notifications SET state = ? WHERE id = ?`, *state, id); err != nil {
			return err
		}
	}
	if pinned != nil {
		if _, err := q.exec(ctx, `UPDATE notifications SET pinned = ? WHERE id = ?`, b2i(*pinned), id); err != nil {
			return err
		}
	}
	return nil
}

// MarkNotifications sets state on every row matching the filter (state of the filter selects the source rows).
func (q *Q) MarkNotifications(ctx context.Context, f NotificationFilter, to string) (int64, error) {
	w, a := f.where(q)
	r, err := q.exec(ctx, `UPDATE notifications SET state = ? WHERE id IN (SELECT n.id FROM notifications n`+w+`)`, append([]any{to}, a...)...)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

// SweepDoneNotifications deletes done rows last updated before cutoff.
func (q *Q) SweepDoneNotifications(ctx context.Context, cutoff time.Time) (int64, error) {
	r, err := q.exec(ctx, `DELETE FROM notifications WHERE state = 'done' AND updated_at < ?`, q.ts(cutoff))
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

// NotificationPrefs returns the reasons a principal switched off (everything else is on).
func (q *Q) NotificationPrefs(ctx context.Context, principalID string) (map[string]bool, error) {
	rs, err := q.rows(ctx, `SELECT reason, enabled FROM notification_prefs WHERE principal_id = ?`, principalID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := map[string]bool{}
	for rs.Next() {
		var r string
		var e int
		if err := rs.Scan(&r, &e); err != nil {
			return nil, err
		}
		out[r] = e != 0
	}
	return out, rs.Err()
}

// SetNotificationPref stores one per-reason toggle.
func (q *Q) SetNotificationPref(ctx context.Context, principalID, reason string, enabled bool) error {
	if _, err := q.exec(ctx, `DELETE FROM notification_prefs WHERE principal_id = ? AND reason = ?`, principalID, reason); err != nil {
		return err
	}
	_, err := q.exec(ctx, `INSERT INTO notification_prefs (principal_id, reason, enabled) VALUES (?,?,?)`, principalID, reason, b2i(enabled))
	return err
}

// RepoWatchLevel returns the principal's Watch mode on a Repository (the `watches` table of M10.4):
// "" means the default (participating).
func (q *Q) RepoWatchLevel(ctx context.Context, repoID, principalID string) (string, error) {
	var l string
	err := q.row(ctx, `SELECT mode FROM watches WHERE repo_id = ? AND user_id = ?`, repoID, principalID).Scan(&l)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return l, err
}

// RepoWatchers lists principals watching a Repository with the given mode.
func (q *Q) RepoWatchers(ctx context.Context, repoID, mode string) ([]string, error) {
	rs, err := q.rows(ctx, `SELECT user_id FROM watches WHERE repo_id = ? AND mode = ?`, repoID, mode)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []string
	for rs.Next() {
		var s string
		if err := rs.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rs.Err()
}

// IssueSubscriptionState returns (subscribed, explicit): explicit is false when the principal never chose.
func (q *Q) IssueSubscriptionState(ctx context.Context, issueID, principalID string) (subscribed, explicit bool, err error) {
	var s int
	err = q.row(ctx, `SELECT subscribed FROM issue_subscriptions WHERE issue_id = ? AND principal_id = ?`, issueID, principalID).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil
	}
	return s != 0, true, err
}
