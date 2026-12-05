package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Migration statuses (M18).
const (
	MigQueued    = "queued"
	MigRunning   = "running"
	MigCompleted = "completed"
	MigFailed    = "failed"
	MigCancelled = "cancelled"
)

// MigrationRow is one guided import of a remote Repository (M18).
type MigrationRow struct {
	ID, RequestedBy, OwnerKind, OwnerID, RepoID              string
	Provider, SourceURL, APIBaseURL, SourceOwner, SourceName string
	Items                                                    string // JSON array of item kinds
	AsMirror, SyncMetadata                                   bool
	MirrorInterval                                           int
	Visibility, Status, Phase, Progress, Warnings            string
	WarningCount                                             int
	Error, CredentialSecretID, TokenLogin, Username          string
	CreatedAt                                                time.Time
	StartedAt, FinishedAt                                    *time.Time
}

const migCols = `id, requested_by, owner_kind, owner_id, repo_id, provider, source_url, api_base_url, source_owner, source_name, items, as_mirror, sync_metadata, mirror_interval, visibility, status, phase, progress, warnings, warning_count, error, credential_secret_id, token_login, username, created_at, started_at, finished_at`

func scanMigration(r scanner) (*MigrationRow, error) {
	var m MigrationRow
	var c Time
	var s, f NullTime
	if err := r.Scan(&m.ID, &m.RequestedBy, &m.OwnerKind, &m.OwnerID, &m.RepoID, &m.Provider, &m.SourceURL, &m.APIBaseURL, &m.SourceOwner, &m.SourceName, &m.Items, &m.AsMirror, &m.SyncMetadata, &m.MirrorInterval, &m.Visibility, &m.Status, &m.Phase, &m.Progress, &m.Warnings, &m.WarningCount, &m.Error, &m.CredentialSecretID, &m.TokenLogin, &m.Username, &c, &s, &f); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "migration.not_found", "migration not found")
		}
		return nil, err
	}
	m.CreatedAt, m.StartedAt, m.FinishedAt = c.T, s.T, f.T
	return &m, nil
}

