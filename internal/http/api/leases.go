package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
)

// leaseGate answers 404 `feature.disabled` for the Lease routes while agents.enabled is off.
func (d *Deps) leaseGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if d.Leases == nil {
			Problem(c, http.StatusNotFound, "feature.disabled", "Not found", "Agent features are disabled on this server")
			c.Abort()
		}
	}
}

func (d *Deps) mountLeases(a *gin.RouterGroup) {
	g := a.Group("", d.leaseGate())
	g.GET("/repos/:owner/:name/leases", d.listLeases)
	g.POST("/repos/:owner/:name/leases", d.claimLease)
	g.POST("/repos/:owner/:name/leases/:id/renew", d.renewLease)
	g.POST("/repos/:owner/:name/leases/:id/break", d.breakLease)
	g.DELETE("/repos/:owner/:name/leases/:id", d.releaseLease)
}

type leaseReq struct {
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Purpose string `json:"purpose"`
	TTL     string `json:"ttl"` // a Go duration such as "30m"; empty = agents.default_lease_ttl
}

func parseTTL(c *gin.Context, s string) (time.Duration, bool) {
	if s == "" {
		return 0, true
	}
	t, err := time.ParseDuration(s)
	if err != nil || t <= 0 {
		Problem(c, http.StatusUnprocessableEntity, lease.RuleTTL, "Unprocessable Entity", "ttl must be a duration such as 30m or 2h")
		return 0, false
	}
	return t, true
}

func (d *Deps) listLeases(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	if !ok {
		return
	}
	ls, err := d.Leases.List(c.Request.Context(), r, c.Query("all") == "true")
	if err != nil {
		d.fail(c, err)
		return
	}
	if ls == nil {
		ls = []*domain.Lease{}
	}
	c.JSON(http.StatusOK, ls)
}

func (d *Deps) claimLease(c *gin.Context) {
	var req leaseReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return
	}
	ttl, ok := parseTTL(c, req.TTL)
	if !ok {
		return
	}
	l, err := d.Leases.Claim(c.Request.Context(), actor(c), r, lease.ClaimInput{Kind: req.Kind, Target: req.Target, Purpose: req.Purpose, TTL: ttl})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, l)
}

func (d *Deps) renewLease(c *gin.Context) {
	var req leaseReq
	_ = c.ShouldBindJSON(&req) // an empty body renews for the default TTL
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return
	}
	ttl, ok := parseTTL(c, req.TTL)
	if !ok {
		return
	}
	l, err := d.Leases.Renew(c.Request.Context(), actor(c), r, c.Param("id"), ttl)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, l)
}

func (d *Deps) releaseLease(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return
	}
	l, err := d.Leases.Release(c.Request.Context(), actor(c), r, c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, l)
}

func (d *Deps) breakLease(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return
	}
	l, err := d.Leases.Break(c.Request.Context(), actor(c), r, c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, l)
}
