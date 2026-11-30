package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// runJSON is the wire form of a Run.
type runJSON struct {
	ID           string     `json:"id"`
	Owner        string     `json:"owner,omitempty"`
	Repo         string     `json:"repo,omitempty"`
	Number       int        `json:"number"`
	Pipeline     string     `json:"pipeline"`
	PipelineName string     `json:"pipeline_name"`
	Title        string     `json:"title"`
	Trigger      string     `json:"trigger"`
	Ref          string     `json:"ref"`
	SHA          string     `json:"sha"`
	ActorID      string     `json:"actor_id"`
	Status       string     `json:"status"`
	Conclusion   string     `json:"conclusion"`
	Approval     string     `json:"approval"`
	Reason       string     `json:"reason,omitempty"`
	QueuedReason string     `json:"queued_reason,omitempty"`
	RerunOf      string     `json:"rerun_of_run_id,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	Jobs         []jobJSON  `json:"jobs,omitempty"`
	// Detail-only fields of GET /runs/{n}.
	Source       string `json:"source,omitempty"`
	PipelinePath string `json:"pipeline_path,omitempty"`
	PipelineFmt  string `json:"pipeline_format,omitempty"`
	RunnerNotice string `json:"runner_notice,omitempty"`
	// CanWrite tells the UI whether to offer Cancel, Re-run, Approve and Run Pipeline.
	CanWrite bool `json:"can_write,omitempty"`
}

type stepJSON struct {
	Idx        int        `json:"idx"`
	Name       string     `json:"name"`
	Status     string     `json:"status"`
	Conclusion string     `json:"conclusion"`
	Ignored    bool       `json:"ignored"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type jobJSON struct {
	ID         string `json:"id"`
	Key        string `json:"key"`
	Instance   string `json:"instance_id"`
	Name       string `json:"name"`
	Check      string `json:"check"`
	Needs      string `json:"needs"`
	Matrix     string `json:"matrix"`
	Attempt    int    `json:"attempt"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Reason     string `json:"reason,omitempty"`
	// Hint explains why a long-queued Job is stuck (no Runner with its labels or executor).
	Hint       string     `json:"hint,omitempty"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Steps      []stepJSON `json:"steps,omitempty"`
}

func toRun(r *store.Run) runJSON {
	return runJSON{ID: r.ID, Number: r.Number, Pipeline: r.PipelineStem, PipelineName: r.PipelineName, Title: r.Title, Trigger: r.Trigger, Ref: r.Ref,
		SHA: r.SHA, ActorID: r.TriggerActorID, Status: r.Status, Conclusion: r.Conclusion, Approval: r.Approval, Reason: r.Reason,
		QueuedReason: r.QueuedReason, RerunOf: r.RerunOfRunID, CreatedAt: r.CreatedAt, StartedAt: r.StartedAt, CompletedAt: r.CompletedAt}
}

func toJob(j *store.Job, steps []*store.Step) jobJSON {
	out := jobJSON{ID: j.ID, Key: j.Key, Instance: j.InstanceID, Name: j.Name, Check: j.CheckName, Needs: j.Needs, Matrix: j.Matrix, Attempt: j.Attempt,
		Status: j.Status, Conclusion: j.Conclusion, Reason: j.Reason, StartedAt: j.StartedAt, FinishedAt: j.CompletedAt}
	for _, s := range steps {
		out.Steps = append(out.Steps, stepJSON{Idx: s.Idx, Name: s.Name, Status: s.Status, Conclusion: s.Conclusion, Ignored: s.Ignored, StartedAt: s.StartedAt, FinishedAt: s.CompletedAt})
	}
	return out
}

// runsRepo resolves the Repository for read access and applies the Pipelines feature switch (404 when off).
func (d *Deps) runsRepo(c *gin.Context) (*domain.Repo, bool) {
	r, ok := d.pipelineRepo(c)
	if !ok {
		return nil, false
	}
	if f, err := d.Store.Q().RepoFeaturesFor(c.Request.Context(), r.ID); err != nil || !f.Pipelines {
		Problem(c, http.StatusNotFound, "repo.not_found", "Not found", "no such repository")
		return nil, false
	}
	return r, true
}

// runsWrite is runsRepo plus write permission and the archive check.
func (d *Deps) runsWrite(c *gin.Context) (*domain.Repo, bool) {
	r, ok := d.runsRepo(c)
	if !ok || !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return nil, false
	}
	if !d.Repos.Access.Can(c.Request.Context(), actor(c), r, access.Write) {
		d.fail(c, domain.Err(domain.ErrDenied, "access.denied", "write access is required"))
		return nil, false
	}
	if r.IsArchived {
		d.fail(c, domain.Err(domain.ErrConflict, "repo.archived", "this Repository is archived"))
		return nil, false
	}
	return r, true
}

