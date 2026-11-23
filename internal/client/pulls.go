package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// PullListOptions filter `pr list`.
type PullListOptions struct {
	State, Search, Author, Base, Cursor string
	Labels                              []string
	Limit                               int
}

func pullState(i domain.Issue) string {
	switch {
	case i.Pull != nil && i.Pull.MergedAt != nil:
		return "merged"
	case i.Pull != nil && i.Pull.IsDraft && i.State == "open":
		return "draft"
	}
	return i.State
}

// PullList lists Pull Requests.
func PullList(ctx context.Context, hostFlag, repo string, o PullListOptions, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	io2 := IssueListOptions{State: o.State, Search: o.Search, Author: o.Author, Labels: o.Labels}
	if o.State == "merged" {
		io2.State = "closed"
	}
	q := url.Values{"q": {IssueQuery(io2)}}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	var out struct {
		Issues []domain.Issue `json:"issues"`
		Next   string         `json:"next_cursor"`
	}
	if err := t.s.Client.Do(ctx, "GET", t.base+"/pulls?"+q.Encode(), nil, &out); err != nil {
		return err
	}
	kept := out.Issues[:0]
	for _, i := range out.Issues {
		if o.Base != "" && i.Pull != nil && i.Pull.BaseRef != o.Base {
			continue
		}
		if o.State == "merged" && pullState(i) != "merged" {
			continue
		}
		kept = append(kept, i)
	}
	out.Issues = kept
	return output.Print(w, oo, out, func(w io.Writer) {
		for _, i := range out.Issues {
			head, base := "", ""
			if i.Pull != nil {
				head, base = i.Pull.HeadRef, i.Pull.BaseRef
			}
			fmt.Fprintf(w, "#%d\t%s\t%s\t%s -> %s\n", i.Number, pullState(i), i.Title, head, base)
		}
		if out.Next != "" {
			fmt.Fprintf(w, "(more: --cursor %s)\n", out.Next)
		}
	})
}

// PullCreateOptions are the inputs of `pr create`.
type PullCreateOptions struct {
	Title, Body, Head, Base string
	Draft, Fill, Web        bool
}

// PullCreate opens a Pull Request. Without --head it uses the branch checked out in the
// current directory.
func PullCreate(ctx context.Context, hostFlag, repo string, o PullCreateOptions, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	if o.Head == "" {
		b, err := client.CurrentBranch(".")
		if err != nil || b == "" {
			return fmt.Errorf("could not tell the head branch: pass --head")
		}
		o.Head = b
	}
	if o.Web {
		fmt.Fprintf(w, "%s%s/compare/%s...%s?expand=1\n", t.s.Base, t.web, url.PathEscape(o.Base), url.PathEscape(o.Head))
		return nil
	}
	if o.Title == "" && !o.Fill {
		return fmt.Errorf("a title is required: pass --title, or --fill to take it from the commits")
	}
	var out domain.Issue
	body := map[string]any{"title": o.Title, "body": o.Body, "head": o.Head, "base": o.Base, "draft": o.Draft}
	if err := t.s.Client.Do(ctx, "POST", t.base+"/pulls", body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) {
		fmt.Fprintf(w, "Created #%d %s\n%s%s/pulls/%d\n", out.Number, out.Title, t.s.Base, t.web, out.Number)
	})
}

type pullDetail struct {
	domain.Issue
	Comments []domain.Comment `json:"comments"`
}

