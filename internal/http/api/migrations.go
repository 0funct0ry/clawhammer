package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/service/migration"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// raw embeds a stored JSON column as JSON, falling back to null.
func raw(s string) json.RawMessage {
	if s == "" || !json.Valid([]byte(s)) {
		return json.RawMessage("null")
	}
	return json.RawMessage(s)
}

// migrationJSON never includes the credential: only whether a token was supplied.
func migrationJSON(m *store.MigrationRow) gin.H {
	return gin.H{"id": m.ID, "repo_id": m.RepoID, "provider": m.Provider, "source_url": m.SourceURL, "source_owner": m.SourceOwner,
		"source_name": m.SourceName, "items": raw(m.Items), "as_mirror": m.AsMirror, "sync_metadata": m.SyncMetadata, "interval": m.MirrorInterval,
		"visibility": m.Visibility, "status": m.Status, "phase": m.Phase, "progress": raw(m.Progress), "warnings": raw(m.Warnings),
		"warning_count": m.WarningCount, "error": m.Error, "token_login": m.TokenLogin, "has_credential": m.CredentialSecretID != "",
		"created_at": m.CreatedAt, "started_at": m.StartedAt, "finished_at": m.FinishedAt}
}

type migrationBody struct {
	Provider     string            `json:"provider"`
	URL          string            `json:"url"`
	Token        string            `json:"token"`
	Username     string            `json:"username"`
	Owner        string            `json:"owner"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Visibility   string            `json:"visibility"`
	Items        []string          `json:"items"`
	AsMirror     bool              `json:"as_mirror"`
	Interval     int               `json:"interval"`
	SyncMetadata bool              `json:"sync_metadata"`
	Authors      map[string]string `json:"authors"`
}

func (d *Deps) migrationsReady(c *gin.Context) bool {
	if d.Migrations == nil || !scopeOK(c, domain.ScopeRepoAdmin, "") {
		if d.Migrations == nil {
			Problem(c, http.StatusNotFound, "migration.disabled", "Migrations are disabled", "migrations.enabled is false on this server")
		}
		return false
	}
	return true
}

func previewJSON(p *provider.Preview) gin.H {
	return gin.H{"name": p.Info.Name, "description": p.Info.Description, "default_branch": p.Info.DefaultBranch, "private": p.Info.Private,
		"size_kb": p.Info.SizeKB, "web_url": p.Info.WebURL, "token_login": p.TokenLogin, "rate_remaining": p.RateRemaining, "warnings": p.Warnings,
		"counts": gin.H{"labels": p.Counts.Labels, "milestones": p.Counts.Milestones, "issues": p.Counts.Issues, "pull_requests": p.Counts.PullRequests, "releases": p.Counts.Releases}}
}

func (d *Deps) previewMigration(c *gin.Context) {
	var b migrationBody
	if c.ShouldBindJSON(&b) != nil {
		bad(c)
		return
	}
	if !d.migrationsReady(c) {
		return
	}
	p, err := d.Migrations.Preview(c.Request.Context(), actor(c), migration.PreviewParams{Provider: b.Provider, URL: b.URL, Token: b.Token})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, previewJSON(p))
}

func (d *Deps) startMigration(c *gin.Context) {
	var b migrationBody
	if c.ShouldBindJSON(&b) != nil {
		bad(c)
		return
	}
	if !d.migrationsReady(c) {
		return
	}
	m, r, err := d.Migrations.Start(c.Request.Context(), actor(c), migration.StartParams{
		PreviewParams: migration.PreviewParams{Provider: b.Provider, URL: b.URL, Token: b.Token}, Username: b.Username, Owner: b.Owner, Name: b.Name,
		Description: b.Description, Visibility: b.Visibility, Items: b.Items, AsMirror: b.AsMirror, Interval: b.Interval, SyncMetadata: b.SyncMetadata, Authors: b.Authors})
	if err != nil {
		d.fail(c, err)
		return
	}
	out := migrationJSON(m)
	out["repo"] = gin.H{"owner": r.Owner, "name": r.Name}
	c.JSON(http.StatusAccepted, out)
}

func (d *Deps) listMigrations(c *gin.Context) {
	if !d.migrationsReady(c) {
		return
	}
	ms, err := d.Migrations.List(c.Request.Context(), actor(c), c.Query("all") == "true")
	if err != nil {
		d.fail(c, err)
		return
	}
	out := make([]gin.H, 0, len(ms))
	for _, m := range ms {
		out = append(out, migrationJSON(m))
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "next_cursor": ""})
}

func (d *Deps) getMigration(c *gin.Context) {
	if !d.migrationsReady(c) {
		return
	}
	m, err := d.Migrations.Get(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, migrationJSON(m))
}

func (d *Deps) repoMigration(c *gin.Context) {
	if !d.migrationsReady(c) {
		return
	}
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	m, err := d.Migrations.ForRepo(c.Request.Context(), actor(c), r.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, migrationJSON(m))
}

func (d *Deps) cancelMigration(c *gin.Context) {
	var b struct {
		DeleteRepo bool `json:"delete_repo"`
	}
	_ = c.ShouldBindJSON(&b)
	if !d.migrationsReady(c) {
		return
	}
	if err := d.Migrations.Cancel(c.Request.Context(), actor(c), c.Param("id"), b.DeleteRepo); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) retryMigration(c *gin.Context) {
	if !d.migrationsReady(c) {
		return
	}
	m, err := d.Migrations.Retry(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, migrationJSON(m))
}

func (d *Deps) deleteMigration(c *gin.Context) {
	if !d.migrationsReady(c) {
		return
	}
	if err := d.Migrations.DeleteRecord(c.Request.Context(), actor(c), c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) mountMigrations(a gin.IRoutes) {
	a.POST("/migrations/preview", d.previewMigration)
	a.POST("/migrations", d.startMigration)
	a.GET("/migrations", d.listMigrations)
	a.GET("/migrations/:id", d.getMigration)
	a.POST("/migrations/:id/cancel", d.cancelMigration)
	a.POST("/migrations/:id/retry", d.retryMigration)
	a.DELETE("/migrations/:id", d.deleteMigration)
	a.GET("/repos/:owner/:name/migration", d.repoMigration)
}
