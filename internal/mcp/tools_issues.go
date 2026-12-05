package mcp

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
)

// writeScopes are the scopes REST's issuesWrite accepts.
var writeScopes = []string{domain.ScopeIssuesWrite, domain.ScopeRepoWrite}

// etagOf is REST's Issue ETag (issues.go etag), so `etag` round-trips with If-Match.
func etagOf(t time.Time) string { return `"` + strconv.FormatInt(t.UnixNano(), 36) + `"` }

type issueItem struct {
	Number      int        `json:"number"`
	Title       string     `json:"title"`
	State       string     `json:"state"`
	StateReason string     `json:"state_reason,omitempty"`
	Author      string     `json:"author"`
	Labels      []string   `json:"labels,omitempty"`
	Assignees   []string   `json:"assignees,omitempty"`
	Milestone   string     `json:"milestone,omitempty"`
	Comments    int        `json:"comments,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ClosedAt    *time.Time `json:"closed_at,omitempty"`
	Etag        string     `json:"etag,omitempty"`
}

func toIssueItem(i *domain.Issue) issueItem {
	it := issueItem{Number: i.Number, Title: i.Title, State: i.State, StateReason: i.StateReason, Author: i.Author.Slug,
		Comments: i.CommentCount, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, ClosedAt: i.ClosedAt}
	for _, l := range i.Labels {
		it.Labels = append(it.Labels, l.Name)
	}
	for _, a := range i.Assignees {
		it.Assignees = append(it.Assignees, a.Slug)
	}
	if i.Milestone != nil {
		it.Milestone = i.Milestone.Title
	}
	return it
}

type issueListArgs struct {
	RepoArgs
	State     string   `json:"state,omitempty" jsonschema:"open, closed or all; default open"`
	Labels    []string `json:"labels,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Author    string   `json:"author,omitempty"`
	Milestone string   `json:"milestone,omitempty"`
	Query     string   `json:"query,omitempty" jsonschema:"free text and search qualifiers (label:, author:, ...)"`
	Sort      string   `json:"sort,omitempty" jsonschema:"created, updated or comments"`
	Limit     int      `json:"limit,omitempty"`
	Cursor    string   `json:"cursor,omitempty"`
	Fields    []string `json:"fields,omitempty"`
}

// quote wraps a value containing spaces for the search syntax.
func quote(v string) string {
	if strings.ContainsAny(v, " \t") {
		return `"` + strings.ReplaceAll(v, `"`, "") + `"`
	}
	return v
}

// buildQuery turns the structured filters into the M7 search syntax.
func buildQuery(state string, labels []string, assignee, author, milestone, sort, free string) (string, error) {
	var q []string
	switch state {
	case "", "open":
		q = append(q, "is:open")
	case "closed":
		q = append(q, "is:closed")
	case "all":
	default:
		return "", invalidArg(`state must be one of: open, closed, all`)
	}
	for _, l := range labels {
		q = append(q, "label:"+quote(l))
	}
	if assignee != "" {
		q = append(q, "assignee:"+quote(assignee))
	}
	if author != "" {
		q = append(q, "author:"+quote(author))
	}
	if milestone != "" {
		q = append(q, "milestone:"+quote(milestone))
	}
	if sort != "" {
		switch sort {
		case "created", "updated", "comments":
			q = append(q, "sort:"+sort)
		default:
			return "", invalidArg(`sort must be one of: created, updated, comments`)
		}
	}
	if free != "" {
		q = append(q, free)
	}
	return strings.Join(q, " "), nil
}

// serviceOffset converts the service's numeric next cursor to ours.
func serviceNext(next string) string {
	if n, err := strconv.Atoi(next); err == nil {
		return EncodeCursor(n)
	}
	return ""
}

func issueList() *Tool {
	return &Tool{
		Name: "issue_list", Group: GroupIssues, Title: "List Issues",
		Description: "List a Repository's Issues (not Pull Requests) with filters. Paged (default 20); `fields` shrinks items.",
		RESTOp:      "GET /repos/{owner}/{name}/issues", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: issueListArgs{}, View: issueItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a issueListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			q, err := buildQuery(a.State, a.Labels, a.Assignee, a.Author, a.Milestone, a.Sort, a.Query)
			if err != nil {
				return nil, err
			}
			off, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "issues", domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			p, err := c.Env.Issues.List(ctx, c.P.User, r, q, strconv.Itoa(off), ClampLimit(a.Limit))
			if err != nil {
				return nil, err
			}
			l := &List{Items: make([]any, 0, len(p.Issues)), Offset: off, NextCursor: serviceNext(p.Next)}
			for _, i := range p.Issues {
				l.Items = append(l.Items, toIssueItem(i))
			}
			return l, nil
		},
	}
}

