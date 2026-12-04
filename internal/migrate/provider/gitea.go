package provider

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// gitea serves both Gitea and Forgejo (same /api/v1); kind only changes labels.
type gitea struct {
	*core
	kind, api, owner, name string
}

func newGitea(cfg Config, u *url.URL) (Provider, error) {
	o, n, err := splitOwnerName(u)
	if err != nil {
		return nil, err
	}
	// a sub-path install (https://host/git/o/n) keeps its prefix
	prefix := strings.TrimSuffix(strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git"), "/"+o+"/"+n)
	if prefix == strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git") {
		prefix = ""
	}
	api := u.Scheme + "://" + u.Host
	if prefix != "" {
		api += "/" + prefix
	}
	return &gitea{core: newCore(cfg, "token"), kind: cfg.Kind, api: api + "/api/v1", owner: o, name: n}, nil
}

func (g *gitea) Kind() string { return g.kind }

func (g *gitea) repo(path string) string {
	return fmt.Sprintf("%s/repos/%s/%s%s", g.api, url.PathEscape(g.owner), url.PathEscape(g.name), path)
}

func (g *gitea) Info(ctx context.Context) (*Info, error) {
	var r wireRepo
	if _, err := g.getJSON(ctx, g.repo(""), &r); err != nil {
		return nil, err
	}
	return r.info(), nil
}

// total reads X-Total-Count of a list with limit=1.
func (g *gitea) total(ctx context.Context, path string) int {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	var page []struct{}
	h, err := g.getJSON(ctx, g.repo(path)+sep+"limit=1", &page)
	if err != nil {
		return -1
	}
	if n, err := strconv.Atoi(h.Get("X-Total-Count")); err == nil {
		return n
	}
	return -1
}

func (g *gitea) Preview(ctx context.Context) (*Preview, error) {
	info, err := g.Info(ctx)
	if err != nil {
		return nil, err
	}
	p := &Preview{Info: *info, RateRemaining: -1}
	if g.auth != "" {
		var u wireUser
		if _, err := g.getJSON(ctx, g.api+"/user", &u); err == nil {
			p.TokenLogin = u.Login
		}
	}
	p.Counts = Counts{
		Labels:       g.total(ctx, "/labels"),
		Milestones:   g.total(ctx, "/milestones?state=all"),
		Issues:       g.total(ctx, "/issues?type=issues&state=all"),
		PullRequests: g.total(ctx, "/pulls?state=all"),
		Releases:     g.total(ctx, "/releases"),
	}
	return p, nil
}

func (g *gitea) Labels(ctx context.Context, fn func([]Label) error) error {
	return numberedPages(ctx, g.core, g.repo("/labels"), g.cfg.PageSize, func(p []wireLabel) error {
		out := make([]Label, len(p))
		for i, l := range p {
			out[i] = Label{l.Name, strings.TrimPrefix(l.Color, "#"), l.Description}
		}
		return fn(out)
	})
}

func (g *gitea) Milestones(ctx context.Context, fn func([]Milestone) error) error {
	return numberedPages(ctx, g.core, g.repo("/milestones?state=all"), g.cfg.PageSize, func(p []wireMilestone) error {
		out := make([]Milestone, len(p))
		for i, m := range p {
			out[i] = Milestone{ID: m.ID, Number: int(m.ID), Title: m.Title, Description: m.Description, DueOn: m.DueOn, State: strings.ToLower(m.State)}
		}
		return fn(out)
	})
}

