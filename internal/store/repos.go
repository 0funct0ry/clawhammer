package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const repoSelect = `SELECT r.id, r.owner_kind, r.owner_id, COALESCE(p.slug, o.slug), r.name, r.description, r.visibility, r.default_branch,
 r.is_archived, r.is_template, r.size_bytes, r.pushed_at, r.created_at, r.forked_from_id, r.template_from_id, r.archived_at, r.is_mirror, r.migration_state
 FROM repos r LEFT JOIN principals p ON r.owner_kind = 'user' AND p.id = r.owner_id
 LEFT JOIN orgs o ON r.owner_kind = 'org' AND o.id = r.owner_id`

func scanRepo(r interface{ Scan(...any) error }) (*domain.Repo, error) {
	var x domain.Repo
	var arch, tmpl, mirror int
	var pushed, archivedAt NullTime
	var created Time
	var forked, tmplFrom sql.NullString
	if err := r.Scan(&x.ID, &x.OwnerKind, &x.OwnerID, &x.Owner, &x.Name, &x.Description, &x.Visibility, &x.DefaultBranch,
		&arch, &tmpl, &x.SizeBytes, &pushed, &created, &forked, &tmplFrom, &archivedAt, &mirror, &x.MigrationState); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
		}
		return nil, err
	}
	x.IsArchived, x.IsTemplate, x.IsMirror = arch == 1, tmpl == 1, mirror == 1
	x.PushedAt, x.CreatedAt = pushed.T, created.T
	x.ForkedFromID, x.TemplateFromID, x.ArchivedAt = forked.String, tmplFrom.String, archivedAt.T
	x.Empty = x.PushedAt == nil
	return &x, nil
}

// CreateRepo inserts a Repository. A duplicate name under the Owner is a conflict.
func (q *Q) CreateRepo(ctx context.Context, r *domain.Repo, now time.Time) error {
	var forked, tmpl any
	if r.ForkedFromID != "" {
		forked = r.ForkedFromID
	}
	if r.TemplateFromID != "" {
		tmpl = r.TemplateFromID
	}
	_, err := q.exec(ctx, `INSERT INTO repos (id, owner_kind, owner_id, name, description, visibility, default_branch, forked_from_id, template_from_id, created_at, updated_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, r.ID, r.OwnerKind, r.OwnerID, r.Name, r.Description, r.Visibility, r.DefaultBranch, forked, tmpl, q.ts(now), q.ts(now))
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "repo.exists", "a Repository with that name already exists")
	}
	return err
}

// RepoByID loads a live Repository by ID.
func (q *Q) RepoByID(ctx context.Context, id string) (*domain.Repo, error) {
	return scanRepo(q.row(ctx, repoSelect+` WHERE r.id = ? AND r.deleted_at IS NULL`, id))
}

// RepoByPath loads a live Repository by Owner slug and name (case-insensitive).
func (q *Q) RepoByPath(ctx context.Context, owner, name string) (*domain.Repo, error) {
	return scanRepo(q.row(ctx, repoSelect+` WHERE COALESCE(p.slug, o.slug) = ? AND lower(r.name) = lower(?) AND r.deleted_at IS NULL`, owner, name))
}

// ListReposByOwner lists live Repositories of an Owner, newest push first. When publicOnly is
// set only public ones are returned; otherwise visibleTo restricts nothing (callers filter).
func (q *Q) ListReposByOwner(ctx context.Context, ownerID string, publicOnly bool, limit int) ([]*domain.Repo, error) {
	query := repoSelect + ` WHERE r.owner_id = ? AND r.deleted_at IS NULL`
	if publicOnly {
		query += ` AND r.visibility = 'public'`
	}
	query += ` ORDER BY r.name ASC LIMIT ?`
	rows, err := q.rows(ctx, query, ownerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Repo
	for rows.Next() {
		r, err := scanRepo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateRepo changes description, default branch and visibility.
func (q *Q) UpdateRepo(ctx context.Context, id, description, defaultBranch, visibility string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE repos SET description = ?, default_branch = ?, visibility = ?, updated_at = ? WHERE id = ?`,
		description, defaultBranch, visibility, q.ts(now), id)
	return err
}

