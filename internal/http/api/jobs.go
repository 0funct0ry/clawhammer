package api

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/http/sse"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// jobTarget loads a Job and its Run after the read-access check; anything unreadable is a 404.
func (d *Deps) jobTarget(c *gin.Context) (*store.Job, *store.Run, *domain.Repo, bool) {
	ctx := c.Request.Context()
	notFound := func() { Problem(c, http.StatusNotFound, "job.not_found", "Not found", "job not found") }
	q := d.Store.Q()
	j, err := q.JobByID(ctx, c.Param("id"))
	if err != nil {
		notFound()
		return nil, nil, nil, false
	}
	run, err := q.RunByID(ctx, j.RunID)
	if err != nil {
		notFound()
		return nil, nil, nil, false
	}
	r, err := q.RepoByID(ctx, run.RepoID)
	if err != nil || !d.Repos.Access.Can(ctx, actor(c), r, access.Read) {
		notFound()
		return nil, nil, nil, false
	}
	if f, err := q.RepoFeaturesFor(ctx, r.ID); err != nil || !f.Pipelines {
		notFound()
		return nil, nil, nil, false
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return nil, nil, nil, false
	}
	return j, run, r, true
}

func (d *Deps) getJob(c *gin.Context) {
	j, run, _, ok := d.jobTarget(c)
	if !ok {
		return
	}
	steps, err := d.Store.Q().StepsOfJob(c.Request.Context(), j.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	expired := false
	if j.Status == store.JobCompleted && j.LogLines > 0 {
		has, _ := d.Store.Q().JobHasSegments(c.Request.Context(), j.ID)
		expired = !has
	}
	var caches []any
	if js, err := d.Store.Q().JobCacheResults(c.Request.Context(), j.ID); err == nil {
		_ = json.Unmarshal([]byte(js), &caches)
	}
	if caches == nil {
		caches = []any{}
	}
	respond(c, gin.H{"job": toJob(j, steps), "run_number": run.Number, "attempt": j.Attempt, "log_lines": j.LogLines,
		"log_truncated": j.LogTruncated, "logs_expired": expired, "cache_results": caches})
}

func attemptOf(c *gin.Context, j *store.Job) int {
	if a, err := strconv.Atoi(c.Query("attempt")); err == nil && a > 0 {
		return a
	}
	return j.Attempt
}

// jobLogs serves the JSON page, or the SSE stream with ?follow=1.
func (d *Deps) jobLogs(c *gin.Context) {
	j, _, _, ok := d.jobTarget(c)
	if !ok {
		return
	}
	attempt := attemptOf(c, j)
	after, _ := strconv.Atoi(c.Query("after"))
	if c.Query("follow") != "" {
		if h := c.GetHeader("Last-Event-ID"); h != "" {
			if n, err := strconv.Atoi(h); err == nil {
				after = n
			}
		}
		d.followLogs(c, j, attempt, after)
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 || limit > 5000 {
		limit = 1000
	}
	lines, err := d.Logs.Read(c.Request.Context(), j.ID, attempt, after, limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	cur, _ := d.Store.Q().JobByID(c.Request.Context(), j.ID)
	next := after
	if len(lines) > 0 {
		next = lines[len(lines)-1].N
	}
	if lines == nil {
		lines = []logs.Line{}
	}
	c.JSON(http.StatusOK, gin.H{"lines": lines, "next": next, "complete": cur != nil && cur.Status == store.JobCompleted && len(lines) < limit})
}

func (d *Deps) followLogs(c *gin.Context, j *store.Job, attempt, after int) {
	ctx := c.Request.Context()
	release, ok := d.SSE.Acquire()
	if !ok {
		Problem(c, http.StatusServiceUnavailable, "sse.too_many", "Too many streams", "the server is at its limit of live streams; retry shortly")
		return
	}
	defer release()
	var ch <-chan logs.Event
	if j.Status != store.JobCompleted {
		var cancel func()
		ch, cancel = d.Logs.Subscribe(j.ID, attempt)
		defer cancel()
		if cur, err := d.Store.Q().JobByID(ctx, j.ID); err == nil && cur.Status == store.JobCompleted {
			cancel()
			ch, j = nil, cur
		}
	}
	w, ok := sse.New(c.Writer)
	if !ok {
		return
	}
	last := after
	end := func() {
		cur, err := d.Store.Q().JobByID(ctx, j.ID)
		if err == nil {
			_ = w.Event("", "end", gin.H{"status": cur.Status, "conclusion": cur.Conclusion})
		}
	}
	// replay what is stored, then continue live
	for {
		ls, err := d.Logs.Read(ctx, j.ID, attempt, last, 1000)
		if err != nil || len(ls) == 0 {
			break
		}
		for _, l := range ls {
			_ = w.Event(strconv.Itoa(l.N), "line", l)
			last = l.N
		}
	}
	if ch == nil {
		end()
		return
	}
	hb := time.NewTicker(sse.HeartbeatEvery * time.Second)
	defer hb.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-hb.C:
			if w.Heartbeat() != nil {
				return
			}
		case e, open := <-ch:
			if !open {
				if cur, err := d.Store.Q().JobByID(ctx, j.ID); err == nil && cur.Status == store.JobCompleted {
					end()
				}
				return
			}
			switch e.Kind {
			case "line":
				if e.Line.N > last {
					_ = w.Event(strconv.Itoa(e.Line.N), "line", e.Line)
					last = e.Line.N
				}
			case "attempt":
				last = 0
				_ = w.Event("", "attempt", e.Data)
			case "step":
				_ = w.Event("", "step", e.Data)
			case "end":
				_ = w.Event("", "end", e.Data)
				return
			}
		}
	}
}

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(\x07|\x1b\\\\)|\x1b[@-Z\\\\-_]")

// jobLogsTxt serves the plain-text log: ANSI stripped unless ?ansi=1, Steps separated by ##[group] lines.
func (d *Deps) jobLogsTxt(c *gin.Context) {
	j, _, _, ok := d.jobTarget(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	steps, _ := d.Store.Q().StepsOfJob(ctx, j.ID)
	names := map[int]string{-1: "Set up job", -2: "Service logs"}
	for _, s := range steps {
		names[s.Idx] = s.Name
	}
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.Status(http.StatusOK)
	bw := bufio.NewWriter(c.Writer)
	defer bw.Flush()
	attempt, after, cur := attemptOf(c, j), 0, -1<<31
	keep := c.Query("ansi") == "1"
	for {
		ls, err := d.Logs.Read(ctx, j.ID, attempt, after, 1000)
		if err != nil || len(ls) == 0 {
			return
		}
		for _, l := range ls {
			if l.Step != cur {
				cur = l.Step
				bw.WriteString("##[group]" + names[l.Step] + "\n")
			}
			t := l.Text
			if !keep {
				t = ansiRE.ReplaceAllString(t, "")
			}
			bw.WriteString(strings.TrimRight(t, "\n") + "\n")
			after = l.N
		}
	}
}

var _ = context.Background
