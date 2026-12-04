package store

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// This file holds the cross-Repository queries behind the dashboard, the global Milestone list and
// Explore (M10.3). Visibility is decided by the services, which filter these rows with access.Can.

func likeArg(s string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToLower(s)) + "%"
}

// MilestoneRow is a Milestone with the Repository it belongs to.
type MilestoneRow struct {
	domain.Milestone
	RepoID string
}

// MilestoneFilter selects Milestones across Repositories.
type MilestoneFilter struct {
	Query  string // matches title and description
	State  string // open | closed | "" (both)
	Sort   string // closest | furthest | most | least
	Limit  int
	Offset int
}

func (f MilestoneFilter) where() (string, []any) {
	w, args := ` WHERE r.deleted_at IS NULL`, []any{}
	if f.Query != "" {
		w += ` AND (lower(m.title) LIKE ? ESCAPE '\' OR lower(m.description) LIKE ? ESCAPE '\')`
		args = append(args, likeArg(f.Query), likeArg(f.Query))
	}
	return w, args
}

// ListMilestonesAcross lists Milestones of every live Repository (callers filter by access).
func (q *Q) ListMilestonesAcross(ctx context.Context, f MilestoneFilter) ([]MilestoneRow, error) {
	w, args := f.where()
	if f.State != "" {
		w += ` AND m.state = ?`
		args = append(args, f.State)
	}
	pct := `(CASE WHEN (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id) = 0 THEN 0 ELSE
 1.0 * (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id AND i.state = 'closed') / (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id) END)`
	order := ` ORDER BY (m.due_on IS NULL), m.due_on ASC, m.title`
	switch f.Sort {
	case "furthest":
		order = ` ORDER BY (m.due_on IS NULL), m.due_on DESC, m.title`
	case "most":
		order = ` ORDER BY ` + pct + ` DESC, m.title`
	case "least":
		order = ` ORDER BY ` + pct + ` ASC, m.title`
	}
	lim := f.Limit
	if lim <= 0 || lim > 200 {
		lim = 200
	}
	args = append(args, lim, f.Offset)
	rows, err := q.rows(ctx, `SELECT m.id, m.title, m.description, m.due_on, m.state,
 (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id AND i.state = 'open'),
 (SELECT COUNT(*) FROM issues i WHERE i.milestone_id = m.id AND i.state = 'closed'), m.repo_id
 FROM milestones m JOIN repos r ON r.id = m.repo_id`+w+order+` LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MilestoneRow
	for rows.Next() {
		var m MilestoneRow
		var due NullTime
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &due, &m.State, &m.Open, &m.Closed, &m.RepoID); err != nil {
			return nil, err
		}
		m.DueOn = due.T
		out = append(out, m)
	}
	return out, rows.Err()
}

// ExploreRepos lists live Repositories matching a query, for Explore (callers filter by access).
func (q *Q) ExploreRepos(ctx context.Context, query, sort string, limit, offset int) ([]*domain.Repo, error) {
	w, args := ` WHERE r.deleted_at IS NULL`, []any{}
	if query != "" {
		w += ` AND (lower(r.name) LIKE ? ESCAPE '\' OR lower(r.description) LIKE ? ESCAPE '\' OR lower(COALESCE(p.slug, o.slug)) LIKE ? ESCAPE '\')`
		args = append(args, likeArg(query), likeArg(query), likeArg(query))
	}
	order := ` ORDER BY r.updated_at DESC, r.id`
	switch sort {
	case "newest":
		order = ` ORDER BY r.created_at DESC, r.id`
	case "alpha":
		order = ` ORDER BY lower(r.name), r.id`
	}
	args = append(args, limit, offset)
	rows, err := q.rows(ctx, repoSelect+w+order+` LIMIT ? OFFSET ?`, args...)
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

// UserSummary is a user as listed by Explore.
type UserSummary struct {
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// ExploreUsers lists enabled users.
func (q *Q) ExploreUsers(ctx context.Context, query, sort string, limit, offset int) ([]UserSummary, error) {
	w, args := ` WHERE p.disabled_at IS NULL`, []any{}
	if query != "" {
		w += ` AND (lower(p.slug) LIKE ? ESCAPE '\' OR lower(p.display_name) LIKE ? ESCAPE '\')`
		args = append(args, likeArg(query), likeArg(query))
	}
	order := ` ORDER BY p.slug`
	if sort == "newest" {
		order = ` ORDER BY p.created_at DESC, p.slug`
	}
	args = append(args, limit, offset)
	rows, err := q.rows(ctx, `SELECT p.slug, p.display_name, p.created_at FROM principals p JOIN users u ON u.principal_id = p.id`+w+order+` LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserSummary{}
	for rows.Next() {
		var u UserSummary
		var t Time
		if err := rows.Scan(&u.Username, &u.DisplayName, &t); err != nil {
			return nil, err
		}
		u.CreatedAt = t.T
		out = append(out, u)
	}
	return out, rows.Err()
}

// OrgSummary is an Organization as listed by Explore.
type OrgSummary struct {
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	RepoCount   int    `json:"repo_count"`
	MemberCount int    `json:"member_count"`
}

// ExploreOrgs lists Organizations; repo_count counts only public Repositories.
func (q *Q) ExploreOrgs(ctx context.Context, query, sort string, limit, offset int) ([]OrgSummary, error) {
	w, args := ``, []any{}
	if query != "" {
		w = ` WHERE (lower(o.slug) LIKE ? ESCAPE '\' OR lower(o.display_name) LIKE ? ESCAPE '\')`
		args = append(args, likeArg(query), likeArg(query))
	}
	order := ` ORDER BY o.slug`
	if sort == "newest" {
		order = ` ORDER BY o.created_at DESC, o.slug`
	}
	args = append(args, limit, offset)
	rows, err := q.rows(ctx, `SELECT o.slug, o.display_name, o.description,
 (SELECT COUNT(*) FROM repos r WHERE r.owner_kind = 'org' AND r.owner_id = o.id AND r.deleted_at IS NULL AND r.visibility = 'public'),
 (SELECT COUNT(*) FROM org_members m WHERE m.org_id = o.id) FROM orgs o`+w+order+` LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrgSummary{}
	for rows.Next() {
		var o OrgSummary
		if err := rows.Scan(&o.Slug, &o.DisplayName, &o.Description, &o.RepoCount, &o.MemberCount); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// FeedEvent is one outbox Event joined to its Repository and actor.
type FeedEvent struct {
	ID        string
	Type      string
	RepoID    string
	Actor     string
	Payload   string
	CreatedAt time.Time
}

// FeedEvents lists feed-worthy Events newest first. ownerIDs restricts to Repositories owned by
// those owners; actorID (when set) additionally includes the user's own activity.
func (q *Q) FeedEvents(ctx context.Context, ownerIDs []string, actorID string, onlyActor bool, limit, offset int) ([]FeedEvent, error) {
	types := `'push','issue.opened','issue.closed','pull.opened','pull.merged','review.submitted','repo.created','release.published'`
	w, args := ` WHERE e.type IN (`+types+`) AND r.deleted_at IS NULL`, []any{}
	var scope []string
	for _, id := range ownerIDs {
		scope = append(scope, `r.owner_id = ?`)
		args = append(args, id)
	}
	if actorID != "" {
		scope = append(scope, `e.actor_id = ?`)
		args = append(args, actorID)
	}
	if len(scope) == 0 {
		return nil, nil
	}
	if onlyActor && actorID != "" {
		w += ` AND e.actor_id = ?`
		args = []any{actorID}
	} else {
		w += ` AND (` + strings.Join(scope, ` OR `) + `)`
	}
	args = append(args, limit, offset)
	rows, err := q.rows(ctx, `SELECT e.id, e.type, e.repo_id, COALESCE(p.slug, ''), e.payload, e.created_at
 FROM events e JOIN repos r ON r.id = e.repo_id LEFT JOIN principals p ON p.id = e.actor_id`+w+` ORDER BY e.created_at DESC, e.id LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FeedEvent
	for rows.Next() {
		var e FeedEvent
		var t Time
		if err := rows.Scan(&e.ID, &e.Type, &e.RepoID, &e.Actor, &e.Payload, &t); err != nil {
			return nil, err
		}
		e.CreatedAt = t.T
		out = append(out, e)
	}
	return out, rows.Err()
}
