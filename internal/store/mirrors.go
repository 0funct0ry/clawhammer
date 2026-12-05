package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Mirror directions and statuses (M18).
const (
	MirrorPull    = "pull"
	MirrorPush    = "push"
	MirrorIdle    = "idle"
	MirrorSyncing = "syncing"
	MirrorFailed  = "failed"
	// MaxPushMirrors is the per-Repository push Mirror cap.
	MaxPushMirrors = 5
)

// MirrorRow is a pull or push Mirror of a Repository.
type MirrorRow struct {
	ID, RepoID, Direction, Provider, RemoteURL, Username, APIBaseURL   string
	SourceOwner, SourceName, CredentialSecretID, PublicKey, SSHHostKey string
	Enabled                                                            bool
	Status                                                             string
	Interval                                                           int
	NextSyncAt, LastSyncAt, LastStartedAt                              *time.Time
	LastDurationMS, ConsecutiveFailures                                int
	LastError, LastResult, MetadataCursor, CreatedBy                   string
	SyncOnPush, Prune, TriggerPipelines, SyncMetadata, Dirty           bool
	CreatedAt, UpdatedAt                                               time.Time
}

const mirCols = `id, repo_id, direction, provider, remote_url, username, api_base_url, source_owner, source_name, credential_secret_id, public_key, ssh_host_key, enabled, status, mirror_interval, next_sync_at, last_sync_at, last_started_at, last_duration_ms, consecutive_failures, last_error, last_result, metadata_cursor, created_by, sync_on_push, prune, trigger_pipelines, sync_metadata, dirty, created_at, updated_at`

func scanMirror(r scanner) (*MirrorRow, error) {
	var m MirrorRow
	var n, l, st NullTime
	var c, u Time
	if err := r.Scan(&m.ID, &m.RepoID, &m.Direction, &m.Provider, &m.RemoteURL, &m.Username, &m.APIBaseURL, &m.SourceOwner, &m.SourceName, &m.CredentialSecretID, &m.PublicKey, &m.SSHHostKey, &m.Enabled, &m.Status, &m.Interval, &n, &l, &st, &m.LastDurationMS, &m.ConsecutiveFailures, &m.LastError, &m.LastResult, &m.MetadataCursor, &m.CreatedBy, &m.SyncOnPush, &m.Prune, &m.TriggerPipelines, &m.SyncMetadata, &m.Dirty, &c, &u); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "mirror.not_found", "mirror not found")
		}
		return nil, err
	}
	m.NextSyncAt, m.LastSyncAt, m.LastStartedAt, m.CreatedAt, m.UpdatedAt = n.T, l.T, st.T, c.T, u.T
	return &m, nil
}

