package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// GhostSlug is the reserved, non-login principal that owns imported content whose author could
// not be mapped (M18, Q-M18-1).
const GhostSlug = "ghost"

// Provenance records where imported content came from.
type Provenance struct{ Author, AuthorID, AuthorURL, Provider string }

// ImportedPull is the pull_requests part of an imported Pull Request.
type ImportedPull struct {
	HeadRepoID, HeadRef, HeadSHA, BaseRef, BaseSHA, MergeBase string
	Draft                                                     bool
	MergedAt                                                  *time.Time
	MergedBy, MergeSHA, MergeStrategy, Reason                 string // Reason is shown as mergeable_reason (fork PRs)
}

// ImportedIssue is an Issue or PR with its remote number and timestamps preserved.
type ImportedIssue struct {
	ID, RepoID, Kind, Title, Body, State, StateReason, AuthorID, MilestoneID string
	Number                                                                   int
	Locked                                                                   bool
	CreatedAt, UpdatedAt                                                     time.Time
	ClosedAt                                                                 *time.Time
	Prov                                                                     Provenance
	Pull                                                                     *ImportedPull
}

// EnsureGhost returns the id of the ghost principal, creating it on first use. It is a User row
// that cannot log in (the password hash matches nothing) and whose slug is reserved.
func (q *Q) EnsureGhost(ctx context.Context, now time.Time) (string, error) {
	var id string
	err := q.row(ctx, `SELECT id FROM principals WHERE slug = ?`, GhostSlug).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	id = domain.NewID()
	if _, err := q.exec(ctx, `INSERT INTO principals (id, kind, slug, display_name, created_at) VALUES (?, 'user', ?, 'Ghost', ?)`, id, GhostSlug, q.ts(now)); err != nil {
		return "", err
	}
	if _, err := q.exec(ctx, `INSERT INTO users (principal_id, email, password_hash, is_site_admin) VALUES (?, ?, '!', ?)`, id, "ghost@ghost.invalid", Bool(false)); err != nil {
		return "", err
	}
	return id, nil
}

// ImportIssue inserts an Issue or PR with the given number and timestamps. It never touches the
// counter (call SetNextNumber at the end) and does not index; use ReindexIssue in the batch.
func (q *Q) ImportIssue(ctx context.Context, i *ImportedIssue) error {
	if i.Kind == "" {
		i.Kind = "issue"
	}
	var ms any
	if i.MilestoneID != "" {
		ms = i.MilestoneID
	}
	if _, err := q.exec(ctx, `INSERT INTO issues (id, repo_id, number, kind, title, body, state, state_reason, author_id, milestone_id, locked, comment_count, created_at, updated_at, closed_at,
 original_author, original_author_id, original_author_url, original_provider, imported)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, 1)`,
		i.ID, i.RepoID, i.Number, i.Kind, i.Title, i.Body, i.State, i.StateReason, i.AuthorID, ms, Bool(i.Locked), q.ts(i.CreatedAt), q.ts(i.UpdatedAt), q.tsPtr(i.ClosedAt),
		i.Prov.Author, i.Prov.AuthorID, i.Prov.AuthorURL, i.Prov.Provider); err != nil {
		return err
	}
	if p := i.Pull; p != nil {
		var mb any
		if p.MergedBy != "" {
			mb = p.MergedBy
		}
		_, err := q.exec(ctx, `INSERT INTO pull_requests (issue_id, head_repo_id, head_ref, head_sha, base_ref, base_sha, merge_base, is_draft, merged_at, merged_by, merge_sha, merge_strategy, mergeable, mergeable_reason, conflicts)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'unknown', ?, '[]')`,
			i.ID, p.HeadRepoID, p.HeadRef, p.HeadSHA, p.BaseRef, p.BaseSHA, p.MergeBase, Bool(p.Draft), q.tsPtr(p.MergedAt), mb, p.MergeSHA, p.MergeStrategy, p.Reason)
		return err
	}
	return nil
}

// ImportComment inserts a conversation comment (or event row) with its original time.
func (q *Q) ImportComment(ctx context.Context, id, issueID, authorID, body, kind, event string, created time.Time, edited *time.Time, p Provenance) error {
	if kind == "" {
		kind = "comment"
	}
	if _, err := q.exec(ctx, `INSERT INTO comments (id, issue_id, author_id, body, kind, event, created_at, edited_at, original_author, original_author_id, original_author_url, original_provider, imported)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`,
		id, issueID, authorID, body, kind, event, q.ts(created), q.tsPtr(edited), p.Author, p.AuthorID, p.AuthorURL, p.Provider); err != nil {
		return err
	}
	if kind == "comment" {
		_, err := q.exec(ctx, `UPDATE issues SET comment_count = comment_count + 1 WHERE id = ?`, issueID)
		return err
	}
	return nil
}

