package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/webhook"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// hookScope resolves the route's Repository or Organization into a webhook.Scope. Management
// needs the webhooks:write scope on tokens; the service enforces admin / owner rights.
func (d *Deps) hookScope(c *gin.Context, kind string) (webhook.Scope, bool) {
	if actor(c) == nil {
		d.fail(c, domain.Err(domain.ErrDenied, "auth.required", "sign in required"))
		return webhook.Scope{}, false
	}
	if kind == "org" {
		o, ok := d.orgFor(c)
		if !ok || !scopeOK(c, domain.ScopeWebhooks, "") {
			return webhook.Scope{}, false
		}
		return webhook.Scope{Kind: "org", ID: o.ID, Org: o}, true
	}
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return webhook.Scope{}, false
	}
	if !scopeOK(c, domain.ScopeWebhooks, r.ID) {
		return webhook.Scope{}, false
	}
	return webhook.Scope{Kind: "repo", ID: r.ID, Repo: r}, true
}

type hookBody struct {
	Name         string   `json:"name"`
	URL          string   `json:"url"`
	Format       string   `json:"format"`
	ContentType  string   `json:"content_type"`
	Events       []string `json:"events"`
	BranchFilter []string `json:"branch_filter"`
	Active       *bool    `json:"active"`
	Secret       *string  `json:"secret"`
}

func (b hookBody) input() webhook.Input {
	return webhook.Input{Name: b.Name, URL: b.URL, Format: b.Format, ContentType: b.ContentType, Events: b.Events, BranchFilter: b.BranchFilter, Active: b.Active, Secret: b.Secret}
}

// hookJSON never includes the secret; secret_set says whether one is stored.
func hookJSON(h *store.Webhook) gin.H {
	return gin.H{"id": h.ID, "scope": h.ScopeKind, "name": h.Name, "url": h.URL, "format": h.Format, "content_type": h.ContentType,
		"secret_set": h.SecretSet, "events": h.Events, "branch_filter": h.BranchFilter, "active": h.Active,
		"consecutive_failures": h.ConsecutiveFailures, "disabled_reason": h.DisabledReason, "created_at": h.CreatedAt, "updated_at": h.UpdatedAt}
}

func rawMap(s string) map[string]string {
	m := map[string]string{}
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

func deliveryJSON(x *store.Delivery, full bool) gin.H {
	o := gin.H{"id": x.ID, "webhook_id": x.WebhookID, "event_id": x.EventID, "event_type": x.EventType, "attempt": x.Attempt,
		"status": x.Status, "response_status": x.ResponseStatus, "error": x.Error, "latency_ms": x.LatencyMS,
		"redelivery_of": x.RedeliveryOf, "next_attempt_at": x.NextAttemptAt, "created_at": x.CreatedAt}
	if full {
		o["request_headers"], o["request_body"] = rawMap(x.RequestHeaders), x.RequestBody
		o["response_headers"], o["response_body_excerpt"] = rawMap(x.ResponseHeaders), x.ResponseExcerpt
	}
	return o
}

func (d *Deps) hookCreate(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b hookBody
		if c.ShouldBindJSON(&b) != nil {
			bad(c)
			return
		}
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		h, err := d.Webhooks.Create(c.Request.Context(), actor(c), sc, b.input())
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusCreated, hookJSON(h))
	}
}

func (d *Deps) hookList(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		hs, err := d.Webhooks.List(c.Request.Context(), actor(c), sc)
		if err != nil {
			d.fail(c, err)
			return
		}
		out := make([]gin.H, 0, len(hs))
		for _, h := range hs {
			out = append(out, hookJSON(h))
		}
		c.JSON(http.StatusOK, gin.H{"items": out, "next_cursor": ""})
	}
}

func (d *Deps) hookGet(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		h, err := d.Webhooks.Get(c.Request.Context(), actor(c), sc, c.Param("id"))
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, hookJSON(h))
	}
}

func (d *Deps) hookUpdate(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b hookBody
		if c.ShouldBindJSON(&b) != nil {
			bad(c)
			return
		}
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		h, err := d.Webhooks.Update(c.Request.Context(), actor(c), sc, c.Param("id"), b.input())
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, hookJSON(h))
	}
}

func (d *Deps) hookDelete(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		if err := d.Webhooks.Delete(c.Request.Context(), actor(c), sc, c.Param("id")); err != nil {
			d.fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (d *Deps) hookTest(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		x, err := d.Webhooks.Test(c.Request.Context(), actor(c), sc, c.Param("id"))
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusCreated, deliveryJSON(x, true))
	}
}

func (d *Deps) hookDeliveries(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		var before time.Time
		if v := c.Query("cursor"); v != "" {
			t, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				Problem(c, http.StatusBadRequest, "request.cursor", "Bad cursor", "the cursor is not valid")
				return
			}
			before = t
		}
		limit, _ := strconv.Atoi(c.Query("limit"))
		if limit <= 0 || limit > 100 {
			limit = 30
		}
		xs, err := d.Webhooks.Deliveries(c.Request.Context(), actor(c), sc, c.Param("id"), before, limit)
		if err != nil {
			d.fail(c, err)
			return
		}
		out, next := make([]gin.H, 0, len(xs)), ""
		for _, x := range xs {
			out = append(out, deliveryJSON(x, false))
		}
		if len(xs) == limit {
			next = xs[len(xs)-1].CreatedAt.Format(time.RFC3339Nano)
		}
		c.JSON(http.StatusOK, gin.H{"items": out, "next_cursor": next})
	}
}

func (d *Deps) hookDelivery(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		x, err := d.Webhooks.Delivery(c.Request.Context(), actor(c), sc, c.Param("id"), c.Param("did"))
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusOK, deliveryJSON(x, true))
	}
}

func (d *Deps) hookRedeliver(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sc, ok := d.hookScope(c, kind)
		if !ok {
			return
		}
		x, err := d.Webhooks.Redeliver(c.Request.Context(), actor(c), sc, c.Param("id"), c.Param("did"))
		if err != nil {
			d.fail(c, err)
			return
		}
		c.JSON(http.StatusCreated, deliveryJSON(x, true))
	}
}

// mountWebhooks registers the Repository and Organization Webhook routes on the authenticated group.
func (d *Deps) mountWebhooks(a gin.IRoutes) {
	for _, s := range []struct{ kind, prefix string }{{"repo", "/repos/:owner/:name"}, {"org", "/orgs/:org"}} {
		a.GET(s.prefix+"/webhooks", d.hookList(s.kind))
		a.POST(s.prefix+"/webhooks", d.hookCreate(s.kind))
		a.GET(s.prefix+"/webhooks/:id", d.hookGet(s.kind))
		a.PATCH(s.prefix+"/webhooks/:id", d.hookUpdate(s.kind))
		a.DELETE(s.prefix+"/webhooks/:id", d.hookDelete(s.kind))
		a.POST(s.prefix+"/webhooks/:id/tests", d.hookTest(s.kind))
		a.GET(s.prefix+"/webhooks/:id/deliveries", d.hookDeliveries(s.kind))
		a.GET(s.prefix+"/webhooks/:id/deliveries/:did", d.hookDelivery(s.kind))
		a.POST(s.prefix+"/webhooks/:id/deliveries/:did/redeliver", d.hookRedeliver(s.kind))
	}
}
