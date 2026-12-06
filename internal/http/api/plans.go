package api

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/trajectory"
)

// planGate answers 404 `feature.disabled` for the Plan and Trajectory routes while agents.enabled is off.
func (d *Deps) planGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if d.Plans == nil {
			Problem(c, http.StatusNotFound, "feature.disabled", "Not found", "Agent features are disabled on this server")
			c.Abort()
		}
	}
}

func (d *Deps) mountPlans(a *gin.RouterGroup) {
	g := a.Group("", d.planGate())
	g.GET("/plans/awaiting", d.plansAwaiting)
	g.GET("/repos/:owner/:name/issues/:n/plans", d.listPlans)
	g.POST("/repos/:owner/:name/issues/:n/plans", d.proposePlan)
	g.POST("/repos/:owner/:name/issues/:n/plans/decision", d.decidePlan)
	g.GET("/repos/:owner/:name/pulls/:n/trajectory", d.getPullTrajectory)
	g.PUT("/repos/:owner/:name/pulls/:n/trajectory", d.uploadPullTrajectory)
	g.GET("/repos/:owner/:name/runs/:n/trajectory", d.getRunTrajectory)
	g.PUT("/repos/:owner/:name/runs/:n/trajectory", d.uploadRunTrajectory)
}

type decisionReq struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
	Revision int    `json:"revision"`
}

func (d *Deps) listPlans(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := issueNumber(c)
	if !ok || !ok2 {
		return
	}
	ps, err := d.Plans.Revisions(c.Request.Context(), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	if ps == nil {
		ps = []*domain.Plan{}
	}
	c.JSON(http.StatusOK, ps)
}

func (d *Deps) proposePlan(c *gin.Context) {
	var doc domain.PlanDoc
	if c.ShouldBindJSON(&doc) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return
	}
	n, ok := issueNumber(c)
	if !ok {
		return
	}
	pl, err := d.Plans.Propose(c.Request.Context(), actor(c), r, n, doc)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, pl)
}

func (d *Deps) decidePlan(c *gin.Context) {
	var req decisionReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return
	}
	n, ok := issueNumber(c)
	if !ok {
		return
	}
	pl, err := d.Plans.Decide(c.Request.Context(), actor(c), r, n, req.Revision, req.Decision, req.Note)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pl)
}

// awaitingItem is one row of the Home "Plans awaiting your decision" card.
type awaitingItem struct {
	Plan  *domain.Plan `json:"plan"`
	Owner string       `json:"owner"`
	Repo  string       `json:"repo"`
	Title string       `json:"title"`
}

func (d *Deps) plansAwaiting(c *gin.Context) {
	ctx := c.Request.Context()
	a := actor(c)
	if a == nil {
		Problem(c, http.StatusUnauthorized, "auth.required", "Sign in required", "sign in to see Plans awaiting your decision")
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, "") {
		return
	}
	owners := []string{a.Username}
	if orgs, err := d.Orgs.ListForUser(ctx, a); err == nil {
		for _, o := range orgs {
			owners = append(owners, o.Slug)
		}
	}
	var repos []*domain.Repo
	for _, o := range owners {
		rs, err := d.Repos.ListByOwner(ctx, a, o)
		if err != nil {
			continue
		}
		for _, r := range rs {
			if d.Repos.Access.Can(ctx, a, r, access.Write) {
				repos = append(repos, r)
			}
		}
	}
	ps, err := d.Plans.Awaiting(ctx, repos)
	if err != nil {
		d.fail(c, err)
		return
	}
	byID := map[string]*domain.Repo{}
	for _, r := range repos {
		byID[r.ID] = r
	}
	out := []awaitingItem{}
	for _, p := range ps {
		r := byID[p.RepoID]
		it := awaitingItem{Plan: p, Owner: r.Owner, Repo: r.Name}
		if i, err := d.Plans.Store.Q().IssueByNumber(ctx, r.ID, p.Number); err == nil && i != nil {
			it.Title = i.Title
		}
		out = append(out, it)
	}
	c.JSON(http.StatusOK, out)
}

func (d *Deps) trajTarget(c *gin.Context, kind string) (*domain.Repo, trajectory.Target, bool) {
	n, err := strconv.Atoi(c.Param("n"))
	if err != nil || n < 1 {
		Problem(c, http.StatusNotFound, "trajectory.not_found", "Not found", kind+" not found")
		return nil, trajectory.Target{}, false
	}
	r, ok := d.issueRepo(c)
	if !ok {
		return nil, trajectory.Target{}, false
	}
	if kind == "run" {
		return r, trajectory.Target{Run: n}, true
	}
	return r, trajectory.Target{PR: n}, true
}

func (d *Deps) getTrajectory(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, t, ok := d.trajTarget(c, kind)
		if !ok || !scopeOK(c, domain.ScopeRepoRead, r.ID) {
			return
		}
		tr, err := d.Trajectories.Get(c.Request.Context(), r, t)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, tr)
	}
}

func (d *Deps) uploadTrajectory(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, t, ok := d.trajTarget(c, kind)
		if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
			return
		}
		limit := d.Trajectories.MaxBytes
		if limit <= 0 {
			limit = 8 << 20
		}
		raw, err := io.ReadAll(io.LimitReader(c.Request.Body, limit+1))
		if err != nil {
			bad(c)
			return
		}
		tr, err := d.Trajectories.Upload(c.Request.Context(), actor(c), r, t, raw)
		if err != nil {
			d.fail(c, err)
			return
		}
		tr.Steps = nil
		c.JSON(http.StatusCreated, tr)
	}
}

func (d *Deps) getPullTrajectory(c *gin.Context)    { d.getTrajectory("pull")(c) }
func (d *Deps) getRunTrajectory(c *gin.Context)     { d.getTrajectory("run")(c) }
func (d *Deps) uploadPullTrajectory(c *gin.Context) { d.uploadTrajectory("pull")(c) }
func (d *Deps) uploadRunTrajectory(c *gin.Context)  { d.uploadTrajectory("run")(c) }