// ImportReview inserts a submitted review. Imported reviews carry imported=1 so the protection
// evaluator can skip them (never counted toward required approvals).
func (q *Q) ImportReview(ctx context.Context, id, issueID, authorID, state, body, sha string, submitted time.Time, p Provenance) error {
	_, err := q.exec(ctx, `INSERT INTO reviews (id, issue_id, author_id, state, body, commit_sha, created_at, submitted_at, original_author, original_author_id, original_author_url, original_provider, imported)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`,
		id, issueID, authorID, state, body, sha, q.ts(submitted), q.ts(submitted), p.Author, p.AuthorID, p.AuthorURL, p.Provider)
	return err
}

// ImportReviewComment inserts an inline comment.
func (q *Q) ImportReviewComment(ctx context.Context, c *domain.ReviewComment, outdated bool, p Provenance) error {
	var parent any
	if c.ParentID != "" {
		parent = c.ParentID
	}
	_, err := q.exec(ctx, `INSERT INTO review_comments (id, issue_id, review_id, author_id, parent_id, path, side, line, start_line, commit_sha, body, outdated, created_at, original_author, original_author_id, original_author_url, original_provider, imported)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`,
		c.ID, c.IssueID, c.ReviewID, c.Author.ID, parent, c.Path, strings.ToLower(c.Side), c.Line, c.StartLine, c.CommitSHA, c.Body, Bool(outdated), q.ts(c.CreatedAt),
		p.Author, p.AuthorID, p.AuthorURL, p.Provider)
	return err
}

// UpsertImportedLabel creates a label or returns the existing one (case-insensitive name).
func (q *Q) UpsertImportedLabel(ctx context.Context, repoID, name, color, desc string) (string, error) {
	if l, err := q.LabelByName(ctx, repoID, name); err == nil && l != nil {
		return l.ID, nil
	}
	l := &domain.Label{ID: domain.NewID(), Name: name, Color: color, Description: desc}
	if err := q.CreateLabel(ctx, repoID, l); err != nil {
		return "", err
	}
	return l.ID, nil
}

// ImportedRelease is a remote Release stored with its original timestamps and provenance.
type ImportedRelease struct {
	Tag, TargetRef, Title, Notes string
	Draft, Prerelease            bool
	AuthorID                     string // principal (the mapped User or ghost)
	Created                      time.Time
	Published                    *time.Time
	TargetSHA                    string // tag commit when the tag exists; "" imports a draft
	Provenance
}

// ImportRelease inserts an imported Release into repoID (created_via "migration", no tag created, no
// Events) and returns its id. A Release whose tag is missing (TargetSHA "") is always stored as a draft.
func (q *Q) ImportRelease(ctx context.Context, repoID string, in ImportedRelease) (string, error) {
	draft := in.Draft || in.TargetSHA == ""
	x := &ReleaseRow{RepoID: repoID, Tag: in.Tag, TargetSHA: in.TargetSHA, TargetRef: in.TargetRef, Title: in.Title, Notes: in.Notes, Draft: draft,
		Prerelease: in.Prerelease, LatestMode: "auto", AuthorID: in.AuthorID, AuthorKind: "user", CreatedVia: "migration"}
	if !draft {
		p := in.Created
		if in.Published != nil {
			p = *in.Published
		}
		x.PublishedAt = &p
		x.TargetRef = ""
	}
	if err := q.InsertRelease(ctx, x, in.Created); err != nil {
		return "", err
	}
	_, err := q.exec(ctx, `UPDATE releases SET original_author=?, original_author_url=?, original_provider=?, imported=1 WHERE id=?`, in.Author, in.AuthorURL, in.Provider, x.ID)
	return x.ID, err
}

// UpdateImportedIssue refreshes an imported Issue or Pull Request from the remote (Mirror metadata
// sync): title, body, state, lock, closing time and, for a Pull Request, the head/base SHAs and merge
// facts. Number, author and creation time never change.
func (q *Q) UpdateImportedIssue(ctx context.Context, i *ImportedIssue) error {
	if _, err := q.exec(ctx, `UPDATE issues SET title=?, body=?, state=?, state_reason=?, locked=?, updated_at=?, closed_at=? WHERE id=? AND imported=1`,
		i.Title, i.Body, i.State, i.StateReason, Bool(i.Locked), q.ts(i.UpdatedAt), q.tsPtr(i.ClosedAt), i.ID); err != nil {
		return err
	}
	if p := i.Pull; p != nil {
		var mb any
		if p.MergedBy != "" {
			mb = p.MergedBy
		}
		_, err := q.exec(ctx, `UPDATE pull_requests SET head_sha=?, base_sha=?, is_draft=?, merged_at=?, merged_by=?, merge_sha=? WHERE issue_id=?`,
			p.HeadSHA, p.BaseSHA, Bool(p.Draft), q.tsPtr(p.MergedAt), mb, p.MergeSHA, i.ID)
		return err
	}
	return nil
}
