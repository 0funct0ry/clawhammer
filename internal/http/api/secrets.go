package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ciScope resolves the Secrets/Variables scope of a route ("repo", "org" or "user") and enforces
// authorisation: write=true needs admin (Repository), owner (Organization) or the account itself;
// write=false (Variables only) needs read access / Organization membership / the account.
// secret marks Secret routes, which are never readable without write rights and need the
// secrets:write PAT scope; Variable writes need pipelines:write.
func (d *Deps) ciScope(c *gin.Context, kind string, write, secret bool) (sc secrets.Scope, ownerID string, ok bool) {
	ctx := c.Request.Context()
	manage := write || secret
	need := domain.ScopePipelines
	if secret {
		need = domain.ScopeSecretsWrite
	}
	switch kind {
	case "repo":
		r, rok := d.runsRepo(c)
		if !rok {
			return
		}
		if manage {
			if !scopeOK(c, need, r.ID) {
				return
			}
			if !d.Repos.Access.Can(ctx, actor(c), r, access.Admin) {
				d.fail(c, domain.Err(domain.ErrDenied, "access.denied", "admin access is required"))
				return
			}
			if write && r.IsArchived {
				d.fail(c, domain.Err(domain.ErrConflict, "repo.archived", "this Repository is archived"))
				return
			}
		} else if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
			return
		}
		sc = secrets.Scope{Kind: store.ScopeRepo, ID: r.ID, Label: r.Owner + "/" + r.Name}
		if r.OwnerKind == "org" {
			sc.OrgID = r.OwnerID
		}
		return sc, r.OwnerID, true
	case "org":
		o, ook := d.orgFor(c)
		if !ook || !scopeOK(c, need, "") {
			return
		}
		a := actor(c)
		if a == nil {
			d.fail(c, domain.Err(domain.ErrDenied, "auth.required", "sign in required"))
			return
		}
		if manage {
			if !d.Orgs.IsOwner(ctx, a, o) {
				d.fail(c, domain.Err(domain.ErrDenied, "access.denied", "Organization owners only"))
				return
			}
		} else if role, _ := d.Store.Q().OrgRole(ctx, o.ID, a.ID); role == "" && !a.IsSiteAdmin {
			Problem(c, http.StatusNotFound, "org.not_found", "Not found", "no such organization")
			return
		}
		return secrets.Scope{Kind: store.ScopeOwner, ID: o.ID, Label: o.Slug, OrgID: o.ID}, "", true
	default: // user
		a := actor(c)
		if a == nil || !scopeOK(c, need, "") {
			if a == nil {
				d.fail(c, domain.Err(domain.ErrDenied, "auth.required", "sign in required"))
			}
			return
		}
		return secrets.Scope{Kind: store.ScopeOwner, ID: a.ID, Label: a.Username}, "", true
	}
}

type valueBody struct {
	Value string `json:"value"`
}

func (d *Deps) listSecrets(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, owner, ok := d.ciScope(c, kind, true, true)
		if !ok {
			return
		}
		l, err := d.Secrets.ListSecrets(c.Request.Context(), sc, owner)
		if err != nil {
			d.fail(c, err)
			return
		}
		respond(c, gin.H{"secrets": l})
	}
}

func (d *Deps) putSecret(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b valueBody
		if c.ShouldBindJSON(&b) != nil {
			bad(c)
			return
		}
		sc, _, ok := d.ciScope(c, kind, true, true)
		if !ok {
			return
		}
		warn, err := d.Secrets.PutSecret(c.Request.Context(), actor(c).ID, sc, c.Param("sname"), b.Value)
		if err != nil {
			d.fail(c, err)
			return
		}
		if len(warn) > 0 {
			c.JSON(http.StatusOK, gin.H{"warnings": warn})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (d *Deps) deleteSecret(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, _, ok := d.ciScope(c, kind, true, true)
		if !ok {
			return
		}
		if err := d.Secrets.DeleteSecret(c.Request.Context(), actor(c).ID, sc, c.Param("sname")); err != nil {
			d.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (d *Deps) listVariables(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, owner, ok := d.ciScope(c, kind, false, false)
		if !ok {
			return
		}
		l, err := d.Secrets.ListVariables(c.Request.Context(), sc, owner)
		if err != nil {
			d.fail(c, err)
			return
		}
		respond(c, gin.H{"variables": l})
	}
}

func (d *Deps) getVariable(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, _, ok := d.ciScope(c, kind, false, false)
		if !ok {
			return
		}
		v, err := d.Store.Q().GetVariable(c.Request.Context(), sc.Kind, sc.ID, c.Param("sname"))
		if err != nil {
			d.fail(c, err)
			return
		}
		respond(c, gin.H{"name": v.Name, "value": v.Value, "updated_at": v.UpdatedAt})
	}
}

func (d *Deps) putVariable(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b valueBody
		if c.ShouldBindJSON(&b) != nil {
			bad(c)
			return
		}
		sc, _, ok := d.ciScope(c, kind, true, false)
		if !ok {
			return
		}
		if err := d.Secrets.PutVariable(c.Request.Context(), actor(c).ID, sc, c.Param("sname"), b.Value); err != nil {
			d.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (d *Deps) deleteVariable(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, _, ok := d.ciScope(c, kind, true, false)
		if !ok {
			return
		}
		if err := d.Secrets.DeleteVariable(c.Request.Context(), actor(c).ID, sc, c.Param("sname")); err != nil {
			d.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// mountSecrets registers the Secrets and Variables routes on the authenticated group.
func (d *Deps) mountSecrets(a gin.IRoutes) {
	for _, s := range []struct{ kind, prefix string }{
		{"repo", "/repos/:owner/:name"}, {"org", "/orgs/:org"}, {"user", "/user"},
	} {
		a.GET(s.prefix+"/secrets", d.listSecrets(s.kind))
		a.PUT(s.prefix+"/secrets/:sname", d.putSecret(s.kind))
		a.DELETE(s.prefix+"/secrets/:sname", d.deleteSecret(s.kind))
		a.GET(s.prefix+"/variables", d.listVariables(s.kind))
		a.GET(s.prefix+"/variables/:sname", d.getVariable(s.kind))
		a.PUT(s.prefix+"/variables/:sname", d.putVariable(s.kind))
		a.DELETE(s.prefix+"/variables/:sname", d.deleteVariable(s.kind))
	}
}
