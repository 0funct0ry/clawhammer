package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func actor(c *gin.Context) *store.UserRow {
	if s := session(c); s != nil {
		return s.User
	}
	return nil
}

// baseURL is the public base URL of the server as seen by this request.
func (d *Deps) baseURL(c *gin.Context) string {
	base := d.ServerURL
	if v := d.Principal.PublicURL(c.Request.Context()); v != "" {
		base = v
	}
	if base == "" {
		scheme := "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + c.Request.Host
	}
	return strings.TrimRight(base, "/")
}

// cloneURLs builds the clone URLs shown in the UI and CLI.
func (d *Deps) cloneURLs(c *gin.Context, r *domain.Repo) gin.H {
	out := gin.H{"http": d.baseURL(c) + "/" + r.Owner + "/" + r.Name + ".git"}
	if host := d.sshCloneHost(c); host != "" {
		out["ssh"] = "ssh://git@" + host + "/" + r.Owner + "/" + r.Name + ".git"
	}
	return out
}

func (d *Deps) repoJSON(c *gin.Context, r *domain.Repo) gin.H {
	out := gin.H{"repo": r, "clone": d.cloneURLs(c, r)}
	if r.ForkedFromID != "" {
		// "forked from" survives while the parent is soft-deleted, but then names no one.
		if p, err := d.Store.Q().RepoByID(c.Request.Context(), r.ForkedFromID); err == nil && d.Repos.Can(c.Request.Context(), actor(c), p, repo.Read) {
			out["forked_from"] = gin.H{"owner": p.Owner, "name": p.Name}
		}
	}
	if r.TemplateFromID != "" {
		if p, err := d.Store.Q().RepoByID(c.Request.Context(), r.TemplateFromID); err == nil && d.Repos.Can(c.Request.Context(), actor(c), p, repo.Read) {
			out["generated_from"] = gin.H{"owner": p.Owner, "name": p.Name}
		}
	}
	return out
}

type createRepoReq struct {
	Owner         string `json:"owner"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Visibility    string `json:"visibility"`
	DefaultBranch string `json:"default_branch"`
	Readme        bool   `json:"readme"`
	Gitignore     string `json:"gitignore"`
	License       string `json:"license"`
	AgentsMD      bool   `json:"agents_md"`
	Template      string `json:"template"` // owner/name of a template Repository
}

func (d *Deps) createRepo(c *gin.Context) {
	var req createRepoReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if !scopeOK(c, domain.ScopeRepoWrite, "") {
		return
	}
	r, err := d.Repos.Create(c.Request.Context(), actor(c), repo.CreateParams{Owner: req.Owner, Name: req.Name,
		Description: req.Description, Visibility: req.Visibility, DefaultBranch: req.DefaultBranch, Readme: req.Readme,
		Gitignore: req.Gitignore, License: req.License, AgentsMD: req.AgentsMD, Template: req.Template})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, d.repoJSON(c, r))
}

func (d *Deps) listRepos(c *gin.Context) {
	owner := c.Query("owner")
	a := actor(c)
	if owner == "" {
		if a == nil {
			Problem(c, http.StatusUnauthorized, "auth.required", "Sign in required", "pass ?owner= or sign in")
			return
		}
		owner = a.Username
	}
	if !scopeOK(c, domain.ScopeRepoRead, "") {
		return
	}
	rs, err := d.Repos.ListByOwner(c.Request.Context(), a, owner)
	if err != nil {
		d.fail(c, err)
		return
	}
	if rs == nil {
		rs = []*domain.Repo{}
	}
	c.JSON(http.StatusOK, gin.H{"repos": rs})
}

func (d *Deps) getRepo(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	out := d.repoJSON(c, r)
	if soc, err := d.Repos.SocialOf(c.Request.Context(), actor(c), r); err == nil {
		out["social"] = soc
	}
	if st, err := d.Repos.StatsOf(c.Request.Context(), r); err == nil {
		out["stats"] = st
	}
	if f, err := d.Repos.Features(c.Request.Context(), r); err == nil {
		out["features"] = f
	}
	if d.Issues != nil {
		counts, err := d.Issues.RepoCounts(c.Request.Context(), r)
		if err != nil {
			d.fail(c, err)
			return
		}
		if d.Releases != nil {
			counts.Releases = d.Releases.Counts(c.Request.Context(), actor(c), r)
		}
		out["counts"] = counts
	}
	c.JSON(http.StatusOK, out)
}

type updateRepoReq struct {
	Description   *string   `json:"description"`
	DefaultBranch *string   `json:"default_branch"`
	Visibility    *string   `json:"visibility"`
	Website       *string   `json:"website"`
	Topics        *[]string `json:"topics"`
}

func (d *Deps) updateRepo(c *gin.Context) {
	var req updateRepoReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoAdmin, r.ID) {
		return
	}
	if err = d.Repos.UpdateDetails(c.Request.Context(), actor(c), r, req.Website, req.Topics); err != nil {
		d.fail(c, err)
		return
	}
	r, err = d.Repos.Update(c.Request.Context(), actor(c), r, req.Description, req.DefaultBranch, req.Visibility)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := d.repoJSON(c, r)
	if soc, err := d.Repos.SocialOf(c.Request.Context(), actor(c), r); err == nil {
		out["social"] = soc
	}
	c.JSON(http.StatusOK, out)
}

func (d *Deps) starRepo(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
		if err != nil {
			d.fail(c, err)
			return
		}
		if err := d.Repos.SetStar(c.Request.Context(), actor(c), r, on); err != nil {
			d.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (d *Deps) listStarred(c *gin.Context) {
	rs, err := d.Repos.Starred(c.Request.Context(), actor(c))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"repos": rs})
}

func (d *Deps) getSubscription(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	soc, err := d.Repos.SocialOf(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mode": soc.Watching, "watchers": soc.Watchers})
}

func (d *Deps) putSubscription(c *gin.Context) {
	var req struct {
		Mode string `json:"mode"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if req.Mode == "" {
		req.Mode = "all"
	}
	d.setWatch(c, req.Mode)
}