func (q *Q) mirrorList(ctx context.Context, where string, args ...any) ([]*MirrorRow, error) {
	rows, err := q.rows(ctx, `SELECT `+mirCols+` FROM mirrors WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MirrorRow
	for rows.Next() {
		m, err := scanMirror(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// InsertMirror creates a Mirror, enforcing one pull Mirror and at most MaxPushMirrors push Mirrors.
func (q *Q) InsertMirror(ctx context.Context, m *MirrorRow) error {
	if m.Status == "" {
		m.Status = MirrorIdle
	}
	if m.LastResult == "" {
		m.LastResult = "{}"
	}
	if m.MetadataCursor == "" {
		m.MetadataCursor = "{}"
	}
	if m.Direction == MirrorPush {
		var n int
		if err := q.row(ctx, `SELECT COUNT(*) FROM mirrors WHERE repo_id=? AND direction='push'`, m.RepoID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxPushMirrors {
			return domain.Err(domain.ErrConflict, "mirror.too_many", "a Repository may have at most 5 push Mirrors")
		}
	} else if has, _ := q.PullMirrorOfRepo(ctx, m.RepoID); has != nil {
		return domain.Err(domain.ErrConflict, "mirror.exists", "the Repository already has a pull Mirror")
	}
	_, err := q.exec(ctx, `INSERT INTO mirrors (`+mirCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.ID, m.RepoID, m.Direction, m.Provider, m.RemoteURL, m.Username, m.APIBaseURL, m.SourceOwner, m.SourceName, m.CredentialSecretID, m.PublicKey, m.SSHHostKey, Bool(m.Enabled), m.Status, m.Interval, q.tsp(m.NextSyncAt), q.tsp(m.LastSyncAt), q.tsp(m.LastStartedAt), m.LastDurationMS, m.ConsecutiveFailures, m.LastError, m.LastResult, m.MetadataCursor, m.CreatedBy, Bool(m.SyncOnPush), Bool(m.Prune), Bool(m.TriggerPipelines), Bool(m.SyncMetadata), Bool(m.Dirty), q.ts(m.CreatedAt), q.ts(m.UpdatedAt))
	return err
}

// tsp is ts for an optional time.
func (q *Q) tsp(t *time.Time) any {
	if t == nil {
		return nil
	}
	return q.ts(*t)
}

// MirrorByID loads one Mirror.
func (q *Q) MirrorByID(ctx context.Context, id string) (*MirrorRow, error) {
	return scanMirror(q.row(ctx, `SELECT `+mirCols+` FROM mirrors WHERE id=?`, id))
}

// MirrorsOfRepo lists a Repository's Mirrors oldest first.
func (q *Q) MirrorsOfRepo(ctx context.Context, repoID string) ([]*MirrorRow, error) {
	return q.mirrorList(ctx, `repo_id=? ORDER BY created_at, id`, repoID)
}

// PullMirrorOfRepo returns the pull Mirror or nil.
func (q *Q) PullMirrorOfRepo(ctx context.Context, repoID string) (*MirrorRow, error) {
	l, err := q.mirrorList(ctx, `repo_id=? AND direction='pull'`, repoID)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return l[0], nil
}

// ListAllMirrors lists every Mirror, optionally filtered (admin list).
func (q *Q) ListAllMirrors(ctx context.Context, status, direction, provider string, limit int) ([]*MirrorRow, error) {
	where, args := `1=1`, []any{}
	for _, f := range [][2]string{{"status", status}, {"direction", direction}, {"provider", provider}} {
		if f[1] != "" {
			where += ` AND ` + f[0] + `=?`
			args = append(args, f[1])
		}
	}
	return q.mirrorList(ctx, where+` ORDER BY created_at DESC, id LIMIT ?`, append(args, limit)...)
}

// DueMirrors lists enabled idle or failed Mirrors whose next_sync_at has passed (a dirty push
// Mirror is made due by MarkPushMirrorsDirty, which sets next_sync_at to the debounce deadline).
func (q *Q) DueMirrors(ctx context.Context, now time.Time, limit int) ([]*MirrorRow, error) {
	return q.mirrorList(ctx, `enabled=1 AND status != 'syncing' AND next_sync_at IS NOT NULL AND next_sync_at <= ? ORDER BY next_sync_at, id LIMIT ?`, q.ts(now), limit)
}

// ClaimMirror atomically marks a Mirror syncing; false when another worker holds it.
func (q *Q) ClaimMirror(ctx context.Context, id string, now time.Time) (bool, error) {
	res, err := q.exec(ctx, `UPDATE mirrors SET status='syncing', last_started_at=?, dirty=0 WHERE id=? AND status != 'syncing'`, q.ts(now), id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// FinishMirrorSync records the outcome and schedules the next sync (next nil = none).
func (q *Q) FinishMirrorSync(ctx context.Context, id string, ok bool, lastErr, result string, dur time.Duration, next *time.Time, now time.Time) error {
	status, fails := MirrorIdle, `0`
	if !ok {
		status, fails = MirrorFailed, `consecutive_failures + 1`
	}
	lastSync := `last_sync_at`
	if ok {
		lastSync = `?`
	}
	args := []any{status}
	if ok {
		args = append(args, q.ts(now))
	}
	// A push that arrived during a successful sync (dirty set again) keeps its debounce deadline.
	nextExpr := `?`
	if ok {
		nextExpr = `CASE WHEN dirty=1 AND next_sync_at IS NOT NULL THEN next_sync_at ELSE ? END`
	}
	args = append(args, lastErr, result, dur.Milliseconds(), q.tsp(next), q.ts(now), id)
	_, err := q.exec(ctx, `UPDATE mirrors SET status=?, last_sync_at=`+lastSync+`, last_error=?, last_result=?, last_duration_ms=?, consecutive_failures=`+fails+`, next_sync_at=`+nextExpr+`, updated_at=? WHERE id=?`, args...)
	return err
}

// ResetSyncingMirrors returns Mirrors found syncing at boot to idle.
func (q *Q) ResetSyncingMirrors(ctx context.Context) error {
	_, err := q.exec(ctx, `UPDATE mirrors SET status='idle' WHERE status='syncing'`)
	return err
}

// MarkPushMirrorsDirty flags a Repository's push Mirrors for a sync at the debounce deadline
// `at`; an earlier pending deadline is kept so a busy Repository is not starved.
func (q *Q) MarkPushMirrorsDirty(ctx context.Context, repoID string, at time.Time) error {
	_, err := q.exec(ctx, `UPDATE mirrors SET dirty=1, next_sync_at=CASE WHEN next_sync_at IS NULL OR next_sync_at > ? THEN ? ELSE next_sync_at END WHERE repo_id=? AND direction='push' AND sync_on_push=1 AND enabled=1 AND status != 'syncing'`, q.ts(at), q.ts(at), repoID)
	if err != nil {
		return err
	}
	// A Mirror that is syncing right now only needs the flag: its finish keeps the deadline.
	_, err = q.exec(ctx, `UPDATE mirrors SET dirty=1, next_sync_at=? WHERE repo_id=? AND direction='push' AND sync_on_push=1 AND enabled=1 AND status='syncing'`, q.ts(at), repoID)
	return err
}

// DueDirtyAtBoot makes enabled Mirrors that were dirty when the server stopped due at `at`.
func (q *Q) DueDirtyAtBoot(ctx context.Context, at time.Time) error {
	_, err := q.exec(ctx, `UPDATE mirrors SET next_sync_at=? WHERE enabled=1 AND dirty=1 AND (next_sync_at IS NULL OR next_sync_at > ?)`, q.ts(at), q.ts(at))
	return err
}

// UpdateMirrorConfig writes the editable fields.
func (q *Q) UpdateMirrorConfig(ctx context.Context, m *MirrorRow, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE mirrors SET remote_url=?, username=?, enabled=?, mirror_interval=?, next_sync_at=?, sync_on_push=?, prune=?, trigger_pipelines=?, sync_metadata=?, credential_secret_id=?, public_key=?, ssh_host_key=?, metadata_cursor=?, updated_at=? WHERE id=?`,
		m.RemoteURL, m.Username, Bool(m.Enabled), m.Interval, q.tsp(m.NextSyncAt), Bool(m.SyncOnPush), Bool(m.Prune), Bool(m.TriggerPipelines), Bool(m.SyncMetadata), m.CredentialSecretID, m.PublicKey, m.SSHHostKey, m.MetadataCursor, q.ts(now), m.ID)
	return err
}

// DeleteMirror removes a Mirror and its items.
func (q *Q) DeleteMirror(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM mirrors WHERE id=?`, id)
	return err
}

// SetRepoIsMirror sets repos.is_mirror.
func (q *Q) SetRepoIsMirror(ctx context.Context, repoID string, v bool) error {
	_, err := q.exec(ctx, `UPDATE repos SET is_mirror=? WHERE id=?`, v, repoID)
	return err
}

// RepoHasIssues reports whether the Repository has any Issue or Pull Request (a pull Mirror needs
// an empty Repository).
func (q *Q) RepoHasIssues(ctx context.Context, repoID string) (bool, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM issues WHERE repo_id=?`, repoID).Scan(&n)
	return n > 0, err
}

