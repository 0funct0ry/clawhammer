package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// CreatePull inserts a Pull Request: an Issue row of kind "pr" (taking the next shared
// number) plus its pull_requests row.
func (q *Q) CreatePull(ctx context.Context, i *domain.Issue, now time.Time) error {
	i.Kind = "pr"
	if err := q.CreateIssue(ctx, i, now); err != nil {
		return err
	}
	p := i.Pull
	if p.Mergeable == "" {
		p.Mergeable = domain.MergeUnknown
	}
	conf, _ := json.Marshal(nonNilConflicts(p.Conflicts))
	_, err := q.exec(ctx, `INSERT INTO pull_requests (issue_id, head_repo_id, head_ref, head_sha, base_ref, base_sha, merge_base, is_draft, mergeable, mergeable_reason, conflicts)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		i.ID, p.HeadRepoID, p.HeadRef, p.HeadSHA, p.BaseRef, p.BaseSHA, p.MergeBase, Bool(p.IsDraft), p.Mergeable, p.MergeReason, string(conf))
	return err
}

func nonNilConflicts(c []domain.PullConflict) []domain.PullConflict {
	if c == nil {
		return []domain.PullConflict{}
	}
	return c
}

// hydratePulls loads the pull_requests rows of every kind=pr Issue in is.
func (q *Q) hydratePulls(ctx context.Context, is []*domain.Issue) error {
	by := map[string]*domain.Issue{}
	var ids []string
	for _, i := range is {
		if i.Kind == "pr" {
			by[i.ID] = i
			ids = append(ids, i.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.rows(ctx, `SELECT pr.issue_id, pr.head_repo_id, pr.head_ref, pr.head_sha, pr.base_ref, pr.base_sha, pr.merge_base, pr.is_draft,
 pr.merged_at, pr.merged_by, mb.slug, mb.kind, pr.merge_sha, pr.merge_strategy, pr.mergeable, pr.mergeable_reason, pr.conflicts, pr.auto_merge, pr.auto_merge_strategy
 FROM pull_requests pr LEFT JOIN principals mb ON mb.id = pr.merged_by WHERE pr.issue_id IN (`+placeholders(len(ids))+`)`, idArgs(ids)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var p domain.PullRequest
		var draft int
		var merged NullTime
		var mbID, mbSlug, mbKind sql.NullString
		var conf string
		var auto int
		if err := rows.Scan(&id, &p.HeadRepoID, &p.HeadRef, &p.HeadSHA, &p.BaseRef, &p.BaseSHA, &p.MergeBase, &draft,
			&merged, &mbID, &mbSlug, &mbKind, &p.MergeSHA, &p.MergeStrategy, &p.Mergeable, &p.MergeReason, &conf, &auto, &p.AutoMergeStrategy); err != nil {
			return err
		}
		p.IsDraft, p.MergedAt, p.AutoMerge = draft == 1, merged.T, auto == 1
		if mbID.Valid {
			p.MergedBy = &domain.Person{ID: mbID.String, Slug: mbSlug.String, Kind: mbKind.String}
		}
		p.Conflicts = []domain.PullConflict{}
		_ = json.Unmarshal([]byte(conf), &p.Conflicts)
		by[id].Pull = &p
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	return q.hydrateDecisions(ctx, by, ids)
}

// UpdatePullBranches records new head/base tips and resets mergeability to unknown.
func (q *Q) UpdatePullBranches(ctx context.Context, issueID, headSHA, baseSHA string) error {
	_, err := q.exec(ctx, `UPDATE pull_requests SET head_sha = ?, base_sha = ?, mergeable = 'unknown', mergeable_reason = '' WHERE issue_id = ?`, headSHA, baseSHA, issueID)
	return err
}

// SetPullBase retargets a Pull Request.
func (q *Q) SetPullBase(ctx context.Context, issueID, baseRef, baseSHA string) error {
	_, err := q.exec(ctx, `UPDATE pull_requests SET base_ref = ?, base_sha = ?, mergeable = 'unknown', mergeable_reason = '' WHERE issue_id = ?`, baseRef, baseSHA, issueID)
	return err
}

// SetPullDraft flips the draft flag.
func (q *Q) SetPullDraft(ctx context.Context, issueID string, draft bool) error {
	_, err := q.exec(ctx, `UPDATE pull_requests SET is_draft = ? WHERE issue_id = ?`, Bool(draft), issueID)
	return err
}

// SetPullMergeability stores the merge engine's verdict for a head/base pair. It only
// applies when the stored tips still match, so a stale background task cannot overwrite
// a newer result; it reports whether it applied.
func (q *Q) SetPullMergeability(ctx context.Context, issueID, headSHA, baseSHA, mergeable, reason, mergeBase string, conflicts []domain.PullConflict) (bool, error) {
	conf, _ := json.Marshal(nonNilConflicts(conflicts))
	res, err := q.exec(ctx, `UPDATE pull_requests SET mergeable = ?, mergeable_reason = ?, merge_base = ?, conflicts = ?
 WHERE issue_id = ? AND head_sha = ? AND base_sha = ?`, mergeable, reason, mergeBase, string(conf), issueID, headSHA, baseSHA)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// MarkPullMerged records a completed merge.
func (q *Q) MarkPullMerged(ctx context.Context, issueID, byID, mergeSHA, strategy string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE pull_requests SET merged_at = ?, merged_by = ?, merge_sha = ?, merge_strategy = ? WHERE issue_id = ?`,
		q.ts(now), byID, mergeSHA, strategy, issueID)
	return err
}

