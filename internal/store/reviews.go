package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// ---- reviews ----

const reviewSelect = `SELECT v.id, v.issue_id, v.author_id, a.slug, a.kind, v.state, v.body, v.commit_sha, v.created_at, v.submitted_at, v.dismissed_at, v.dismiss_reason
 FROM reviews v JOIN principals a ON a.id = v.author_id`

func scanReview(r interface{ Scan(...any) error }) (*domain.Review, error) {
	var v domain.Review
	var created Time
	var sub, dis NullTime
	if err := r.Scan(&v.ID, &v.IssueID, &v.Author.ID, &v.Author.Slug, &v.Author.Kind, &v.State, &v.Body, &v.CommitSHA, &created, &sub, &dis, &v.DismissReason); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "review.not_found", "review not found")
		}
		return nil, err
	}
	v.CreatedAt, v.SubmittedAt, v.DismissedAt = created.T, sub.T, dis.T
	return &v, nil
}

// CreateReview inserts a review (normally pending).
func (q *Q) CreateReview(ctx context.Context, v *domain.Review, now time.Time) error {
	v.CreatedAt = now
	_, err := q.exec(ctx, `INSERT INTO reviews (id, issue_id, author_id, state, body, commit_sha, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.IssueID, v.Author.ID, v.State, v.Body, v.CommitSHA, q.ts(now))
	return err
}

// ReviewByID loads a review.
func (q *Q) ReviewByID(ctx context.Context, id string) (*domain.Review, error) {
	return scanReview(q.row(ctx, reviewSelect+` WHERE v.id = ?`, id))
}

// PendingReview returns the author's pending review on a Pull Request, or nil.
func (q *Q) PendingReview(ctx context.Context, issueID, authorID string) (*domain.Review, error) {
	v, err := scanReview(q.row(ctx, reviewSelect+` WHERE v.issue_id = ? AND v.author_id = ? AND v.state = 'pending'`, issueID, authorID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return v, nil
}

// SubmitReview turns a pending review into a submitted one.
func (q *Q) SubmitReview(ctx context.Context, id, state, body, sha string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE reviews SET state = ?, body = ?, commit_sha = ?, submitted_at = ? WHERE id = ?`, state, body, sha, q.ts(now), id)
	return err
}

// DismissReview marks a submitted review dismissed.
func (q *Q) DismissReview(ctx context.Context, id, by, reason string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE reviews SET state = 'dismissed', dismissed_by = ?, dismissed_at = ?, dismiss_reason = ? WHERE id = ?`, by, q.ts(now), reason, id)
	return err
}

// ListReviews returns the submitted reviews of a Pull Request, plus viewerID's pending one.
func (q *Q) ListReviews(ctx context.Context, issueID, viewerID string) ([]*domain.Review, error) {
	rows, err := q.rows(ctx, reviewSelect+` WHERE v.issue_id = ? AND (v.state <> 'pending' OR v.author_id = ?) ORDER BY v.created_at, v.id`, issueID, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.Review{}
	for rows.Next() {
		v, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ---- review comments ----

const rcSelect = `SELECT c.id, c.issue_id, c.review_id, c.author_id, a.slug, a.kind, COALESCE(c.parent_id, ''), c.path, c.side, c.line, c.start_line,
 c.commit_sha, c.body, c.outdated, c.resolved, c.applied, v.state, c.created_at, c.edited_at
 FROM review_comments c JOIN principals a ON a.id = c.author_id JOIN reviews v ON v.id = c.review_id`

func scanRC(r interface{ Scan(...any) error }) (*domain.ReviewComment, error) {
	var c domain.ReviewComment
	var out, res, app int
	var state string
	var created Time
	var edited NullTime
	if err := r.Scan(&c.ID, &c.IssueID, &c.ReviewID, &c.Author.ID, &c.Author.Slug, &c.Author.Kind, &c.ParentID, &c.Path, &c.Side, &c.Line, &c.StartLine,
		&c.CommitSHA, &c.Body, &out, &res, &app, &state, &created, &edited); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "review.comment_not_found", "review comment not found")
		}
		return nil, err
	}
	c.Outdated, c.Resolved, c.Applied, c.Pending = out == 1, res == 1, app == 1, state == domain.ReviewPending
	c.CreatedAt, c.EditedAt = created.T, edited.T
	return &c, nil
}

// AddReviewComment inserts an inline comment into a review.
func (q *Q) AddReviewComment(ctx context.Context, c *domain.ReviewComment, now time.Time) error {
	c.CreatedAt = now
	var parent any
	if c.ParentID != "" {
		parent = c.ParentID
	}
	_, err := q.exec(ctx, `INSERT INTO review_comments (id, issue_id, review_id, author_id, parent_id, path, side, line, start_line, commit_sha, body, created_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.IssueID, c.ReviewID, c.Author.ID, parent, c.Path, c.Side, c.Line, c.StartLine, c.CommitSHA, c.Body, q.ts(now))
	return err
}

