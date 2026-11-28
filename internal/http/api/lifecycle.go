package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
)

type flagReq struct {
	Archived *bool `json:"archived"`
	Template *bool `json:"template"`
}

// putArchived archives or unarchives a Repository: PUT /repos/{o}/{r}/archived {archived: bool}.
func (d *Deps) putArchived(c *gin.Context) {
	var req flagReq
	if c.ShouldBindJSON(&req) != nil || req.Archived == nil {
		bad(c)
		return
	}
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	r, err := d.Repos.SetArchived(c.Request.Context(), actor(c), r, *req.Archived)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.repoJSON(c, r))
}

// putTemplate switches template-repository mode: PUT /repos/{o}/{r}/template {template: bool}.
func (d *Deps) putTemplate(c *gin.Context) {
	var req flagReq
	if c.ShouldBindJSON(&req) != nil || req.Template == nil {
		bad(c)
		return
	}
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	r, err := d.Repos.SetTemplate(c.Request.Context(), actor(c), r, *req.Template)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.repoJSON(c, r))
}

// adminDeletedRepos lists soft-deleted Repositories for restoring.
func (d *Deps) adminDeletedRepos(c *gin.Context) {
	rs, err := d.Repos.ListDeleted(c.Request.Context(), actor(c))
	if err != nil {
		d.fail(c, err)
		return
	}
	out := []gin.H{}
	for _, r := range rs {
		out = append(out, gin.H{"id": r.ID, "owner": r.Owner, "name": r.Name, "visibility": r.Visibility, "size_bytes": r.SizeBytes})
	}
	c.JSON(http.StatusOK, gin.H{"repos": out})
}

// adminRestoreRepo restores a soft-deleted Repository by id.
func (d *Deps) adminRestoreRepo(c *gin.Context) {
	r, err := d.Repos.Restore(c.Request.Context(), actor(c), c.Param("owner"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.repoJSON(c, r))
}

// forkRepo is POST /repos/{o}/{r}/fork {owner?, name?, default_branch_only?}.
func (d *Deps) forkRepo(c *gin.Context) {
	var req struct {
		Owner             string `json:"owner"`
		Name              string `json:"name"`
		DefaultBranchOnly bool   `json:"default_branch_only"`
	}
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	parent, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, parent.ID) {
		return
	}
	f, err := d.Repos.Fork(c.Request.Context(), actor(c), parent, repo.ForkParams{Owner: req.Owner, Name: req.Name, DefaultBranchOnly: req.DefaultBranchOnly})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, d.repoJSON(c, f))
}

// listForks is GET /repos/{o}/{r}/forks.
func (d *Deps) listForks(c *gin.Context) {
	parent, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	fs, err := d.Repos.Forks(c.Request.Context(), actor(c), parent)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := []gin.H{}
	for _, f := range fs {
		out = append(out, gin.H{"owner": f.Owner, "name": f.Name, "visibility": f.Visibility, "created_at": f.CreatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"forks": out})
}