func (d *Deps) listRuns(c *gin.Context) {
	r, ok := d.runsRepo(c)
	if !ok {
		return
	}
	lim, _ := strconv.Atoi(c.Query("limit"))
	before, _ := strconv.Atoi(c.Query("before"))
	list, err := d.Store.Q().ListRuns(c.Request.Context(), store.RunFilter{RepoID: r.ID, Pipeline: c.Query("pipeline"), Status: c.Query("status"),
		Conclusion: c.Query("conclusion"), Trigger: c.Query("trigger"), Actor: c.Query("actor"), PRID: c.Query("pr"), Ref: c.Query("ref"), BeforeNumber: before, Limit: lim})
	if err != nil {
		d.fail(c, err)
		return
	}
	out := make([]runJSON, 0, len(list))
	for _, x := range list {
		j := toRun(x)
		j.Owner, j.Repo = r.Owner, r.Name
		out = append(out, j)
	}
	rs, _ := d.Store.Q().ListRunners(c.Request.Context())
	respond(c, gin.H{"runs": out, "runner_notice": runsvc.RunnerNotice(rs), "can_write": d.canWriteRuns(c, r)})
}

// canWriteRuns reports whether the caller may start, cancel, re-run or approve Runs of r.
func (d *Deps) canWriteRuns(c *gin.Context, r *domain.Repo) bool {
	return !r.IsArchived && d.Repos.Access.Can(c.Request.Context(), actor(c), r, access.Write)
}

// listAllRuns is GET /runs: Runs of every Repository the caller can read, newest first (cursor: `before` = Run id).
func (d *Deps) listAllRuns(c *gin.Context) {
	ctx := c.Request.Context()
	u := actor(c)
	lim, _ := strconv.Atoi(c.Query("limit"))
	if lim <= 0 || lim > 100 {
		lim = 30
	}
	f := store.RunFilter{Pipeline: c.Query("pipeline"), Status: c.Query("status"), Conclusion: c.Query("conclusion"), Trigger: c.Query("trigger"),
		Actor: c.Query("actor"), Ref: c.Query("ref"), BeforeID: c.Query("before"), Limit: 200}
	q := d.Store.Q()
	repos := map[string]*domain.Repo{}
	allowed := map[string]bool{}
	out := []runJSON{}
	next := ""
	for len(out) < lim {
		page, err := q.ListRuns(ctx, f)
		if err != nil {
			d.fail(c, err)
			return
		}
		for _, x := range page {
			if len(out) == lim {
				break
			}
			f.BeforeID = x.ID
			r, ok := repos[x.RepoID]
			if !ok {
				r, _ = q.RepoByID(ctx, x.RepoID)
				repos[x.RepoID] = r
				if r != nil {
					allowed[x.RepoID] = d.Repos.Access.Can(ctx, u, r, access.Read)
					if feat, err := q.RepoFeaturesFor(ctx, r.ID); err != nil || !feat.Pipelines {
						allowed[x.RepoID] = false
					}
				}
			}
			if r == nil || !allowed[x.RepoID] {
				continue
			}
			j := toRun(x)
			j.Owner, j.Repo = r.Owner, r.Name
			out = append(out, j)
			next = x.ID
		}
		if len(page) < f.Limit {
			next = ""
			break
		}
		if len(out) == lim {
			break
		}
	}
	rs, _ := q.ListRunners(ctx)
	respond(c, gin.H{"runs": out, "next": next, "runner_notice": runsvc.RunnerNotice(rs)})
}

func (d *Deps) runOf(c *gin.Context, r *domain.Repo) (*store.Run, bool) {
	n, err := strconv.Atoi(c.Param("n"))
	if err != nil {
		bad(c)
		return nil, false
	}
	run, err := d.Store.Q().RunByNumber(c.Request.Context(), r.ID, n)
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	return run, true
}

