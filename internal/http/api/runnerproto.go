package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/service/runners"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ProtocolHeader carries the Runner protocol version on every /runner request.
const ProtocolHeader = "X-Clawhammer-Protocol"

const runnerKey = "cwh.runner"

// protocolGate answers 426 to a Runner that speaks another protocol version.
func protocolGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader(ProtocolHeader) != strconv.Itoa(proto.Version) {
			c.Header("Upgrade", "clawhammer-runner/"+strconv.Itoa(proto.Version))
			Problem(c, http.StatusUpgradeRequired, "runner.protocol_unsupported", "Upgrade required", "this server speaks Runner protocol "+strconv.Itoa(proto.Version)+"; update the Runner")
			c.Abort()
			return
		}
		c.Next()
	}
}

// runnerAuth resolves the bearer token (cwr_…) to a Runner.
func (d *Deps) runnerAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		r, err := d.RunnerSvc.Authenticate(c.Request.Context(), tok)
		if err != nil {
			c.Header("WWW-Authenticate", `Bearer realm="clawhammer-runner"`)
			Problem(c, http.StatusUnauthorized, "runner.token_invalid", "Unauthorized", "invalid Runner token")
			c.Abort()
			return
		}
		c.Set(runnerKey, r)
		c.Next()
	}
}

func runnerOf(c *gin.Context) *store.RunnerRow {
	r, _ := c.Get(runnerKey)
	x, _ := r.(*store.RunnerRow)
	return x
}

// runnerJob loads a Job and checks that the authenticated Runner claimed it; anything else is a 404.
func (d *Deps) runnerJob(c *gin.Context) (*store.Job, *store.Run, bool) {
	ctx := c.Request.Context()
	rn := runnerOf(c)
	j, err := d.Store.Q().JobByID(ctx, c.Param("id"))
	if err != nil || j.RunnerID != rn.ID {
		Problem(c, http.StatusNotFound, "job.not_found", "Not found", "job not found")
		return nil, nil, false
	}
	run, err := d.Store.Q().RunByID(ctx, j.RunID)
	if err != nil {
		Problem(c, http.StatusNotFound, "job.not_found", "Not found", "job not found")
		return nil, nil, false
	}
	return j, run, true
}

type registerReq struct {
	Token          string   `json:"token"`
	Name           string   `json:"name"`
	Labels         []string `json:"labels"`
	Version        string   `json:"version"`
	OS             string   `json:"os"`
	Arch           string   `json:"arch"`
	MaxConcurrency int      `json:"max_concurrency"`
	AllowShell     bool     `json:"allow_shell"`
	Executor       string   `json:"executor"`
	Protocol       int      `json:"protocol"`
}

// runnerRegister is POST /runner/register: consumes a registration token and returns the Runner token (once).
func (d *Deps) runnerRegister(c *gin.Context) {
	var req registerReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, tok, err := d.RunnerSvc.Register(c.Request.Context(), req.Token, runners.RegisterInput{Name: req.Name, Executor: req.Executor, Version: req.Version, OS: req.OS, Arch: req.Arch,
		Labels: req.Labels, MaxConcurrency: req.MaxConcurrency, Protocol: req.Protocol, AllowShell: req.AllowShell})
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, gin.H{"runner_id": r.ID, "runner_token": tok, "name": r.Name, "scope": r.Scope, "server_protocol": proto.Version})
}

type claimReq struct {
	Status         string   `json:"status"`
	StatusDetail   string   `json:"status_detail"`
	Labels         []string `json:"labels"`
	Version        string   `json:"version"`
	Executor       string   `json:"executor"`
	AllowShell     bool     `json:"allow_shell"`
	MaxConcurrency int      `json:"max_concurrency"`
	OS             string   `json:"os"`
	Arch           string   `json:"arch"`
}

