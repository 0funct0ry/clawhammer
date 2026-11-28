package store

import (
	"context"
	"fmt"
	"time"
)

// PinnedRepoIDs lists a user's pinned Repositories in display order.
func (q *Q) PinnedRepoIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := q.rows(ctx, `SELECT repo_id FROM pinned_repos WHERE user_id = ? ORDER BY position`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// PinRepo appends a pin (a no-op when already pinned).
func (q *Q) PinRepo(ctx context.Context, userID, repoID string, now time.Time) error {
	var n int
	if err := q.row(ctx, `SELECT COUNT(*) FROM pinned_repos WHERE user_id = ?`, userID).Scan(&n); err != nil {
		return err
	}
	_, err := q.exec(ctx, `INSERT INTO pinned_repos (user_id, repo_id, position, created_at) VALUES (?, ?, ?, ?)
 ON CONFLICT (user_id, repo_id) DO NOTHING`, userID, repoID, n, q.ts(now))
	return err
}

// UnpinRepo removes a pin.
func (q *Q) UnpinRepo(ctx context.Context, userID, repoID string) error {
	_, err := q.exec(ctx, `DELETE FROM pinned_repos WHERE user_id = ? AND repo_id = ?`, userID, repoID)
	return err
}

// ContributionCounts holds one day of a user's activity.
type ContributionCounts struct {
	Date                            string `json:"date"`
	Commits, Issues, Pulls, Reviews int
}

// Contributions counts, per UTC day since `since`, the Issues, Pull Requests and reviews a user authored.
// Repositories that are not public are included only when includePrivate is set (the user looking at their own profile).
// Commits are matched by author email: the user's primary address or a verified secondary one.
func (q *Q) Contributions(ctx context.Context, userID string, since time.Time, includePrivate bool) (map[string]*ContributionCounts, error) {
	vis := ` AND r.visibility = 'public'`
	if includePrivate {
		vis = ""
	}
	out := map[string]*ContributionCounts{}
	add := func(query string, bump func(*ContributionCounts)) error {
		rows, err := q.rows(ctx, query, userID, q.ts(since))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var tt Time
			if err := rows.Scan(&tt); err != nil {
				return err
			}
			d := tt.T.UTC().Format("2006-01-02")
			c := out[d]
			if c == nil {
				c = &ContributionCounts{Date: d}
				out[d] = c
			}
			bump(c)
		}
		return rows.Err()
	}
	issueQ := `SELECT i.created_at FROM issues i JOIN repos r ON r.id = i.repo_id WHERE i.author_id = ? AND i.created_at >= ? AND i.kind = '%s'` + vis
	if err := add(fmt.Sprintf(issueQ, "issue"), func(c *ContributionCounts) { c.Issues++ }); err != nil {
		return nil, err
	}
	if err := add(fmt.Sprintf(issueQ, "pr"), func(c *ContributionCounts) { c.Pulls++ }); err != nil {
		return nil, err
	}
	revQ := `SELECT v.created_at FROM reviews v JOIN issues i ON i.id = v.issue_id JOIN repos r ON r.id = i.repo_id WHERE v.author_id = ? AND v.created_at >= ? AND v.state <> 'pending'` + vis
	if err := add(revQ, func(c *ContributionCounts) { c.Reviews++ }); err != nil {
		return nil, err
	}
	commitQ := `SELECT ci.author_at FROM commit_index ci JOIN repos r ON r.id = ci.repo_id
 WHERE r.deleted_at IS NULL AND ci.author_at >= ? AND ci.author_email IN (
   SELECT lower(email) FROM users WHERE principal_id = ?
   UNION SELECT lower(email) FROM user_emails WHERE user_id = ? AND verified_at IS NOT NULL)` + vis
	rows, err := q.rows(ctx, commitQ, q.ts(since), userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tt Time
		if err := rows.Scan(&tt); err != nil {
			return nil, err
		}
		d := tt.T.UTC().Format("2006-01-02")
		c := out[d]
		if c == nil {
			c = &ContributionCounts{Date: d}
			out[d] = c
		}
		c.Commits++
	}
	return out, rows.Err()
}
