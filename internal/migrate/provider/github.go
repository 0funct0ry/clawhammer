package provider

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

type github struct {
	*core
	api, owner, name string
}

func newGitHub(cfg Config, u *url.URL) (Provider, error) {
	o, n, err := splitOwnerName(u)
	if err != nil {
		return nil, err
	}
	api := "https://api.github.com"
	if !strings.EqualFold(u.Hostname(), "github.com") {
		api = u.Scheme + "://" + u.Host + "/api/v3" // GitHub Enterprise Server
	}
	return &github{core: newCore(cfg, "Bearer"), api: api, owner: o, name: n}, nil
}

func (g *github) Kind() string { return GitHub }

func (g *github) repo(path string) string {
	return fmt.Sprintf("%s/repos/%s/%s%s", g.api, url.PathEscape(g.owner), url.PathEscape(g.name), path)
}

func since(q string, t time.Time) string {
	if t.IsZero() {
		return q
	}
	return q + "&since=" + url.QueryEscape(t.UTC().Format(time.RFC3339))
}

func (g *github) Info(ctx context.Context) (*Info, error) {
	var r wireRepo
	if _, err := g.getJSON(ctx, g.repo(""), &r); err != nil {
		return nil, err
	}
	return r.info(), nil
}

func (g *github) Preview(ctx context.Context) (*Preview, error) {
	info, err := g.Info(ctx)
	if err != nil {
		return nil, err
	}
	p := &Preview{Info: *info, RateRemaining: g.remain, Counts: Counts{-1, -1, -1, -1, -1}}
	if g.auth == "" {
		p.Warnings = append(p.Warnings, "unauthenticated: GitHub allows only 60 requests per hour; add a token for larger Repositories")
	} else {
		var u wireUser
		if _, err := g.getJSON(ctx, g.api+"/user", &u); err == nil {
			p.TokenLogin = u.Login
		}
	}
	c := &p.Counts
	c.Labels, _ = g.lastPageCount(ctx, g.repo("/labels"))
	c.Milestones, _ = g.lastPageCount(ctx, g.repo("/milestones?state=all"))
	c.Releases, _ = g.lastPageCount(ctx, g.repo("/releases"))
	if prs, err := g.lastPageCount(ctx, g.repo("/pulls?state=all")); err == nil {
		c.PullRequests = prs
		if all, err := g.lastPageCount(ctx, g.repo("/issues?state=all")); err == nil {
			c.Issues = all - prs // /issues lists PRs too
			if c.Issues < 0 {
				c.Issues = 0
			}
		}
	}
	p.RateRemaining = g.remain
	return p, nil
}

func (g *github) Labels(ctx context.Context, fn func([]Label) error) error {
	return linkPages(ctx, g.core, g.repo("/labels?per_page=100"), func(p []wireLabel) error {
		out := make([]Label, len(p))
		for i, l := range p {
			out[i] = Label{l.Name, l.Color, l.Description}
		}
		return fn(out)
	})
}

func (g *github) Milestones(ctx context.Context, fn func([]Milestone) error) error {
	return linkPages(ctx, g.core, g.repo("/milestones?state=all&sort=due_on&direction=asc&per_page=100"), func(p []wireMilestone) error {
		out := make([]Milestone, len(p))
		for i, m := range p {
			out[i] = Milestone{ID: m.ID, Number: m.Number, Title: m.Title, Description: m.Description, DueOn: m.DueOn, State: strings.ToLower(m.State)}
		}
		return fn(out)
	})
}

// Issues lists issues and/or PRs in ascending creation order; /issues returns PRs too and they
// are recognised by pull_request. PR head/base/merge data comes from /pulls/{n}.
func (g *github) Issues(ctx context.Context, o ListOpts, fn func([]Issue) error) error {
	first := since(g.repo("/issues?state=all&sort=created&direction=asc&per_page=100"), o.Since)
	return linkPages(ctx, g.core, first, func(p []wireIssue) error {
		var out []Issue
		for i := range p {
			isPR := p[i].PullRequest != nil
			if (isPR && !o.Pull) || (!isPR && !o.Issues) {
				continue
			}
			is := p[i].issue()
			if isPR {
				var wp wirePull
				if _, err := g.getJSON(ctx, g.repo(fmt.Sprintf("/pulls/%d", is.Number)), &wp); err != nil {
					return err
				}
				is.Pull = wp.pull()
			}
			out = append(out, is)
		}
		if len(out) == 0 {
			return nil
		}
		return fn(out)
	})
}

