package api

import (
	"net/http"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/archive"
	"github.com/gin-gonic/gin"
)

// archiveDownload serves GET|HEAD /{owner}/{repo}/archive/{ref}.{zip|tar.gz} and the API twin
// (M17 R5): resolve tag, then branch, then full SHA; build or reuse the cached, deterministic archive.
func (d *Deps) archiveDownload(c *gin.Context) {
	ctx := c.Request.Context()
	name := c.Param("name")
	if name == "" {
		name = c.Param("repo")
	}
	r, err := d.Repos.Get(ctx, actor(c), c.Param("owner"), name)
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	rest := strings.Trim(c.Param("ref"), "/")
	format, typ := "", ""
	switch {
	case strings.HasSuffix(rest, ".tar.gz"):
		rest, format, typ = strings.TrimSuffix(rest, ".tar.gz"), archive.TarGz, "application/gzip"
	case strings.HasSuffix(rest, ".zip"):
		rest, format, typ = strings.TrimSuffix(rest, ".zip"), archive.Zip, "application/zip"
	default:
		d.fail(c, domain.Err(domain.ErrInvalid, "archive.format", "archive format must be zip or tar.gz"))
		return
	}
	t, err := d.Archives.Resolve(r, rest)
	if err != nil {
		d.fail(c, err)
		return
	}
	row, err := d.Archives.Ensure(ctx, r, t, format, false)
	if err != nil {
		d.fail(c, err)
		return
	}
	cc := "private, no-cache"
	switch {
	case r.Visibility != domain.VisPublic:
	case t.Immutable():
		cc = "public, max-age=31536000, immutable"
	default:
		cc = "no-cache"
	}
	serveBlob(ctx, c, blobResponse{Store: d.Archives.Blobs, Key: row.BlobKey, Size: row.Size, ETag: row.SHA256,
		Filename: t.Filename(format), ContentType: typ, CacheControl: cc})
}

var _ = http.StatusOK