// MarkPushed records a successful push and the new on-disk size.
func (q *Q) MarkPushed(ctx context.Context, id string, size int64, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE repos SET pushed_at = ?, size_bytes = ?, updated_at = ? WHERE id = ?`, q.ts(now), size, q.ts(now), id)
	return err
}

// CommitRow is one commit_index entry.
type CommitRow struct {
	SHA, Parents string
	Generation   int
	CommittedAt  time.Time
	// AuthorEmail is lowercased; "" is stored as an empty string so the row counts as filled.
	AuthorEmail string
	AuthorAt    time.Time
}

// UpsertCommit inserts a commit_index row if absent.
func (q *Q) UpsertCommit(ctx context.Context, repoID string, c CommitRow) error {
	at := c.AuthorAt
	if at.IsZero() {
		at = c.CommittedAt
	}
	// A row indexed before M10.7 has no author yet; a later walk fills it in.
	_, err := q.exec(ctx, `INSERT INTO commit_index (repo_id, sha, parents, generation, committed_at, author_email, author_at) VALUES (?, ?, ?, ?, ?, ?, ?)
 ON CONFLICT (repo_id, sha) DO UPDATE SET author_email = excluded.author_email, author_at = excluded.author_at
 WHERE commit_index.author_email IS NULL`, repoID, c.SHA, c.Parents, c.Generation, q.ts(c.CommittedAt), c.AuthorEmail, q.ts(at))
	return err
}

// CommitGeneration returns the generation number of an indexed commit.
// Rows without an author (indexed before M10.7) report not-indexed so that the next walk backfills them.
func (q *Q) CommitGeneration(ctx context.Context, repoID, sha string) (int, bool, error) {
	var g int
	err := q.row(ctx, `SELECT generation FROM commit_index WHERE repo_id = ? AND sha = ? AND author_email IS NOT NULL`, repoID, sha).Scan(&g)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return g, err == nil, err
}

// CountCommits returns the number of indexed commits.
func (q *Q) CountCommits(ctx context.Context, repoID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM commit_index WHERE repo_id = ?`, repoID).Scan(&n)
	return n, err
}

// InsertEvent appends an Event to the outbox, assigning the next monotonic seq (M16).
// Private Repositories' Events are stored with visibility "private".
func (q *Q) InsertEvent(ctx context.Context, typ, ownerID, repoID, actorID string, payload any, now time.Time) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	vis := "public"
	if repoID != "" {
		var v string
		if err := q.row(ctx, `SELECT visibility FROM repos WHERE id = ?`, repoID).Scan(&v); err == nil && v != "public" {
			vis = "private"
		}
	}
	if q.s.Dialect == Postgres {
		// serialise appenders so seq order equals commit order
		if _, err := q.exec(ctx, `SELECT pg_advisory_xact_lock(1601)`); err != nil {
			return err
		}
	}
	_, err = q.exec(ctx, `INSERT INTO events (id, type, owner_id, repo_id, actor_id, payload, created_at, seq, visibility)
		VALUES (?, ?, ?, ?, ?, ?, ?, (SELECT COALESCE(MAX(seq), 0) + 1 FROM events), ?)`,
		domain.NewID(), typ, ownerID, repoID, actorID, string(b), q.ts(now), vis)
	if err != nil {
		return err
	}
	if q.wrote != nil {
		*q.wrote = true
	} else {
		q.s.kickEvents()
	}
	return nil
}

// CountEvents counts Events of a type for a Repository.
func (q *Q) CountEvents(ctx context.Context, typ, repoID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM events WHERE type = ? AND repo_id = ?`, typ, repoID).Scan(&n)
	return n, err
}

// ---- tokens ----

const tokenSelect = `SELECT id, principal_id, kind, name, prefix, scopes, repo_ids, expires_at, last_used_at, created_at FROM tokens`

func scanToken(r interface{ Scan(...any) error }) (*domain.Token, error) {
	var t domain.Token
	var scopes string
	var repoIDs sql.NullString
	var exp, last NullTime
	var created Time
	if err := r.Scan(&t.ID, &t.PrincipalID, &t.Kind, &t.Name, &t.Prefix, &scopes, &repoIDs, &exp, &last, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "token.not_found", "token not found")
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(scopes), &t.Scopes)
	if repoIDs.Valid {
		_ = json.Unmarshal([]byte(repoIDs.String), &t.RepoIDs)
	}
	t.ExpiresAt, t.LastUsedAt, t.CreatedAt = exp.T, last.T, created.T
	return &t, nil
}

// CreateToken stores a token by the SHA-256 of its secret.
func (q *Q) CreateToken(ctx context.Context, t *domain.Token, hash string, now time.Time) error {
	scopes, _ := json.Marshal(t.Scopes)
	var repoIDs any
	if len(t.RepoIDs) > 0 {
		b, _ := json.Marshal(t.RepoIDs)
		repoIDs = string(b)
	}
	_, err := q.exec(ctx, `INSERT INTO tokens (id, principal_id, kind, name, prefix, hash, scopes, repo_ids, expires_at, created_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, t.ID, t.PrincipalID, t.Kind, t.Name, t.Prefix, hash, string(scopes), repoIDs, q.tsPtr(t.ExpiresAt), q.ts(now))
	return err
}

// TokenByHash loads a token by secret hash.
func (q *Q) TokenByHash(ctx context.Context, hash string) (*domain.Token, error) {
	return scanToken(q.row(ctx, tokenSelect+` WHERE hash = ?`, hash))
}

