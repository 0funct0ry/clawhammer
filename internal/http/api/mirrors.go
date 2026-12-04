package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/mirror"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// mirrorJSON never includes the credential (token or private key): only whether one is stored.
// public_key is the SSH deploy key to add to the remote.
func mirrorJSON(m *store.MirrorRow) gin.H {
	return gin.H{"id": m.ID, "repo_id": m.RepoID, "direction": m.Direction, "provider": m.Provider, "url": m.RemoteURL, "username": m.Username,
		"enabled": m.Enabled, "status": m.Status, "interval": m.Interval, "next_sync_at": m.NextSyncAt, "last_sync_at": m.LastSyncAt,
		"last_duration_ms": m.LastDurationMS, "consecutive_failures": m.ConsecutiveFailures, "last_error": m.LastError, "last_result": raw(m.LastResult),
		"sync_on_push": m.SyncOnPush, "prune": m.Prune, "trigger_pipelines": m.TriggerPipelines, "sync_metadata": m.SyncMetadata,
		"credential_set": m.CredentialSecretID != "", "public_key": m.PublicKey, "ssh_host_key": m.SSHHostKey,
		"created_at": m.CreatedAt, "updated_at": m.UpdatedAt}
}

type mirrorBody struct {
	Direction        string `json:"direction"`
	Provider         string `json:"provider"`
	URL              string `json:"url"`
	Username         string `json:"username"`
	Token            string `json:"token"`
	Interval         *int   `json:"interval"`
	SyncOnPush       *bool  `json:"sync_on_push"`
	Prune            *bool  `json:"prune"`
	SyncMetadata     bool   `json:"sync_metadata"`
	TriggerPipelines bool   `json:"trigger_pipelines"`
	Confirm          bool   `json:"confirm"`
	Enabled          *bool  `json:"enabled"`
}

// mirrorRepo resolves the route's Repository; Mirrors need the repo:admin token scope.
func (d *Deps) mirrorRepo(c *gin.Context) (*domain.Repo, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	if !scopeOK(c, domain.ScopeRepoAdmin, r.ID) {
		return nil, false
	}
	return r, true
}

func (d *Deps) createMirror(c *gin.Context) {
	var b mirrorBody
	if c.ShouldBindJSON(&b) != nil {
		bad(c)
		return
	}
	r, ok := d.mirrorRepo(c)
	if !ok {
		return
	}
	m, err := d.Mirrors.Create(c.Request.Context(), actor(c), r, mirror.CreateParams{Direction: b.Direction, Provider: b.Provider, URL: b.URL,
		Username: b.Username, Token: b.Token, Interval: b.Interval, SyncOnPush: b.SyncOnPush, Prune: b.Prune, SyncMetadata: b.SyncMetadata,
		TriggerPipelines: b.TriggerPipelines, Confirm: b.Confirm})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, mirrorJSON(m))
}

func (d *Deps) listMirrors(c *gin.Context) {
	r, ok := d.mirrorRepo(c)
	if !ok {
		return
	}
	ms, err := d.Mirrors.List(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := make([]gin.H, 0, len(ms))
	for _, m := range ms {
		out = append(out, mirrorJSON(m))
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "next_cursor": ""})
}

func (d *Deps) getMirror(c *gin.Context) {
	r, ok := d.mirrorRepo(c)
	if !ok {
		return
	}
	m, err := d.Mirrors.Get(c.Request.Context(), actor(c), r, c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, mirrorJSON(m))
}

func (d *Deps) updateMirror(c *gin.Context) {
	var b mirrorBody
	if c.ShouldBindJSON(&b) != nil {
		bad(c)
		return
	}
	r, ok := d.mirrorRepo(c)
	if !ok {
		return
	}
	ctx, id := c.Request.Context(), c.Param("id")
	var m *store.MirrorRow
	var err error
	if b.Interval != nil {
		if m, err = d.Mirrors.SetInterval(ctx, actor(c), r, id, *b.Interval); err != nil {
			d.fail(c, err)
			return
		}
	}
	if b.Enabled != nil {
		if m, err = d.Mirrors.SetEnabled(ctx, actor(c), r, id, *b.Enabled); err != nil {
			d.fail(c, err)
			return
		}
	}
	if m == nil {
		if m, err = d.Mirrors.Get(ctx, actor(c), r, id); err != nil {
			d.fail(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, mirrorJSON(m))
}

// mirrorAction wraps the id-only actions (sync, convert, delete, retrust).
func (d *Deps) mirrorAction(do func(c *gin.Context, r *domain.Repo, id string) (*store.MirrorRow, error), status int) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, ok := d.mirrorRepo(c)
		if !ok {
			return
		}
		m, err := do(c, r, c.Param("id"))
		if err != nil {
			d.fail(c, err)
			return
		}
		if m == nil {
			c.Status(status)
			return
		}
		c.JSON(status, mirrorJSON(m))
	}
}

func (d *Deps) adminMirrors(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if limit < 1 || limit > 500 {
		limit = 100
	}
	ms, err := d.Store.Q().ListAllMirrors(c.Request.Context(), c.Query("status"), c.Query("direction"), c.Query("provider"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := make([]gin.H, 0, len(ms))
	for _, m := range ms {
		o := mirrorJSON(m)
		if r, err := d.Store.Q().RepoByID(c.Request.Context(), m.RepoID); err == nil {
			o["repo"] = r.Owner + "/" + r.Name
		}
		out = append(out, o)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "next_cursor": ""})
}

func (d *Deps) mountMirrors(a gin.IRoutes) {
	const p = "/repos/:owner/:name/mirrors"
	a.GET(p, d.listMirrors)
	a.POST(p, d.createMirror)
	a.GET(p+"/:id", d.getMirror)
	a.PATCH(p+"/:id", d.updateMirror)
	a.DELETE(p+"/:id", d.mirrorAction(func(c *gin.Context, r *domain.Repo, id string) (*store.MirrorRow, error) {
		return nil, d.Mirrors.Delete(c.Request.Context(), actor(c), r, id)
	}, http.StatusNoContent))
	a.POST(p+"/:id/sync", d.mirrorAction(func(c *gin.Context, r *domain.Repo, id string) (*store.MirrorRow, error) {
		if err := d.Mirrors.SyncNow(c.Request.Context(), actor(c), r, id); err != nil {
			return nil, err
		}
		return d.Mirrors.Get(c.Request.Context(), actor(c), r, id)
	}, http.StatusAccepted))
	a.POST(p+"/:id/convert", d.mirrorAction(func(c *gin.Context, r *domain.Repo, id string) (*store.MirrorRow, error) {
		return nil, d.Mirrors.Convert(c.Request.Context(), actor(c), r, id)
	}, http.StatusNoContent))
	a.POST(p+"/:id/retrust", d.mirrorAction(func(c *gin.Context, r *domain.Repo, id string) (*store.MirrorRow, error) {
		return d.Mirrors.Retrust(c.Request.Context(), actor(c), r, id)
	}, http.StatusAccepted))
}
