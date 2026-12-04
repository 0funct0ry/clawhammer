package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Release asset states.
const (
	AssetUploading = "uploading"
	AssetAvailable = "available"
)

// ReleaseRow is a Release (M17). A draft has no PublishedAt and no tag resolved yet.
type ReleaseRow struct {
	ID, RepoID, Tag, TargetSHA, TargetRef, Title, Notes string
	Draft, Prerelease                                   bool
	LatestMode                                          string // auto|pin|never
	TagCreatedByRelease                                 bool
	AuthorID, AuthorKind, CreatedVia, SourceRunID       string
	CreatedAt, UpdatedAt                                time.Time
	PublishedAt                                         *time.Time
}

const relCols = `id, repo_id, tag, target_sha, target_ref, title, notes, is_draft, is_prerelease, latest_mode, tag_created_by_release, author_id, author_kind, created_via, source_run_id, created_at, updated_at, published_at`

func scanRelease(r scanner) (*ReleaseRow, error) {
	var x ReleaseRow
	var draft, pre, tcr int
	var c, u Time
	var p NullTime
	if err := r.Scan(&x.ID, &x.RepoID, &x.Tag, &x.TargetSHA, &x.TargetRef, &x.Title, &x.Notes, &draft, &pre, &x.LatestMode, &tcr,
		&x.AuthorID, &x.AuthorKind, &x.CreatedVia, &x.SourceRunID, &c, &u, &p); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "release.not_found", "release not found")
		}
		return nil, err
	}
	x.Draft, x.Prerelease, x.TagCreatedByRelease = draft != 0, pre != 0, tcr != 0
	x.CreatedAt, x.UpdatedAt, x.PublishedAt = c.T, u.T, p.T
	return &x, nil
}

func (q *Q) relArgs(x *ReleaseRow) []any {
	var pub any
	if x.PublishedAt != nil {
		pub = q.ts(*x.PublishedAt)
	}
	return []any{x.ID, x.RepoID, x.Tag, x.TargetSHA, x.TargetRef, x.Title, x.Notes, Bool(x.Draft), Bool(x.Prerelease), x.LatestMode,
		Bool(x.TagCreatedByRelease), x.AuthorID, x.AuthorKind, x.CreatedVia, x.SourceRunID, q.ts(x.CreatedAt), q.ts(x.UpdatedAt), pub}
}

// InsertRelease stores a Release; (repo_id, tag) is unique, so a duplicate is a unique violation.
func (q *Q) InsertRelease(ctx context.Context, x *ReleaseRow, now time.Time) error {
	if x.ID == "" {
		x.ID = domain.NewID()
	}
	if x.LatestMode == "" {
		x.LatestMode = "auto"
	}
	if x.AuthorKind == "" {
		x.AuthorKind = "user"
	}
	if x.CreatedVia == "" {
		x.CreatedVia = "ui"
	}
	x.CreatedAt, x.UpdatedAt = now, now
	_, err := q.exec(ctx, `INSERT INTO releases (`+relCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, q.relArgs(x)...)
	return err
}

// UpdateRelease rewrites every mutable column of a Release.
func (q *Q) UpdateRelease(ctx context.Context, x *ReleaseRow, now time.Time) error {
	x.UpdatedAt = now
	var pub any
	if x.PublishedAt != nil {
		pub = q.ts(*x.PublishedAt)
	}
	_, err := q.exec(ctx, `UPDATE releases SET tag=?, target_sha=?, target_ref=?, title=?, notes=?, is_draft=?, is_prerelease=?, latest_mode=?,
		tag_created_by_release=?, updated_at=?, published_at=? WHERE id=?`,
		x.Tag, x.TargetSHA, x.TargetRef, x.Title, x.Notes, Bool(x.Draft), Bool(x.Prerelease), x.LatestMode,
		Bool(x.TagCreatedByRelease), q.ts(now), pub, x.ID)
	return err
}