func (d *Deps) deleteSubscription(c *gin.Context) { d.setWatch(c, "") }

func (d *Deps) setWatch(c *gin.Context, mode string) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if err := d.Repos.SetWatch(c.Request.Context(), actor(c), r, mode); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mode": mode})
}

func (d *Deps) repoTemplates(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"gitignore": repo.GitignoreNames(), "license": repo.LicenseNames()})
}

// ---- tokens ----

func (d *Deps) listTokens(c *gin.Context) {
	ts, err := d.Tokens.List(c.Request.Context(), actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	if ts == nil {
		ts = []*domain.Token{}
	}
	c.JSON(http.StatusOK, gin.H{"tokens": ts, "scopes": domain.AllScopes})
}

type createTokenReq struct {
	Name      string     `json:"name"`
	Scopes    []string   `json:"scopes"`
	RepoIDs   []string   `json:"repo_ids"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func (d *Deps) createToken(c *gin.Context) {
	var req createTokenReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	t, secret, err := d.Tokens.Create(c.Request.Context(), actor(c).ID, req.Name, req.Scopes, req.RepoIDs, req.ExpiresAt)
	if err != nil {
		d.fail(c, err)
		return
	}
	// The secret is shown exactly once.
	c.JSON(http.StatusCreated, gin.H{"token": t, "secret": secret})
}

func (d *Deps) revokeToken(c *gin.Context) {
	if err := d.Tokens.Revoke(c.Request.Context(), actor(c).ID, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) userRepos(fn func(*Deps, *gin.Context) ([]*domain.Repo, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		rs, err := fn(d, c)
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"repos": rs})
	}
}

func (d *Deps) pinRepo(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
		if err == nil && on {
			err = d.Repos.Pin(c.Request.Context(), actor(c), r)
		} else if err == nil {
			err = d.Repos.Unpin(c.Request.Context(), actor(c), r)
		}
		if err != nil {
			d.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (d *Deps) contributions(c *gin.Context) {
	days, err := d.Repos.Contributions(c.Request.Context(), actor(c), c.Param("user"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"days": days})
}

func (d *Deps) getFeatures(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err == nil {
		var f domain.RepoFeatures
		if f, err = d.Repos.Features(c.Request.Context(), r); err == nil {
			c.JSON(http.StatusOK, f)
			return
		}
	}
	d.fail(c, err)
}

func (d *Deps) putFeatures(c *gin.Context) {
	var req domain.RepoFeatures
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err == nil && !scopeOK(c, domain.ScopeRepoAdmin, r.ID) {
		return
	}
	if err == nil {
		var f domain.RepoFeatures
		if f, err = d.Repos.SetFeatures(c.Request.Context(), actor(c), r, req); err == nil {
			c.JSON(http.StatusOK, f)
			return
		}
	}
	d.fail(c, err)
}
