package store

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// WatchModes are the valid subscription modes of a Repository.
var WatchModes = map[string]bool{"participating": true, "all": true, "ignore": true, "custom": true}

// SetStar stars (on) or unstars (off) a Repository for a user. Idempotent.
func (q *Q) SetStar(ctx context.Context, userID, repoID string, on bool, now time.Time) error {
	if !on {
		_, err := q.exec(ctx, `DELETE FROM stars WHERE user_id = ? AND repo_id = ?`, userID, repoID)
		return err
	}
	_, err := q.exec(ctx, `INSERT INTO stars (user_id, repo_id, created_at) VALUES (?, ?, ?)
 ON CONFLICT (user_id, repo_id) DO NOTHING`, userID, repoID, q.ts(now))
	return err
}

// StarState returns the star count of a Repository and whether userID (may be "") starred it.
func (q *Q) StarState(ctx context.Context, userID, repoID string) (int, bool, error) {
	var n int
	if err := q.row(ctx, `SELECT COUNT(*) FROM stars WHERE repo_id = ?`, repoID).Scan(&n); err != nil {
		return 0, false, err
	}
	if userID == "" {
		return n, false, nil
	}
	var mine int
	err := q.row(ctx, `SELECT COUNT(*) FROM stars WHERE repo_id = ? AND user_id = ?`, repoID, userID).Scan(&mine)
	return n, mine > 0, err
}

// StarredRepoIDs lists the Repositories a user starred, newest first.
func (q *Q) StarredRepoIDs(ctx context.Context, userID string, limit int) ([]string, error) {
	rows, err := q.rows(ctx, `SELECT repo_id FROM stars WHERE user_id = ? ORDER BY created_at DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// SetWatch sets a user's subscription mode; an empty mode removes it.
func (q *Q) SetWatch(ctx context.Context, userID, repoID, mode string, now time.Time) error {
	if mode == "" {
		_, err := q.exec(ctx, `DELETE FROM watches WHERE user_id = ? AND repo_id = ?`, userID, repoID)
		return err
	}
	if !WatchModes[mode] {
		return domain.Err(domain.ErrInvalid, "watch.invalid_mode", "mode must be participating, all, ignore or custom")
	}
	_, err := q.exec(ctx, `INSERT INTO watches (user_id, repo_id, mode, created_at) VALUES (?, ?, ?, ?)
 ON CONFLICT (user_id, repo_id) DO UPDATE SET mode = excluded.mode`, userID, repoID, mode, q.ts(now))
	return err
}

// WatchState returns the number of watchers (mode all/custom/participating, not ignore) and the
// user's own mode ("" when not subscribed).
func (q *Q) WatchState(ctx context.Context, userID, repoID string) (int, string, error) {
	var n int
	if err := q.row(ctx, `SELECT COUNT(*) FROM watches WHERE repo_id = ? AND mode <> 'ignore'`, repoID).Scan(&n); err != nil {
		return 0, "", err
	}
	if userID == "" {
		return n, "", nil
	}
	var mode string
	rows, err := q.rows(ctx, `SELECT mode FROM watches WHERE repo_id = ? AND user_id = ?`, repoID, userID)
	if err != nil {
		return 0, "", err
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&mode); err != nil {
			return 0, "", err
		}
	}
	return n, mode, rows.Err()
}

// NormalizeTopics lower-cases, trims, de-duplicates and validates topics (max 20).
func NormalizeTopics(in []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		if len(t) > 35 || strings.ContainsAny(t, " \t\n/\\,") {
			return nil, domain.Err(domain.ErrInvalid, "repo.invalid_topic", "topics are up to 35 characters without spaces or slashes")
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) > 20 {
		return nil, domain.Err(domain.ErrInvalid, "repo.too_many_topics", "a Repository has at most 20 topics")
	}
	sort.Strings(out)
	return out, nil
}

// SetTopics replaces a Repository's topics (already normalised).
func (q *Q) SetTopics(ctx context.Context, repoID string, topics []string) error {
	if _, err := q.exec(ctx, `DELETE FROM repo_topics WHERE repo_id = ?`, repoID); err != nil {
		return err
	}
	for _, t := range topics {
		if _, err := q.exec(ctx, `INSERT INTO repo_topics (repo_id, topic) VALUES (?, ?)`, repoID, t); err != nil {
			return err
		}
	}
	return nil
}

// Topics lists a Repository's topics alphabetically.
func (q *Q) Topics(ctx context.Context, repoID string) ([]string, error) {
	rows, err := q.rows(ctx, `SELECT topic FROM repo_topics WHERE repo_id = ? ORDER BY topic`, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SetWebsite stores the Repository's website URL.
func (q *Q) SetWebsite(ctx context.Context, repoID, website string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE repos SET website = ?, updated_at = ? WHERE id = ?`, website, q.ts(now), repoID)
	return err
}

// Website returns the Repository's website URL.
func (q *Q) Website(ctx context.Context, repoID string) (string, error) {
	var w string
	err := q.row(ctx, `SELECT website FROM repos WHERE id = ?`, repoID).Scan(&w)
	return w, err
}

// TrashedBranch is a deleted branch that can still be restored.
type TrashedBranch struct {
	Name      string    `json:"name"`
	SHA       string    `json:"sha"`
	DeletedBy string    `json:"deleted_by"`
	DeletedAt time.Time `json:"deleted_at"`
}

