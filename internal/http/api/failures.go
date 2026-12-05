package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/failures"
	"github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// respondFailures writes JSON with an ETag; completed Runs may be cached for a minute.
func respondFailures(c *gin.Context, v any, completed bool) {
	body, err := json.Marshal(v)
	if err != nil {
		Problem(c, http.StatusInternalServerError, "internal", "Internal error", "could not encode response")
		return
	}
	sum := sha256.Sum256(body)
	tag := `"` + hex.EncodeToString(sum[:8]) + `"`
	c.Header("ETag", tag)
	if completed {
		c.Header("Cache-Control", "private, max-age=60")
	} else {
		c.Header("Cache-Control", "private, max-age=0")
	}
	if c.GetHeader("If-None-Match") == tag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func failureFilter(c *gin.Context) (run.FailureFilter, bool) {
	f := run.FailureFilter{Job: c.Query("job"), PathPrefix: c.Query("path"), OnlyNew: c.Query("new") == "true"}
	switch s := c.Query("severity"); s {
	case "", "error", "warning", "note":
		f.MinSeverity = s
	default:
		bad(c)
		return f, false
	}
	if l := c.Query("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 {
			bad(c)
			return f, false
		}
		f.Limit = n
	}
	return f, true
}

// runByRef resolves {n} as a Run number or a Run id inside the Repository.
func (d *Deps) runByRef(c *gin.Context, r *domain.Repo) (*store.Run, bool) {
	if n, err := strconv.Atoi(c.Param("n")); err == nil {
		x, err := d.Store.Q().RunByNumber(c.Request.Context(), r.ID, n)
		if err != nil {
			d.fail(c, err)
			return nil, false
		}
		return x, true
	}
	x, err := d.Store.Q().RunByID(c.Request.Context(), c.Param("n"))
	if err != nil || x.RepoID != r.ID {
		Problem(c, http.StatusNotFound, "run.not_found", "Not found", "run not found")
		return nil, false
	}
	return x, true
}

// runFailures is GET /repos/{o}/{r}/runs/{n}/failures (read access): the merged bundle, JSON or SARIF.
func (d *Deps) runFailures(c *gin.Context) {
	r, ok := d.runsRepo(c)
	if !ok {
		return
	}
	rn, ok := d.runByRef(c, r)
	if !ok {
		return
	}
	f, ok := failureFilter(c)
	if !ok {
		return
	}
	b, err := run.BuildRunBundle(c.Request.Context(), d.Store.Q(), rn, f)
	if err != nil {
		d.fail(c, err)
		return
	}
	completed := rn.Status == store.RunCompleted
	switch c.DefaultQuery("format", "json") {
	case "json":
		respondFailures(c, b, completed)
	case "sarif":
		respondFailures(c, failures.WriteSARIF(b), completed)
	default:
		bad(c)
	}
}

// jobFailures is GET /repos/{o}/{r}/jobs/{id}/failures: one Job's bundle.
func (d *Deps) jobFailures(c *gin.Context) {
	j, rn, r, ok := d.jobTarget(c)
	if !ok {
		return
	}
	if c.Param("owner") != "" && (c.Param("owner") != r.Owner || c.Param("name") != r.Name) {
		Problem(c, http.StatusNotFound, "job.not_found", "Not found", "job not found")
		return
	}
	b, err := run.JobFailureBundle(c.Request.Context(), d.Store.Q(), rn, j)
	if err != nil {
		d.fail(c, err)
		return
	}
	respondFailures(c, b, j.Status == store.JobCompleted)
}

// pullFailures is GET /repos/{o}/{r}/pulls/{n}/failures: findings with a path of the newest Run of each
// Pipeline on the PR head sha (one request per Files page).
func (d *Deps) pullFailures(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 {
		return
	}
	ctx := c.Request.Context()
	q := d.Store.Q()
	i, err := q.IssueByNumber(ctx, r.ID, n)
	if err != nil || i.Kind != "pr" || i.Pull == nil {
		Problem(c, http.StatusNotFound, "pull.not_found", "Not found", "pull request not found")
		return
	}
	sha := i.Pull.HeadSHA
	runs, err := q.RunsOnSHA(ctx, r.ID, sha)
	if err != nil {
		d.fail(c, err)
		return
	}
	type runDoc struct {
		Pipeline string            `json:"pipeline"`
		Number   int               `json:"number"`
		SHA      string            `json:"sha"`
		Status   string            `json:"status"`
		Failures []failures.Entry  `json:"failures"`
		Jobs     map[string]string `json:"jobs"`
	}
	out := []runDoc{}
	prefix := c.Query("path")
	for _, rn := range runs {
		rows, err := q.FailuresOfRuns(ctx, []string{rn.ID}, prefix)
		if err != nil {
			d.fail(c, err)
			return
		}
		doc := runDoc{Pipeline: rn.PipelineStem, Number: rn.Number, SHA: rn.SHA, Status: rn.Status, Failures: []failures.Entry{}, Jobs: map[string]string{}}
		jobs, _ := q.JobsOfRun(ctx, rn.ID)
		for _, j := range jobs {
			doc.Jobs[j.ID] = j.Key
		}
		for _, row := range rows {
			doc.Failures = append(doc.Failures, run.RowEntry(row))
		}
		out = append(out, doc)
	}
	respondFailures(c, gin.H{"sha": sha, "runs": out}, true)
}