// Issues lists issues (type=issues) then pull requests (type=pulls), each ascending.
func (g *gitea) Issues(ctx context.Context, o ListOpts, fn func([]Issue) error) error {
	for _, kind := range []struct {
		typ  string
		want bool
	}{{"issues", o.Issues}, {"pulls", o.Pull}} {
		if !kind.want {
			continue
		}
		path := g.repo("/issues?type=" + kind.typ + "&state=all&sort=oldest")
		if !o.Since.IsZero() {
			path += "&since=" + url.QueryEscape(o.Since.UTC().Format(time.RFC3339))
		}
		err := numberedPages(ctx, g.core, path, g.cfg.PageSize, func(p []wireIssue) error {
			out := make([]Issue, 0, len(p))
			for i := range p {
				is := p[i].issue()
				if kind.typ == "pulls" {
					var wp wirePull
					if _, err := g.getJSON(ctx, g.repo(fmt.Sprintf("/pulls/%d", is.Number)), &wp); err != nil {
						return err
					}
					is.Pull = wp.pull()
				}
				out = append(out, is)
			}
			return fn(out)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *gitea) Comments(ctx context.Context, t time.Time, fn func([]Comment) error) error {
	path := g.repo("/issues/comments")
	if !t.IsZero() {
		path += "?since=" + url.QueryEscape(t.UTC().Format(time.RFC3339))
	}
	return numberedPages(ctx, g.core, path, g.cfg.PageSize, func(p []wireComment) error {
		out := make([]Comment, len(p))
		for i, c := range p {
			n := trailingInt(c.IssueURL)
			if n == 0 {
				n = trailingInt(c.PullURL)
			}
			out[i] = Comment{ID: c.ID, Number: n, Author: c.User.user(), Body: c.Body, Created: c.CreatedAt, Updated: c.UpdatedAt}
		}
		return fn(out)
	})
}

// ReviewComments is per review on Gitea (see Reviews); there is no repository-wide list.
func (g *gitea) ReviewComments(context.Context, time.Time, func([]ReviewComment) error) error {
	return ErrUnsupported
}

type gtReview struct {
	ID          int64     `json:"id"`
	User        *wireUser `json:"user"`
	Body        string    `json:"body"`
	State       string    `json:"state"`
	CommitID    string    `json:"commit_id"`
	SubmittedAt time.Time `json:"submitted_at"`
	Dismissed   bool      `json:"dismissed"`
}

type gtReviewComment struct {
	ID        int64     `json:"id"`
	ReviewID  int64     `json:"pull_request_review_id"`
	User      *wireUser `json:"user"`
	Path      string    `json:"path"`
	DiffHunk  string    `json:"diff_hunk"`
	Position  int       `json:"position"`
	OrigPos   int       `json:"original_position"`
	CommitID  string    `json:"commit_id"`
	OrigID    string    `json:"original_commit_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (g *gitea) Reviews(ctx context.Context, pr int) ([]Review, error) {
	var out []Review
	err := numberedPages(ctx, g.core, g.repo(fmt.Sprintf("/pulls/%d/reviews", pr)), g.cfg.PageSize, func(p []gtReview) error {
		for _, r := range p {
			st := ""
			switch strings.ToUpper(r.State) {
			case "APPROVED":
				st = "approved"
			case "REQUEST_CHANGES":
				st = "changes_requested"
			case "COMMENT":
				st = "commented"
			}
			if r.Dismissed {
				st = "dismissed"
			}
			if st == "" { // PENDING, REQUEST_REVIEW
				continue
			}
			rv := Review{ID: r.ID, Number: pr, Author: r.User.user(), State: st, Body: r.Body, CommitSHA: r.CommitID, SubmittedAt: r.SubmittedAt}
			if err := numberedPages(ctx, g.core, g.repo(fmt.Sprintf("/pulls/%d/reviews/%d/comments", pr, r.ID)), g.cfg.PageSize, func(cs []gtReviewComment) error {
				for _, c := range cs {
					rc := ReviewComment{ID: c.ID, ReviewID: r.ID, Number: pr, Author: c.User.user(), Path: c.Path, DiffHunk: c.DiffHunk, Body: c.Body,
						CommitSHA: c.CommitID, Created: c.CreatedAt, Updated: c.UpdatedAt, Side: "RIGHT", Line: c.Position}
					if c.Position == 0 && c.OrigPos > 0 {
						rc.Side, rc.Line = "LEFT", c.OrigPos
					}
					if rc.CommitSHA == "" {
						rc.CommitSHA = c.OrigID
					}
					rv.Comments = append(rv.Comments, rc)
				}
				return nil
			}); err != nil {
				return err
			}
			out = append(out, rv)
		}
		return nil
	})
	return out, err
}

func (g *gitea) Releases(ctx context.Context, fn func([]Release) error) error {
	return numberedPages(ctx, g.core, g.repo("/releases"), g.cfg.PageSize, func(p []wireRelease) error {
		out := make([]Release, len(p))
		for i := range p {
			out[i] = p[i].release(false)
		}
		return fn(out)
	})
}

func (g *gitea) Download(ctx context.Context, a Asset) (io.ReadCloser, error) {
	resp, err := g.get(ctx, a.URL, "")
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}