// TrashBranch records a deleted branch tip for later restore (replaces an older record).
func (q *Q) TrashBranch(ctx context.Context, repoID, name, sha, by string, now time.Time) error {
	_, err := q.exec(ctx, `INSERT INTO branch_trash (repo_id, name, sha, deleted_by, deleted_at) VALUES (?, ?, ?, ?, ?)
 ON CONFLICT (repo_id, name) DO UPDATE SET sha = excluded.sha, deleted_by = excluded.deleted_by, deleted_at = excluded.deleted_at`,
		repoID, name, sha, by, q.ts(now))
	return err
}

// TrashedBranches lists restorable branches deleted at or after since, newest first.
func (q *Q) TrashedBranches(ctx context.Context, repoID string, since time.Time) ([]TrashedBranch, error) {
	rows, err := q.rows(ctx, `SELECT name, sha, deleted_by, deleted_at FROM branch_trash WHERE repo_id = ? AND deleted_at >= ? ORDER BY deleted_at DESC`,
		repoID, q.ts(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TrashedBranch
	for rows.Next() {
		var b TrashedBranch
		var at Time
		if err := rows.Scan(&b.Name, &b.SHA, &b.DeletedBy, &at); err != nil {
			return nil, err
		}
		b.DeletedAt = at.T
		out = append(out, b)
	}
	return out, rows.Err()
}

// UntrashBranch removes a trash record (after restore, or when purging).
func (q *Q) UntrashBranch(ctx context.Context, repoID, name string) error {
	_, err := q.exec(ctx, `DELETE FROM branch_trash WHERE repo_id = ? AND name = ?`, repoID, name)
	return err
}

// PurgeBranchTrash drops records older than before.
func (q *Q) PurgeBranchTrash(ctx context.Context, before time.Time) error {
	_, err := q.exec(ctx, `DELETE FROM branch_trash WHERE deleted_at < ?`, q.ts(before))
	return err
}

// PutLanguages caches language stats (JSON) for the default-branch commit.
func (q *Q) PutLanguages(ctx context.Context, repoID, sha, stats string) error {
	_, err := q.exec(ctx, `INSERT INTO repo_languages (repo_id, commit_sha, stats) VALUES (?, ?, ?)
 ON CONFLICT (repo_id) DO UPDATE SET commit_sha = excluded.commit_sha, stats = excluded.stats`, repoID, sha, stats)
	return err
}

// Languages returns cached language stats and the commit they were computed for ("" when none).
func (q *Q) Languages(ctx context.Context, repoID string) (sha, stats string, err error) {
	rows, err := q.rows(ctx, `SELECT commit_sha, stats FROM repo_languages WHERE repo_id = ?`, repoID)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	if rows.Next() {
		err = rows.Scan(&sha, &stats)
	}
	return sha, stats, err
}

// PulseCounts are the issue and Pull Request tallies of a Pulse period.
type PulseCounts struct {
	PullsMerged  int `json:"pulls_merged"`
	PullsOpened  int `json:"pulls_opened"`
	IssuesClosed int `json:"issues_closed"`
	IssuesOpened int `json:"issues_opened"`
}

// PulseCounts tallies activity of a Repository since the given time.
func (q *Q) PulseCounts(ctx context.Context, repoID string, since time.Time) (PulseCounts, error) {
	var out PulseCounts
	ts := q.ts(since)
	one := func(dst *int, query string, args ...any) error {
		return q.row(ctx, query, args...).Scan(dst)
	}
	if err := one(&out.PullsMerged, `SELECT COUNT(*) FROM pull_requests pr JOIN issues i ON i.id = pr.issue_id
 WHERE i.repo_id = ? AND pr.merged_at IS NOT NULL AND pr.merged_at >= ?`, repoID, ts); err != nil {
		return out, err
	}
	if err := one(&out.PullsOpened, `SELECT COUNT(*) FROM issues WHERE repo_id = ? AND kind = 'pr' AND created_at >= ?`, repoID, ts); err != nil {
		return out, err
	}
	if err := one(&out.IssuesClosed, `SELECT COUNT(*) FROM issues WHERE repo_id = ? AND kind = 'issue' AND closed_at IS NOT NULL AND closed_at >= ?`, repoID, ts); err != nil {
		return out, err
	}
	err := one(&out.IssuesOpened, `SELECT COUNT(*) FROM issues WHERE repo_id = ? AND kind = 'issue' AND created_at >= ?`, repoID, ts)
	return out, err
}

// RepoFeaturesFor returns a Repository's feature switches (all on when unset).
func (q *Q) RepoFeaturesFor(ctx context.Context, repoID string) (domain.RepoFeatures, error) {
	var i, p, r, pl int
	err := q.row(ctx, `SELECT issues, pulls, releases, pipelines FROM repo_features WHERE repo_id = ?`, repoID).Scan(&i, &p, &r, &pl)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RepoFeatures{Issues: true, Pulls: true, Releases: true, Pipelines: true}, nil
	}
	return domain.RepoFeatures{Issues: i == 1, Pulls: p == 1, Releases: r == 1, Pipelines: pl == 1}, err
}

// SetRepoFeatures upserts a Repository's feature switches.
func (q *Q) SetRepoFeatures(ctx context.Context, repoID string, f domain.RepoFeatures) error {
	_, err := q.exec(ctx, `INSERT INTO repo_features (repo_id, issues, pulls, releases, pipelines) VALUES (?, ?, ?, ?, ?)
 ON CONFLICT (repo_id) DO UPDATE SET issues = excluded.issues, pulls = excluded.pulls, releases = excluded.releases, pipelines = excluded.pipelines`,
		repoID, Bool(f.Issues), Bool(f.Pulls), Bool(f.Releases), Bool(f.Pipelines))
	return err
}
