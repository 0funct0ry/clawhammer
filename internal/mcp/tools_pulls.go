package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/service/pull"
	"github.com/0funct0ry/clawhammer/internal/service/review"
)

type prItem struct {
	issueItem
	Draft          bool   `json:"draft,omitempty"`
	Base           string `json:"base,omitempty"`
	Head           string `json:"head,omitempty"`
	Fork           bool   `json:"fork,omitempty"`
	Checks         string `json:"checks,omitempty"`
	ReviewDecision string `json:"review_decision,omitempty"`
	Merged         bool   `json:"merged,omitempty"`
}

func toPRItem(i *domain.Issue, repoID string) prItem {
	it := prItem{issueItem: toIssueItem(i)}
	if p := i.Pull; p != nil {
		it.Draft, it.Base, it.Head, it.Checks, it.ReviewDecision = p.IsDraft, p.BaseRef, p.HeadRef, p.CheckState, p.ReviewDecision
		it.Fork = p.HeadRepoID != "" && p.HeadRepoID != repoID
		it.Merged = p.MergedAt != nil
	}
	return it
}

type prListArgs struct {
	RepoArgs
	State  string   `json:"state,omitempty" jsonschema:"open, closed or all; default open"`
	Author string   `json:"author,omitempty"`
	Label  string   `json:"label,omitempty"`
	Base   string   `json:"base,omitempty" jsonschema:"base branch"`
	Head   string   `json:"head,omitempty" jsonschema:"head branch"`
	Query  string   `json:"query,omitempty" jsonschema:"free text and search qualifiers"`
	Limit  int      `json:"limit,omitempty"`
	Cursor string   `json:"cursor,omitempty"`
	Fields []string `json:"fields,omitempty"`
}

func prList() *Tool {
	return &Tool{
		Name: "pr_list", Group: GroupPulls, Title: "List Pull Requests",
		Description: "List a Repository's Pull Requests with filters. Paged (default 20); `fields` shrinks items.",
		RESTOp:      "GET /repos/{owner}/{name}/pulls", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: prListArgs{}, View: prItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			var labels []string
			if a.Label != "" {
				labels = []string{a.Label}
			}
			q, err := buildQuery(a.State, labels, "", a.Author, "", "", a.Query)
			if err != nil {
				return nil, err
			}
			q = "is:pr " + q
			off, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			// base/head have no search qualifier: fetch pages and filter until the page is full.
			limit := ClampLimit(a.Limit)
			l := &List{Items: []any{}, Offset: off}
			for pos := off; len(l.Items) < limit; {
				p, err := c.Env.Pulls.List(ctx, c.P.User, r, q, itoa(pos), 100)
				if err != nil {
					return nil, err
				}
				for k, i := range p.Issues {
					it := toPRItem(i, r.ID)
					if (a.Base != "" && it.Base != a.Base) || (a.Head != "" && it.Head != a.Head) {
						continue
					}
					if len(l.Items) == limit {
						l.NextCursor = EncodeCursor(pos + k)
						return l, nil
					}
					l.Items = append(l.Items, it)
				}
				if p.Next == "" {
					break
				}
				pos += len(p.Issues)
			}
			return l, nil
		},
	}
}

func itoa(n int) string { return fmt.Sprint(n) }

type prRefArgs struct {
	RepoArgs
	Number int `json:"number" jsonschema:"Pull Request number"`
}

type mergeRow struct {
	Code string `json:"code"`
	Met  bool   `json:"met"`
	Text string `json:"text"`
}

type reviewSummary struct {
	Decision  string   `json:"decision,omitempty"`
	Approved  []string `json:"approved_by,omitempty"`
	Changes   []string `json:"changes_requested_by,omitempty"`
	Requested []string `json:"review_requested,omitempty"`
}

