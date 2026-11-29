package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
)

// browseView authorises the request for a Repository and opens its browse view.
func (d *Deps) browseView(c *gin.Context) (*browse.View, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return nil, false
	}
	return d.Browse.Open(r), true
}

// respond writes v as JSON with a content ETag (SPEC §16: GETs carry an ETag).
func respond(c *gin.Context, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		Problem(c, http.StatusInternalServerError, "internal", "Internal error", "could not encode response")
		return
	}
	sum := sha256.Sum256(body)
	tag := `"` + hex.EncodeToString(sum[:8]) + `"`
	c.Header("ETag", tag)
	c.Header("Cache-Control", "private, no-cache")
	if c.GetHeader("If-None-Match") == tag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func diffOpts(c *gin.Context) browse.DiffOptions {
	return browse.DiffOptions{IgnoreWhitespace: c.Query("ignore_ws") == "1", Path: c.Query("path")}
}

func (d *Deps) browseTree(c *gin.Context) {
	if v, ok := d.browseView(c); ok {
		if doc, err := v.Tree(c.Param("rest")); err != nil {
			d.fail(c, err)
		} else {
			respond(c, doc)
		}
	}
}

func (d *Deps) browseBlob(c *gin.Context) {
	if v, ok := d.browseView(c); ok {
		if doc, err := v.Blob(c.Param("rest")); err != nil {
			d.fail(c, err)
		} else {
			respond(c, doc)
		}
	}
}

func (d *Deps) browseBlame(c *gin.Context) {
	if v, ok := d.browseView(c); ok {
		if doc, err := v.Blame(c.Param("rest")); err != nil {
			d.fail(c, err)
		} else {
			respond(c, doc)
		}
	}
}

func (d *Deps) browseFiles(c *gin.Context) {
	if v, ok := d.browseView(c); ok {
		if f, err := v.Files(c.Param("rest")); err != nil {
			d.fail(c, err)
		} else {
			respond(c, gin.H{"files": f})
		}
	}
}

func (d *Deps) browseCommits(c *gin.Context) {
	v, ok := d.browseView(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	f := gitengine.LogFilter{Q: strings.TrimSpace(c.Query("q")), Author: strings.TrimSpace(c.Query("author"))}
	if t, err := time.Parse("2006-01-02", c.Query("since")); err == nil {
		f.Since = t
	}
	if t, err := time.Parse("2006-01-02", c.Query("until")); err == nil {
		f.Until = t.Add(24*time.Hour - time.Second)
	}
	doc, err := v.CommitsFiltered(c.Query("ref"), c.Query("path"), c.Query("cursor"), limit, f)
	if err != nil {
		d.fail(c, err)
		return
	}
	d.addStatuses(c, v.Repo.ID, doc.Items)
	respond(c, doc)
}

func (d *Deps) browseCommit(c *gin.Context) {
	if v, ok := d.browseView(c); ok {
		if doc, err := v.Commit(c.Param("sha"), diffOpts(c)); err != nil {
			d.fail(c, err)
		} else {
			items := []browse.CommitDoc{doc.CommitDoc}
			d.addStatuses(c, v.Repo.ID, items)
			doc.Status = items[0].Status
			respond(c, doc)
		}
	}
}

// addStatuses fills the rolled-up commit status of a page of commits with one query.
func (d *Deps) addStatuses(c *gin.Context, repoID string, items []browse.CommitDoc) {
	shas := make([]string, len(items))
	for i, it := range items {
		shas[i] = it.SHA
	}
	roll, err := d.Store.Q().StatusRollups(c.Request.Context(), repoID, shas)
	if err != nil {
		return // statuses are decoration; never fail the page
	}
	for i := range items {
		items[i].Status = roll[items[i].SHA]
	}
}

func (d *Deps) browseCompare(c *gin.Context) {
	v, ok := d.browseView(c)
	if !ok {
		return
	}
	base, head, found := strings.Cut(strings.Trim(c.Param("range"), "/"), "...")
	if !found || base == "" || head == "" {
		Problem(c, http.StatusUnprocessableEntity, "request.bad_range", "Invalid range", "use <base>...<head>")
		return
	}
	doc, err := v.Compare(base, head, diffOpts(c))
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, doc)
}

