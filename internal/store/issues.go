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

const issueSelect = `SELECT i.id, i.repo_id, i.number, i.kind, i.title, i.body, i.state, i.state_reason,
 i.author_id, a.slug, a.kind, i.milestone_id, i.locked, i.comment_count, i.created_at, i.updated_at, i.closed_at, i.pinned_at, i.lock_reason
 FROM issues i JOIN principals a ON a.id = i.author_id`

func scanIssue(r interface{ Scan(...any) error }) (*domain.Issue, string, error) {
	var i domain.Issue
	var ms sql.NullString
	var lock int
	var created, updated Time
	var closed, pinned NullTime
	if err := r.Scan(&i.ID, &i.RepoID, &i.Number, &i.Kind, &i.Title, &i.Body, &i.State, &i.StateReason,
		&i.Author.ID, &i.Author.Slug, &i.Author.Kind, &ms, &lock, &i.CommentCount, &created, &updated, &closed, &pinned, &i.LockReason); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", domain.Err(domain.ErrNotFound, "issue.not_found", "issue not found")
		}
		return nil, "", err
	}
	i.Locked, i.Pinned = lock == 1, pinned.T != nil
	i.CreatedAt, i.UpdatedAt, i.ClosedAt = created.T, updated.T, closed.T
	i.Labels, i.Assignees = []domain.Label{}, []domain.Person{}
	return &i, ms.String, nil
}

