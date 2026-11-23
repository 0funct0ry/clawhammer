package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// IssueListOptions filter `issue list`.
type IssueListOptions struct {
	State, Search, Assignee, Author, Milestone, Cursor string
	Labels                                             []string
	Limit                                              int
}

type issueTarget struct {
	s    *Session
	base string // /repos/owner/name
	web  string // /owner/name
}

func target(hostFlag, repo string) (*issueTarget, error) {
	if repo == "" {
		return nil, fmt.Errorf("a Repository is required: pass --repo owner/name")
	}
	owner, name, err := SplitRepo(repo)
	if err != nil {
		return nil, err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return nil, err
	}
	return &issueTarget{s: s, base: "/repos/" + esc(owner) + "/" + esc(name), web: "/" + owner + "/" + name}, nil
}

func quoteIf(s string) string {
	if strings.ContainsAny(s, " \t") {
		return `"` + s + `"`
	}
	return s
}

// IssueQuery builds the search string for the given options (SPEC §9.2 syntax).
func IssueQuery(o IssueListOptions) string {
	var parts []string
	switch o.State {
	case "", "open", "closed":
		if o.State != "" {
			parts = append(parts, "is:"+o.State)
		} else {
			parts = append(parts, "is:open")
		}
	case "all":
	default:
		parts = append(parts, "is:"+o.State)
	}
	for _, l := range o.Labels {
		parts = append(parts, "label:"+quoteIf(l))
	}
	if o.Assignee != "" {
		parts = append(parts, "assignee:"+o.Assignee)
	}
	if o.Author != "" {
		parts = append(parts, "author:"+o.Author)
	}
	if o.Milestone != "" {
		parts = append(parts, "milestone:"+quoteIf(o.Milestone))
	}
	if o.Search != "" {
		parts = append(parts, o.Search)
	}
	return strings.Join(parts, " ")
}

func labelNames(ls []domain.Label) string {
	n := make([]string, len(ls))
	for i, l := range ls {
		n[i] = l.Name
	}
	return strings.Join(n, ",")
}

// IssueList lists Issues.
func IssueList(ctx context.Context, hostFlag, repo string, o IssueListOptions, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	q := url.Values{"q": {IssueQuery(o)}}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	var out struct {
		Issues []domain.Issue `json:"issues"`
		Next   string         `json:"next_cursor"`
		Open   int            `json:"open_count"`
		Closed int            `json:"closed_count"`
	}
	if err := t.s.Client.Do(ctx, "GET", t.base+"/issues?"+q.Encode(), nil, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) {
		for _, i := range out.Issues {
			fmt.Fprintf(w, "#%d\t%s\t%s\t%s\n", i.Number, i.State, i.Title, labelNames(i.Labels))
		}
		if out.Next != "" {
			fmt.Fprintf(w, "(more: --cursor %s)\n", out.Next)
		}
	})
}

// IssueCreateOptions are the inputs of `issue create`.
type IssueCreateOptions struct {
	Title, Body, Template, Milestone string
	Labels, Assignees                []string
	Web                              bool
}

// IssueCreate opens an Issue (or, with --web, prints the browser URL of the new-Issue form).
func IssueCreate(ctx context.Context, hostFlag, repo string, o IssueCreateOptions, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	if o.Web {
		fmt.Fprintln(w, t.s.Base+t.web+"/issues?new=1")
		return nil
	}
	if o.Template != "" {
		var ts struct {
			Templates []struct {
				File, Name, Body string
				Labels           []string
			} `json:"templates"`
		}
		if err := t.s.Client.Do(ctx, "GET", t.base+"/issue-templates", nil, &ts); err != nil {
			return err
		}
		found := false
		for _, tp := range ts.Templates {
			if strings.EqualFold(tp.Name, o.Template) || strings.EqualFold(tp.File, o.Template) || strings.EqualFold(tp.File, o.Template+".md") {
				found = true
				if o.Body == "" {
					o.Body = tp.Body
				}
				o.Labels = append(tp.Labels, o.Labels...)
			}
		}
		if !found {
			return fmt.Errorf("no Issue template named %q", o.Template)
		}
	}
	var out domain.Issue
	body := map[string]any{"title": o.Title, "body": o.Body, "labels": o.Labels, "assignees": o.Assignees, "milestone": o.Milestone}
	if err := t.s.Client.Do(ctx, "POST", t.base+"/issues", body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) {
		fmt.Fprintf(w, "Created #%d %s\n%s%s/issues/%d\n", out.Number, out.Title, t.s.Base, t.web, out.Number)
	})
}

type issueDetail struct {
	domain.Issue
	Comments []domain.Comment `json:"comments"`
}

// IssueView prints an Issue with its comments.
func IssueView(ctx context.Context, hostFlag, repo string, n int, web bool, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	if web {
		fmt.Fprintf(w, "%s%s/issues/%d\n", t.s.Base, t.web, n)
		return nil
	}
	var d issueDetail
	if err := t.s.Client.Do(ctx, "GET", fmt.Sprintf("%s/issues/%d", t.base, n), nil, &d); err != nil {
		return err
	}
	return output.Print(w, oo, d, func(w io.Writer) {
		fmt.Fprintf(w, "#%d %s\n%s", d.Number, d.Title, d.State)
		if d.StateReason != "" {
			fmt.Fprintf(w, " (%s)", d.StateReason)
		}
		fmt.Fprintf(w, " · opened by %s\n", d.Author.Slug)
		if l := labelNames(d.Labels); l != "" {
			fmt.Fprintf(w, "labels: %s\n", l)
		}
		if len(d.Assignees) > 0 {
			names := make([]string, len(d.Assignees))
			for i, a := range d.Assignees {
				names[i] = a.Slug
			}
			fmt.Fprintf(w, "assignees: %s\n", strings.Join(names, ","))
		}
		if d.Milestone != nil {
			fmt.Fprintf(w, "milestone: %s\n", d.Milestone.Title)
		}
		fmt.Fprintf(w, "\n%s\n", d.Body)
		for _, c := range d.Comments {
			if c.Kind == "comment" {
				fmt.Fprintf(w, "\n--- %s commented ---\n%s\n", c.Author.Slug, c.Body)
			}
		}
	})
}