// PullView prints a Pull Request.
func PullView(ctx context.Context, hostFlag, repo string, n int, web bool, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	if web {
		fmt.Fprintf(w, "%s%s/pulls/%d\n", t.s.Base, t.web, n)
		return nil
	}
	var d pullDetail
	if err := t.s.Client.Do(ctx, "GET", fmt.Sprintf("%s/pulls/%d", t.base, n), nil, &d); err != nil {
		return err
	}
	var st map[string]any
	_ = t.s.Client.Do(ctx, "GET", fmt.Sprintf("%s/pulls/%d/status", t.base, n), nil, &st)
	return output.Print(w, oo, map[string]any{"pull": d, "status": st}, func(w io.Writer) {
		fmt.Fprintf(w, "#%d %s\n%s · %s wants to merge %s into %s\n", d.Number, d.Title, pullState(d.Issue), d.Author.Slug, d.Pull.HeadRef, d.Pull.BaseRef)
		if st != nil {
			fmt.Fprintf(w, "mergeable: %v\n", st["mergeable"])
			if cs, _ := st["conflicts"].([]any); len(cs) > 0 {
				for _, c := range cs {
					m := c.(map[string]any)
					fmt.Fprintf(w, "  conflict: %v (%v)\n", m["path"], m["kind"])
				}
			}
		}
		if d.Body != "" {
			fmt.Fprintf(w, "\n%s\n", d.Body)
		}
		for _, c := range d.Comments {
			if c.Kind == "comment" {
				fmt.Fprintf(w, "\n— %s:\n%s\n", c.Author.Slug, c.Body)
			}
		}
	})
}

// PullDiff prints the Pull Request's changes as a unified diff.
func PullDiff(ctx context.Context, hostFlag, repo string, n int, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var doc struct {
		Files []struct {
			Path    string      `json:"path"`
			OldPath string      `json:"old_path"`
			Status  string      `json:"status"`
			Binary  bool        `json:"binary"`
			Hunks   []diff.Hunk `json:"hunks"`
		} `json:"files"`
	}
	if err := t.s.Client.Do(ctx, "GET", fmt.Sprintf("%s/pulls/%d/compare", t.base, n), nil, &doc); err != nil {
		return err
	}
	return output.Print(w, oo, doc, func(w io.Writer) {
		for _, f := range doc.Files {
			old := f.OldPath
			if old == "" {
				old = f.Path
			}
			fmt.Fprintf(w, "diff --clawhammer a/%s b/%s\n", old, f.Path)
			if f.Binary {
				fmt.Fprintln(w, "Binary files differ")
				continue
			}
			fmt.Fprintf(w, "--- a/%s\n+++ b/%s\n%s", old, f.Path, diff.Unified(f.Hunks))
		}
	})
}

// PullCheckout fetches the Pull Request's head branch and checks it out in dir.
func PullCheckout(ctx context.Context, hostFlag, repo string, n int, dir, branch string, w io.Writer) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var d pullDetail
	if err := t.s.Client.Do(ctx, "GET", fmt.Sprintf("%s/pulls/%d", t.base, n), nil, &d); err != nil {
		return err
	}
	if branch == "" {
		branch = d.Pull.HeadRef
	}
	owner, name, _ := SplitRepo(repo)
	remote := t.s.Base + "/" + owner + "/" + name + ".git"
	if err := client.CheckoutBranch(ctx, dir, remote, t.s.Entry.Token, d.Pull.HeadRef, branch); err != nil {
		return err
	}
	fmt.Fprintf(w, "Checked out #%d (%s) as %s\n", n, d.Pull.HeadRef, branch)
	return nil
}

// PullMergeOptions are the inputs of `pr merge`.
type PullMergeOptions struct {
	Strategy, Title, Body string
	DeleteBranch          bool
}

// PullMerge merges a Pull Request.
func PullMerge(ctx context.Context, hostFlag, repo string, n int, o PullMergeOptions, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	if o.Strategy != "" && !domain.ValidStrategy(strings.ToLower(o.Strategy)) {
		return fmt.Errorf("unknown strategy %q: use merge, squash, rebase or ff", o.Strategy)
	}
	body := map[string]any{"strategy": strings.ToLower(o.Strategy), "title": o.Title, "message": o.Body}
	if o.DeleteBranch {
		body["delete_branch"] = true
	}
	var out domain.Issue
	if err := t.s.Client.Do(ctx, "POST", fmt.Sprintf("%s/pulls/%d/merge", t.base, n), body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) {
		sha := ""
		if out.Pull != nil {
			sha = out.Pull.MergeSHA
		}
		fmt.Fprintf(w, "Merged #%d (%s) %.10s\n", out.Number, out.Pull.MergeStrategy, sha)
	})
}

