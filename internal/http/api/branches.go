package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func (d *Deps) branchTarget(c *gin.Context, scope string) (*domain.Repo, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	if !scopeOK(c, scope, r.ID) {
		return nil, false
	}
	return r, true
}

func branchParam(c *gin.Context) string { return strings.Trim(c.Param("branch"), "/") }

func (d *Deps) createBranch(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
		From string `json:"from"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.branchTarget(c, domain.ScopeRepoWrite)
	if !ok {
		return
	}
	sha, err := d.Branches.Create(c.Request.Context(), actor(c), r, req.Name, req.From)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"name": req.Name, "sha": sha})
}

func (d *Deps) renameBranch(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.branchTarget(c, domain.ScopeRepoWrite)
	if !ok {
		return
	}
	if err := d.Branches.Rename(c.Request.Context(), actor(c), r, branchParam(c), req.Name); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": req.Name})
}

func (d *Deps) deleteBranch(c *gin.Context) {
	r, ok := d.branchTarget(c, domain.ScopeRepoWrite)
	if !ok {
		return
	}
	if err := d.Branches.Delete(c.Request.Context(), actor(c), r, branchParam(c)); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) restoreBranch(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.branchTarget(c, domain.ScopeRepoWrite)
	if !ok {
		return
	}
	if err := d.Branches.Restore(c.Request.Context(), actor(c), r, req.Name); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": req.Name})
}

func (d *Deps) trashedBranches(c *gin.Context) {
	r, ok := d.branchTarget(c, domain.ScopeRepoRead)
	if !ok {
		return
	}
	list, err := d.Branches.Trashed(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"branches": list})
}
