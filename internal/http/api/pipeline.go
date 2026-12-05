package api

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/schema"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	"github.com/0funct0ry/clawhammer/internal/store"
)

var schemaETag = func() string {
	h := sha256.Sum256(schema.JSON)
	return `"` + hex.EncodeToString(h[:8]) + `"`
}()

// pipelineSchema serves the embedded Pipeline JSON Schema (anonymous).
func pipelineSchema(c *gin.Context) {
	c.Header("ETag", schemaETag)
	c.Header("Cache-Control", "public, max-age=3600")
	if c.GetHeader("If-None-Match") == schemaETag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, "application/schema+json", schema.JSON)
}

// validateLimiter is a small per-actor token bucket: 30 validations per minute.
var validateLimiter = struct {
	sync.Mutex
	m map[string]*bucket
}{m: map[string]*bucket{}}

type bucket struct {
	tokens float64
	last   time.Time
}

func allowValidate(who string, now time.Time) bool {
	l := &validateLimiter
	l.Lock()
	defer l.Unlock()
	b := l.m[who]
	if b == nil {
		if len(l.m) > 10000 {
			l.m = map[string]*bucket{}
		}
		b = &bucket{tokens: 30, last: now}
		l.m[who] = b
	}
	b.tokens = math.Min(30, b.tokens+now.Sub(b.last).Seconds()*0.5)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

type validateReq struct {
	Files []validate.File `json:"files"`
}

// validatePipelines validates up to 16 files without touching any Repository.
func (d *Deps) validatePipelines(c *gin.Context) {
	if !scopeOK(c, domain.ScopeRepoRead, "") {
		return
	}
	var req validateReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if len(req.Files) == 0 || len(req.Files) > 16 {
		Problem(c, http.StatusUnprocessableEntity, "pipeline.validate.files", "Invalid request", "send between 1 and 16 files")
		return
	}
	total := 0
	for _, f := range req.Files {
		total += len(f.Content)
		if len(f.Content) > 256<<10 {
			Problem(c, http.StatusRequestEntityTooLarge, "pipeline.validate.too_large", "Too large", f.Path+" is larger than 256 KiB")
			return
		}
	}
	if total > 1<<20 {
		Problem(c, http.StatusRequestEntityTooLarge, "pipeline.validate.too_large", "Too large", "total content exceeds 1 MiB")
		return
	}
	if !allowValidate(actor(c).ID, time.Now()) {
		c.Header("Retry-After", "2")
		Problem(c, http.StatusTooManyRequests, "rate_limited", "Too many requests", "slow down")
		return
	}
	c.JSON(http.StatusOK, gin.H{"files": validate.Files(req.Files)})
}

// pipelineRepo loads the Repository for the caller with read access and a read-scoped token.
func (d *Deps) pipelineRepo(c *gin.Context) (*domain.Repo, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return nil, false
	}
	return r, true
}

func (d *Deps) listPipelines(c *gin.Context) {
	r, ok := d.pipelineRepo(c)
	if !ok {
		return
	}
	out, err := d.Pipelines.List(c.Request.Context(), r, c.Query("ref"))
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, gin.H{"pipelines": out})
}

func (d *Deps) getPipeline(c *gin.Context) {
	r, ok := d.pipelineRepo(c)
	if !ok {
		return
	}
	det, _, err := d.Pipelines.Get(c.Request.Context(), r, c.Query("ref"), c.Param("stem"))
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, det)
}

func (d *Deps) planPipeline(c *gin.Context) {
	var req pipelinesvc.PlanRequest
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.pipelineRepo(c)
	if !ok {
		return
	}
	pl, ierrs, err := d.Pipelines.Plan(c.Request.Context(), r, c.Query("ref"), c.Param("stem"), req, d.ServerURL)
	if err != nil {
		d.fail(c, err)
		return
	}
	if len(ierrs) > 0 {
		Problem(c, http.StatusUnprocessableEntity, ierrs[0].Code, "Invalid input", ierrs[0].Msg)
		return
	}
	c.JSON(http.StatusOK, pl)
}

// commitStatuses returns the latest status per context and the rolled-up state of a commit.
func (d *Deps) commitStatuses(c *gin.Context) {
	r, ok := d.pipelineRepo(c)
	if !ok {
		return
	}
	sha := c.Param("sha")
	if full, _, err := d.Repos.Engine.Reader(r.OwnerID, r.ID).ResolveRev(sha); err == nil && full != "" {
		sha = full
	}
	list, err := d.Store.Q().LatestStatuses(c.Request.Context(), r.ID, sha)
	if err != nil {
		d.fail(c, err)
		return
	}
	states := make([]string, len(list))
	for i, s := range list {
		states[i] = s.State
	}
	out := gin.H{"sha": sha, "statuses": list}
	if st := store.Rollup(states); st != "" {
		out["state"] = st
	}
	respond(c, out)
}