type prGetView struct {
	prItem
	Body       string        `json:"body,omitempty"`
	Truncated  bool          `json:"truncated,omitempty"`
	HeadSHA    string        `json:"head_sha"`
	BaseSHA    string        `json:"base_sha"`
	Mergeable  string        `json:"mergeable,omitempty"`
	Reason     string        `json:"mergeable_reason,omitempty"`
	CanMerge   bool          `json:"can_merge"`
	MergeBox   []mergeRow    `json:"merge_box,omitempty"`
	Strategies []string      `json:"strategies,omitempty"`
	Reviews    reviewSummary `json:"reviews"`
	Conflicts  []string      `json:"conflicts,omitempty"`
}

// getPullOnly loads a Pull Request; Issue numbers answer not_found.
func (e *Env) getPullOnly(ctx context.Context, p Principal, r *domain.Repo, n int) (*issue.Detail, error) {
	det, err := e.Pulls.Get(ctx, p.User, r, n)
	if err != nil {
		return nil, err
	}
	if det.Pull == nil {
		return nil, domain.Err(domain.ErrNotFound, "pull.not_found", "pull request not found")
	}
	return det, nil
}

func prGet() *Tool {
	return &Tool{
		Name: "pr_get", Group: GroupPulls, Title: "Get a Pull Request",
		Description: "A Pull Request's state, refs and SHAs, mergeability, merge-box rows (checks, approvals, code owners, conflicts), review summary and labels. No diff: use pr_files / pr_diff.",
		RESTOp:      "GET /repos/{owner}/{name}/pulls/{n}", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: prRefArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prRefArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			det, err := c.Env.getPullOnly(ctx, c.P, r, a.Number)
			if err != nil {
				return nil, err
			}
			out := prGetView{prItem: toPRItem(det.Issue, r.ID), HeadSHA: det.Pull.HeadSHA, BaseSHA: det.Pull.BaseSHA,
				Mergeable: det.Pull.Mergeable, Reason: det.Pull.MergeReason}
			out.Etag = etagOf(det.UpdatedAt)
			out.Body, out.Truncated = CutText(det.Body)
			for _, cf := range det.Pull.Conflicts {
				out.Conflicts = append(out.Conflicts, cf.Path)
			}
			if st, err := c.Env.Pulls.Status(ctx, c.P.User, r, a.Number); err == nil {
				out.CanMerge, out.Strategies = st.CanMerge, st.Strategies
				if st.Mergeable != "" {
					out.Mergeable, out.Reason = st.Mergeable, st.Reason
				}
				for _, rq := range st.Requirements {
					out.MergeBox = append(out.MergeBox, mergeRow{Code: rq.Code, Met: rq.Met, Text: rq.Text})
				}
			}
			if ov, err := c.Env.Reviews.Get(ctx, c.P.User, r, a.Number); err == nil {
				out.Reviews.Decision = ov.Decision
				for _, v := range ov.Verdicts {
					switch v.State {
					case domain.ReviewApproved:
						out.Reviews.Approved = append(out.Reviews.Approved, v.Reviewer.Slug)
					case domain.ReviewChangesRequested:
						out.Reviews.Changes = append(out.Reviews.Changes, v.Reviewer.Slug)
					}
				}
				for _, rq := range ov.Requests {
					out.Reviews.Requested = append(out.Reviews.Requested, rq.Reviewer.Slug)
				}
			}
			return out, nil
		},
	}
}

type prFilesArgs struct {
	prRefArgs
	Limit  int    `json:"limit,omitempty" jsonschema:"default 20, max 100"`
	Cursor string `json:"cursor,omitempty"`
}

func prFiles() *Tool {
	return &Tool{
		Name: "pr_files", Group: GroupPulls, Title: "Files changed in a Pull Request",
		Description: "Changed files with status and added/deleted counts, paged. No patches: use pr_diff with a path.",
		RESTOp:      "GET /repos/{owner}/{name}/pulls/{n}/compare", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: prFilesArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prFilesArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			off, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			doc, err := c.Env.Pulls.Compare(ctx, c.P.User, r, a.Number, browse.DiffOptions{})
			if err != nil {
				return nil, err
			}
			rows := make([]fileStat, len(doc.Files))
			for i, f := range doc.Files {
				rows[i] = statOf(f)
			}
			return page(rows, off, ClampLimit(a.Limit)), nil
		},
	}
}