// runnerClaim is POST /runner/claim: a long poll (≤ 30 s). The body refreshes the Runner's reported
// state; with ?idle=1 only the refresh happens (how an unavailable Runner reports in).
func (d *Deps) runnerClaim(c *gin.Context) {
	ctx := c.Request.Context()
	rn := runnerOf(c)
	var req claimReq
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if err := d.RunnerSvc.Refresh(ctx, rn, runners.RefreshInput{Status: req.Status, Detail: req.StatusDetail, Version: req.Version, Labels: req.Labels, Executor: req.Executor,
		AllowShell: req.AllowShell, MaxConcurrency: req.MaxConcurrency, OS: req.OS, Arch: req.Arch}); err != nil {
		d.fail(c, err)
		return
	}
	if c.Query("idle") == "1" {
		c.Status(http.StatusNoContent)
		return
	}
	wait := 25 * time.Second
	if n, err := strconv.Atoi(c.Query("wait")); err == nil && n >= 0 && n <= 30 {
		wait = time.Duration(n) * time.Second
	}
	p, err := d.Backend.Claim(ctx, rn.ID, wait)
	if err != nil {
		if ctx.Err() != nil {
			return // the Runner went away
		}
		d.fail(c, err)
		return
	}
	if p == nil {
		c.Status(http.StatusNoContent)
		return
	}
	respond(c, p)
}