func patchPull(ctx context.Context, hostFlag, repo string, n int, body map[string]any, verb string, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var out domain.Issue
	if err := t.s.Client.Do(ctx, "PATCH", fmt.Sprintf("%s/pulls/%d", t.base, n), body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "%s #%d\n", verb, out.Number) })
}

// PullReady marks a draft Pull Request ready for review.
func PullReady(ctx context.Context, hostFlag, repo string, n int, w io.Writer, oo output.Options) error {
	return patchPull(ctx, hostFlag, repo, n, map[string]any{"draft": false}, "Ready for review:", w, oo)
}

// PullClose closes a Pull Request without merging.
func PullClose(ctx context.Context, hostFlag, repo string, n int, comment string, w io.Writer, oo output.Options) error {
	if comment != "" {
		if err := IssueComment(ctx, hostFlag, repo, n, comment, io.Discard, output.Options{}); err != nil {
			return err
		}
	}
	return patchPull(ctx, hostFlag, repo, n, map[string]any{"state": "closed"}, "Closed", w, oo)
}

// PullReviewOptions are the inputs of PullReview.
type PullReviewOptions struct {
	Approve        bool
	RequestChanges bool
	Body           string // summary text
}

// PullReview submits a review: an approval, a change request or a plain comment.
func PullReview(ctx context.Context, hostFlag, repo string, n int, o PullReviewOptions, w io.Writer, oo output.Options) error {
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	state := "commented"
	switch {
	case o.Approve && o.RequestChanges:
		return fmt.Errorf("choose one of --approve and --request-changes")
	case o.Approve:
		state = "approved"
	case o.RequestChanges:
		state = "changes_requested"
		if strings.TrimSpace(o.Body) == "" {
			return fmt.Errorf("--request-changes needs --body (or --file) explaining what to change")
		}
	case strings.TrimSpace(o.Body) == "":
		return fmt.Errorf("choose --approve, --request-changes, or give --comment/--body text")
	}
	var out domain.Review
	if err := t.s.Client.Do(ctx, "POST", fmt.Sprintf("%s/pulls/%d/reviews", t.base, n), map[string]any{"state": state, "body": o.Body}, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "Reviewed #%d: %s\n", n, strings.ReplaceAll(out.State, "_", " ")) })
}

// PullCommentOptions are the inputs of PullComment.
type PullCommentOptions struct {
	Body      string
	Path      string
	Line      int
	StartLine int
	Side      string
}

// PullComment comments on a Pull Request: a conversation comment, or, with a path and line,
// a one-comment inline review.
func PullComment(ctx context.Context, hostFlag, repo string, n int, o PullCommentOptions, w io.Writer, oo output.Options) error {
	if strings.TrimSpace(o.Body) == "" {
		return fmt.Errorf("a comment body is required (--body or --file)")
	}
	if o.Path == "" && (o.Line != 0 || o.StartLine != 0) {
		return fmt.Errorf("--line needs --path")
	}
	if o.Path == "" {
		return IssueComment(ctx, hostFlag, repo, n, o.Body, w, oo)
	}
	if o.Line < 1 {
		return fmt.Errorf("--path needs --line")
	}
	t, err := target(hostFlag, repo)
	if err != nil {
		return err
	}
	var out domain.ReviewComment
	body := map[string]any{"path": o.Path, "line": o.Line, "start_line": o.StartLine, "side": o.Side, "body": o.Body, "single": true}
	if err := t.s.Client.Do(ctx, "POST", fmt.Sprintf("%s/pulls/%d/review-comments", t.base, n), body, &out); err != nil {
		return err
	}
	return output.Print(w, oo, out, func(w io.Writer) { fmt.Fprintf(w, "Commented on %s:%d of #%d\n", out.Path, out.Line, n) })
}
