package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/runners"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type currentJobJSON struct {
	JobID     string `json:"job_id"`
	RunNumber int    `json:"run_number"`
	Repo      string `json:"repo"`
}

type runnerJSON struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	Kind         string           `json:"kind"`
	Scope        string           `json:"scope"`
	ScopeID      string           `json:"scope_id,omitempty"`
	Inherited    bool             `json:"inherited,omitempty"`
	Executor     string           `json:"executor"`
	Labels       []string         `json:"labels"`
	Version      string           `json:"version"`
	OS           string           `json:"os"`
	Arch         string           `json:"arch"`
	Concurrency  int              `json:"max_concurrency"`
	AllowShell   bool             `json:"allow_shell"`
	Status       string           `json:"status"`
	StatusDetail string           `json:"status_detail,omitempty"`
	Disabled     bool             `json:"disabled"`
	CurrentJobs  []currentJobJSON `json:"current_jobs"`
	RegisteredAt time.Time        `json:"registered_at"`
	LastSeenAt   *time.Time       `json:"last_seen_at,omitempty"`
}

func (d *Deps) toRunnerJSON(c *gin.Context, r *store.RunnerRow) runnerJSON {
	ctx := c.Request.Context()
	labels := r.Labels
	if labels == nil {
		labels = []string{}
	}
	scope := r.Scope
	if scope == "" {
		scope = runners.ScopeSite
	}
	out := runnerJSON{ID: r.ID, Name: r.Name, Kind: r.Kind, Scope: scope, ScopeID: r.ScopeID, Executor: r.Executor, Labels: labels, Version: r.Version, OS: r.OS, Arch: r.Arch,
		Concurrency: r.MaxConcurrency, AllowShell: r.AllowShell, Status: r.EffectiveStatus(time.Now()), StatusDetail: r.StatusDetail, Disabled: r.Disabled,
		CurrentJobs: []currentJobJSON{}, RegisteredAt: r.RegisteredAt, LastSeenAt: r.LastSeenAt}
	if jobs, err := d.Store.Q().ActiveJobsOfRunner(ctx, r.ID); err == nil {
		for _, j := range jobs {
			if run, err := d.Store.Q().RunByID(ctx, j.RunID); err == nil {
				name := ""
				if repo, err := d.Store.Q().RepoByID(ctx, run.RepoID); err == nil {
					name = repo.Owner + "/" + repo.Name
				}
				out.CurrentJobs = append(out.CurrentJobs, currentJobJSON{JobID: j.ID, RunNumber: run.Number, Repo: name})
			}
		}
	}
	return out
}

type regTokenJSON struct {
	ID        string     `json:"id"`
	Scope     string     `json:"scope"`
	Status    string     `json:"status"` // active|used|expired
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	RunnerID  string     `json:"runner_id,omitempty"`
}

func toRegToken(t *store.RegTokenRow, now time.Time) regTokenJSON {
	st := "active"
	switch {
	case t.UsedAt != nil:
		st = "used"
	case now.After(t.ExpiresAt):
		st = "expired"
	}
	return regTokenJSON{ID: t.ID, Scope: t.Scope, Status: st, CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt, UsedAt: t.UsedAt, RunnerID: t.RunnerID}
}

// canManageRunners reports whether the signed-in User may manage Runners (and registration tokens)
// at a scope: site admins for the site, Organization owners (or the account itself) for an Owner,
// Repository admins for a Repository.
func (d *Deps) canManageRunners(c *gin.Context, scope, scopeID string) bool {
	ctx := c.Request.Context()
	a := actor(c)
	if a == nil {
		return false
	}
	switch scope {
	case runners.ScopeSite:
		return a.IsSiteAdmin
	case runners.ScopeOwner:
		if scopeID == a.ID {
			return true
		}
		o, err := d.Store.Q().OrgByID(ctx, scopeID)
		return err == nil && d.Orgs.IsOwner(ctx, a, o)
	case runners.ScopeRepo:
		r, err := d.Store.Q().RepoByID(ctx, scopeID)
		return err == nil && d.Repos.Access.Can(ctx, a, r, access.Admin)
	}
	return false
}

// runnerScope resolves the scope of a Runners route ("site", "org", "user" or "repo") and checks management rights.
func (d *Deps) runnerScope(c *gin.Context, kind string) (scope, scopeID, ownerID string, ok bool) {
	ctx := c.Request.Context()
	switch kind {
	case "site":
		scope = runners.ScopeSite
		if !scopeOK(c, domain.ScopeAdmin, "") {
			return
		}
	case "org":
		o, found := d.orgFor(c)
		if !found || !scopeOK(c, domain.ScopeOrgAdmin, "") {
			return
		}
		scope, scopeID = runners.ScopeOwner, o.ID
	case "user":
		a := actor(c)
		if a == nil || !scopeOK(c, domain.ScopePipelines, "") {
			return
		}
		scope, scopeID = runners.ScopeOwner, a.ID
	case "repo":
		r, found := d.runsRepo(c)
		if !found || !scopeOK(c, domain.ScopePipelines, r.ID) {
			return
		}
		scope, scopeID, ownerID = runners.ScopeRepo, r.ID, r.OwnerID
	}
	if !d.canManageRunners(c, scope, scopeID) {
		d.fail(c, domain.Err(domain.ErrDenied, "access.denied", "you cannot manage Runners here"))
		return
	}
	_ = ctx
	return scope, scopeID, ownerID, true
}