func placeholders(n int) string {
	if n == 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func idArgs(ids []string) []any {
	a := make([]any, len(ids))
	for i, v := range ids {
		a[i] = v
	}
	return a
}

// NextNumber atomically allocates the next Issue/PR number of a Repository.
func (q *Q) NextNumber(ctx context.Context, repoID string) (int, error) {
	var n int
	err := q.row(ctx, `INSERT INTO repo_counters (repo_id, kind, next) VALUES (?, 'number', 2)
 ON CONFLICT (repo_id, kind) DO UPDATE SET next = repo_counters.next + 1 RETURNING next - 1`, repoID).Scan(&n)
	return n, err
}

// CreateIssue inserts an Issue, assigning its number.
func (q *Q) CreateIssue(ctx context.Context, i *domain.Issue, now time.Time) error {
	n, err := q.NextNumber(ctx, i.RepoID)
	if err != nil {
		return err
	}
	i.Number = n
	if i.Kind == "" {
		i.Kind = "issue"
	}
	i.State, i.CreatedAt, i.UpdatedAt = domain.IssueOpen, now, now
	var ms any
	if i.Milestone != nil {
		ms = i.Milestone.ID
	}
	_, err = q.exec(ctx, `INSERT INTO issues (id, repo_id, number, kind, title, body, state, state_reason, author_id, milestone_id, locked, comment_count, created_at, updated_at)
 VALUES (?, ?, ?, ?, ?, ?, 'open', '', ?, ?, 0, 0, ?, ?)`,
		i.ID, i.RepoID, i.Number, i.Kind, i.Title, i.Body, i.Author.ID, ms, q.ts(now), q.ts(now))
	return err
}

// IssueByNumber loads one Issue with labels, assignees and Milestone.
func (q *Q) IssueByNumber(ctx context.Context, repoID string, number int) (*domain.Issue, error) {
	return q.oneIssue(ctx, issueSelect+` WHERE i.repo_id = ? AND i.number = ?`, repoID, number)
}

// IssueByID loads one Issue by ID.
func (q *Q) IssueByID(ctx context.Context, id string) (*domain.Issue, error) {
	return q.oneIssue(ctx, issueSelect+` WHERE i.id = ?`, id)
}

func (q *Q) oneIssue(ctx context.Context, query string, args ...any) (*domain.Issue, error) {
	i, ms, err := scanIssue(q.row(ctx, query, args...))
	if err != nil {
		return nil, err
	}
	if err := q.hydrate(ctx, []*domain.Issue{i}, map[string]string{i.ID: ms}); err != nil {
		return nil, err
	}
	return i, nil
}

func (q *Q) hydrate(ctx context.Context, is []*domain.Issue, ms map[string]string) error {
	if len(is) == 0 {
		return nil
	}
	ids := make([]string, len(is))
	by := map[string]*domain.Issue{}
	for k, i := range is {
		ids[k], by[i.ID] = i.ID, i
	}
	in := placeholders(len(ids))
	rows, err := q.rows(ctx, `SELECT il.issue_id, l.id, l.name, l.color, l.description FROM issue_labels il JOIN labels l ON l.id = il.label_id
 WHERE il.issue_id IN (`+in+`) ORDER BY l.name`, idArgs(ids)...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var iid string
		var l domain.Label
		if err := rows.Scan(&iid, &l.ID, &l.Name, &l.Color, &l.Description); err != nil {
			rows.Close()
			return err
		}
		by[iid].Labels = append(by[iid].Labels, l)
	}
	rows.Close()
	rows, err = q.rows(ctx, `SELECT ia.issue_id, p.id, p.slug, p.kind FROM issue_assignees ia JOIN principals p ON p.id = ia.principal_id
 WHERE ia.issue_id IN (`+in+`) ORDER BY p.slug`, idArgs(ids)...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var iid string
		var p domain.Person
		if err := rows.Scan(&iid, &p.ID, &p.Slug, &p.Kind); err != nil {
			rows.Close()
			return err
		}
		by[iid].Assignees = append(by[iid].Assignees, p)
	}
	rows.Close()
	if err := q.hydratePulls(ctx, is); err != nil {
		return err
	}
	cache := map[string]*domain.Milestone{}
	for _, i := range is {
		mid := ms[i.ID]
		if mid == "" {
			continue
		}
		if m, ok := cache[mid]; ok {
			i.Milestone = m
			continue
		}
		m, err := q.MilestoneByID(ctx, mid)
		if err != nil {
			return err
		}
		cache[mid], i.Milestone = m, m
	}
	return nil
}

// UpdateIssue writes the mutable fields of an Issue and bumps updated_at.
func (q *Q) UpdateIssue(ctx context.Context, i *domain.Issue, now time.Time) error {
	var ms any
	if i.Milestone != nil {
		ms = i.Milestone.ID
	}
	i.UpdatedAt = now
	_, err := q.exec(ctx, `UPDATE issues SET title = ?, body = ?, state = ?, state_reason = ?, milestone_id = ?, locked = ?, lock_reason = ?, closed_at = ?, updated_at = ? WHERE id = ?`,
		i.Title, i.Body, i.State, i.StateReason, ms, Bool(i.Locked), i.LockReason, q.tsPtr(i.ClosedAt), q.ts(now), i.ID)
	return err
}

// SetIssueLabels replaces the label set of an Issue.
func (q *Q) SetIssueLabels(ctx context.Context, issueID string, labelIDs []string) error {
	if _, err := q.exec(ctx, `DELETE FROM issue_labels WHERE issue_id = ?`, issueID); err != nil {
		return err
	}
	for _, id := range labelIDs {
		if _, err := q.exec(ctx, `INSERT INTO issue_labels (issue_id, label_id) VALUES (?, ?)`, issueID, id); err != nil {
			return err
		}
	}
	return nil
}

// SetIssueAssignees replaces the assignee set of an Issue.
func (q *Q) SetIssueAssignees(ctx context.Context, issueID string, principalIDs []string) error {
	if _, err := q.exec(ctx, `DELETE FROM issue_assignees WHERE issue_id = ?`, issueID); err != nil {
		return err
	}
	for _, id := range principalIDs {
		if _, err := q.exec(ctx, `INSERT INTO issue_assignees (issue_id, principal_id) VALUES (?, ?)`, issueID, id); err != nil {
			return err
		}
	}
	return nil
}

// PrincipalBySlug resolves a Principal slug.
func (q *Q) PrincipalBySlug(ctx context.Context, slug string) (domain.Person, error) {
	var p domain.Person
	err := q.row(ctx, `SELECT id, slug, kind FROM principals WHERE slug = ? AND disabled_at IS NULL`, strings.ToLower(slug)).Scan(&p.ID, &p.Slug, &p.Kind)
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.Err(domain.ErrNotFound, "user.not_found", "no such user: "+slug)
	}
	return p, err
}

