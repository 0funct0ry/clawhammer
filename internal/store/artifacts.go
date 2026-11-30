package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Artifact statuses.
const (
	ArtifactAvailable = "available"
	ArtifactExpired   = "expired"
)

// ArtifactRow is an uploaded Artifact (a tar.zst object in the blob store).
type ArtifactRow struct {
	ID, RepoID, RunID, JobID, Name, Kind, BlobKey string
	Size                                          int64
	SHA256                                        string
	FileCount                                     int
	Status                                        string
	ExpiresAt                                     *time.Time
	CreatedAt                                     time.Time
}

const artCols = `id, repo_id, run_id, job_id, name, kind, blob_key, size, sha256, file_count, status, expires_at, created_at`

func scanArtifact(r scanner) (*ArtifactRow, error) {
	var a ArtifactRow
	var exp NullTime
	var c Time
	if err := r.Scan(&a.ID, &a.RepoID, &a.RunID, &a.JobID, &a.Name, &a.Kind, &a.BlobKey, &a.Size, &a.SHA256, &a.FileCount, &a.Status, &exp, &c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "artifact.not_found", "artifact not found")
		}
		return nil, err
	}
	a.ExpiresAt, a.CreatedAt = exp.T, c.T
	return &a, nil
}

// InsertArtifact stores a row; (job_id, name) is unique, so a duplicate is a unique violation.
func (q *Q) InsertArtifact(ctx context.Context, a *ArtifactRow, now time.Time) error {
	if a.ID == "" {
		a.ID = domain.NewID()
	}
	if a.Kind == "" {
		a.Kind = "file"
	}
	a.Status, a.CreatedAt = ArtifactAvailable, now
	var exp any
	if a.ExpiresAt != nil {
		exp = q.ts(*a.ExpiresAt)
	}
	_, err := q.exec(ctx, `INSERT INTO artifacts (`+artCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.RepoID, a.RunID, a.JobID, a.Name, a.Kind, a.BlobKey, a.Size, a.SHA256, a.FileCount, a.Status, exp, q.ts(now))
	return err
}

// ArtifactByID loads one Artifact.
func (q *Q) ArtifactByID(ctx context.Context, id string) (*ArtifactRow, error) {
	return scanArtifact(q.row(ctx, `SELECT `+artCols+` FROM artifacts WHERE id = ?`, id))
}