// InsertMigration stores a new queued migration.
func (q *Q) InsertMigration(ctx context.Context, m *MigrationRow) error {
	if m.Items == "" {
		m.Items = "[]"
	}
	if m.Progress == "" {
		m.Progress = "{}"
	}
	if m.Warnings == "" {
		m.Warnings = "[]"
	}
	if m.Status == "" {
		m.Status = MigQueued
	}
	_, err := q.exec(ctx, `INSERT INTO migrations (`+migCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NULL,NULL)`,
		m.ID, m.RequestedBy, m.OwnerKind, m.OwnerID, m.RepoID, m.Provider, m.SourceURL, m.APIBaseURL, m.SourceOwner, m.SourceName, m.Items, Bool(m.AsMirror), Bool(m.SyncMetadata), m.MirrorInterval, m.Visibility, m.Status, m.Phase, m.Progress, m.Warnings, m.WarningCount, m.Error, m.CredentialSecretID, m.TokenLogin, m.Username, q.ts(m.CreatedAt))
	return err
}

// MigrationByID loads one migration.
func (q *Q) MigrationByID(ctx context.Context, id string) (*MigrationRow, error) {
	return scanMigration(q.row(ctx, `SELECT `+migCols+` FROM migrations WHERE id=?`, id))
}

// MigrationOfRepo loads the newest migration of a Repository.
func (q *Q) MigrationOfRepo(ctx context.Context, repoID string) (*MigrationRow, error) {
	return scanMigration(q.row(ctx, `SELECT `+migCols+` FROM migrations WHERE repo_id=? ORDER BY created_at DESC LIMIT 1`, repoID))
}

// ListMigrations lists a requester's migrations newest first (all when requester is "").
func (q *Q) ListMigrations(ctx context.Context, requester string, limit int) ([]*MigrationRow, error) {
	query, args := `SELECT `+migCols+` FROM migrations`, []any{}
	if requester != "" {
		query += ` WHERE requested_by=?`
		args = append(args, requester)
	}
	rows, err := q.rows(ctx, query+` ORDER BY created_at DESC, id LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MigrationRow
	for rows.Next() {
		m, err := scanMigration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountActiveMigrations counts a requester's queued or running migrations (all when "").
func (q *Q) CountActiveMigrations(ctx context.Context, requester string) (int, error) {
	var n int
	query, args := `SELECT COUNT(*) FROM migrations WHERE status IN ('queued','running')`, []any{}
	if requester != "" {
		query += ` AND requested_by=?`
		args = append(args, requester)
	}
	err := q.row(ctx, query, args...).Scan(&n)
	return n, err
}

// ClaimMigration atomically moves the oldest queued migration to running (nil when none).
func (q *Q) ClaimMigration(ctx context.Context, now time.Time) (*MigrationRow, error) {
	var id string
	err := q.row(ctx, `SELECT id FROM migrations WHERE status='queued' ORDER BY created_at, id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	res, err := q.exec(ctx, `UPDATE migrations SET status='running', started_at=COALESCE(started_at, ?) WHERE id=? AND status='queued'`, q.ts(now), id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, nil // lost the race
	}
	return q.MigrationByID(ctx, id)
}

// RequeueRunningMigrations resets running migrations after a restart so they resume.
func (q *Q) RequeueRunningMigrations(ctx context.Context) (int64, error) {
	res, err := q.exec(ctx, `UPDATE migrations SET status='queued' WHERE status='running'`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// UpdateMigrationProgress records phase, progress JSON and warnings.
func (q *Q) UpdateMigrationProgress(ctx context.Context, id, phase, progress, warnings string, warningCount int) error {
	_, err := q.exec(ctx, `UPDATE migrations SET phase=?, progress=?, warnings=?, warning_count=? WHERE id=?`, phase, progress, warnings, warningCount, id)
	return err
}

// FinishMigration sets a terminal status.
func (q *Q) FinishMigration(ctx context.Context, id, status, errMsg string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE migrations SET status=?, error=?, finished_at=? WHERE id=?`, status, errMsg, q.ts(now), id)
	return err
}

// SetMigrationCredential records (or clears, with "") the credential Secret id.
func (q *Q) SetMigrationCredential(ctx context.Context, id, secretID string) error {
	_, err := q.exec(ctx, `UPDATE migrations SET credential_secret_id=? WHERE id=?`, secretID, id)
	return err
}

// SetMigrationUsername stores the HTTP username of the source credential.
func (q *Q) SetMigrationUsername(ctx context.Context, id, username string) error {
	_, err := q.exec(ctx, `UPDATE migrations SET username=? WHERE id=?`, username, id)
	return err
}

// SetRepoMigrationState sets repos.migration_state (none|migrating|failed).
func (q *Q) SetRepoMigrationState(ctx context.Context, repoID, state string) error {
	_, err := q.exec(ctx, `UPDATE repos SET migration_state=? WHERE id=?`, state, repoID)
	return err
}

// RepoMigrationState reads repos.migration_state.
func (q *Q) RepoMigrationState(ctx context.Context, repoID string) (string, error) {
	var s string
	err := q.row(ctx, `SELECT migration_state FROM repos WHERE id=?`, repoID).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	return s, err
}

// MigrationItem is the idempotency record of one imported remote object.
type MigrationItem struct {
	MigrationID, Kind, RemoteID, LocalID string
	RemoteNumber                         int
}

// PutMigrationItem records an imported object; a repeat is a no-op (resume safe).
func (q *Q) PutMigrationItem(ctx context.Context, it MigrationItem) error {
	var num any
	if it.RemoteNumber > 0 {
		num = it.RemoteNumber
	}
	_, err := q.exec(ctx, `INSERT INTO migration_items (migration_id, kind, remote_id, remote_number, local_id) VALUES (?,?,?,?,?) ON CONFLICT (migration_id, kind, remote_id) DO NOTHING`,
		it.MigrationID, it.Kind, it.RemoteID, num, it.LocalID)
	return err
}

// MigrationItemLocal returns the local id for a remote object ("" when not imported yet).
func (q *Q) MigrationItemLocal(ctx context.Context, migrationID, kind, remoteID string) (string, error) {
	var id string
	err := q.row(ctx, `SELECT local_id FROM migration_items WHERE migration_id=? AND kind=? AND remote_id=?`, migrationID, kind, remoteID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// CountMigrationItems counts imported objects of a kind.
func (q *Q) CountMigrationItems(ctx context.Context, migrationID, kind string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM migration_items WHERE migration_id=? AND kind=?`, migrationID, kind).Scan(&n)
	return n, err
}

// SetMigrationAuthor maps a remote login to a local principal.
func (q *Q) SetMigrationAuthor(ctx context.Context, migrationID, remoteLogin, principalID string) error {
	_, err := q.exec(ctx, `INSERT INTO migration_authors (migration_id, remote_login, local_principal_id) VALUES (?,?,?) ON CONFLICT (migration_id, remote_login) DO UPDATE SET local_principal_id=excluded.local_principal_id`, migrationID, remoteLogin, principalID)
	return err
}

// MigrationAuthors returns the remote login → local principal map.
func (q *Q) MigrationAuthors(ctx context.Context, migrationID string) (map[string]string, error) {
	rows, err := q.rows(ctx, `SELECT remote_login, local_principal_id FROM migration_authors WHERE migration_id=?`, migrationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var l, p string
		if err := rows.Scan(&l, &p); err != nil {
			return nil, err
		}
		out[l] = p
	}
	return out, rows.Err()
}

// SetNextNumber sets the shared Issue/Pull Request counter to at least next (never lowers it).
func (q *Q) SetNextNumber(ctx context.Context, repoID string, next int) error {
	_, err := q.exec(ctx, `INSERT INTO repo_counters (repo_id, kind, next) VALUES (?, 'number', ?) ON CONFLICT (repo_id, kind) DO UPDATE SET next = CASE WHEN repo_counters.next < excluded.next THEN excluded.next ELSE repo_counters.next END`, repoID, next)
	return err
}

// MigrationItemMap returns remote_id → local_id for every imported object of a kind.
func (q *Q) MigrationItemMap(ctx context.Context, migrationID, kind string) (map[string]string, error) {
	rows, err := q.rows(ctx, `SELECT remote_id, local_id FROM migration_items WHERE migration_id=? AND kind=?`, migrationID, kind)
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

// RequeueMigration moves a failed migration back to queued (Retry).
func (q *Q) RequeueMigration(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `UPDATE migrations SET status='queued', error='', finished_at=NULL WHERE id=?`, id)
	return err
}

// DeleteMigration removes a migration record and (by cascade) its items and author mappings.
func (q *Q) DeleteMigration(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM migrations WHERE id=?`, id)
	return err
}
