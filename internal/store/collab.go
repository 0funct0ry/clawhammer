package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// MaxPinnedIssues is how many Issues a Repository may pin.
const MaxPinnedIssues = 3

// SetIssuePinned pins or unpins an Issue and reports the pinned count after the change.
func (q *Q) SetIssuePinned(ctx context.Context, repoID, issueID string, pinned bool, now time.Time) (int, error) {
	var err error
	if pinned {
		_, err = q.exec(ctx, `UPDATE issues SET pinned_at = ? WHERE id = ? AND pinned_at IS NULL`, q.ts(now), issueID)
	} else {
		_, err = q.exec(ctx, `UPDATE issues SET pinned_at = NULL WHERE id = ?`, issueID)
	}
	if err != nil {
		return 0, err
	}
	var n int
	err = q.row(ctx, `SELECT COUNT(*) FROM issues WHERE repo_id = ? AND pinned_at IS NOT NULL`, repoID).Scan(&n)
	return n, err
}

// DeleteIssue removes an Issue with its comments, reactions, labels, assignees and search document.
func (q *Q) DeleteIssue(ctx context.Context, issueID string) error {
	for _, stmt := range []string{
		`DELETE FROM reactions WHERE subject_kind = 'comment' AND subject_id IN (SELECT id FROM comments WHERE issue_id = ?)`,
		`DELETE FROM reactions WHERE subject_kind = 'issue' AND subject_id = ?`,
		`DELETE FROM issue_search WHERE issue_id = ?`,
		`DELETE FROM issues WHERE id = ?`,
	} {
		if _, err := q.exec(ctx, stmt, issueID); err != nil {
			return err
		}
	}
	return nil
}

// TransferIssue moves an Issue to another Repository, giving it the next number there.
// Labels are carried over by name where the target has them; the Milestone is dropped.
func (q *Q) TransferIssue(ctx context.Context, issueID, fromRepoID, toRepoID string, now time.Time) (int, error) {
	n, err := q.NextNumber(ctx, toRepoID)
	if err != nil {
		return 0, err
	}
	// Re-point carried labels: keep only those whose name exists in the target.
	rows, err := q.rows(ctx, `SELECT l.id, t.id FROM issue_labels il JOIN labels l ON l.id = il.label_id
 JOIN labels t ON t.repo_id = ? AND t.name = l.name WHERE il.issue_id = ?`, toRepoID, issueID)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var from, to string
		if err := rows.Scan(&from, &to); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, to)
	}
	rows.Close()
	if err := q.SetIssueLabels(ctx, issueID, ids); err != nil {
		return 0, err
	}
	_, err = q.exec(ctx, `UPDATE issues SET repo_id = ?, number = ?, milestone_id = NULL, pinned_at = NULL, updated_at = ? WHERE id = ? AND repo_id = ?`,
		toRepoID, n, q.ts(now), issueID, fromRepoID)
	if err != nil {
		return 0, err
	}
	if _, err := q.exec(ctx, `UPDATE issue_search SET repo_id = ? WHERE issue_id = ?`, toRepoID, issueID); err != nil {
		return 0, err
	}
	return n, nil
}

// SetIssueSubscription records an explicit subscribe (true) or mute (false).
func (q *Q) SetIssueSubscription(ctx context.Context, issueID, principalID string, subscribed bool, now time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO issue_subscriptions (issue_id, principal_id, subscribed, created_at) VALUES (?, ?, ?, ?)
 ON CONFLICT (issue_id, principal_id) DO UPDATE SET subscribed = excluded.subscribed`,
		issueID, principalID, Bool(subscribed), q.ts(now))
	return err
}

// IssueSubscribed reports whether the principal follows the thread. Without an explicit
// choice it follows when it authored, commented on or is assigned to the Issue.
func (q *Q) IssueSubscribed(ctx context.Context, issueID, principalID string) (bool, error) {
	var v int
	err := q.row(ctx, `SELECT subscribed FROM issue_subscriptions WHERE issue_id = ? AND principal_id = ?`, issueID, principalID).Scan(&v)
	if err == nil {
		return v == 1, nil
	}
	if err != sql.ErrNoRows {
		return false, err
	}
	people, err := q.IssueParticipants(ctx, issueID)
	if err != nil {
		return false, err
	}
	for _, p := range people {
		if p.ID == principalID {
			return true, nil
		}
	}
	return false, nil
}

// IssueParticipants lists the author, commenters and assignees of an Issue, author first.
func (q *Q) IssueParticipants(ctx context.Context, issueID string) ([]domain.Person, error) {
	rows, err := q.rows(ctx, `SELECT p.id, p.slug, p.kind, MIN(x.ord) AS o FROM principals p JOIN (
   SELECT author_id AS pid, 0 AS ord FROM issues WHERE id = ?
   UNION ALL SELECT author_id, 1 FROM comments WHERE issue_id = ? AND kind = 'comment'
   UNION ALL SELECT principal_id, 2 FROM issue_assignees WHERE issue_id = ?
 ) x ON x.pid = p.id GROUP BY p.id, p.slug, p.kind ORDER BY o, p.slug`, issueID, issueID, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Person{}
	for rows.Next() {
		var p domain.Person
		var o int
		if err := rows.Scan(&p.ID, &p.Slug, &p.Kind, &o); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SetPullAutoMerge arms or disarms "merge when checks pass".
func (q *Q) SetPullAutoMerge(ctx context.Context, issueID string, on bool, strategy, byID string) error {
	var by any
	if on {
		by = byID
	}
	if !on {
		strategy = ""
	}
	_, err := q.exec(ctx, `UPDATE pull_requests SET auto_merge = ?, auto_merge_strategy = ?, auto_merge_by = ? WHERE issue_id = ?`,
		Bool(on), strategy, by, issueID)
	return err
}

// SetPullViewed marks or clears a file as viewed for a reviewer at the given head.
func (q *Q) SetPullViewed(ctx context.Context, issueID, principalID, path, headSHA string, viewed bool) error {
	if !viewed {
		_, err := q.exec(ctx, `DELETE FROM pull_viewed_files WHERE issue_id = ? AND principal_id = ? AND path = ?`, issueID, principalID, path)
		return err
	}
	_, err := q.exec(ctx, `INSERT INTO pull_viewed_files (issue_id, principal_id, path, head_sha) VALUES (?, ?, ?, ?)
 ON CONFLICT (issue_id, principal_id, path) DO UPDATE SET head_sha = excluded.head_sha`, issueID, principalID, path, headSHA)
	return err
}

// PullViewed returns the paths the principal viewed at the given head; marks made against
// an older head are stale and omitted.
func (q *Q) PullViewed(ctx context.Context, issueID, principalID, headSHA string) ([]string, error) {
	rows, err := q.rows(ctx, `SELECT path FROM pull_viewed_files WHERE issue_id = ? AND principal_id = ? AND head_sha = ? ORDER BY path`,
		issueID, principalID, headSHA)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