// SearchPrincipals lists Principals whose slug starts with prefix (for @mention completion).
func (q *Q) SearchPrincipals(ctx context.Context, prefix string, limit int) ([]domain.Person, error) {
	rows, err := q.rows(ctx, `SELECT id, slug, kind FROM principals WHERE slug LIKE ? AND disabled_at IS NULL ORDER BY slug LIMIT ?`,
		strings.ToLower(prefix)+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Person{}
	for rows.Next() {
		var p domain.Person
		if err := rows.Scan(&p.ID, &p.Slug, &p.Kind); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ---- labels ----

// ListLabels lists a Repository's labels by name.
func (q *Q) ListLabels(ctx context.Context, repoID string) ([]domain.Label, error) {
	rows, err := q.rows(ctx, `SELECT l.id, l.name, l.color, l.description,
 (SELECT COUNT(*) FROM issue_labels il JOIN issues i ON i.id = il.issue_id WHERE il.label_id = l.id AND i.state = 'open')
 FROM labels l WHERE l.repo_id = ? ORDER BY l.name`, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Label{}
	for rows.Next() {
		var l domain.Label
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &l.Description, &l.OpenIssues); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// LabelByName finds a label case-insensitively.
func (q *Q) LabelByName(ctx context.Context, repoID, name string) (*domain.Label, error) {
	var l domain.Label
	err := q.row(ctx, `SELECT id, name, color, description FROM labels WHERE repo_id = ? AND lower(name) = lower(?)`, repoID, name).
		Scan(&l.ID, &l.Name, &l.Color, &l.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.ErrNotFound, "label.not_found", "no such label: "+name)
	}
	return &l, err
}

// CreateLabel inserts a label; duplicate names conflict.
func (q *Q) CreateLabel(ctx context.Context, repoID string, l *domain.Label) error {
	if _, err := q.exec(ctx, `INSERT INTO labels (id, repo_id, name, color, description) VALUES (?, ?, ?, ?, ?)`,
		l.ID, repoID, l.Name, l.Color, l.Description); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "label.exists", "a label with that name already exists")
		}
		return err
	}
	return nil
}

// UpdateLabel rewrites a label.
func (q *Q) UpdateLabel(ctx context.Context, repoID string, l *domain.Label) error {
	_, err := q.exec(ctx, `UPDATE labels SET name = ?, color = ?, description = ? WHERE id = ? AND repo_id = ?`, l.Name, l.Color, l.Description, l.ID, repoID)
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "label.exists", "a label with that name already exists")
	}
	return err
}

// DeleteLabel removes a label (and its assignments).
func (q *Q) DeleteLabel(ctx context.Context, repoID, id string) error {
	_, err := q.exec(ctx, `DELETE FROM labels WHERE id = ? AND repo_id = ?`, id, repoID)
	return err
}

// ---- milestones ----

func (q *Q) scanMilestones(rows *sql.Rows) ([]domain.Milestone, error) {
	defer rows.Close()
	out := []domain.Milestone{}
	for rows.Next() {
		var m domain.Milestone
		var due NullTime
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &due, &m.State, &m.Open, &m.Closed); err != nil {
			return nil, err
		}
		m.DueOn = due.T
		out = append(out, m)
	}
	return out, rows.Err()
}

const milestoneSelect = `SELECT m.id, m.title, m.description, m.due_on, m.state,
 (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id AND i.state = 'open'),
 (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id AND i.state = 'closed') FROM milestones m`