func (d *Deps) listRunnersAt(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, scopeID, ownerID, ok := d.runnerScope(c, kind)
		if !ok {
			return
		}
		ctx := c.Request.Context()
		var rows []*store.RunnerRow
		var err error
		switch {
		case scope == runners.ScopeRepo:
			rows, err = d.Store.Q().RunnersAvailableTo(ctx, scopeID, ownerID) // own + inherited
		case scope == runners.ScopeSite:
			rows, err = d.Store.Q().ListRunners(ctx)
		default:
			rows, err = d.Store.Q().RunnersOfScope(ctx, scope, scopeID)
		}
		if err != nil {
			d.fail(c, err)
			return
		}
		out := make([]runnerJSON, 0, len(rows))
		for _, r := range rows {
			j := d.toRunnerJSON(c, r)
			j.Inherited = scope == runners.ScopeRepo && (r.Scope != runners.ScopeRepo)
			out = append(out, j)
		}
		toks, _ := d.Store.Q().RegTokensOfScope(ctx, scope, scopeID)
		tj := make([]regTokenJSON, 0, len(toks))
		now := time.Now()
		for _, t := range toks {
			tj = append(tj, toRegToken(t, now))
		}
		respond(c, gin.H{"runners": out, "registration_tokens": tj})
	}
}

func (d *Deps) createRegToken(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, scopeID, _, ok := d.runnerScope(c, kind)
		if !ok {
			return
		}
		plain, row, err := d.RunnerSvc.CreateToken(c.Request.Context(), actor(c).ID, scope, scopeID)
		if err != nil {
			d.fail(c, err)
			return
		}
		url := strings.TrimRight(d.ServerURL, "/")
		c.JSON(http.StatusCreated, gin.H{"token": plain, "id": row.ID, "scope": scope, "expires_at": row.ExpiresAt,
			"command": "clawhammer runner register --url " + url + " --token " + plain})
	}
}

// runnerByID loads a Runner and checks management rights over its scope.
func (d *Deps) runnerByID(c *gin.Context) (*store.RunnerRow, bool) {
	r, err := d.Store.Q().RunnerByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		Problem(c, http.StatusNotFound, "runner.not_found", "Not found", "runner not found")
		return nil, false
	}
	scope := r.Scope
	if scope == "" {
		scope = runners.ScopeSite
	}
	if !d.canManageRunners(c, scope, r.ScopeID) {
		Problem(c, http.StatusNotFound, "runner.not_found", "Not found", "runner not found")
		return nil, false
	}
	return r, true
}

// patchRunner is PATCH /runners/{id} {"disabled": bool}: disable or enable a Runner.
func (d *Deps) patchRunner(c *gin.Context) {
	var req struct {
		Disabled *bool `json:"disabled"`
	}
	if c.ShouldBindJSON(&req) != nil || req.Disabled == nil {
		bad(c)
		return
	}
	r, ok := d.runnerByID(c)
	if !ok {
		return
	}
	if err := d.RunnerSvc.SetDisabled(c.Request.Context(), r.ID, *req.Disabled); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// deleteRunner is DELETE /runners/{id}: its token stops working at once and its Jobs are requeued.
func (d *Deps) deleteRunner(c *gin.Context) {
	r, ok := d.runnerByID(c)
	if !ok {
		return
	}
	if err := d.RunnerSvc.Remove(c.Request.Context(), r.ID); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// revokeRegToken is DELETE /runners/registration_tokens/{id}.
func (d *Deps) revokeRegToken(c *gin.Context) {
	ctx := c.Request.Context()
	t, err := d.Store.Q().RegTokenByID(ctx, c.Param("id"))
	if err != nil || !d.canManageRunners(c, t.Scope, t.ScopeID) {
		Problem(c, http.StatusNotFound, "runner.token_not_found", "Not found", "registration token not found")
		return
	}
	if err := d.Store.Q().DeleteRegToken(ctx, t.ID); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// mountRunners registers the Runner management routes on the authenticated group.
func (d *Deps) mountRunners(a gin.IRoutes) {
	for _, s := range []struct{ kind, prefix string }{
		{"site", ""}, {"org", "/orgs/:org"}, {"user", "/user"}, {"repo", "/repos/:owner/:name"},
	} {
		a.GET(s.prefix+"/runners", d.listRunnersAt(s.kind))
		a.POST(s.prefix+"/runners/registration_tokens", d.createRegToken(s.kind))
	}
	a.DELETE("/runners/registration_tokens/:id", d.revokeRegToken)
	a.PATCH("/runners/:id", d.patchRunner)
	a.DELETE("/runners/:id", d.deleteRunner)
}