func (q *Q) artifactList(ctx context.Context, where string, args ...any) ([]*ArtifactRow, error) {
	rows, err := q.rows(ctx, `SELECT `+artCols+` FROM artifacts WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ArtifactRow
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ArtifactsOfRun lists a Run's Artifacts ordered by Job and name.
func (q *Q) ArtifactsOfRun(ctx context.Context, runID string) ([]*ArtifactRow, error) {
	return q.artifactList(ctx, `run_id = ? ORDER BY job_id, name`, runID)
}

// RepoArtifactBytes sums the size of a Repository's non-expired Artifacts (the quota counter).
func (q *Q) RepoArtifactBytes(ctx context.Context, repoID string) (n int64, err error) {
	err = q.row(ctx, `SELECT COALESCE(SUM(size), 0) FROM artifacts WHERE repo_id = ? AND status = 'available'`, repoID).Scan(&n)
	return
}

// ExpiredArtifacts lists available Artifacts whose expiry has passed.
func (q *Q) ExpiredArtifacts(ctx context.Context, now time.Time, limit int) ([]*ArtifactRow, error) {
	return q.artifactList(ctx, `status = 'available' AND expires_at IS NOT NULL AND expires_at <= ? ORDER BY expires_at LIMIT ?`, q.ts(now), limit)
}

// MarkArtifactExpired flags a row whose blob was removed.
func (q *Q) MarkArtifactExpired(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `UPDATE artifacts SET status = 'expired', size = 0 WHERE id = ?`, id)
	return err
}

// ArtifactBlobKeysOfRepo lists every blob key of a Repository (for purging).
func (q *Q) ArtifactBlobKeysOfRepo(ctx context.Context, repoID string) ([]string, error) {
	rows, err := q.artifactList(ctx, `repo_id = ? AND status = 'available'`, repoID)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.BlobKey)
	}
	return keys, nil
}

// CacheRow is a stored cache entry (a tar.zst object).
type CacheRow struct {
	ID, RepoID, Scope, Key, Version, SHA256, BlobKey string
	Size                                             int64
	CreatedAt, LastUsedAt                            time.Time
}

const cacheCols = `id, repo_id, scope, key, version, size, sha256, blob_key, created_at, last_used_at`

func scanCache(r scanner) (*CacheRow, error) {
	var c CacheRow
	var a, b Time
	if err := r.Scan(&c.ID, &c.RepoID, &c.Scope, &c.Key, &c.Version, &c.Size, &c.SHA256, &c.BlobKey, &a, &b); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "cache.not_found", "cache entry not found")
		}
		return nil, err
	}
	c.CreatedAt, c.LastUsedAt = a.T, b.T
	return &c, nil
}

func (q *Q) cacheList(ctx context.Context, where string, args ...any) ([]*CacheRow, error) {
	rows, err := q.rows(ctx, `SELECT `+cacheCols+` FROM caches WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*CacheRow
	for rows.Next() {
		c, err := scanCache(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// FindCache returns the entry with exactly this scope, key and version (domain.ErrNotFound if none).
func (q *Q) FindCache(ctx context.Context, repoID, scope, key, version string) (*CacheRow, error) {
	return scanCache(q.row(ctx, `SELECT `+cacheCols+` FROM caches WHERE repo_id=? AND scope=? AND key=? AND version=?`, repoID, scope, key, version))
}

// FindCachePrefix returns the newest entry in scope whose key starts with prefix (same version).
func (q *Q) FindCachePrefix(ctx context.Context, repoID, scope, prefix, version string) (*CacheRow, error) {
	rows, err := q.cacheList(ctx, `repo_id=? AND scope=? AND version=? AND substr(key, 1, ?) = ? ORDER BY created_at DESC, id DESC LIMIT 1`, repoID, scope, version, len(prefix), prefix)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, domain.Err(domain.ErrNotFound, "cache.not_found", "cache entry not found")
	}
	return rows[0], nil
}

// InsertCache stores a new entry; an existing (repo, scope, key, version) is a unique violation.
func (q *Q) InsertCache(ctx context.Context, c *CacheRow, now time.Time) error {
	if c.ID == "" {
		c.ID = domain.NewID()
	}
	c.CreatedAt, c.LastUsedAt = now, now
	_, err := q.exec(ctx, `INSERT INTO caches (`+cacheCols+`) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		c.ID, c.RepoID, c.Scope, c.Key, c.Version, c.Size, c.SHA256, c.BlobKey, q.ts(now), q.ts(now))
	return err
}

// TouchCache records a restore (LRU).
func (q *Q) TouchCache(ctx context.Context, id string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE caches SET last_used_at = ? WHERE id = ?`, q.ts(now), id)
	return err
}

// ListCaches lists a Repository's entries, most recently used first.
func (q *Q) ListCaches(ctx context.Context, repoID string) ([]*CacheRow, error) {
	return q.cacheList(ctx, `repo_id = ? ORDER BY last_used_at DESC, id`, repoID)
}

// CacheByID loads an entry of repoID.
func (q *Q) CacheByID(ctx context.Context, repoID, id string) (*CacheRow, error) {
	return scanCache(q.row(ctx, `SELECT `+cacheCols+` FROM caches WHERE repo_id=? AND id=?`, repoID, id))
}

// DeleteCacheRow removes a row.
func (q *Q) DeleteCacheRow(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM caches WHERE id = ?`, id)
	return err
}

// RepoCacheBytes sums a Repository's cache sizes.
func (q *Q) RepoCacheBytes(ctx context.Context, repoID string) (n int64, err error) {
	err = q.row(ctx, `SELECT COALESCE(SUM(size), 0) FROM caches WHERE repo_id = ?`, repoID).Scan(&n)
	return
}

// StaleCaches lists entries not used since before (retention sweep).
func (q *Q) StaleCaches(ctx context.Context, before time.Time, limit int) ([]*CacheRow, error) {
	return q.cacheList(ctx, `last_used_at < ? ORDER BY last_used_at LIMIT ?`, q.ts(before), limit)
}

// SetJobCacheResults stores the per-Job cache outcome JSON.
func (q *Q) SetJobCacheResults(ctx context.Context, jobID, js string) error {
	_, err := q.exec(ctx, `UPDATE jobs SET cache_results = ? WHERE id = ?`, js, jobID)
	return err
}

// JobCacheResults returns the stored JSON ("[]" when none).
func (q *Q) JobCacheResults(ctx context.Context, jobID string) (js string, err error) {
	err = q.row(ctx, `SELECT cache_results FROM jobs WHERE id = ?`, jobID).Scan(&js)
	return
}