// ListMilestones lists a Repository's Milestones.
func (q *Q) ListMilestones(ctx context.Context, repoID string) ([]domain.Milestone, error) {
	rows, err := q.rows(ctx, milestoneSelect+` WHERE m.repo_id = ? ORDER BY m.title`, repoID)
	if err != nil {
		return nil, err
	}
	return q.scanMilestones(rows)
}

// MilestoneByID loads one Milestone.
func (q *Q) MilestoneByID(ctx context.Context, id string) (*domain.Milestone, error) {
	rows, err := q.rows(ctx, milestoneSelect+` WHERE m.id = ?`, id)
	if err != nil {
		return nil, err
	}
	ms, err := q.scanMilestones(rows)
	if err != nil {
		return nil, err
	}
	if len(ms) == 0 {
		return nil, domain.Err(domain.ErrNotFound, "milestone.not_found", "milestone not found")
	}
	return &ms[0], nil
}

// MilestoneByTitle loads a Milestone by title.
func (q *Q) MilestoneByTitle(ctx context.Context, repoID, title string) (*domain.Milestone, error) {
	rows, err := q.rows(ctx, milestoneSelect+` WHERE m.repo_id = ? AND m.title = ?`, repoID, title)
	if err != nil {
		return nil, err
	}
	ms, err := q.scanMilestones(rows)
	if err != nil {
		return nil, err
	}
	if len(ms) == 0 {
		return nil, domain.Err(domain.ErrNotFound, "milestone.not_found", "no such milestone: "+title)
	}
	return &ms[0], nil
}

// CreateMilestone inserts a Milestone.
func (q *Q) CreateMilestone(ctx context.Context, repoID string, m *domain.Milestone, now time.Time) error {
	if _, err := q.exec(ctx, `INSERT INTO milestones (id, repo_id, title, description, due_on, state, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.ID, repoID, m.Title, m.Description, q.tsPtr(m.DueOn), m.State, q.ts(now)); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "milestone.exists", "a milestone with that title already exists")
		}
		return err
	}
	return nil
}

// UpdateMilestone rewrites a Milestone.
func (q *Q) UpdateMilestone(ctx context.Context, repoID string, m *domain.Milestone) error {
	_, err := q.exec(ctx, `UPDATE milestones SET title = ?, description = ?, due_on = ?, state = ? WHERE id = ? AND repo_id = ?`,
		m.Title, m.Description, q.tsPtr(m.DueOn), m.State, m.ID, repoID)
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "milestone.exists", "a milestone with that title already exists")
	}
	return err
}

// DeleteMilestone removes a Milestone; Issues keep existing without one.
func (q *Q) DeleteMilestone(ctx context.Context, repoID, id string) error {
	_, err := q.exec(ctx, `DELETE FROM milestones WHERE id = ? AND repo_id = ?`, id, repoID)
	return err
}

// ---- comments and timeline ----

// AddComment appends a comment or timeline event and updates the Issue's counters.
func (q *Q) AddComment(ctx context.Context, c *domain.Comment, now time.Time) error {
	c.CreatedAt = now
	if _, err := q.exec(ctx, `INSERT INTO comments (id, issue_id, author_id, body, kind, event, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.IssueID, c.Author.ID, c.Body, c.Kind, c.Event, q.ts(now)); err != nil {
		return err
	}
	if c.Kind == "comment" {
		if _, err := q.exec(ctx, `UPDATE issues SET comment_count = comment_count + 1, updated_at = ? WHERE id = ?`, q.ts(now), c.IssueID); err != nil {
			return err
		}
	}
	return nil
}

func scanComment(r interface{ Scan(...any) error }) (*domain.Comment, error) {
	var c domain.Comment
	var created Time
	var edited NullTime
	if err := r.Scan(&c.ID, &c.IssueID, &c.Author.ID, &c.Author.Slug, &c.Author.Kind, &c.Body, &c.Kind, &c.Event, &created, &edited); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "comment.not_found", "comment not found")
		}
		return nil, err
	}
	c.CreatedAt, c.EditedAt = created.T, edited.T
	return &c, nil
}