func (d *Deps) browseRefs(c *gin.Context) {
	v, ok := d.browseView(c)
	if !ok {
		return
	}
	br, tags, err := v.Refs()
	if err != nil {
		d.fail(c, err)
		return
	}
	switch c.Param("kind") {
	case "branches":
		shas := make([]string, len(br))
		for i, b := range br {
			shas[i] = b.SHA
		}
		if roll, err := d.Store.Q().StatusRollups(c.Request.Context(), v.Repo.ID, shas); err == nil {
			for i := range br {
				br[i].Status = roll[br[i].SHA]
			}
		}
		respond(c, gin.H{"items": nz(br)})
	case "tags":
		respond(c, gin.H{"items": nz(tags)})
	}
}

func nz[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

var rawTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".ico": "image/x-icon", ".bmp": "image/bmp", ".svg": "image/svg+xml",
}

// raw serves file bytes from /{owner}/{repo}/raw/{ref}/{path} (SPEC §21.1):
// nosniff, a sandbox CSP, attachment for anything that could execute (SVG, HTML)
// and plain text for the rest.
func (d *Deps) raw(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("repo"))
	if err != nil {
		c.String(http.StatusNotFound, "not found")
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	f, err := d.Browse.Open(r).Raw(c.Param("rest"))
	if err != nil {
		code := http.StatusNotFound
		if de, ok := err.(*domain.Error); ok && de.Kind == domain.ErrInvalid {
			code = http.StatusUnprocessableEntity
		}
		c.String(code, err.Error())
		return
	}
	ext := strings.ToLower(path.Ext(f.Name))
	ct, known := rawTypes[ext]
	disp := "inline"
	switch {
	case ext == ".svg":
		disp = "attachment"
	case known:
	case isText(f.Content):
		ct = "text/plain; charset=utf-8"
	default:
		ct, disp = "application/octet-stream", "attachment"
	}
	if c.Query("download") == "1" {
		disp = "attachment"
	}
	c.Header("Content-Disposition", disp+`; filename="`+strings.NewReplacer(`"`, "", "\\", "", "\r", "", "\n", "").Replace(f.Name)+`"`)
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-cache")
	c.Data(http.StatusOK, ct, f.Content)
}

func isText(b []byte) bool {
	n := len(b)
	if n > 8000 {
		n = 8000
	}
	for _, x := range b[:n] {
		if x == 0 {
			return false
		}
	}
	return true
}

func (d *Deps) browseArchive(c *gin.Context) {
	v, ok := d.browseView(c)
	if !ok {
		return
	}
	rest := strings.Trim(c.Param("ref"), "/")
	format, typ := "", ""
	switch {
	case strings.HasSuffix(rest, ".tar.gz"):
		rest, format, typ = strings.TrimSuffix(rest, ".tar.gz"), "tar.gz", "application/gzip"
	case strings.HasSuffix(rest, ".zip"):
		rest, format, typ = strings.TrimSuffix(rest, ".zip"), "zip", "application/zip"
	default:
		d.fail(c, domain.Err(domain.ErrInvalid, "archive.format", "archive format must be zip or tar.gz"))
		return
	}
	// Resolve first so an unknown ref answers with a JSON error before any byte is streamed.
	if _, err := v.Resolve(rest); err != nil {
		d.fail(c, err)
		return
	}
	c.Header("Content-Type", typ)
	c.Header("Cache-Control", "private, no-cache")
	var name string
	buf := c.Writer
	name = v.Repo.Name + "-" + strings.ReplaceAll(rest, "/", "-") + "." + format
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	if _, err := v.Archive(rest, format, buf); err != nil && d.Log != nil {
		d.Log.Error("archive failed", "repo", v.Repo.ID, "err", err)
	}
}

func (d *Deps) repoLanguages(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	langs, err := d.Repos.Languages(c.Request.Context(), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"languages": langs})
}

func (d *Deps) repoActivity(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	period := c.DefaultQuery("period", "week")
	rep, err := d.Activity.Get(c.Request.Context(), r, period)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rep)
}
