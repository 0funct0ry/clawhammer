package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
)

// agentGuard runs after authentication: an Agent call is refused with 423 while the Agent is paused and with
// 429 (Retry-After) once it used api_calls_per_hour (SPEC §14.4). Users pass untouched.
func (d *Deps) agentGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if d.Policy == nil {
			return
		}
		s := session(c)
		if s == nil || s.User == nil || !s.User.IsAgent() {
			return
		}
		if err := d.Policy.APICall(c.Request.Context(), s.User.ID); err != nil {
			d.fail(c, err)
			c.Abort()
		}
	}
}

// policyGate answers 404 `feature.disabled` for the policy routes while agents.enabled is off.
func (d *Deps) policyGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if d.Policy == nil {
			Problem(c, http.StatusNotFound, "feature.disabled", "Not found", "Agent features are disabled on this server")
			c.Abort()
		}
	}
}

func (d *Deps) mountPolicy(a *gin.RouterGroup) {
	g := a.Group("", d.policyGate())
	g.GET("/repos/:owner/:name/policy", d.getPolicy)
	g.PUT("/repos/:owner/:name/policy", d.requireHuman(), d.putPolicy)
	g.GET("/repos/:owner/:name/policy/explain", d.explainPolicy)
	g.GET("/repos/:owner/:name/policy/denials", d.policyDenials)
	g.GET("/agents/:slug/quota", d.agentQuota)
	g.GET("/user/policy", d.requireHuman(), d.getOwnerPolicy)
	g.PUT("/user/policy", d.requireHuman(), d.putOwnerPolicy)
	g.GET("/orgs/:org/policy", d.requireHuman(), d.getOwnerPolicy)
	g.PUT("/orgs/:org/policy", d.requireHuman(), d.putOwnerPolicy)
}

// policyOwner resolves the account whose defaults a /user/policy or /orgs/:org/policy request addresses.
func (d *Deps) policyOwner(c *gin.Context) (kind, id string, ok bool) {
	if c.Param("org") == "" {
		u := actor(c)
		return domain.OwnerUser, u.ID, true
	}
	o, ok := d.orgFor(c)
	if !ok {
		return "", "", false
	}
	return domain.OwnerOrg, o.ID, true
}

func (d *Deps) getOwnerPolicy(c *gin.Context) {
	kind, id, ok := d.policyOwner(c)
	if !ok {
		return
	}
	doc, err := d.Policy.GetOwner(c.Request.Context(), actor(c), kind, id)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", `"`+strconv.Itoa(doc.Version)+`"`)
	c.JSON(http.StatusOK, doc)
}

func (d *Deps) putOwnerPolicy(c *gin.Context) {
	kind, id, ok := d.policyOwner(c)
	if !ok {
		return
	}
	raw, version, ok := d.policyBody(c)
	if !ok {
		return
	}
	doc, err := d.Policy.SetOwner(c.Request.Context(), actor(c), kind, id, raw, version)
	d.policyPut(c, doc, err)
}

// policyBody reads the raw document and the If-Match version of a policy PUT, answering 428/400 itself.
func (d *Deps) policyBody(c *gin.Context) ([]byte, int, bool) {
	raw, err := c.GetRawData()
	if err != nil {
		bad(c)
		return nil, 0, false
	}
	match := strings.Trim(strings.TrimSpace(c.GetHeader("If-Match")), `"`)
	if match == "" {
		Problem(c, http.StatusPreconditionRequired, "policy.if_match_required", "Precondition required", "send the policy version you read in an If-Match header (0 when none is set)")
		return nil, 0, false
	}
	version, err := strconv.Atoi(match)
	if err != nil || version < 0 {
		Problem(c, http.StatusBadRequest, "policy.if_match_invalid", "Bad request", "If-Match must be the policy version number")
		return nil, 0, false
	}
	return raw, version, true
}

// policyPut answers a policy PUT: 412 for a stale If-Match, the document with its new ETag otherwise.
func (d *Deps) policyPut(c *gin.Context, doc *policy.Document, err error) {
	if err != nil {
		if de, ok := err.(*domain.Error); ok && de.Rule == "policy.version_conflict" {
			Problem(c, http.StatusPreconditionFailed, de.Rule, "Precondition failed", de.Msg)
			return
		}
		d.fail(c, err)
		return
	}
	c.Header("ETag", `"`+strconv.Itoa(doc.Version)+`"`)
	c.JSON(http.StatusOK, doc)
}

func (d *Deps) getPolicy(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	doc, err := d.Policy.Get(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", `"`+strconv.Itoa(doc.Version)+`"`)
	c.JSON(http.StatusOK, doc)
}

// putPolicy replaces the Repository's policy. The body is the JSON document; the If-Match header carries the
// version read (0 when none was set).
func (d *Deps) putPolicy(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	raw, version, ok := d.policyBody(c)
	if !ok {
		return
	}
	doc, err := d.Policy.Set(c.Request.Context(), actor(c), r, raw, version)
	d.policyPut(c, doc, err)
}

func (d *Deps) explainPolicy(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	req := policy.Request{Action: c.Query("action"), Ref: c.Query("ref"), Strategy: c.Query("strategy"), Draft: c.Query("draft") == "true"}
	if p := c.Query("paths"); p != "" {
		for _, x := range strings.Split(p, ",") {
			if x = strings.TrimSpace(x); x != "" {
				req.Paths = append(req.Paths, x)
			}
		}
	}
	req.Delete = c.Query("delete") == "true"
	req.ChangedLines, _ = strconv.Atoi(c.Query("lines"))
	if req.Action == "" {
		req.Action = policy.ActPush
	}
	ex, err := d.Policy.Explain(c.Request.Context(), actor(c), r, c.Query("principal"), req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, ex)
}

func (d *Deps) policyDenials(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	rows, err := d.Policy.Denials(c.Request.Context(), actor(c), r, limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"denials": rows})
}

func (d *Deps) agentQuota(c *gin.Context) {
	if d.AgentSvc == nil {
		Problem(c, http.StatusNotFound, "feature.disabled", "Not found", "Agent features are disabled on this server")
		return
	}
	a, err := d.AgentSvc.Get(c.Request.Context(), actor(c), c.Param("slug"))
	if err != nil {
		d.fail(c, err)
		return
	}
	rows, tier, err := d.Policy.AgentQuota(c.Request.Context(), a)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"agent": a.Slug, "tier": tier, "quota": rows})
}