const commentSelect = `SELECT c.id, c.issue_id, c.author_id, a.slug, a.kind, c.body, c.kind, c.event, c.created_at, c.edited_at
 FROM comments c JOIN principals a ON a.id = c.author_id`

// CommentByID loads a comment.
func (q *Q) CommentByID(ctx context.Context, id string) (*domain.Comment, error) {
	return scanComment(q.row(ctx, commentSelect+` WHERE c.id = ?`, id))
}

// ListComments returns an Issue's comments and events in order.
func (q *Q) ListComments(ctx context.Context, issueID string) ([]*domain.Comment, error) {
	rows, err := q.rows(ctx, commentSelect+` WHERE c.issue_id = ? ORDER BY c.created_at, c.id`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.Comment{}
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// EditComment replaces a comment's body.
func (q *Q) EditComment(ctx context.Context, id, body string, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE comments SET body = ?, edited_at = ? WHERE id = ?`, body, q.ts(now), id)
	return err
}

// DeleteComment removes a comment and decrements the Issue's counter.
func (q *Q) DeleteComment(ctx context.Context, c *domain.Comment, now time.Time) error {
	if _, err := q.exec(ctx, `DELETE FROM comments WHERE id = ?`, c.ID); err != nil {
		return err
	}
	if _, err := q.exec(ctx, `DELETE FROM reactions WHERE subject_kind = 'comment' AND subject_id = ?`, c.ID); err != nil {
		return err
	}
	_, err := q.exec(ctx, `UPDATE issues SET comment_count = comment_count - 1, updated_at = ? WHERE id = ? AND comment_count > 0`, q.ts(now), c.IssueID)
	return err
}

// ---- reactions ----

// ToggleReaction adds the reaction, or removes it when present; it returns whether it is now set.
func (q *Q) ToggleReaction(ctx context.Context, kind, subjectID, principalID, emoji string) (bool, error) {
	res, err := q.exec(ctx, `DELETE FROM reactions WHERE subject_kind = ? AND subject_id = ? AND principal_id = ? AND emoji = ?`, kind, subjectID, principalID, emoji)
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return false, nil
	}
	_, err = q.exec(ctx, `INSERT INTO reactions (subject_kind, subject_id, principal_id, emoji) VALUES (?, ?, ?, ?)`, kind, subjectID, principalID, emoji)
	return err == nil, err
}

// ReactionsFor aggregates reactions per subject ID, flagging those set by viewerID.
func (q *Q) ReactionsFor(ctx context.Context, kind string, ids []string, viewerID string) (map[string][]domain.Reaction, error) {
	out := map[string][]domain.Reaction{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.rows(ctx, `SELECT subject_id, emoji, COUNT(*), SUM(CASE WHEN principal_id = ? THEN 1 ELSE 0 END) FROM reactions
 WHERE subject_kind = ? AND subject_id IN (`+placeholders(len(ids))+`) GROUP BY subject_id, emoji`, append([]any{viewerID, kind}, idArgs(ids)...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, emoji string
		var n, mine int
		if err := rows.Scan(&id, &emoji, &n, &mine); err != nil {
			return nil, err
		}
		out[id] = append(out[id], domain.Reaction{Emoji: emoji, Count: n, Mine: mine > 0})
	}
	for _, v := range out {
		sort.Slice(v, func(a, b int) bool { return v[a].Emoji < v[b].Emoji })
	}
	return out, rows.Err()
}

// ---- search ----

// ReindexIssue rebuilds the full-text document of an Issue (title, body and comments).
func (q *Q) ReindexIssue(ctx context.Context, issueID string) error {
	var repoID, title, body string
	if err := q.row(ctx, `SELECT repo_id, title, body FROM issues WHERE id = ?`, issueID).Scan(&repoID, &title, &body); err != nil {
		return err
	}
	var doc strings.Builder
	doc.WriteString(title + "\n" + body)
	rows, err := q.rows(ctx, `SELECT body FROM comments WHERE issue_id = ? AND kind = 'comment' ORDER BY created_at, id`, issueID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			rows.Close()
			return err
		}
		doc.WriteString("\n" + b)
	}
	rows.Close()
	if _, err := q.exec(ctx, `DELETE FROM issue_search WHERE issue_id = ?`, issueID); err != nil {
		return err
	}
	if q.s.Dialect == Postgres {
		_, err = q.exec(ctx, `INSERT INTO issue_search (issue_id, repo_id, doc, tsv) VALUES (?, ?, ?, to_tsvector('simple', ?))`, issueID, repoID, doc.String(), doc.String())
	} else {
		_, err = q.exec(ctx, `INSERT INTO issue_search (issue_id, repo_id, doc) VALUES (?, ?, ?)`, issueID, repoID, doc.String())
	}
	return err
}

// IssueFilter is the parsed form of a search query (SPEC §9.2).
type IssueFilter struct {
	RepoID          string   // restrict to one Repository
	Kind            string   // issue | pr | "" (any)
	State           string   // open | closed | "" (any)
	Labels          []string // all must match
	Assignee        string   // slug
	Author          string   // slug
	Involves        string   // principal ID: author or assignee
	Milestone       string   // title
	Mentions        string   // slug: "@slug" appears in the body
	ReviewRequested string   // slug: has an open review request
	ReviewedBy      string   // slug: submitted a review
	RepoPath        string   // owner/name
	Terms           []string // free-text words (all must match)
	Phrases         []string // quoted phrases (all must match)
	Sort            string   // updated | created | comments, optionally with -asc
	Empty           bool     // filters on features not built yet (plan:) match nothing
	LeaseHeld       bool     // lease:held: the Issue has an active Lease
	Limit           int
	Offset          int
}

func (f IssueFilter) where(d Dialect) (string, []any) {
	var w []string
	var a []any
	if f.Empty {
		return "1 = 0", nil
	}
	if f.LeaseHeld {
		now := time.Now().UTC()
		var arg any = now.Format(time.RFC3339Nano)
		cast := "CAST(i.number AS TEXT)"
		if d == Postgres {
			arg = now
		}
		w = append(w, `EXISTS (SELECT 1 FROM leases ls WHERE ls.repo_id = i.repo_id AND ls.target_kind = 'issue' AND ls.target = `+cast+` AND ls.released_at IS NULL AND ls.expires_at > ?)`)
		a = append(a, arg)
	}
	if f.RepoID != "" {
		w, a = append(w, "i.repo_id = ?"), append(a, f.RepoID)
	}
	if f.Kind != "" {
		w, a = append(w, "i.kind = ?"), append(a, f.Kind)
	}
	if f.State != "" {
		w, a = append(w, "i.state = ?"), append(a, f.State)
	}
	for _, l := range f.Labels {
		w = append(w, `EXISTS (SELECT 1 FROM issue_labels il JOIN labels l ON l.id = il.label_id WHERE il.issue_id = i.id AND lower(l.name) = lower(?))`)
		a = append(a, l)
	}
	if f.Assignee != "" {
		w = append(w, `EXISTS (SELECT 1 FROM issue_assignees ia JOIN principals p ON p.id = ia.principal_id WHERE ia.issue_id = i.id AND p.slug = ?)`)
		a = append(a, strings.ToLower(f.Assignee))
	}
	if f.Author != "" {
		w, a = append(w, "a.slug = ?"), append(a, strings.ToLower(f.Author))
	}
	if f.Involves != "" {
		w = append(w, `(i.author_id = ? OR EXISTS (SELECT 1 FROM issue_assignees ia WHERE ia.issue_id = i.id AND ia.principal_id = ?))`)
		a = append(a, f.Involves, f.Involves)
	}
	if f.Mentions != "" {
		w = append(w, `lower(i.body) LIKE ? ESCAPE '\'`)
		a = append(a, likeArg("@"+f.Mentions))
	}
	if f.ReviewRequested != "" {
		w = append(w, `EXISTS (SELECT 1 FROM review_requests rr JOIN principals p ON p.id = rr.principal_id WHERE rr.issue_id = i.id AND p.slug = ?)`)
		a = append(a, f.ReviewRequested)
	}
	if f.ReviewedBy != "" {
		w = append(w, `EXISTS (SELECT 1 FROM reviews rv JOIN principals p ON p.id = rv.author_id WHERE rv.issue_id = i.id AND rv.state <> 'pending' AND p.slug = ?)`)
		a = append(a, f.ReviewedBy)
	}
	if f.RepoPath != "" {
		w = append(w, `i.repo_id IN (SELECT r.id FROM repos r LEFT JOIN principals rp ON r.owner_kind = 'user' AND rp.id = r.owner_id LEFT JOIN orgs ro ON r.owner_kind = 'org' AND ro.id = r.owner_id WHERE lower(COALESCE(rp.slug, ro.slug) || '/' || r.name) = ?)`)
		a = append(a, f.RepoPath)
	}
	if f.Milestone != "" {
		w = append(w, `EXISTS (SELECT 1 FROM milestones m WHERE m.id = i.milestone_id AND m.title = ?)`)
		a = append(a, f.Milestone)
	}
	for _, t := range append(append([]string{}, f.Terms...), f.Phrases...) {
		if d == Postgres {
			w = append(w, `i.id IN (SELECT issue_id FROM issue_search WHERE tsv @@ phraseto_tsquery('simple', ?))`)
			a = append(a, t)
		} else {
			w = append(w, `i.id IN (SELECT issue_id FROM issue_search WHERE issue_search MATCH ?)`)
			a = append(a, `"`+strings.ReplaceAll(t, `"`, `""`)+`"`)
		}
	}
	if len(w) == 0 {
		return "1 = 1", nil
	}
	return strings.Join(w, " AND "), a
}

// IssueCounts returns open and closed totals for the filter, ignoring its State.
func (q *Q) IssueCounts(ctx context.Context, f IssueFilter) (open, closed int, err error) {
	f.State = ""
	w, a := f.where(q.s.Dialect)
	err = q.row(ctx, `SELECT COALESCE(SUM(CASE WHEN i.state = 'open' THEN 1 ELSE 0 END), 0), COALESCE(SUM(CASE WHEN i.state = 'closed' THEN 1 ELSE 0 END), 0)
 FROM issues i JOIN principals a ON a.id = i.author_id WHERE `+w, a...).Scan(&open, &closed)
	return
}

// ListIssues runs a filtered, sorted, paged Issue query.
func (q *Q) ListIssues(ctx context.Context, f IssueFilter) ([]*domain.Issue, error) {
	w, a := f.where(q.s.Dialect)
	order := "i.updated_at DESC, i.id DESC"
	switch f.Sort {
	case "created":
		order = "i.created_at DESC, i.id DESC"
	case "created-asc":
		order = "i.created_at ASC, i.id ASC"
	case "updated-asc":
		order = "i.updated_at ASC, i.id ASC"
	case "comments":
		order = "i.comment_count DESC, i.id DESC"
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 30
	}
	rows, err := q.rows(ctx, issueSelect+` WHERE `+w+` ORDER BY `+order+` LIMIT ? OFFSET ?`, append(a, limit, f.Offset)...)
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
	if err := q.hydrate(ctx, out, ms); err != nil {
		return nil, err
	}
	return out, nil
}
