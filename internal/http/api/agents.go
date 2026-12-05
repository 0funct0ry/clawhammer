package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/agent"
)

// agentsGate answers 404 `feature.disabled` for every Agent route while agents.enabled is off
// ("off means absent", SPEC §1).
func (d *Deps) agentsGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !d.Agents || d.AgentSvc == nil {
			Problem(c, http.StatusNotFound, "feature.disabled", "Not found", agent.DisabledMessage)
		}
	}
}

// requireHuman allows a browser session or a Personal Access Token of a human User (the CLI
// uses one) and refuses an Agent: an Agent token never manages Agents or tokens.
func (d *Deps) requireHuman() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := session(c); s != nil && s.User != nil && s.User.IsAgent() {
			Problem(c, http.StatusForbidden, "auth.session_required", "Forbidden", "an Agent cannot manage Agents or tokens")
			c.Abort()
			return
		}
		c.Next()
	}
}

// mountAgents registers the Agent routes (SPEC §14.1, §17). Management routes need a human
// caller: a browser session or a User's Personal Access Token.
func (d *Deps) mountAgents(a *gin.RouterGroup) {
	g := a.Group("", d.agentsGate())
	g.GET("/orgs/:org/agents", d.listOrgAgents)
	g.POST("/orgs/:org/agents", d.requireHuman(), d.createOrgAgent)
	g.PUT("/orgs/:org/agent-settings", d.requireHuman(), d.putOrgAgentSettings)
	g.GET("/user/agents", d.requireHuman(), d.listUserAgents)
	g.POST("/user/agents", d.requireHuman(), d.createUserAgent)
	g.PUT("/user/agent-settings", d.requireHuman(), d.putUserAgentSettings)
	g.GET("/agents/:slug", d.getAgent)
	g.PATCH("/agents/:slug", d.requireHuman(), d.editAgent)
	g.DELETE("/agents/:slug", d.requireHuman(), d.deleteAgent)
	g.POST("/agents/:slug/pause", d.requireHuman(), d.pauseAgent)
	g.POST("/agents/:slug/resume", d.requireHuman(), d.resumeAgent)
	g.GET("/agents/:slug/tokens", d.requireHuman(), d.listAgentTokens)
	g.POST("/agents/:slug/tokens", d.requireHuman(), d.createAgentToken)
	g.DELETE("/agents/:slug/tokens/:id", d.requireHuman(), d.revokeAgentToken)
	g.POST("/agents/:slug/ssh-keys", d.requireHuman(), d.addAgentSSHKey)
}

type agentReq struct {
	Slug         string    `json:"slug"`
	Sponsor      string    `json:"sponsor"`
	Client       *string   `json:"client"`
	Provider     *string   `json:"provider"`
	Model        *string   `json:"model"`
	Description  *string   `json:"description"`
	DisplayName  *string   `json:"display_name"`
	Capabilities *[]string `json:"capabilities"`
}

func (r agentReq) input() agent.Input {
	in := agent.Input{Slug: r.Slug, Sponsor: r.Sponsor, Client: r.Client, Provider: r.Provider, Model: r.Model,
		Description: r.Description, Display: r.DisplayName}
	if r.Capabilities != nil {
		in.Capabilities, in.CapabilitiesSet = *r.Capabilities, true
	}
	return in
}

func (d *Deps) agentOwnerOrg(c *gin.Context) (agent.Owner, bool) {
	o, ok := d.orgFor(c)
	if !ok {
		return agent.Owner{}, false
	}
	return agent.Owner{Kind: domain.OwnerOrg, ID: o.ID, Slug: o.Slug}, true
}

func userOwner(c *gin.Context) agent.Owner {
	u := actor(c)
	return agent.Owner{Kind: domain.OwnerUser, ID: u.ID, Slug: u.Username}
}

func (d *Deps) listOrgAgents(c *gin.Context) {
	o, ok := d.agentOwnerOrg(c)
	if !ok || !orgScope(c) {
		return
	}
	as, err := d.AgentSvc.List(c.Request.Context(), actor(c), o)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"agents": as, "enabled": d.Store.Q().OwnerAgentsEnabled(c.Request.Context(), o.Kind, o.ID)})
}

func (d *Deps) createOrgAgent(c *gin.Context) {
	var req agentReq
	o, ok := d.agentOwnerOrg(c)
	if !ok {
		return
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	a, err := d.AgentSvc.Create(c.Request.Context(), actor(c), o, req.input())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"agent": a})
}