type prDiffArgs struct {
	prRefArgs
	Path    string `json:"path" jsonschema:"the one file to diff"`
	Context *int   `json:"context,omitempty" jsonschema:"context lines around changes, 0-3, default 3"`
}

// trimContext cuts leading and trailing context lines of each hunk to n.
func trimContext(f browse.FileDoc, n int) browse.FileDoc {
	var hs []diff.Hunk
	for _, h := range f.Hunks {
		lo, hi := 0, len(h.Lines)
		for lo < hi && h.Lines[lo].Kind == ' ' && leadingCtx(h.Lines[lo:]) > n {
			lo++
		}
		for hi > lo && h.Lines[hi-1].Kind == ' ' && trailingCtx(h.Lines[lo:hi]) > n {
			hi--
		}
		nh := diff.Hunk{Lines: h.Lines[lo:hi], OldStart: h.OldStart + lo, NewStart: h.NewStart + lo}
		for _, l := range nh.Lines {
			if l.Kind != '+' {
				nh.OldLines++
			}
			if l.Kind != '-' {
				nh.NewLines++
			}
		}
		hs = append(hs, nh)
	}
	f.Hunks = hs
	return f
}

func leadingCtx(ls []diff.Line) int {
	n := 0
	for _, l := range ls {
		if l.Kind != ' ' {
			break
		}
		n++
	}
	return n
}

func trailingCtx(ls []diff.Line) int {
	n := 0
	for i := len(ls) - 1; i >= 0 && ls[i].Kind == ' '; i-- {
		n++
	}
	return n
}

func prDiff() *Tool {
	return &Tool{
		Name: "pr_diff", Group: GroupPulls, Title: "Diff of one file in a Pull Request",
		Description: "Unified patch of ONE file of a Pull Request (max 64 KiB, hunks never split mid-line). Find paths with pr_files. `context` 0-3.",
		RESTOp:      "GET /repos/{owner}/{name}/pulls/{n}/compare", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: prDiffArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prDiffArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			n := 3
			if a.Context != nil {
				n = *a.Context
			}
			if a.Path == "" || n < 0 || n > 3 {
				return nil, invalidArg("path is required and context must be 0-3")
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			doc, err := c.Env.Pulls.Compare(ctx, c.P.User, r, a.Number, browse.DiffOptions{Path: a.Path})
			if err != nil {
				return nil, err
			}
			f, ok := pickFile(doc.Files, a.Path)
			if !ok {
				return nil, domain.Err(domain.ErrNotFound, "repo.path_not_found", "that Pull Request does not change that path")
			}
			if n < 3 {
				f = trimContext(f, n)
			}
			return renderPatch(f, MaxPatchBytes), nil
		},
	}
}