// ReleaseByTag loads a Release by tag.
func (q *Q) ReleaseByTag(ctx context.Context, repoID, tag string) (*ReleaseRow, error) {
	return scanRelease(q.row(ctx, `SELECT `+relCols+` FROM releases WHERE repo_id = ? AND tag = ?`, repoID, tag))
}

// ReleaseByID loads a Release by id.
func (q *Q) ReleaseByID(ctx context.Context, repoID, id string) (*ReleaseRow, error) {
	return scanRelease(q.row(ctx, `SELECT `+relCols+` FROM releases WHERE repo_id = ? AND id = ?`, repoID, id))
}

// DeleteRelease removes a Release row (assets cascade).
func (q *Q) DeleteRelease(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM releases WHERE id = ?`, id)
	return err
}

func (q *Q) releaseList(ctx context.Context, tail string, args ...any) ([]*ReleaseRow, error) {
	rows, err := q.rows(ctx, `SELECT `+relCols+` FROM releases `+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ReleaseRow
	for rows.Next() {
		x, err := scanRelease(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// ListReleases lists a Repository's Releases: drafts first (only when withDrafts), then by published time,
// newest first. Cursor pagination is by offset on this stable order.
func (q *Q) ListReleases(ctx context.Context, repoID string, withDrafts bool, offset, limit int) ([]*ReleaseRow, error) {
	where := `WHERE repo_id = ?`
	if !withDrafts {
		where += ` AND is_draft = 0`
	}
	return q.releaseList(ctx, where+` ORDER BY is_draft DESC, COALESCE(published_at, created_at) DESC, id DESC LIMIT ? OFFSET ?`, repoID, limit, offset)
}

// LatestCandidates returns published Releases that are not pre-releases and not "never" (capped at 5000).
func (q *Q) LatestCandidates(ctx context.Context, repoID string) ([]*ReleaseRow, error) {
	return q.releaseList(ctx, `WHERE repo_id = ? AND is_draft = 0 AND is_prerelease = 0 AND latest_mode <> 'never'
		ORDER BY published_at DESC, id DESC LIMIT 5000`, repoID)
}

// ReleaseCounts returns the published and draft counts of a Repository.
func (q *Q) ReleaseCounts(ctx context.Context, repoID string) (published, drafts int, err error) {
	err = q.row(ctx, `SELECT COALESCE(SUM(CASE WHEN is_draft = 0 THEN 1 ELSE 0 END), 0), COALESCE(SUM(CASE WHEN is_draft = 1 THEN 1 ELSE 0 END), 0)
		FROM releases WHERE repo_id = ?`, repoID).Scan(&published, &drafts)
	return
}

// ClearPin turns a pinned Release back to auto (unpublish, delete-adjacent, pre-release flips).
func (q *Q) ClearPin(ctx context.Context, repoID string) error {
	_, err := q.exec(ctx, `UPDATE releases SET latest_mode = 'auto' WHERE repo_id = ? AND latest_mode = 'pin'`, repoID)
	return err
}

// AssetRow is a Release asset.
type AssetRow struct {
	ID, ReleaseID, Name, BlobKey string
	Size                         int64
	SHA256, ContentType          string
	Downloads                    int64
	State                        string
	UploaderID, SourceArtifactID string
	CreatedAt                    time.Time
}

const assetCols = `id, release_id, name, blob_key, size, sha256, content_type, downloads, state, uploader_id, source_artifact_id, created_at`

func scanAsset(r scanner) (*AssetRow, error) {
	var a AssetRow
	var c Time
	if err := r.Scan(&a.ID, &a.ReleaseID, &a.Name, &a.BlobKey, &a.Size, &a.SHA256, &a.ContentType, &a.Downloads, &a.State, &a.UploaderID, &a.SourceArtifactID, &c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "release.asset_not_found", "asset not found")
		}
		return nil, err
	}
	a.CreatedAt = c.T
	return &a, nil
}

// InsertAsset stores an asset row in state uploading unless set; (release_id, name) is unique.
func (q *Q) InsertAsset(ctx context.Context, a *AssetRow, now time.Time) error {
	if a.ID == "" {
		a.ID = domain.NewID()
	}
	if a.State == "" {
		a.State = AssetUploading
	}
	if a.ContentType == "" {
		a.ContentType = "application/octet-stream"
	}
	a.CreatedAt = now
	_, err := q.exec(ctx, `INSERT INTO release_assets (`+assetCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.ReleaseID, a.Name, a.BlobKey, a.Size, a.SHA256, a.ContentType, a.Downloads, a.State, a.UploaderID, a.SourceArtifactID, q.ts(now))
	return err
}

// FinishAsset flips an uploading asset to available with its final size and checksum.
func (q *Q) FinishAsset(ctx context.Context, id string, size int64, sha string) error {
	_, err := q.exec(ctx, `UPDATE release_assets SET state = 'available', size = ?, sha256 = ? WHERE id = ?`, size, sha, id)
	return err
}

// AssetByID loads an asset of a Release.
func (q *Q) AssetByID(ctx context.Context, releaseID, id string) (*AssetRow, error) {
	return scanAsset(q.row(ctx, `SELECT `+assetCols+` FROM release_assets WHERE release_id = ? AND id = ?`, releaseID, id))
}

// AssetByName loads an asset of a Release by name.
func (q *Q) AssetByName(ctx context.Context, releaseID, name string) (*AssetRow, error) {
	return scanAsset(q.row(ctx, `SELECT `+assetCols+` FROM release_assets WHERE release_id = ? AND name = ?`, releaseID, name))
}

func (q *Q) assetList(ctx context.Context, where string, args ...any) ([]*AssetRow, error) {
	rows, err := q.rows(ctx, `SELECT `+assetCols+` FROM release_assets WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*AssetRow
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AssetsOfRelease lists available assets sorted by name.
func (q *Q) AssetsOfRelease(ctx context.Context, releaseID string) ([]*AssetRow, error) {
	return q.assetList(ctx, `release_id = ? AND state = 'available' ORDER BY name`, releaseID)
}

// CountAssets counts every asset row (including uploading) of a Release.
func (q *Q) CountAssets(ctx context.Context, releaseID string) (n int, err error) {
	err = q.row(ctx, `SELECT COUNT(*) FROM release_assets WHERE release_id = ?`, releaseID).Scan(&n)
	return
}

// RenameAsset changes an asset name (unique per Release).
func (q *Q) RenameAsset(ctx context.Context, id, name string) error {
	_, err := q.exec(ctx, `UPDATE release_assets SET name = ? WHERE id = ?`, name, id)
	return err
}

// DeleteAsset removes an asset row.
func (q *Q) DeleteAsset(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM release_assets WHERE id = ?`, id)
	return err
}

// BumpDownloads atomically increments an asset's download counter.
func (q *Q) BumpDownloads(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `UPDATE release_assets SET downloads = downloads + 1 WHERE id = ?`, id)
	return err
}

// StaleUploads lists uploading assets older than before (the crash sweeper).
func (q *Q) StaleUploads(ctx context.Context, before time.Time, limit int) ([]*AssetRow, error) {
	return q.assetList(ctx, `state = 'uploading' AND created_at <= ? ORDER BY created_at LIMIT ?`, q.ts(before), limit)
}

// AssetBlobKeysOfRelease lists all blob keys of a Release's assets.
func (q *Q) AssetBlobKeysOfRelease(ctx context.Context, releaseID string) ([]string, error) {
	rows, err := q.assetList(ctx, `release_id = ?`, releaseID)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(rows))
	for _, a := range rows {
		keys = append(keys, a.BlobKey)
	}
	return keys, nil
}

// ArchiveRow is an archive cache entry.
type ArchiveRow struct {
	RepoID, TreeSHA, Format, PrefixHash, BlobKey string
	Size                                         int64
	SHA256                                       string
	CreatedAt, LastUsedAt                        time.Time
	Pinned                                       bool
}

const arcCols = `repo_id, tree_sha, format, prefix_hash, blob_key, size, sha256, created_at, last_used_at, pinned`

func scanArchive(r scanner) (*ArchiveRow, error) {
	var a ArchiveRow
	var c, u Time
	var pin int
	if err := r.Scan(&a.RepoID, &a.TreeSHA, &a.Format, &a.PrefixHash, &a.BlobKey, &a.Size, &a.SHA256, &c, &u, &pin); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "archive.not_found", "archive not cached")
		}
		return nil, err
	}
	a.CreatedAt, a.LastUsedAt, a.Pinned = c.T, u.T, pin != 0
	return &a, nil
}

// ArchiveGet loads a cache entry.
func (q *Q) ArchiveGet(ctx context.Context, repoID, tree, format, prefixHash string) (*ArchiveRow, error) {
	return scanArchive(q.row(ctx, `SELECT `+arcCols+` FROM archive_cache WHERE repo_id=? AND tree_sha=? AND format=? AND prefix_hash=?`,
		repoID, tree, format, prefixHash))
}

// ArchivePut inserts a cache entry; a concurrent builder's duplicate is a unique violation.
func (q *Q) ArchivePut(ctx context.Context, a *ArchiveRow, now time.Time) error {
	a.CreatedAt, a.LastUsedAt = now, now
	_, err := q.exec(ctx, `INSERT INTO archive_cache (`+arcCols+`) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		a.RepoID, a.TreeSHA, a.Format, a.PrefixHash, a.BlobKey, a.Size, a.SHA256, q.ts(now), q.ts(now), Bool(a.Pinned))
	return err
}

// ArchiveTouch records a use of an entry (and optionally pins it).
func (q *Q) ArchiveTouch(ctx context.Context, repoID, tree, format, prefixHash string, pin bool, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE archive_cache SET last_used_at = ?, pinned = CASE WHEN ? = 1 THEN 1 ELSE pinned END
		WHERE repo_id=? AND tree_sha=? AND format=? AND prefix_hash=?`, q.ts(now), Bool(pin), repoID, tree, format, prefixHash)
	return err
}

// ArchivesUnusedSince lists unpinned entries last used before the cutoff.
func (q *Q) ArchivesUnusedSince(ctx context.Context, cutoff time.Time, limit int) ([]*ArchiveRow, error) {
	rows, err := q.rows(ctx, `SELECT `+arcCols+` FROM archive_cache WHERE pinned = 0 AND last_used_at <= ? ORDER BY last_used_at LIMIT ?`, q.ts(cutoff), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ArchiveRow
	for rows.Next() {
		a, err := scanArchive(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ArchiveDelete removes a cache entry.
func (q *Q) ArchiveDelete(ctx context.Context, repoID, tree, format, prefixHash string) error {
	_, err := q.exec(ctx, `DELETE FROM archive_cache WHERE repo_id=? AND tree_sha=? AND format=? AND prefix_hash=?`, repoID, tree, format, prefixHash)
	return err
}

// RunReleaseRow is the outcome of a Run's release finalisation.
type RunReleaseRow struct {
	RunID, RepoID, ReleaseID, Status, Message string
	AssetsAttached                            int
	FinishedAt                                time.Time
}

// UpsertRunRelease stores or replaces a Run's release outcome (idempotent per run).
func (q *Q) UpsertRunRelease(ctx context.Context, x *RunReleaseRow, now time.Time) error {
	if _, err := q.exec(ctx, `DELETE FROM run_releases WHERE run_id = ?`, x.RunID); err != nil {
		return err
	}
	x.FinishedAt = now
	_, err := q.exec(ctx, `INSERT INTO run_releases (run_id, repo_id, release_id, status, message, assets_attached, finished_at) VALUES (?,?,?,?,?,?,?)`,
		x.RunID, x.RepoID, x.ReleaseID, x.Status, x.Message, x.AssetsAttached, q.ts(now))
	return err
}

// RunReleaseByRun loads a Run's release outcome.
func (q *Q) RunReleaseByRun(ctx context.Context, runID string) (*RunReleaseRow, error) {
	var x RunReleaseRow
	var f Time
	err := q.row(ctx, `SELECT run_id, repo_id, release_id, status, message, assets_attached, finished_at FROM run_releases WHERE run_id = ?`, runID).
		Scan(&x.RunID, &x.RepoID, &x.ReleaseID, &x.Status, &x.Message, &x.AssetsAttached, &f)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.ErrNotFound, "release.run_not_found", "no release outcome for this run")
	}
	x.FinishedAt = f.T
	return &x, err
}

// ReleaseBlobKeysOfRepo lists every release asset and archive blob key of a Repository (for purging).
func (q *Q) ReleaseBlobKeysOfRepo(ctx context.Context, repoID string) ([]string, error) {
	var keys []string
	rows, err := q.rows(ctx, `SELECT a.blob_key FROM release_assets a JOIN releases r ON r.id = a.release_id WHERE r.repo_id = ?
		UNION ALL SELECT blob_key FROM archive_cache WHERE repo_id = ?`, repoID, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// MergedPull is the light record generated notes need for one merged Pull Request.
type MergedPull struct {
	Number                               int
	Title, AuthorSlug, AuthorKind        string
	MergeSHA, Strategy, BaseSHA, HeadSHA string
	MergedAt                             time.Time
	Labels                               []string // lower-cased
}

// MergedPulls lists every merged Pull Request of a Repository by merge time then number.
func (q *Q) MergedPulls(ctx context.Context, repoID string) ([]*MergedPull, error) {
	rows, err := q.rows(ctx, `SELECT i.id, i.number, i.title, p.slug, p.kind, pr.merge_sha, pr.merge_strategy, pr.base_sha, pr.head_sha, pr.merged_at
		FROM issues i JOIN pull_requests pr ON pr.issue_id = i.id JOIN principals p ON p.id = i.author_id
		WHERE i.repo_id = ? AND i.kind = 'pr' AND pr.merged_at IS NOT NULL ORDER BY pr.merged_at, i.number`, repoID)
	if err != nil {
		return nil, err
	}
	var out []*MergedPull
	byID := map[string]*MergedPull{}
	for rows.Next() {
		var id string
		var m MergedPull
		var at Time
		if err := rows.Scan(&id, &m.Number, &m.Title, &m.AuthorSlug, &m.AuthorKind, &m.MergeSHA, &m.Strategy, &m.BaseSHA, &m.HeadSHA, &at); err != nil {
			rows.Close()
			return nil, err
		}
		m.MergedAt = at.T
		out = append(out, &m)
		byID[id] = &m
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	lr, err := q.rows(ctx, `SELECT il.issue_id, l.name FROM issue_labels il JOIN labels l ON l.id = il.label_id JOIN issues i ON i.id = il.issue_id
		WHERE i.repo_id = ? AND i.kind = 'pr'`, repoID)
	if err != nil {
		return nil, err
	}
	defer lr.Close()
	for lr.Next() {
		var id, name string
		if err := lr.Scan(&id, &name); err != nil {
			return nil, err
		}
		if m := byID[id]; m != nil {
			m.Labels = append(m.Labels, strings.ToLower(name))
		}
	}
	return out, lr.Err()
}

// RunsNeedingRelease lists successful tag Runs since the cutoff with no recorded release outcome
// (the durable catch-up for release.attach after a restart).
func (q *Q) RunsNeedingRelease(ctx context.Context, since time.Time, limit int) ([]*Run, error) {
	rs, err := q.rows(ctx, `SELECT `+runCols+` FROM runs r WHERE r.status = 'completed' AND r.conclusion = 'success'
		AND r.ref LIKE 'refs/tags/%' AND r.trigger IN ('tag','manual') AND r.pr_id = '' AND r.created_at >= ?
		AND NOT EXISTS (SELECT 1 FROM run_releases x WHERE x.run_id = r.id) ORDER BY r.created_at LIMIT ?`, q.ts(since), limit)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Run
	for rs.Next() {
		r, err := scanRun(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}