// OpenPullsByHead lists open Pull Requests whose head is ref of repoID.
func (q *Q) OpenPullsByHead(ctx context.Context, repoID, ref string) ([]*domain.Issue, error) {
	return q.openPulls(ctx, `pr.head_repo_id = ? AND pr.head_ref = ?`, repoID, ref)
}

// OpenPullsByBase lists open Pull Requests (of repoID) targeting ref.
func (q *Q) OpenPullsByBase(ctx context.Context, repoID, ref string) ([]*domain.Issue, error) {
	return q.openPulls(ctx, `i.repo_id = ? AND pr.base_ref = ?`, repoID, ref)
}

func (q *Q) openPulls(ctx context.Context, cond string, args ...any) ([]*domain.Issue, error) {
	rows, err := q.rows(ctx, issueSelect+` JOIN pull_requests pr ON pr.issue_id = i.id WHERE i.state = 'open' AND `+cond+` ORDER BY i.number`, args...)
	if err != nil {
		return nil, err
	}
	var out []*domain.Issue
	ms := map[string]string{}
	for rows.Next() {
		i, m, err := scanIssue(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, i)
		ms[i.ID] = m
	}
	rows.Close()
	return out, q.hydrate(ctx, out, ms)
}

// PullHeadExists reports whether an open PR already exists for head -> base in repoID.
func (q *Q) OpenPullFor(ctx context.Context, repoID, headRepoID, headRef, baseRef string) (int, bool, error) {
	var n int
	err := q.row(ctx, `SELECT i.number FROM issues i JOIN pull_requests pr ON pr.issue_id = i.id
 WHERE i.repo_id = ? AND i.state = 'open' AND pr.head_repo_id = ? AND pr.head_ref = ? AND pr.base_ref = ?`, repoID, headRepoID, headRef, baseRef).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return n, err == nil, err
}

// PullSettingsFor returns a Repository's pull-request settings (defaults when unset).
func (q *Q) PullSettingsFor(ctx context.Context, repoID string) (domain.PullSettings, error) {
	var s, tpl string
	var del int
	err := q.row(ctx, `SELECT merge_strategies, delete_branch_on_merge, template FROM repo_pull_settings WHERE repo_id = ?`, repoID).Scan(&s, &del, &tpl)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.PullSettings{MergeStrategies: append([]string{}, domain.MergeStrategies...)}, nil
	}
	if err != nil {
		return domain.PullSettings{}, err
	}
	out := domain.PullSettings{MergeStrategies: []string{}, DeleteBranchOnMerge: del == 1, Template: tpl}
	for _, v := range strings.Split(s, ",") {
		if domain.ValidStrategy(v) {
			out.MergeStrategies = append(out.MergeStrategies, v)
		}
	}
	return out, nil
}

// SetPullSettings upserts a Repository's pull-request settings.
func (q *Q) SetPullSettings(ctx context.Context, repoID string, s domain.PullSettings) error {
	_, err := q.exec(ctx, `INSERT INTO repo_pull_settings (repo_id, merge_strategies, delete_branch_on_merge, template) VALUES (?, ?, ?, ?)
 ON CONFLICT (repo_id) DO UPDATE SET merge_strategies = excluded.merge_strategies, delete_branch_on_merge = excluded.delete_branch_on_merge, template = excluded.template`,
		repoID, strings.Join(s.MergeStrategies, ","), Bool(s.DeleteBranchOnMerge), s.Template)
	return err
}

// RenamePullRefs follows a branch rename in open Pull Requests: head refs of PRs whose head is
// repoID/old and base refs of PRs targeting repoID/old.
func (q *Q) RenamePullRefs(ctx context.Context, repoID, old, name string) error {
	if _, err := q.exec(ctx, `UPDATE pull_requests SET head_ref = ? WHERE head_repo_id = ? AND head_ref = ?
 AND issue_id IN (SELECT id FROM issues WHERE state = 'open')`, name, repoID, old); err != nil {
		return err
	}
	_, err := q.exec(ctx, `UPDATE pull_requests SET base_ref = ? WHERE base_ref = ?
 AND issue_id IN (SELECT id FROM issues WHERE state = 'open' AND repo_id = ?)`, name, old, repoID)
	return err
}