// ReviewCommentByID loads one inline comment.
func (q *Q) ReviewCommentByID(ctx context.Context, id string) (*domain.ReviewComment, error) {
	return scanRC(q.row(ctx, rcSelect+` WHERE c.id = ?`, id))
}

// ListReviewComments returns a Pull Request's inline comments, hiding other authors' pending ones.
func (q *Q) ListReviewComments(ctx context.Context, issueID, viewerID string) ([]*domain.ReviewComment, error) {
	rows, err := q.rows(ctx, rcSelect+` WHERE c.issue_id = ? AND (v.state <> 'pending' OR v.author_id = ?) ORDER BY c.created_at, c.id`, issueID, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.ReviewComment{}
	for rows.Next() {
		c, err := scanRC(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// AllReviewComments returns every inline comment of a Pull Request, pending ones included.
func (q *Q) AllReviewComments(ctx context.Context, issueID string) ([]*domain.ReviewComment, error) {
	rows, err := q.rows(ctx, rcSelect+` WHERE c.issue_id = ? ORDER BY c.created_at, c.id`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.ReviewComment{}
	for rows.Next() {
		c, err := scanRC(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// EditReviewComment replaces a comment's body.
func (q *Q) EditReviewComment(ctx context.Context, id, body string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE review_comments SET body = ?, edited_at = ? WHERE id = ?`, body, q.ts(now), id)
	return err
}

// DeleteReviewComment removes a comment (and its replies).
func (q *Q) DeleteReviewComment(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM review_comments WHERE id = ?`, id)
	return err
}

// SetThreadResolved resolves or reopens a thread rooted at rootID.
func (q *Q) SetThreadResolved(ctx context.Context, rootID, by string, resolved bool) error {
	var b any
	if resolved {
		b = by
	}
	_, err := q.exec(ctx, `UPDATE review_comments SET resolved = ?, resolved_by = ? WHERE id = ? OR parent_id = ?`, Bool(resolved), b, rootID, rootID)
	return err
}

// MarkCommentApplied records that a suggestion was committed.
func (q *Q) MarkCommentApplied(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `UPDATE review_comments SET applied = 1 WHERE id = ?`, id)
	return err
}

// MoveReviewComment updates a comment's position after a push; outdated comments keep their old line.
func (q *Q) MoveReviewComment(ctx context.Context, id, path string, line, startLine int, sha string, outdated bool) error {
	_, err := q.exec(ctx, `UPDATE review_comments SET path = ?, line = ?, start_line = ?, commit_sha = ?, outdated = ? WHERE id = ? OR parent_id = ?`,
		path, line, startLine, sha, Bool(outdated), id, id)
	return err
}

// ---- review requests ----

// RequestReview records a review request; an existing one is kept.
func (q *Q) RequestReview(ctx context.Context, issueID, principalID, source, by string, now time.Time) (bool, error) {
	var b any
	if by != "" {
		b = by
	}
	res, err := q.exec(ctx, `INSERT INTO review_requests (issue_id, principal_id, source, requested_by, created_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT (issue_id, principal_id) DO NOTHING`,
		issueID, principalID, source, b, q.ts(now))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// RemoveReviewRequest deletes a review request.
func (q *Q) RemoveReviewRequest(ctx context.Context, issueID, principalID string) error {
	_, err := q.exec(ctx, `DELETE FROM review_requests WHERE issue_id = ? AND principal_id = ?`, issueID, principalID)
	return err
}

// ListReviewRequests returns the open review requests of a Pull Request.
func (q *Q) ListReviewRequests(ctx context.Context, issueID string) ([]domain.ReviewRequest, error) {
	rows, err := q.rows(ctx, `SELECT p.id, p.slug, p.kind, r.source, r.created_at FROM review_requests r JOIN principals p ON p.id = r.principal_id
 WHERE r.issue_id = ? ORDER BY r.created_at, p.slug`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ReviewRequest{}
	for rows.Next() {
		var rr domain.ReviewRequest
		var t Time
		if err := rows.Scan(&rr.Reviewer.ID, &rr.Reviewer.Slug, &rr.Reviewer.Kind, &rr.Source, &t); err != nil {
			return nil, err
		}
		rr.RequestedAt = t.T
		out = append(out, rr)
	}
	return out, rows.Err()
}

// ReviewSummary is the derived review state of a Pull Request per reviewer.
type ReviewSummary struct {
	Reviewer domain.Person
	State    string
	// Imported marks a verdict copied from another host (M18): shown, but never counted by protection.
	Imported bool
}

// ReviewStates returns the latest non-dismissed, submitted verdict per reviewer.
func (q *Q) ReviewStates(ctx context.Context, issueID string) ([]ReviewSummary, error) {
	rows, err := q.rows(ctx, `SELECT v.author_id, a.slug, a.kind, v.state, v.imported FROM reviews v JOIN principals a ON a.id = v.author_id
 WHERE v.issue_id = ? AND v.state IN ('commented', 'approved', 'changes_requested') ORDER BY v.submitted_at, v.id`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	latest := map[string]ReviewSummary{}
	var order []string
	for rows.Next() {
		var s ReviewSummary
		var imp int
		if err := rows.Scan(&s.Reviewer.ID, &s.Reviewer.Slug, &s.Reviewer.Kind, &s.State, &imp); err != nil {
			return nil, err
		}
		s.Imported = imp != 0
		prev, seen := latest[s.Reviewer.ID]
		if !seen {
			order = append(order, s.Reviewer.ID)
		}
		// A plain comment never replaces an approval or a change request.
		if seen && s.State == domain.ReviewCommented && prev.State != domain.ReviewCommented {
			continue
		}
		latest[s.Reviewer.ID] = s
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]ReviewSummary, 0, len(order))
	for _, id := range order {
		out = append(out, latest[id])
	}
	return out, nil
}

// hydrateDecisions fills Pull.ReviewDecision for the given Pull Request Issues.
func (q *Q) hydrateDecisions(ctx context.Context, by map[string]*domain.Issue, ids []string) error {
	args := idArgs(ids)
	rows, err := q.rows(ctx, `SELECT v.issue_id, v.author_id, v.state FROM reviews v
 WHERE v.issue_id IN (`+placeholders(len(ids))+`) AND v.state IN ('commented', 'approved', 'changes_requested') ORDER BY v.submitted_at, v.id`, args...)
	if err != nil {
		return err
	}
	type key struct{ issue, author string }
	latest := map[key]string{}
	for rows.Next() {
		var is, au, st string
		if err := rows.Scan(&is, &au, &st); err != nil {
			rows.Close()
			return err
		}
		k := key{is, au}
		if prev, ok := latest[k]; ok && st == domain.ReviewCommented && prev != domain.ReviewCommented {
			continue
		}
		latest[k] = st
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	dec := map[string]string{}
	for k, st := range latest {
		switch {
		case st == domain.ReviewChangesRequested:
			dec[k.issue] = domain.ReviewChangesRequested
		case st == domain.ReviewApproved && dec[k.issue] != domain.ReviewChangesRequested:
			dec[k.issue] = domain.ReviewApproved
		}
	}
	rq, err := q.rows(ctx, `SELECT DISTINCT issue_id FROM review_requests WHERE issue_id IN (`+placeholders(len(ids))+`)`, args...)
	if err != nil {
		return err
	}
	defer rq.Close()
	for rq.Next() {
		var is string
		if err := rq.Scan(&is); err != nil {
			return err
		}
		if dec[is] == "" {
			dec[is] = "review_requested"
		}
	}
	for id, i := range by {
		i.Pull.ReviewDecision = dec[id]
	}
	return rq.Err()
}