type switchReq struct {
	Enabled bool `json:"enabled"`
}

func (d *Deps) putOrgAgentSettings(c *gin.Context) {
	var req switchReq
	o, ok := d.agentOwnerOrg(c)
	if !ok {
		return
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if err := d.AgentSvc.SetOwnerEnabled(c.Request.Context(), actor(c), o, req.Enabled); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": req.Enabled})
}

func (d *Deps) putUserAgentSettings(c *gin.Context) {
	var req switchReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if err := d.AgentSvc.SetOwnerEnabled(c.Request.Context(), actor(c), userOwner(c), req.Enabled); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": req.Enabled})
}

// listUserAgents returns the Agents of the caller's personal account and those they sponsor.
func (d *Deps) listUserAgents(c *gin.Context) {
	ctx, me := c.Request.Context(), actor(c)
	own, err := d.AgentSvc.List(ctx, me, userOwner(c))
	if err != nil {
		d.fail(c, err)
		return
	}
	sponsored, err := d.AgentSvc.ListSponsored(ctx, me)
	if err != nil {
		d.fail(c, err)
		return
	}
	seen := map[string]bool{}
	out := []*domain.Agent{}
	for _, a := range append(own, sponsored...) {
		if !seen[a.ID] {
			seen[a.ID] = true
			out = append(out, a)
		}
	}
	c.JSON(http.StatusOK, gin.H{"agents": out, "enabled": d.Store.Q().OwnerAgentsEnabled(ctx, domain.OwnerUser, me.ID)})
}

func (d *Deps) createUserAgent(c *gin.Context) {
	var req agentReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if req.Sponsor == "" {
		req.Sponsor = actor(c).Username // a personal Agent is sponsored by its account
	}
	a, err := d.AgentSvc.Create(c.Request.Context(), actor(c), userOwner(c), req.input())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"agent": a})
}

func (d *Deps) agentView(c *gin.Context, a *domain.Agent) gin.H {
	ctx, me := c.Request.Context(), actor(c)
	h := gin.H{"agent": a, "capabilities_all": domain.AllCapabilities}
	if me != nil {
		h["can_manage"] = d.AgentSvc.CanManage(ctx, me, a)
	}
	return h
}

func (d *Deps) getAgent(c *gin.Context) {
	a, err := d.AgentSvc.Get(c.Request.Context(), actor(c), c.Param("slug"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.agentView(c, a))
}

func (d *Deps) editAgent(c *gin.Context) {
	var req agentReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	a, err := d.AgentSvc.Edit(c.Request.Context(), actor(c), c.Param("slug"), req.input())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.agentView(c, a))
}

func (d *Deps) deleteAgent(c *gin.Context) {
	if err := d.AgentSvc.Delete(c.Request.Context(), actor(c), c.Param("slug")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) pauseAgent(c *gin.Context) {
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	a, err := d.AgentSvc.Pause(c.Request.Context(), actor(c), c.Param("slug"), req.Reason)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.agentView(c, a))
}

func (d *Deps) resumeAgent(c *gin.Context) {
	a, err := d.AgentSvc.Resume(c.Request.Context(), actor(c), c.Param("slug"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.agentView(c, a))
}

func (d *Deps) listAgentTokens(c *gin.Context) {
	ts, err := d.AgentSvc.ListTokens(c.Request.Context(), actor(c), c.Param("slug"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"tokens": ts})
}

func (d *Deps) createAgentToken(c *gin.Context) {
	var req struct {
		Name      string     `json:"name"`
		Scopes    []string   `json:"scopes"`
		RepoIDs   []string   `json:"repo_ids"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	t, secret, err := d.AgentSvc.CreateToken(c.Request.Context(), actor(c), c.Param("slug"), req.Name, req.Scopes, req.RepoIDs, req.ExpiresAt)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": t, "secret": secret}) // shown exactly once
}

func (d *Deps) revokeAgentToken(c *gin.Context) {
	if err := d.AgentSvc.RevokeToken(c.Request.Context(), actor(c), c.Param("slug"), c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) addAgentSSHKey(c *gin.Context) {
	var req struct {
		Title string `json:"title"`
		Key   string `json:"key"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	k, err := d.AgentSvc.AddSSHKey(c.Request.Context(), actor(c), c.Param("slug"), req.Title, req.Key)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"key": k})
}