type prCreateArgs struct {
	RepoArgs
	Base           string `json:"base,omitempty" jsonschema:"base branch; default the default branch"`
	Head           string `json:"head" jsonschema:"head branch"`
	HeadOwner      string `json:"head_owner,omitempty" jsonschema:"fork owner, for a cross-repository Pull Request"`
	HeadRepo       string `json:"head_repo,omitempty" jsonschema:"fork name; defaults to repo"`
	Title          string `json:"title"`
	Body           string `json:"body,omitempty"`
	Draft          bool   `json:"draft,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

func prCreate() *Tool {
	return &Tool{
		Name: "pr_create", Group: GroupPulls, Title: "Open a Pull Request",
		Description: "Open a Pull Request from a head branch (optionally in a fork) into a base branch.",
		RESTOp:      "POST /repos/{owner}/{name}/pulls", Scopes: writeScopes,
		Args: prCreateArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prCreateArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			hr := ""
			if a.HeadOwner != "" {
				name := a.HeadRepo
				if name == "" {
					name = a.Repo
				}
				hr = a.HeadOwner + "/" + name
			}
			i, err := c.Env.Pulls.Create(ctx, c.P.User, r, pull.CreateInput{Title: a.Title, Body: a.Body, Head: a.Head, HeadRepo: hr, Base: a.Base, Draft: a.Draft})
			if err != nil {
				return nil, err
			}
			return toPRItem(i, r.ID), nil
		},
	}
}

type prUpdateArgs struct {
	prRefArgs
	Title          *string  `json:"title,omitempty"`
	Body           *string  `json:"body,omitempty"`
	Base           *string  `json:"base,omitempty"`
	Draft          *bool    `json:"draft,omitempty" jsonschema:"true = convert to draft, false = ready for review"`
	State          *string  `json:"state,omitempty" jsonschema:"closed or open (reopen)"`
	LabelsAdd      []string `json:"labels_add,omitempty"`
	LabelsRemove   []string `json:"labels_remove,omitempty"`
	Assignees      []string `json:"assignees,omitempty"`
	Reviewers      []string `json:"reviewers,omitempty" jsonschema:"request reviews from these Users"`
	Etag           string   `json:"etag,omitempty"`
	IdempotencyKey string   `json:"idempotency_key,omitempty"`
}

func prUpdate() *Tool {
	return &Tool{
		Name: "pr_update", Group: GroupPulls, Title: "Update a Pull Request",
		Description: "Change title, body, base, draft/ready, open/closed, labels, assignees; request reviewers. Merge with pr_merge.",
		RESTOp:      "PATCH /repos/{owner}/{name}/pulls/{n}", Scopes: writeScopes, Idempotent: true,
		Args: prUpdateArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prUpdateArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.State != nil && *a.State != domain.IssueClosed && *a.State != domain.IssueOpen {
				return nil, invalidArg("state must be one of: closed, open")
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			cur, err := c.Env.getPullOnly(ctx, c.P, r, a.Number)
			if err != nil {
				return nil, err
			}
			if a.Etag != "" && a.Etag != etagOf(cur.UpdatedAt) {
				return nil, &toolError{Rule: "pull.stale", Message: "the Pull Request changed since you loaded it", Hint: "re-read it with pr_get and retry with the new etag", Status: 412}
			}
			u, n := c.P.User, a.Number
			if a.Title != nil || a.Body != nil || a.Base != nil {
				if _, err := c.Env.Pulls.Update(ctx, u, r, n, pull.Patch{Title: a.Title, Body: a.Body, Base: a.Base}); err != nil {
					return nil, err
				}
			}
			if a.Draft != nil {
				if _, err := c.Env.Pulls.SetDraft(ctx, u, r, n, *a.Draft); err != nil {
					return nil, err
				}
			}
			if a.State != nil {
				var err error
				if *a.State == domain.IssueClosed {
					_, err = c.Env.Pulls.Close(ctx, u, r, n)
				} else {
					_, err = c.Env.Pulls.Reopen(ctx, u, r, n)
				}
				if err != nil {
					return nil, err
				}
			}
			if len(a.LabelsAdd)+len(a.LabelsRemove) > 0 || a.Assignees != nil {
				p := issue.Patch{}
				if len(a.LabelsAdd)+len(a.LabelsRemove) > 0 {
					ls := labelNames(cur.Labels, a.LabelsAdd, a.LabelsRemove)
					p.Labels = &ls
				}
				if a.Assignees != nil {
					p.Assignees = &a.Assignees
				}
				if _, err := c.Env.Issues.Update(ctx, u, r, n, p); err != nil {
					return nil, err
				}
			}
			if len(a.Reviewers) > 0 {
				if _, err := c.Env.Reviews.RequestReviewers(ctx, u, r, n, a.Reviewers); err != nil {
					return nil, err
				}
			}
			det, err := c.Env.getPullOnly(ctx, c.P, r, n)
			if err != nil {
				return nil, err
			}
			it := toPRItem(det.Issue, r.ID)
			it.Etag = etagOf(det.UpdatedAt)
			return it, nil
		},
	}
}

func prComment() *Tool {
	return &Tool{
		Name: "pr_comment", Group: GroupPulls, Title: "Comment on a Pull Request",
		Description: "Add a conversation comment to a Pull Request (for inline comments use pr_review).",
		RESTOp:      "POST /repos/{owner}/{name}/issues/{n}/comments", Scopes: writeScopes,
		Args: commentArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a commentArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			if _, err := c.Env.getPullOnly(ctx, c.P, r, a.Number); err != nil {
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

type reviewComment struct {
	Path       string `json:"path"`
	Line       int    `json:"line" jsonschema:"line in the new file (side right) or old file (side left)"`
	Side       string `json:"side,omitempty" jsonschema:"right (default) or left"`
	StartLine  int    `json:"start_line,omitempty" jsonschema:"first line of a multi-line comment"`
	Body       string `json:"body"`
	Suggestion string `json:"suggestion,omitempty" jsonschema:"replacement text for the commented lines"`
}

type prReviewArgs struct {
	prRefArgs
	Event           string          `json:"event" jsonschema:"approve, request_changes or comment"`
	Body            string          `json:"body,omitempty"`
	Comments        []reviewComment `json:"comments,omitempty" jsonschema:"inline comments, at most 50, anchored to the current head"`
	ExpectedHeadSHA string          `json:"expected_head_sha,omitempty" jsonschema:"fail with pull.head_changed if the head moved since you read it"`
	IdempotencyKey  string          `json:"idempotency_key,omitempty"`
}

var reviewStates = map[string]string{"approve": domain.ReviewApproved, "request_changes": domain.ReviewChangesRequested, "comment": domain.ReviewCommented}

func prReview() *Tool {
	return &Tool{
		Name: "pr_review", Group: GroupPulls, Title: "Review a Pull Request",
		Description: "Submit one review: approve, request_changes or comment, with optional inline comments (max 50) anchored to the current head. Pass expected_head_sha to refuse a moved head.",
		RESTOp:      "POST /repos/{owner}/{name}/pulls/{n}/reviews", Scopes: writeScopes,
		Args: prReviewArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prReviewArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			state, ok := reviewStates[a.Event]
			if !ok {
				return nil, invalidArg("event must be one of: approve, request_changes, comment")
			}
			if len(a.Comments) > 50 {
				return nil, invalidArg("comments: at most 50 per review")
			}
			for i, cm := range a.Comments { // validate everything before the first write
				if cm.Path == "" || cm.Line < 1 || cm.StartLine < 0 || (cm.Side != "" && cm.Side != "left" && cm.Side != "right") || (strings.TrimSpace(cm.Body) == "" && cm.Suggestion == "") {
					return nil, invalidArg(fmt.Sprintf("comments[%d]: path, line >= 1, side left|right and a body or suggestion are required", i))
				}
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			det, err := c.Env.getPullOnly(ctx, c.P, r, a.Number)
			if err != nil {
				return nil, err
			}
			if a.ExpectedHeadSHA != "" && a.ExpectedHeadSHA != det.Pull.HeadSHA {
				return nil, &toolError{Rule: "pull.head_changed", Message: "the head branch changed; review the new commits and try again", Hint: hints["pull.head_changed"], Status: 409}
			}
			for i, cm := range a.Comments {
				body := cm.Body
				if cm.Suggestion != "" {
					body += "\n\n```suggestion\n" + cm.Suggestion + "\n```"
				}
				if _, err := c.Env.Reviews.AddComment(ctx, c.P.User, r, a.Number, review.CommentInput{Path: cm.Path, Side: cm.Side, Line: cm.Line, StartLine: cm.StartLine, Body: body}); err != nil {
					return nil, wrapAt(err, fmt.Sprintf("comments[%d]", i))
				}
			}
			v, err := c.Env.Reviews.Submit(ctx, c.P.User, r, a.Number, review.SubmitInput{State: state, Body: a.Body})
			if err != nil {
				return nil, err
			}
			return struct {
				ID       string    `json:"id"`
				State    string    `json:"state"`
				Comments int       `json:"comments"`
				Commit   string    `json:"commit"`
				At       time.Time `json:"submitted_at,omitempty"`
			}{v.ID, v.State, len(a.Comments), shortSHA(v.CommitSHA), derefTime(v.SubmittedAt)}, nil
		},
	}
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

// wrapAt prefixes a domain error's message with where it happened, keeping its rule.
func wrapAt(err error, where string) error {
	var de *domain.Error
	if errors.As(err, &de) {
		return domain.Err(de.Kind, de.Rule, where+": "+de.Msg)
	}
	return err
}

type prMergeArgs struct {
	prRefArgs
	Strategy        string `json:"strategy,omitempty" jsonschema:"merge, squash, rebase or ff; default the Repository's first enabled strategy"`
	Title           string `json:"title,omitempty"`
	Message         string `json:"message,omitempty"`
	DeleteBranch    *bool  `json:"delete_branch,omitempty"`
	ExpectedHeadSHA string `json:"expected_head_sha" jsonschema:"the head SHA you reviewed (from pr_get); required"`
	IdempotencyKey  string `json:"idempotency_key,omitempty"`
}

func prMerge() *Tool {
	return &Tool{
		Name: "pr_merge", Group: GroupPulls, Title: "Merge a Pull Request",
		Description: "Merge a Pull Request. Requires expected_head_sha (from pr_get). Protection, required checks, approvals and code owners are enforced; a refusal lists the blocking rows.",
		RESTOp:      "POST /repos/{owner}/{name}/pulls/{n}/merge", Scopes: writeScopes, Destructive: true,
		Args: prMergeArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a prMergeArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.ExpectedHeadSHA == "" {
				return nil, invalidArg("expected_head_sha is required: pass the head SHA from pr_get")
			}
			if a.Strategy != "" && !domain.ValidStrategy(a.Strategy) {
				return nil, invalidArg("strategy must be one of: " + strings.Join(domain.MergeStrategies, ", "))
			}
			r, err := c.Env.featureRepo(ctx, c.P, a.Owner, a.Repo, "pulls", writeScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			if _, err := c.Env.getPullOnly(ctx, c.P, r, a.Number); err != nil {
				return nil, err
			}
			_, err = c.Env.Pulls.Merge(ctx, c.P.User, r, a.Number, pull.MergeInput{Strategy: a.Strategy, Title: a.Title, Message: a.Message, DeleteBranch: a.DeleteBranch, ExpectedHead: a.ExpectedHeadSHA})
			if err != nil {
				return nil, c.Env.mergeRefusal(ctx, c.P, r, a.Number, err)
			}
			det, err := c.Env.getPullOnly(ctx, c.P, r, a.Number)
			if err != nil {
				return nil, err
			}
			out := toPRItem(det.Issue, r.ID)
			return struct {
				prItem
				MergeSHA string `json:"merge_sha,omitempty"`
			}{out, shortSHA(det.Pull.MergeSHA)}, nil
		},
	}
}

// mergeRefusal keeps REST's rule and message and lists the unmet merge-box rows in the hint.
func (e *Env) mergeRefusal(ctx context.Context, p Principal, r *domain.Repo, n int, err error) error {
	var de *domain.Error
	if !errors.As(err, &de) {
		return err
	}
	te := &toolError{Rule: de.Rule, Message: de.Msg, Status: statusOf(de), Hint: hints[de.Rule]}
	if st, serr := e.Pulls.Status(ctx, p.User, r, n); serr == nil {
		var rows []string
		for _, rq := range st.Requirements {
			if !rq.Met {
				rows = append(rows, rq.Code)
			}
		}
		if len(rows) > 0 {
			h := "blocking: " + strings.Join(rows, ", ")
			if len(h) > 160 {
				h = h[:157] + "..."
			}
			te.Hint = h
		}
	}
	if te.Hint == "" {
		te.Hint = genericHint
	}
	return te
}