// SetMirrorHostKey pins (or, with "", clears) a push Mirror's trusted SSH host key fingerprint.
func (q *Q) SetMirrorHostKey(ctx context.Context, id, fingerprint string) error {
	_, err := q.exec(ctx, `UPDATE mirrors SET ssh_host_key=? WHERE id=?`, fingerprint, id)
	return err
}

// MirrorItemLocal returns the local id of a remote object recorded by a Mirror's metadata sync ("" when unseen).
func (q *Q) MirrorItemLocal(ctx context.Context, mirrorID, kind, remoteID string) (string, error) {
	var id string
	err := q.row(ctx, `SELECT local_id FROM mirror_items WHERE mirror_id=? AND kind=? AND remote_id=?`, mirrorID, kind, remoteID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// PutMirrorItem records a synced object; a repeat is a no-op.
func (q *Q) PutMirrorItem(ctx context.Context, mirrorID, kind, remoteID, localID string) error {
	_, err := q.exec(ctx, `INSERT INTO mirror_items (mirror_id, kind, remote_id, local_id) VALUES (?,?,?,?) ON CONFLICT (mirror_id, kind, remote_id) DO NOTHING`, mirrorID, kind, remoteID, localID)
	return err
}

// MirrorItemMap maps remote id to local id for one kind of a Mirror's synced objects.
func (q *Q) MirrorItemMap(ctx context.Context, mirrorID, kind string) (map[string]string, error) {
	rows, err := q.rows(ctx, `SELECT remote_id, local_id FROM mirror_items WHERE mirror_id=? AND kind=?`, mirrorID, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var r, l string
		if err := rows.Scan(&r, &l); err != nil {
			return nil, err
		}
		out[r] = l
	}
	return out, rows.Err()
}

// SetMirrorCursor stores the metadata sync cursor (JSON).
func (q *Q) SetMirrorCursor(ctx context.Context, id, cursor string) error {
	_, err := q.exec(ctx, `UPDATE mirrors SET metadata_cursor=? WHERE id=?`, cursor, id)
	return err
}
