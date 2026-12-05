package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/service/pull"
)

func pullNumber(c *gin.Context) (int, bool) {
	n, err := strconv.Atoi(c.Param("n"))
	if err != nil || n < 1 {
		Problem(c, http.StatusNotFound, "pull.not_found", "Not found", "pull request not found")
		return 0, false
	}
	return n, true
}

// pullsWrite lets a PAT with repo:write (or issues:write) change Pull Requests of repoID.
func pullsWrite(c *gin.Context, repoID string) bool { return issuesWrite(c, repoID) }

func (d *Deps) listPulls(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Pulls.List(c.Request.Context(), actor(c), r, c.Query("q"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

type createPullReq struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Head  string `json:"head"`
	Base  string `json:"base"`
	Draft bool   `json:"draft"`
	// HeadRepo is the fork (owner/name) holding the head branch; empty for same-repository Pull Requests.
	HeadRepo string `json:"head_repo"`
	// Optional pickers applied right after creation (the Compare / New Pull Request page).
	Labels    []string `json:"labels"`
	Assignees []string `json:"assignees"`
	Reviewers []string `json:"reviewers"`
	Milestone string   `json:"milestone"`
}

func (d *Deps) createPull(c *gin.Context) {
	var req createPullReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !pullsWrite(c, r.ID) {
		return
	}
	i, err := d.Pulls.Create(c.Request.Context(), actor(c), r, pull.CreateInput{Title: req.Title, Body: req.Body, Head: req.Head, HeadRepo: req.HeadRepo, Base: req.Base, Draft: req.Draft})
	if err != nil {
		d.fail(c, err)
		return
	}
	// Apply the creation-time pickers. The Pull Request exists either way, so a failure is
	// reported as a warning instead of failing the request.
	var warnings []string
	ctx := c.Request.Context()
	if len(req.Labels) > 0 || len(req.Assignees) > 0 || req.Milestone != "" {
		p := issue.Patch{}
		if len(req.Labels) > 0 {
			p.Labels = &req.Labels
		}
		if len(req.Assignees) > 0 {
			p.Assignees = &req.Assignees
		}
		if req.Milestone != "" {
			p.Milestone = &req.Milestone
		}
		if upd, err := d.Issues.Update(ctx, actor(c), r, i.Number, p); err != nil {
			warnings = append(warnings, err.Error())
		} else {
			i = upd
		}
	}
	if len(req.Reviewers) > 0 && d.Reviews != nil {
		if _, err := d.Reviews.RequestReviewers(ctx, actor(c), r, i.Number, req.Reviewers); err != nil {
			warnings = append(warnings, err.Error())
		}
	}
	c.JSON(http.StatusCreated, struct {
		*domain.Issue
		Warnings []string `json:"warnings,omitempty"`
	}{i, warnings})
}

func (d *Deps) pullTemplate(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	t, err := d.Pulls.Template(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"body": t})
}

func (d *Deps) getPull(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 {
		return
	}
	det, err := d.Pulls.Get(c.Request.Context(), actor(c), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	tag := etag(det.UpdatedAt)
	c.Header("ETag", tag)
	if c.GetHeader("If-None-Match") == tag {
		c.Status(http.StatusNotModified)
		return
	}
	c.JSON(http.StatusOK, det)
}

type updatePullReq struct {
	Title *string `json:"title"`
	Body  *string `json:"body"`
	Base  *string `json:"base"`
	State *string `json:"state"`
	Draft *bool   `json:"draft"`
}

func (d *Deps) updatePull(c *gin.Context) {
	var req updatePullReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	ctx, a := c.Request.Context(), actor(c)
	var err error
	if m := c.GetHeader("If-Match"); m != "" {
		cur, gerr := d.Pulls.Get(ctx, a, r, n)
		if gerr != nil {
			d.fail(c, gerr)
			return
		}
		if m != etag(cur.UpdatedAt) {
			Problem(c, http.StatusPreconditionFailed, "pull.stale", "Precondition failed", "the Pull Request changed since you loaded it")
			return
		}
	}
	if req.Title != nil || req.Body != nil || req.Base != nil {
		_, err = d.Pulls.Update(ctx, a, r, n, pull.Patch{Title: req.Title, Body: req.Body, Base: req.Base})
	}
	if err == nil && req.Draft != nil {
		_, err = d.Pulls.SetDraft(ctx, a, r, n, *req.Draft)
	}
	if err == nil && req.State != nil {
		switch *req.State {
		case domain.IssueClosed:
			_, err = d.Pulls.Close(ctx, a, r, n)
		case domain.IssueOpen:
			_, err = d.Pulls.Reopen(ctx, a, r, n)
		default:
			bad(c)
			return
		}
	}
	if err != nil {
		d.fail(c, err)
		return
	}
	det, err := d.Pulls.Get(ctx, a, r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", etag(det.UpdatedAt))
	c.JSON(http.StatusOK, det)
}

type mergePullReq struct {
	Strategy     string `json:"strategy"`
	Title        string `json:"title"`
	Message      string `json:"message"`
	DeleteBranch *bool  `json:"delete_branch"`
	ExpectedHead string `json:"expected_head"`
}

func (d *Deps) mergePull(c *gin.Context) {
	var req mergePullReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	if _, err := d.Pulls.Merge(c.Request.Context(), actor(c), r, n, pull.MergeInput{Strategy: req.Strategy, Title: req.Title,
		Message: req.Message, DeleteBranch: req.DeleteBranch, ExpectedHead: req.ExpectedHead}); err != nil {
		d.fail(c, err)
		return
	}
	det, err := d.Pulls.Get(c.Request.Context(), actor(c), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, det)
}

func (d *Deps) pullStatus(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 {
		return
	}
	st, err := d.Pulls.Status(c.Request.Context(), actor(c), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}

func (d *Deps) pullCompare(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 {
		return
	}
	doc, err := d.Pulls.Compare(c.Request.Context(), actor(c), r, n, browse.DiffOptions{IgnoreWhitespace: c.Query("ignore_ws") == "1", Path: c.Query("path")})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, doc)
}

func (d *Deps) pullSettings(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	s, err := d.Pulls.Settings(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (d *Deps) setPullSettings(c *gin.Context) {
	var req domain.PullSettings
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	s, err := d.Pulls.SetSettings(c.Request.Context(), actor(c), r, req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

type autoMergeReq struct {
	Strategy string `json:"strategy"`
}

func (d *Deps) pullAutoMerge(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req autoMergeReq
		if on && c.ShouldBindJSON(&req) != nil {
			bad(c)
			return
		}
		r, ok := d.issueRepo(c)
		n, ok2 := pullNumber(c)
		if !ok || !ok2 || !issuesWrite(c, r.ID) {
			return
		}
		i, err := d.Pulls.SetAutoMerge(c.Request.Context(), actor(c), r, n, on, req.Strategy)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, i)
	}
}

type viewedReq struct {
	Path string `json:"path"`
}

func (d *Deps) getPullViewed(c *gin.Context) {
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 {
		return
	}
	v, err := d.Pulls.Viewed(c.Request.Context(), actor(c), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"viewed": v})
}

func (d *Deps) setPullViewed(viewed bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req viewedReq
		if c.ShouldBindJSON(&req) != nil {
			bad(c)
			return
		}
		r, ok := d.issueRepo(c)
		n, ok2 := pullNumber(c)
		if !ok || !ok2 {
			return
		}
		v, err := d.Pulls.SetViewed(c.Request.Context(), actor(c), r, n, req.Path, viewed)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"viewed": v})
	}
}
