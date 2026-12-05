package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/render"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
)

func (d *Deps) issueRepo(c *gin.Context) (*domain.Repo, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	return r, true
}

// issueRepoRead is issueRepo plus the repo:read scope and allow-list check a token needs
// to read Issues and Pull Requests (M19: MCP tools mirror this exactly).
func (d *Deps) issueRepoRead(c *gin.Context) (*domain.Repo, bool) {
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return nil, false
	}
	return r, true
}

// issuesWrite lets a PAT with issues:write (or repo:write) change Issues of repoID.
func issuesWrite(c *gin.Context, repoID string) bool {
	t := viaToken(c)
	if t == nil || ((t.HasScope(domain.ScopeIssuesWrite) || t.HasScope(domain.ScopeRepoWrite)) && t.AllowsRepo(repoID)) {
		return true
	}
	Problem(c, http.StatusForbidden, "auth.scope", "Insufficient scope", "this token needs the issues:write scope for this Repository")
	return false
}

func issueNumber(c *gin.Context) (int, bool) {
	n, err := strconv.Atoi(c.Param("n"))
	if err != nil || n < 1 {
		Problem(c, http.StatusNotFound, "issue.not_found", "Not found", "issue not found")
		return 0, false
	}
	return n, true
}

func etag(t time.Time) string { return `"` + strconv.FormatInt(t.UnixNano(), 36) + `"` }