// IssueEditOptions are the changes of `issue edit`; nil/empty values stay unchanged.
type IssueEditOptions struct {
	Title, Body, Milestone *string
	Labels, Assignees      *[]string
}

// IssueEdit changes an Issue.
func IssueEdit(ctx context.Context, hostFlag, repo string, n int, o IssueEditOptions, w io.Writer, oo output.Options) error {
	body := map[string]any{}
	if o.Title != nil {
		body["title"] = *o.Title
	}
	if o.Body != nil {
		body["body"] = *o.Body
	}
	if o.Milestone != nil {
		body["milestone"] = *o.Milestone
	}
	if o.Labels != nil {
		body["labels"] = *o.Labels
	}
	if o.Assignees != nil {
		body["assignees"] = *o.Assignees
	}
	if len(body) == 0 {
		return fmt.Errorf("nothing to change: pass --title, --body, --label, --assignee or --milestone")
	}
	return patchIssue(ctx, hostFlag, repo, n, body, "Updated", w, oo)
}

func patchIssue(ctx context.Context, hostFlag, repo string, n int, body map[string]any, verb string, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var out domain.Issue
	if err := t.s.Client.Do(ctx, "PATCH", fmt.Sprintf("%s/issues/%d", t.base, n), body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "%s #%d %s\n", verb, out.Number, out.Title) })
}

// IssueComment adds a comment.
func IssueComment(ctx context.Context, hostFlag, repo string, n int, body string, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var out domain.Comment
	if err := t.s.Client.Do(ctx, "POST", fmt.Sprintf("%s/issues/%d/comments", t.base, n), map[string]any{"body": body}, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "Commented on #%d\n", n) })
}

// IssueClose closes an Issue, optionally commenting first.
func IssueClose(ctx context.Context, hostFlag, repo string, n int, reason, comment string, w io.Writer, oo output.Options) error {
	if comment != "" {
		if err := IssueComment(ctx, hostFlag, repo, n, comment, io.Discard, output.Options{}); err != nil {
			return err
		}
	}
	return patchIssue(ctx, hostFlag, repo, n, map[string]any{"state": "closed", "state_reason": reason}, "Closed", w, oo)
}

// IssueReopen reopens an Issue.
func IssueReopen(ctx context.Context, hostFlag, repo string, n int, w io.Writer, oo output.Options) error {
	return patchIssue(ctx, hostFlag, repo, n, map[string]any{"state": "open"}, "Reopened", w, oo)
}

// IssueLabel adds labels to an Issue, keeping the ones it already has.
func IssueLabel(ctx context.Context, hostFlag, repo string, n int, add []string, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var cur issueDetail
	if err := t.s.Client.Do(ctx, "GET", fmt.Sprintf("%s/issues/%d", t.base, n), nil, &cur); err != nil {
		return err
	}
	set := []string{}
	have := map[string]bool{}
	for _, l := range cur.Labels {
		set, have[strings.ToLower(l.Name)] = append(set, l.Name), true
	}
	for _, l := range add {
		if !have[strings.ToLower(l)] {
			set = append(set, l)
		}
	}
	return patchIssue(ctx, hostFlag, repo, n, map[string]any{"labels": set}, "Labeled", w, oo)
}

// IssueLock locks (with an optional reason) or unlocks an Issue's conversation.
func IssueLock(ctx context.Context, hostFlag, repo string, n int, unlock bool, reason string, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	method, verb, body := "PUT", "Locked", any(map[string]any{"reason": reason})
	if unlock {
		method, verb, body = "DELETE", "Unlocked", nil
	}
	var out domain.Issue
	if err := t.s.Client.Do(ctx, method, fmt.Sprintf("%s/issues/%d/lock", t.base, n), body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "%s #%d %s\n", verb, out.Number, out.Title) })
}

// IssuePin pins or unpins an Issue.
func IssuePin(ctx context.Context, hostFlag, repo string, n int, unpin bool, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	method, verb := "PUT", "Pinned"
	if unpin {
		method, verb = "DELETE", "Unpinned"
	}
	var out domain.Issue
	if err := t.s.Client.Do(ctx, method, fmt.Sprintf("%s/issues/%d/pin", t.base, n), nil, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "%s #%d %s\n", verb, out.Number, out.Title) })
}

// IssueTransfer moves an Issue to another Repository (owner/name).
func IssueTransfer(ctx context.Context, hostFlag, repo string, n int, to string, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var out domain.Issue
	if err := t.s.Client.Do(ctx, "POST", fmt.Sprintf("%s/issues/%d/transfer", t.base, n), map[string]any{"to": to}, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "Transferred to %s as #%d\n", to, out.Number) })
}

// IssueDelete permanently deletes an Issue.
func IssueDelete(ctx context.Context, hostFlag, repo string, n int, w io.Writer) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	if err := t.s.Client.Do(ctx, "DELETE", fmt.Sprintf("%s/issues/%d", t.base, n), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Deleted #%d\n", n)
	return nil
}