func (d *Deps) runnerStart(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	var req struct {
		TimeoutMS int64 `json:"timeout_ms"`
	}
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if err := d.Backend.Start(c.Request.Context(), j.ID, time.Duration(req.TimeoutMS)*time.Millisecond); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerHeartbeat(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	cancel, err := d.Backend.Heartbeat(c.Request.Context(), j.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, gin.H{"cancel": cancel})
}

// runnerLogs is POST /runner/jobs/{id}/logs: NDJSON of LogLine, at most 64 KiB per batch; the server masks.
func (d *Deps) runnerLogs(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10))
	if err != nil {
		Problem(c, http.StatusRequestEntityTooLarge, "too_large", "Payload too large", "a log batch is limited to 64 KiB")
		return
	}
	var batch []proto.LogLine
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64<<10), 64<<10)
	for sc.Scan() {
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var l proto.LogLine
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			bad(c)
			return
		}
		batch = append(batch, l)
	}
	attempt, _ := strconv.Atoi(c.Query("attempt"))
	if attempt < 1 {
		attempt = j.Attempt
	}
	if err := d.Backend.AppendLogs(c.Request.Context(), j.ID, attempt, batch); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerStep(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	var u proto.StepUpdate
	idx, err := strconv.Atoi(c.Param("idx"))
	if err != nil || c.ShouldBindJSON(&u) != nil {
		bad(c)
		return
	}
	u.Idx = idx
	if err := d.Backend.StepUpdate(c.Request.Context(), j.ID, u); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerComplete(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	var res proto.Result
	if c.ShouldBindJSON(&res) != nil {
		bad(c)
		return
	}
	if err := d.Backend.Complete(c.Request.Context(), j.ID, res); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerArtifact(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	var a proto.ArtifactReport
	if c.ShouldBindJSON(&a) != nil {
		bad(c)
		return
	}
	if err := d.Backend.ReportArtifact(c.Request.Context(), j.ID, a); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerReports(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<20)
	var files []proto.ReportFile
	if c.ShouldBindJSON(&files) != nil {
		bad(c)
		return
	}
	if err := d.Backend.ReportFiles(c.Request.Context(), j.ID, files); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerCacheCommit(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	var cc proto.CacheCommit
	if c.ShouldBindJSON(&cc) != nil {
		bad(c)
		return
	}
	if err := d.Backend.CommitCache(c.Request.Context(), j.ID, cc); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) runnerCacheResults(c *gin.Context) {
	j, _, ok := d.runnerJob(c)
	if !ok {
		return
	}
	var rs []proto.CacheResult
	if c.ShouldBindJSON(&rs) != nil {
		bad(c)
		return
	}
	if err := d.Backend.SetCacheResults(c.Request.Context(), j.ID, rs); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// blobKey validates the object key of a Runner's blob request: a Runner may touch only its own
// Job's Artifact objects and its Repository's cache objects (never another Repository's).
func (d *Deps) blobKey(c *gin.Context, j *store.Job, run *store.Run, write bool) (string, bool) {
	key := c.Query("key")
	okArt := strings.HasPrefix(key, "artifacts/"+run.ID+"/"+j.ID+"/")
	okCache := strings.HasPrefix(key, "caches/"+run.RepoID+"/")
	if key == "" || strings.Contains(key, "..") || (!okCache && (!write || !okArt)) {
		Problem(c, http.StatusForbidden, "runner.blob_key", "Forbidden", "this object key is not available to this Job")
		return "", false
	}
	if j.Status != store.JobClaimed && j.Status != store.JobRunning {
		d.fail(c, domain.Err(domain.ErrConflict, "job.not_active", "the Job is not active"))
		return "", false
	}
	if d.Backend == nil || d.Backend.Blobs == nil {
		Problem(c, http.StatusServiceUnavailable, "storage.unavailable", "Unavailable", "no blob store")
		return "", false
	}
	return key, true
}

// runnerBlobPut is PUT /runner/jobs/{id}/blob?key= : streams an Artifact or cache object into the blob store.
func (d *Deps) runnerBlobPut(c *gin.Context) {
	j, run, ok := d.runnerJob(c)
	if !ok {
		return
	}
	key, ok := d.blobKey(c, j, run, true)
	if !ok {
		return
	}
	lim := d.Backend.Limits.MaxArtifactBytes
	if d.Backend.Limits.MaxCacheBytes > lim {
		lim = d.Backend.Limits.MaxCacheBytes
	}
	if lim <= 0 {
		lim = 1 << 30
	}
	n, err := d.Backend.Blobs.PutStream(c.Request.Context(), key, http.MaxBytesReader(c.Writer, c.Request.Body, lim+(1<<20)), -1)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			Problem(c, http.StatusRequestEntityTooLarge, "too_large", "Payload too large", "the object is too large")
			return
		}
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"size": n})
}

// runnerBlobGet is GET /runner/jobs/{id}/blob?key= : streams a cache object to the Runner.
func (d *Deps) runnerBlobGet(c *gin.Context) {
	j, run, ok := d.runnerJob(c)
	if !ok {
		return
	}
	key, ok := d.blobKey(c, j, run, false)
	if !ok {
		return
	}
	rc, err := d.Backend.Blobs.Open(c.Request.Context(), key, 0, -1)
	if errors.Is(err, blob.ErrNotFound) {
		Problem(c, http.StatusNotFound, "blob.not_found", "Not found", "object not found")
		return
	}
	if err != nil {
		d.fail(c, err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", "application/octet-stream")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

// runnerBlobDelete is DELETE /runner/jobs/{id}/blob?key= (cleanup of an object the Runner could not register).
func (d *Deps) runnerBlobDelete(c *gin.Context) {
	j, run, ok := d.runnerJob(c)
	if !ok {
		return
	}
	key, ok := d.blobKey(c, j, run, true)
	if !ok {
		return
	}
	if err := d.Backend.Blobs.Delete(c.Request.Context(), key); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// mountRunnerProtocol registers /api/v1/runner/*.
func (d *Deps) mountRunnerProtocol(g *gin.RouterGroup) {
	r := g.Group("/runner", protocolGate())
	r.POST("/register", d.runnerRegister)
	a := r.Group("", d.runnerAuth())
	a.POST("/claim", d.runnerClaim)
	a.POST("/jobs/:id/start", d.runnerStart)
	a.POST("/jobs/:id/heartbeat", d.runnerHeartbeat)
	a.POST("/jobs/:id/logs", d.runnerLogs)
	a.POST("/jobs/:id/steps/:idx", d.runnerStep)
	a.POST("/jobs/:id/artifacts", d.runnerArtifact)
	a.POST("/jobs/:id/reports", d.runnerReports)
	a.POST("/jobs/:id/cache/commit", d.runnerCacheCommit)
	a.POST("/jobs/:id/cache/results", d.runnerCacheResults)
	a.PUT("/jobs/:id/blob", d.runnerBlobPut)
	a.GET("/jobs/:id/blob", d.runnerBlobGet)
	a.DELETE("/jobs/:id/blob", d.runnerBlobDelete)
	a.POST("/jobs/:id/complete", d.runnerComplete)
}