// ListTokens lists a principal's tokens, newest first.
func (q *Q) ListTokens(ctx context.Context, principalID string) ([]*domain.Token, error) {
	rows, err := q.rows(ctx, tokenSelect+` WHERE principal_id = ? ORDER BY created_at DESC`, principalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Token
	for rows.Next() {
		t, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DeleteToken revokes a token owned by the principal. Returns false if none matched.
func (q *Q) DeleteToken(ctx context.Context, principalID, id string) (bool, error) {
	res, err := q.exec(ctx, `DELETE FROM tokens WHERE id = ? AND principal_id = ?`, id, principalID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// TouchToken sets last_used_at.
func (q *Q) TouchToken(ctx context.Context, id string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE tokens SET last_used_at = ? WHERE id = ?`, q.ts(now), id)
	return err
}

// DeleteRepoHard removes a Repository row (used to roll back a failed creation).
func (q *Q) DeleteRepoHard(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM repos WHERE id = ?`, id)
	return err
}

// SetArchived marks a Repository archived (or not) and stamps archived_at.
func (q *Q) SetArchived(ctx context.Context, id string, archived bool, now time.Time) error {
	if archived {
		_, err := q.exec(ctx, `UPDATE repos SET is_archived = 1, archived_at = ?, updated_at = ? WHERE id = ?`, q.ts(now), q.ts(now), id)
		return err
	}
	_, err := q.exec(ctx, `UPDATE repos SET is_archived = 0, archived_at = NULL, updated_at = ? WHERE id = ?`, q.ts(now), id)
	return err
}

// SetTemplate toggles the template flag.
func (q *Q) SetTemplate(ctx context.Context, id string, on bool, now time.Time) error {
	v := 0
	if on {
		v = 1
	}
	_, err := q.exec(ctx, `UPDATE repos SET is_template = ?, updated_at = ? WHERE id = ?`, v, q.ts(now), id)
	return err
}

// SoftDeleteRepo hides a Repository; its name stays reserved until it is purged.
func (q *Q) SoftDeleteRepo(ctx context.Context, id string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE repos SET deleted_at = ?, updated_at = ? WHERE id = ?`, q.ts(now), q.ts(now), id)
	return err
}

// RestoreRepo clears deleted_at.
func (q *Q) RestoreRepo(ctx context.Context, id string, now time.Time) error {
	res, err := q.exec(ctx, `UPDATE repos SET deleted_at = NULL, updated_at = ? WHERE id = ? AND deleted_at IS NOT NULL`, q.ts(now), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Err(domain.ErrNotFound, "repo.not_found", "no deleted Repository with that id")
	}
	return nil
}

// DeletedRepoByID loads a soft-deleted Repository.
func (q *Q) DeletedRepoByID(ctx context.Context, id string) (*domain.Repo, error) {
	return scanRepo(q.row(ctx, repoSelect+` WHERE r.id = ? AND r.deleted_at IS NOT NULL`, id))
}

// ListDeletedRepos lists soft-deleted Repositories, newest deletion first.
func (q *Q) ListDeletedRepos(ctx context.Context) ([]*domain.Repo, error) {
	rs, err := q.rows(ctx, repoSelect+` WHERE r.deleted_at IS NOT NULL ORDER BY r.deleted_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*domain.Repo
	for rs.Next() {
		r, err := scanRepo(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// ExpiredDeletedRepos lists Repositories soft-deleted before cutoff.
func (q *Q) ExpiredDeletedRepos(ctx context.Context, cutoff time.Time) ([]*domain.Repo, error) {
	rs, err := q.rows(ctx, repoSelect+` WHERE r.deleted_at IS NOT NULL AND r.deleted_at < ?`, q.ts(cutoff))
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*domain.Repo
	for rs.Next() {
		r, err := scanRepo(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// DetachForks clears forked_from_id of every fork of a purged Repository.
func (q *Q) DetachForks(ctx context.Context, parentID string) error {
	_, err := q.exec(ctx, `UPDATE repos SET forked_from_id = NULL WHERE forked_from_id = ?`, parentID)
	return err
}

// ForkOf returns the owner's existing fork of a Repository, if any.
func (q *Q) ForkOf(ctx context.Context, ownerID, parentID string) (*domain.Repo, error) {
	return scanRepo(q.row(ctx, repoSelect+` WHERE r.owner_id = ? AND r.forked_from_id = ? AND r.deleted_at IS NULL`, ownerID, parentID))
}

// ListForks lists the live forks of a Repository, newest first.
func (q *Q) ListForks(ctx context.Context, parentID string) ([]*domain.Repo, error) {
	rs, err := q.rows(ctx, repoSelect+` WHERE r.forked_from_id = ? AND r.deleted_at IS NULL ORDER BY r.created_at DESC`, parentID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*domain.Repo
	for rs.Next() {
		r, err := scanRepo(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}