func (d *Deps) listIssues(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Issues.List(c.Request.Context(), actor(c), r, c.Query("q"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) searchIssues(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Issues.Search(c.Request.Context(), actor(c), c.Query("q"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) searchPulls(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Pulls.Search(c.Request.Context(), actor(c), c.Query("q"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

type createIssueReq struct {
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Labels    []string `json:"labels"`
	Assignees []string `json:"assignees"`
	Milestone string   `json:"milestone"`
}

func (d *Deps) createIssue(c *gin.Context) {
	var req createIssueReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	i, err := d.Issues.Create(c.Request.Context(), actor(c), r, issue.CreateInput{Title: req.Title, Body: req.Body,
		Labels: req.Labels, Assignees: req.Assignees, Milestone: req.Milestone})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, i)
}

func (d *Deps) getIssue(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 {
		return
	}
	det, err := d.Issues.Get(c.Request.Context(), actor(c), r, n)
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

type updateIssueReq struct {
	Title       *string   `json:"title"`
	Body        *string   `json:"body"`
	State       *string   `json:"state"`
	StateReason *string   `json:"state_reason"`
	Milestone   *string   `json:"milestone"`
	Labels      *[]string `json:"labels"`
	Assignees   *[]string `json:"assignees"`
	Locked      *bool     `json:"locked"`
}

func (d *Deps) updateIssue(c *gin.Context) {
	var req updateIssueReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	ctx := c.Request.Context()
	if m := c.GetHeader("If-Match"); m != "" {
		cur, err := d.Issues.Get(ctx, actor(c), r, n)
		if err != nil {
			d.fail(c, err)
			return
		}
		if m != etag(cur.UpdatedAt) {
			Problem(c, http.StatusPreconditionFailed, "issue.stale", "Precondition failed", "the Issue changed since you loaded it")
			return
		}
	}
	i, err := d.Issues.Update(ctx, actor(c), r, n, issue.Patch{Title: req.Title, Body: req.Body, State: req.State,
		StateReason: req.StateReason, Milestone: req.Milestone, Labels: req.Labels, Assignees: req.Assignees, Locked: req.Locked})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", etag(i.UpdatedAt))
	c.JSON(http.StatusOK, i)
}

type bodyReq struct {
	Body string `json:"body"`
}

func (d *Deps) addIssueComment(c *gin.Context) {
	var req bodyReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	cm, err := d.Issues.AddComment(c.Request.Context(), actor(c), r, n, req.Body)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, cm)
}

func (d *Deps) editIssueComment(c *gin.Context) {
	var req bodyReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	cm, err := d.Issues.EditComment(c.Request.Context(), actor(c), r, n, c.Param("id"), req.Body)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cm)
}

func (d *Deps) deleteIssueComment(c *gin.Context) {
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	if err := d.Issues.DeleteComment(c.Request.Context(), actor(c), r, n, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type reactReq struct {
	Emoji     string `json:"emoji"`
	CommentID string `json:"comment_id"`
}

func (d *Deps) reactIssue(c *gin.Context) {
	var req reactReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	rx, err := d.Issues.React(c.Request.Context(), actor(c), r, n, req.CommentID, req.Emoji)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"reactions": rx})
}

func (d *Deps) listLabels(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	ls, err := d.Issues.Labels(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"labels": ls})
}

func (d *Deps) createLabel(c *gin.Context) {
	var req domain.Label
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	l, err := d.Issues.CreateLabel(c.Request.Context(), actor(c), r, req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, l)
}

func (d *Deps) updateLabel(c *gin.Context) {
	var req domain.Label
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	l, err := d.Issues.UpdateLabel(c.Request.Context(), actor(c), r, c.Param("label"), req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, l)
}

func (d *Deps) deleteLabel(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	if err := d.Issues.DeleteLabel(c.Request.Context(), actor(c), r, c.Param("label")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listMilestones(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	ms, err := d.Issues.Milestones(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"milestones": ms})
}

func (d *Deps) createMilestone(c *gin.Context) {
	var req domain.Milestone
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	m, err := d.Issues.CreateMilestone(c.Request.Context(), actor(c), r, req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, m)
}

func (d *Deps) updateMilestone(c *gin.Context) {
	var req domain.Milestone
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	m, err := d.Issues.UpdateMilestone(c.Request.Context(), actor(c), r, c.Param("title"), req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, m)
}

func (d *Deps) deleteMilestone(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	if err := d.Issues.DeleteMilestone(c.Request.Context(), actor(c), r, c.Param("title")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) issueTemplates(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	ts, err := d.Issues.Templates(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"templates": ts})
}

func (d *Deps) mentionables(c *gin.Context) {
	ps, err := d.Issues.Mentionable(c.Request.Context(), c.Query("prefix"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"principals": ps})
}

type markdownReq struct {
	Text  string `json:"text"`
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// renderMarkdown previews Markdown for the editor, resolving #N and @slug autolinks against a Repository.
func (d *Deps) renderMarkdown(c *gin.Context) {
	var req markdownReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	ctx := render.MarkdownContext{}
	if req.Owner != "" && req.Repo != "" {
		if r, err := d.Repos.Get(c.Request.Context(), actor(c), req.Owner, req.Repo); err == nil {
			ctx = render.MarkdownContext{Owner: r.Owner, Repo: r.Name, Ref: r.DefaultBranch}
		}
	}
	html, err := render.Markdown([]byte(req.Text), ctx)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"html": html})
}

// ---- M10.5: bulk, lock, pin, transfer, delete, subscriptions ----

type bulkReq struct {
	Numbers      []int    `json:"numbers"`
	State        *string  `json:"state"`
	StateReason  *string  `json:"state_reason"`
	AddLabels    []string `json:"add_labels"`
	RemoveLabels []string `json:"remove_labels"`
	Assignees    []string `json:"assignees"`
	Milestone    *string  `json:"milestone"`
}

func (d *Deps) bulkIssues(c *gin.Context) {
	var req bulkReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !issuesWrite(c, r.ID) {
		return
	}
	res, err := d.Issues.Bulk(c.Request.Context(), actor(c), r, req.Numbers, issue.BulkPatch{State: req.State, StateReason: req.StateReason,
		AddLabels: req.AddLabels, RemoveLabels: req.RemoveLabels, Assignees: req.Assignees, Milestone: req.Milestone})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": res})
}

type lockReq struct {
	Reason string `json:"reason"`
}

func (d *Deps) lockIssue(locked bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req lockReq
		if locked && c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
			bad(c)
			return
		}
		r, ok := d.issueRepo(c)
		n, ok2 := issueNumber(c)
		if !ok || !ok2 || !issuesWrite(c, r.ID) {
			return
		}
		i, err := d.Issues.SetLocked(c.Request.Context(), actor(c), r, n, locked, req.Reason)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, i)
	}
}

func (d *Deps) pinIssue(pinned bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, ok := d.issueRepo(c)
		n, ok2 := issueNumber(c)
		if !ok || !ok2 || !issuesWrite(c, r.ID) {
			return
		}
		i, err := d.Issues.SetPinned(c.Request.Context(), actor(c), r, n, pinned)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, i)
	}
}

type transferReq struct {
	To string `json:"to"` // owner/name
}

func (d *Deps) transferIssue(c *gin.Context) {
	var req transferReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	owner, name, found := strings.Cut(strings.Trim(req.To, "/"), "/")
	if !found || owner == "" || name == "" {
		bad(c)
		return
	}
	to, err := d.Repos.Get(c.Request.Context(), actor(c), owner, name)
	if err != nil {
		d.fail(c, err)
		return
	}
	if !issuesWrite(c, to.ID) {
		return
	}
	i, err := d.Issues.Transfer(c.Request.Context(), actor(c), r, to, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, i)
}

func (d *Deps) deleteIssue(c *gin.Context) {
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 || !issuesWrite(c, r.ID) {
		return
	}
	if err := d.Issues.Delete(c.Request.Context(), actor(c), r, n); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) getIssueSubscription(c *gin.Context) {
	r, ok := d.issueRepo(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 {
		return
	}
	s, err := d.Issues.Subscription(c.Request.Context(), actor(c), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (d *Deps) subscribeIssue(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, ok := d.issueRepo(c)
		n, ok2 := issueNumber(c)
		if !ok || !ok2 || !issuesWrite(c, r.ID) {
			return
		}
		s, err := d.Issues.Subscribe(c.Request.Context(), actor(c), r, n, on)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, s)
	}
}