type issueRefArgs struct {
	RepoArgs
	Number int `json:"number" jsonschema:"Issue number"`
}

type commentView struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	Truncated bool      `json:"truncated,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func toCommentView(cm *domain.Comment) commentView {
	b, cut := CutText(cm.Body)
	return commentView{ID: cm.ID, Author: cm.Author.Slug, Body: b, Truncated: cut, CreatedAt: cm.CreatedAt}
}

type issueGetArgs struct {
	issueRefArgs
	CommentsLimit  int    `json:"comments_limit,omitempty" jsonschema:"default 20, max 100"`
	CommentsCursor string `json:"comments_cursor,omitempty"`
}

type issueGetView struct {
	issueItem
	Body           string        `json:"body,omitempty"`
	Truncated      bool          `json:"truncated,omitempty"`
	Hint           string        `json:"hint,omitempty"`
	Locked         bool          `json:"locked,omitempty"`
	CommentList    []commentView `json:"comment_list,omitempty"`
	CommentsCursor string        `json:"comments_next_cursor,omitempty"`
}

// getIssueOnly loads an Issue and hides Pull Requests behind not_found.
func (e *Env) getIssueOnly(ctx context.Context, p Principal, r *domain.Repo, n int) (*issue.Detail, error) {
	det, err := e.Issues.Get(ctx, p.User, r, n)
	if err != nil {
		return nil, err
	}
	if det.Kind != "issue" {
		return nil, domain.Err(domain.ErrNotFound, "issue.not_found", "issue not found")
	}
	return det, nil
}

func issueGet() *Tool {
	return &Tool{
		Name: "issue_get", Group: GroupIssues, Title: "Get an Issue",
		Description: "One Issue with its body and the first comments (`comments_limit`, `comments_cursor`). Text over 4 KiB is cut and flagged. Returns an etag for issue_update.",
		RESTOp:      "GET /repos/{owner}/{name}/issues/{n}", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: issueGetArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a issueGetArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			off, err := DecodeCursor(a.CommentsCursor)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "issues", domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			det, err := c.Env.getIssueOnly(ctx, c.P, r, a.Number)
			if err != nil {
				return nil, err
			}
			out := issueGetView{issueItem: toIssueItem(det.Issue), Locked: det.Locked}
			out.Etag = etagOf(det.UpdatedAt)
			var cms []*domain.Comment
			for _, cm := range det.Comments {
				if cm.Kind == "comment" {
					cms = append(cms, cm)
				}
			}
			out.Body, out.Truncated = CutText(det.Body)
			if out.Truncated {
				out.Hint = "body cut at 4 KiB; the full text is available in the web UI"
			}
			lim := ClampLimit(a.CommentsLimit)
			if off > len(cms) {
				off = len(cms)
			}
			end := min(off+lim, len(cms))
			for _, cm := range cms[off:end] {
				out.CommentList = append(out.CommentList, toCommentView(cm))
			}
			if end < len(cms) {
				out.CommentsCursor = EncodeCursor(end)
			}
			return out, nil
		},
	}
}

type issueCreateArgs struct {
	RepoArgs
	Title          string   `json:"title"`
	Body           string   `json:"body,omitempty" jsonschema:"Markdown"`
	Labels         []string `json:"labels,omitempty"`
	Assignees      []string `json:"assignees,omitempty"`
	Milestone      string   `json:"milestone,omitempty"`
	IdempotencyKey string   `json:"idempotency_key,omitempty" jsonschema:"retry-safe key: the same key and arguments replay the first result"`
}

func issueCreate() *Tool {
	return &Tool{
		Name: "issue_create", Group: GroupIssues, Title: "Create an Issue",
		Description: "Open an Issue. Labels, assignees and milestone need write access. Text is stored as given; do not include secrets.",
		RESTOp:      "POST /repos/{owner}/{name}/issues", Scopes: writeScopes,
		Args: issueCreateArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a issueCreateArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "issues", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			i, err := c.Env.Issues.Create(ctx, c.P.User, r, issue.CreateInput{Title: a.Title, Body: a.Body, Labels: a.Labels, Assignees: a.Assignees, Milestone: a.Milestone})
			if err != nil {
				return nil, err
			}
			return toIssueItem(i), nil
		},
	}
}

type issueUpdateArgs struct {
	issueRefArgs
	Title          *string  `json:"title,omitempty"`
	Body           *string  `json:"body,omitempty"`
	State          *string  `json:"state,omitempty" jsonschema:"open or closed"`
	StateReason    *string  `json:"state_reason,omitempty" jsonschema:"completed, not_planned or reopened"`
	LabelsAdd      []string `json:"labels_add,omitempty"`
	LabelsRemove   []string `json:"labels_remove,omitempty"`
	Assignees      []string `json:"assignees,omitempty" jsonschema:"replaces the assignee list"`
	Milestone      *string  `json:"milestone,omitempty" jsonschema:"empty string clears"`
	Etag           string   `json:"etag,omitempty" jsonschema:"etag from issue_get; the update fails with issue.stale if the Issue changed"`
	IdempotencyKey string   `json:"idempotency_key,omitempty"`
}

func issueUpdate() *Tool {
	return &Tool{
		Name: "issue_update", Group: GroupIssues, Title: "Update an Issue",
		Description: "Change an Issue's title, body, state, labels (add/remove), assignees or milestone. Pass `etag` from issue_get to avoid overwriting concurrent edits.",
		RESTOp:      "PATCH /repos/{owner}/{name}/issues/{n}", Scopes: writeScopes, Idempotent: true,
		Args: issueUpdateArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a issueUpdateArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "issues", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			cur, err := c.Env.getIssueOnly(ctx, c.P, r, a.Number)
			if err != nil {
				return nil, err
			}
			if a.Etag != "" && a.Etag != etagOf(cur.UpdatedAt) {
				return nil, &toolError{Rule: "issue.stale", Message: "the Issue changed since you loaded it", Hint: "re-read it with issue_get and retry with the new etag", Status: 412}
			}
			p := issue.Patch{Title: a.Title, Body: a.Body, State: a.State, StateReason: a.StateReason, Milestone: a.Milestone}
			if len(a.LabelsAdd)+len(a.LabelsRemove) > 0 {
				ls := labelNames(cur.Labels, a.LabelsAdd, a.LabelsRemove)
				p.Labels = &ls
			}
			if a.Assignees != nil {
				p.Assignees = &a.Assignees
			}
			i, err := c.Env.Issues.Update(ctx, c.P.User, r, a.Number, p)
			if err != nil {
				return nil, err
			}
			it := toIssueItem(i)
			it.Etag = etagOf(i.UpdatedAt)
			return it, nil
		},
	}
}

// labelNames applies add/remove to the current label names, keeping order.
func labelNames(cur []domain.Label, add, remove []string) []string {
	rm := map[string]bool{}
	for _, r := range remove {
		rm[strings.ToLower(r)] = true
	}
	seen := map[string]bool{}
	out := []string{}
	for _, l := range cur {
		if !rm[strings.ToLower(l.Name)] {
			out = append(out, l.Name)
			seen[strings.ToLower(l.Name)] = true
		}
	}
	for _, n := range add {
		if !seen[strings.ToLower(n)] && !rm[strings.ToLower(n)] {
			out = append(out, n)
			seen[strings.ToLower(n)] = true
		}
	}
	return out
}

type commentArgs struct {
	issueRefArgs
	Body           string `json:"body" jsonschema:"Markdown"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

func issueComment() *Tool {
	return &Tool{
		Name: "issue_comment", Group: GroupIssues, Title: "Comment on an Issue",
		Description: "Add a comment to an Issue.",
		RESTOp:      "POST /repos/{owner}/{name}/issues/{n}/comments", Scopes: writeScopes,
		Args: commentArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a commentArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "issues", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			if _, err := c.Env.getIssueOnly(ctx, c.P, r, a.Number); err != nil {
				return nil, err
			}
			cm, err := c.Env.Issues.AddComment(ctx, c.P.User, r, a.Number, a.Body)
			if err != nil {
				return nil, err
			}
			return toCommentView(cm), nil
		},
	}
}
