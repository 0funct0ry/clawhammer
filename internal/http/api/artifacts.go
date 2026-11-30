package api

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type artifactJSON struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	JobID     string     `json:"job_id"`
	JobKey    string     `json:"job_key"`
	Size      int64      `json:"size"`
	FileCount int        `json:"file_count"`
	SHA256    string     `json:"sha256"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// listArtifacts is GET /repos/{o}/{r}/runs/{n}/artifacts (anyone who can read the Repository).
func (d *Deps) listArtifacts(c *gin.Context) {
	r, ok := d.runsRepo(c)
	if !ok {
		return
	}
	run, ok := d.runOf(c, r)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := d.Store.Q().ArtifactsOfRun(ctx, run.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	keys := map[string]string{}
	if jobs, err := d.Store.Q().JobsOfRun(ctx, run.ID); err == nil {
		for _, j := range jobs {
			keys[j.ID] = j.Key
		}
	}
	out := make([]artifactJSON, 0, len(rows))
	for _, a := range rows {
		out = append(out, artifactJSON{ID: a.ID, Name: a.Name, JobID: a.JobID, JobKey: keys[a.JobID], Size: a.Size, FileCount: a.FileCount, SHA256: a.SHA256, Status: a.Status, ExpiresAt: a.ExpiresAt, CreatedAt: a.CreatedAt})
	}
	respond(c, gin.H{"artifacts": out})
}

// downloadArtifact is GET /artifacts/{id}/download: needs a signed-in User or token with read
// access to the Repository (anything else, including a private Repository, is a 404). The body is
// streamed through the server, or answered with a 302 to a presigned URL when configured.
func (d *Deps) downloadArtifact(c *gin.Context) {
	ctx := c.Request.Context()
	nf := func() { Problem(c, http.StatusNotFound, "artifact.not_found", "Not found", "artifact not found") }
	a, err := d.Store.Q().ArtifactByID(ctx, c.Param("id"))
	if err != nil {
		nf()
		return
	}
	r, err := d.Store.Q().RepoByID(ctx, a.RepoID)
	if err != nil || actor(c) == nil || !d.Repos.Access.Can(ctx, actor(c), r, access.Read) {
		nf()
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	if a.Status != store.ArtifactAvailable || d.Backend == nil || d.Backend.Blobs == nil {
		Problem(c, http.StatusGone, "artifact.expired", "Gone", "this artifact has expired")
		return
	}
	if d.RedirectDownloads {
		if u, err := d.Backend.Blobs.Presign(ctx, http.MethodGet, a.BlobKey, 5*time.Minute); err == nil {
			c.Redirect(http.StatusFound, u)
			return
		}
	}
	rc, err := d.Backend.Blobs.Open(ctx, a.BlobKey, 0, -1)
	if err == blob.ErrNotFound {
		Problem(c, http.StatusGone, "artifact.expired", "Gone", "this artifact is no longer stored")
		return
	}
	if err != nil {
		d.fail(c, err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", "application/zstd")
	c.Header("Content-Disposition", `attachment; filename="`+run.SanitizeName(a.Name)+`.tar.zst"`)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Length", strconv.FormatInt(a.Size, 10))
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

type cacheJSON struct {
	ID         string    `json:"id"`
	Key        string    `json:"key"`
	Scope      string    `json:"scope"`
	Size       int64     `json:"size"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
}

func (d *Deps) cacheRepo(c *gin.Context) (*domain.Repo, bool) {
	r, ok := d.runsRepo(c)
	if !ok || !scopeOK(c, domain.ScopePipelines, r.ID) {
		return nil, false
	}
	if !d.Repos.Access.Can(c.Request.Context(), actor(c), r, access.Admin) {
		d.fail(c, domain.Err(domain.ErrDenied, "access.denied", "admin access is required"))
		return nil, false
	}
	return r, true
}

// listCaches is GET /repos/{o}/{r}/caches (admin), with the usage against the quota.
func (d *Deps) listCaches(c *gin.Context) {
	r, ok := d.cacheRepo(c)
	if !ok {
		return
	}
	rows, err := d.Store.Q().ListCaches(c.Request.Context(), r.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := make([]cacheJSON, 0, len(rows))
	var used int64
	for _, x := range rows {
		used += x.Size
		out = append(out, cacheJSON{ID: x.ID, Key: x.Key, Scope: x.Scope, Size: x.Size, CreatedAt: x.CreatedAt, LastUsedAt: x.LastUsedAt})
	}
	quota := int64(0)
	if d.Backend != nil {
		quota = d.Backend.Limits.CacheQuota
		if quota == 0 {
			quota = run.DefaultCILimits().CacheQuota
		}
	}
	respond(c, gin.H{"caches": out, "used_bytes": used, "quota_bytes": quota})
}

// deleteCache is DELETE /repos/{o}/{r}/caches/{id} (admin).
func (d *Deps) deleteCache(c *gin.Context) {
	r, ok := d.cacheRepo(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	row, err := d.Store.Q().CacheByID(ctx, r.ID, c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	d.removeCache(c, row)
	c.Status(http.StatusNoContent)
}

// deleteAllCaches is DELETE /repos/{o}/{r}/caches (admin).
func (d *Deps) deleteAllCaches(c *gin.Context) {
	r, ok := d.cacheRepo(c)
	if !ok {
		return
	}
	rows, err := d.Store.Q().ListCaches(c.Request.Context(), r.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	for _, x := range rows {
		d.removeCache(c, x)
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) removeCache(c *gin.Context, row *store.CacheRow) {
	ctx := c.Request.Context()
	if d.Backend != nil && d.Backend.Blobs != nil {
		_ = d.Backend.Blobs.Delete(ctx, row.BlobKey)
	}
	_ = d.Store.Q().DeleteCacheRow(ctx, row.ID)
}