func (d *Deps) getRun(c *gin.Context) {
	r, ok := d.runsRepo(c)
	if !ok {
		return
	}
	run, ok := d.runOf(c, r)
	if !ok {
		return
	}
	q := d.Store.Q()
	jobs, err := q.JobsOfRun(c.Request.Context(), run.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := toRun(run)
	out.Owner, out.Repo = r.Owner, r.Name
	rs, _ := q.ListRunners(c.Request.Context())
	now := time.Now()
	for _, j := range jobs {
		steps, err := q.StepsOfJob(c.Request.Context(), j.ID)
		if err != nil {
			d.fail(c, err)
			return
		}
		jj := toJob(j, steps)
		jj.Hint = runsvc.StuckReasonFor(j, rs, r.ID, r.OwnerID, now)
		out.Jobs = append(out.Jobs, jj)
	}
	var sn struct {
		Pipeline struct{ Path, Format, Source string } `json:"pipeline"`
	}
	if json.Unmarshal([]byte(run.SpecSnapshot), &sn) == nil {
		out.Source, out.PipelinePath, out.PipelineFmt = sn.Pipeline.Source, sn.Pipeline.Path, sn.Pipeline.Format
	}
	out.RunnerNotice = runsvc.RunnerNotice(rs)
	out.CanWrite = d.canWriteRuns(c, r)
	respond(c, out)
}

type dispatchReq struct {
	Ref    string            `json:"ref"`
	Inputs map[string]string `json:"inputs"`
}

// dispatchRun is POST /repos/{o}/{r}/pipelines/{stem}/runs (manual dispatch, M13 §4.3).
func (d *Deps) dispatchRun(c *gin.Context) {
	var req dispatchReq
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.runsWrite(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if req.Ref == "" {
		req.Ref = r.DefaultBranch
	}
	sha, kind, err := d.Repos.Engine.Reader(r.OwnerID, r.ID).ResolveRev(req.Ref)
	if err != nil || (kind != "branch" && kind != "tag") {
		Problem(c, http.StatusUnprocessableEntity, "ref.not_found", "Invalid ref", "the branch or tag does not exist")
		return
	}
	detail, res, err := d.Pipelines.Get(ctx, r, req.Ref, c.Param("stem"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !res.OK || detail.Model == nil {
		Problem(c, http.StatusUnprocessableEntity, "pipeline.invalid", "Invalid Pipeline", "the Pipeline has validation errors at this ref")
		return
	}
	full := "refs/heads/" + req.Ref
	if kind == "tag" {
		full = "refs/tags/" + req.Ref
	}
	u := actor(c)
	cfg := plan.DefaultConfig()
	cfg.RepoOwner, cfg.RepoName = r.Owner, r.Name
	cfg.RepoURL = d.ServerURL + "/" + r.Owner + "/" + r.Name
	ev := plan.Event{Kind: plan.KindManual, Ref: full, After: sha, Inputs: req.Inputs, DefaultBranch: r.DefaultBranch, Actor: u.Username}
	pl, ierrs, err := plan.Build(detail.Model, c.Param("stem"), ev, cfg, nil)
	if err != nil {
		d.fail(c, err)
		return
	}
	if len(ierrs) > 0 {
		Problem(c, http.StatusUnprocessableEntity, ierrs[0].Code, "Invalid input", ierrs[0].Msg)
		return
	}
	if !pl.Matched {
		Problem(c, http.StatusUnprocessableEntity, "pipeline.not_manual", "Not manual", "this Pipeline cannot be started manually")
		return
	}
	run, err := d.Runs.Create(ctx, runCreate(r, detail, pl, ev, full, sha, u.ID))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toRun(run))
}

func (d *Deps) cancelRun(c *gin.Context) {
	r, ok := d.runsWrite(c)
	if !ok {
		return
	}
	run, ok := d.runOf(c, r)
	if !ok {
		return
	}
	out, err := d.Runs.Cancel(c.Request.Context(), run.ID, "cancelled by "+actor(c).Username)
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, toRun(out))
}

func (d *Deps) approveRun(c *gin.Context) {
	r, ok := d.runsWrite(c)
	if !ok {
		return
	}
	run, ok := d.runOf(c, r)
	if !ok {
		return
	}
	out, err := d.Runs.Approve(c.Request.Context(), run.ID, actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, toRun(out))
}

func (d *Deps) rerunRun(c *gin.Context) {
	var req struct {
		FailedOnly bool `json:"failed_only"`
	}
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.runsWrite(c)
	if !ok {
		return
	}
	run, ok := d.runOf(c, r)
	if !ok {
		return
	}
	out, err := d.Runs.Rerun(c.Request.Context(), r, run.Number, req.FailedOnly, actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toRun(out))
}

// pullChecks is GET /repos/{o}/{r}/pulls/{n}/checks: the newest Run of each Pipeline on the head
// commit (with Jobs and Steps) plus the state of every required check of the base branch.
func (d *Deps) pullChecks(c *gin.Context) {
	r, ok := d.issueRepo(c)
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
	pipelines := make([]runJSON, 0, len(runs))
	for _, run := range runs {
		out := toRun(run)
		jobs, err := q.JobsOfRun(ctx, run.ID)
		if err != nil {
			d.fail(c, err)
			return
		}
		for _, j := range jobs {
			steps, err := q.StepsOfJob(ctx, j.ID)
			if err != nil {
				d.fail(c, err)
				return
			}
			out.Jobs = append(out.Jobs, toJob(j, steps))
		}
		pipelines = append(pipelines, out)
	}
	required := []protect.CheckResult{}
	if rules, ok, err := d.Protect.Effective(ctx, r.ID, "branch", i.Pull.BaseRef); err == nil && ok && len(rules.RequiredChecks) > 0 {
		required = d.Protect.EvalChecks(ctx, r, sha, rules.RequiredChecks)
	}
	respond(c, gin.H{"sha": sha, "pipelines": pipelines, "required": required})
}