func (g *github) Comments(ctx context.Context, t time.Time, fn func([]Comment) error) error {
	return linkPages(ctx, g.core, since(g.repo("/issues/comments?sort=created&direction=asc&per_page=100"), t), func(p []wireComment) error {
		out := make([]Comment, len(p))
		for i, c := range p {
			out[i] = Comment{ID: c.ID, Number: trailingInt(c.IssueURL), Author: c.User.user(), Body: c.Body, Created: c.CreatedAt, Updated: c.UpdatedAt}
		}
		return fn(out)
	})
}

type ghReviewComment struct {
	ID        int64     `json:"id"`
	ReviewID  int64     `json:"pull_request_review_id"`
	ReplyTo   int64     `json:"in_reply_to_id"`
	PullURL   string    `json:"pull_request_url"`
	User      *wireUser `json:"user"`
	Path      string    `json:"path"`
	Side      string    `json:"side"`
	Line      int       `json:"line"`
	StartLine int       `json:"start_line"`
	CommitID  string    `json:"commit_id"`
	OrigID    string    `json:"original_commit_id"`
	DiffHunk  string    `json:"diff_hunk"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (g *github) ReviewComments(ctx context.Context, t time.Time, fn func([]ReviewComment) error) error {
	return linkPages(ctx, g.core, since(g.repo("/pulls/comments?sort=created&direction=asc&per_page=100"), t), func(p []ghReviewComment) error {
		out := make([]ReviewComment, len(p))
		for i, c := range p {
			sha := c.CommitID
			if sha == "" {
				sha = c.OrigID
			}
			out[i] = ReviewComment{ID: c.ID, ReviewID: c.ReviewID, InReplyTo: c.ReplyTo, Number: trailingInt(c.PullURL), Author: c.User.user(),
				Path: c.Path, Side: strings.ToUpper(c.Side), Line: c.Line, StartLine: c.StartLine, CommitSHA: sha, DiffHunk: c.DiffHunk, Body: c.Body, Created: c.CreatedAt, Updated: c.UpdatedAt}
		}
		return fn(out)
	})
}

type ghReview struct {
	ID          int64     `json:"id"`
	User        *wireUser `json:"user"`
	Body        string    `json:"body"`
	State       string    `json:"state"`
	CommitID    string    `json:"commit_id"`
	SubmittedAt time.Time `json:"submitted_at"`
}

func (g *github) Reviews(ctx context.Context, pr int) ([]Review, error) {
	var out []Review
	err := linkPages(ctx, g.core, g.repo(fmt.Sprintf("/pulls/%d/reviews?per_page=100", pr)), func(p []ghReview) error {
		for _, r := range p {
			st := strings.ToLower(r.State)
			if st == "pending" {
				continue
			}
			out = append(out, Review{ID: r.ID, Number: pr, Author: r.User.user(), State: st, Body: r.Body, CommitSHA: r.CommitID, SubmittedAt: r.SubmittedAt})
		}
		return nil
	})
	return out, err
}

func (g *github) Releases(ctx context.Context, fn func([]Release) error) error {
	return linkPages(ctx, g.core, g.repo("/releases?per_page=100"), func(p []wireRelease) error {
		out := make([]Release, len(p))
		for i := range p {
			out[i] = p[i].release(true)
		}
		return fn(out)
	})
}

func (g *github) Download(ctx context.Context, a Asset) (io.ReadCloser, error) {
	accept := ""
	if a.API {
		accept = "application/octet-stream"
	}
	resp, err := g.get(ctx, a.URL, accept)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}
