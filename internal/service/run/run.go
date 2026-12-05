// Package run creates Runs from plans and drives them through the Job state
// machine (M13 §4, §5). The database is the source of truth; the scheduler is
// a single goroutine kicked after state changes and on a tick.
package run

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Limits and timings (overridable in tests).
const (
	DefaultMaxQueued = 100
	HeartbeatLoss    = 60 * time.Second
)

// Service owns Run creation and scheduling.
type Service struct {
	Store     *store.Store
	Now       func() time.Time
	MaxQueued int
	// ServerURL builds the target URL of commit statuses.
	ServerURL string
	// OnRunChanged is called after a Run changed state (commit status, auto-merge); may be nil.
	OnRunChanged func(ctx context.Context, r *store.Run)
	// Logs receives step events and the end of Jobs; may be nil.
	Logs *logs.Hub
	// Triggers creates Runs from push and pull request Events; may be nil.
	Triggers *Trigger
	// Policy enforces Autonomy Policy trigger rules and quotas on Runs started by Agents; may be nil.
	Policy *policy.Service

	kick   chan struct{}
	tokens jobTokens
	mu     sync.Mutex // serialises scheduler passes and claims
}

// New returns a Service.
func New(st *store.Store) *Service {
	return &Service{Store: st, Now: time.Now, MaxQueued: DefaultMaxQueued, kick: make(chan struct{}, 1)}
}

// Kick wakes the scheduler.
func (s *Service) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Start runs the scheduler until ctx ends.
func (s *Service) Start(ctx context.Context) {
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.kick:
			case <-t.C:
			}
			_ = s.Schedule(ctx)
		}
	}()
}

// CreateParams describes a Run to create.
type CreateParams struct {
	Repo       *domain.Repo
	Pipeline   *model.Pipeline
	PipelineID string
	Plan       *plan.Plan
	BlobSHA    string
	Path       string
	Format     string
	// Source is the Pipeline file text, frozen in the snapshot for the Run page.
	Source string

	Trigger, Ref, SHA, Title string
	// Event is the planning event, kept in the snapshot so execution can rebuild the expression context.
	Event            plan.Event
	PRID, HeadRepoID string
	EventID          string
	ActorID          string
	Inputs           map[string]any
	NeedsApproval    bool
	RerunOf          string
	// Reuse maps instance id → original Job for failed-only re-runs.
	Reuse map[string]*store.Job
}

type snapshot struct {
	Pipeline struct {
		Stem, Name, Path, Format, BlobSHA, Source string
	} `json:"pipeline"`
	Model *model.Pipeline `json:"model"`
	Plan  *plan.Plan      `json:"plan"`
	Event plan.Event      `json:"event"`
}

func stepName(st model.Step) string {
	if st.Name != "" {
		return string(st.Name)
	}
	l, _, _ := strings.Cut(strings.TrimSpace(string(st.Run)), "\n")
	return l
}

// Create inserts a Run with its Jobs and Steps in one transaction.
func (s *Service) Create(ctx context.Context, p CreateParams) (*store.Run, error) {
	if err := s.Policy.CheckRunTrigger(ctx, p.Repo, p.ActorID, p.Ref); err != nil {
		return nil, err
	}
	now := s.Now()
	pl := p.Plan
	r := &store.Run{
		RepoID: p.Repo.ID, PipelineID: p.PipelineID, PipelineStem: pl.Stem, PipelineName: pl.Pipeline, Title: p.Title,
		Trigger: p.Trigger, TriggerEventID: p.EventID, TriggerActorID: p.ActorID, Ref: p.Ref, SHA: p.SHA, PRID: p.PRID,
		HeadRepoID: p.HeadRepoID, Status: store.RunQueued, ConcurrencyGroup: pl.Group, CancelPrevious: pl.GroupCancel,
		RerunOfRunID: p.RerunOf, CreatedAt: now, Approval: store.ApprovalNone,
	}
	if p.NeedsApproval {
		r.Approval, r.QueuedReason = store.ApprovalRequired, "waiting for approval"
	}
	in, _ := json.Marshal(p.Inputs)
	r.Inputs = string(in)
	var sn snapshot
	sn.Pipeline.Stem, sn.Pipeline.Name, sn.Pipeline.Path, sn.Pipeline.Format, sn.Pipeline.BlobSHA, sn.Pipeline.Source = pl.Stem, pl.Pipeline, p.Path, p.Format, p.BlobSHA, p.Source
	sn.Model, sn.Plan, sn.Event = p.Pipeline, pl, p.Event
	b, err := json.Marshal(sn)
	if err != nil {
		return nil, err
	}
	r.SpecSnapshot = string(b)

	jobsByKey := map[string]model.Job{}
	if p.Pipeline != nil {
		for _, e := range p.Pipeline.Jobs {
			jobsByKey[e.Key] = e.Value
		}
	}
	var jobs []*store.Job
	var stepsPer [][]*store.Step
	allSkipped := true
	for _, jp := range pl.Jobs {
		needs, _ := json.Marshal(jp.Needs)
		mx, _ := json.Marshal(jp.Matrix)
		mj := jobsByKey[jp.Key]
		spec, _ := json.Marshal(execSpec(p.Pipeline, mj, jp))
		j := &store.Job{ID: domain.NewID(), Key: jp.Key, InstanceID: jp.ID, Name: jp.Name, CheckName: jp.Check, Matrix: string(mx),
			Needs: string(needs), Attempt: 1, Status: store.JobBlocked, Spec: string(spec), Reason: jp.Reason}
		switch {
		case p.Reuse != nil && p.Reuse[jp.ID] != nil:
			o := p.Reuse[jp.ID]
			j.Status, j.Conclusion, j.ReusedFromJobID, j.CompletedAt, j.Reason = store.JobCompleted, store.ConclSuccess, o.ID, &now, "reused from a previous Run"
			allSkipped = false
		case jp.State == plan.StateSkipped:
			j.Status, j.Conclusion, j.CompletedAt = store.JobCompleted, store.ConclSkipped, &now
		default:
			allSkipped = false
		}
		var steps []*store.Step
		for i, st := range jobsByKey[jp.Key].Steps {
			ss := &store.Step{ID: domain.NewID(), JobID: j.ID, Idx: i, Name: stepName(st), Status: store.StepPending}
			if j.Status == store.JobCompleted {
				ss.Status, ss.Conclusion = store.StepCompleted, j.Conclusion
				if j.Conclusion == store.ConclSkipped {
					ss.Conclusion = store.ConclSkipped
				}
			}
			steps = append(steps, ss)
		}
		jobs = append(jobs, j)
		stepsPer = append(stepsPer, steps)
	}
	if allSkipped {
		r.Status, r.Conclusion, r.CompletedAt, r.QueuedReason = store.RunCompleted, store.ConclSkipped, &now, ""
		if len(pl.Jobs) == 0 {
			r.Reason = "no runnable Jobs"
		}
	}

	if err := s.insert(ctx, p.Repo, r, jobs, stepsPer, now); err != nil {
		return nil, err
	}
	return r, nil
}

// insert stores a Run with Jobs and Steps, applies flood and concurrency rules and emits run.queued.
func (s *Service) insert(ctx context.Context, repo *domain.Repo, r *store.Run, jobs []*store.Job, stepsPer [][]*store.Step, now time.Time) error {
	var cancelled []*store.Run
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if n, err := q.CountOpenRuns(ctx, repo.ID); err != nil {
			return err
		} else if s.MaxQueued > 0 && n >= s.MaxQueued && r.Status != store.RunCompleted {
			r.Status, r.Conclusion, r.CompletedAt, r.Reason = store.RunCompleted, store.ConclCancelled, &now, "too_many_queued"
			for _, j := range jobs {
				if j.Status != store.JobCompleted {
					j.Status, j.Conclusion, j.CompletedAt = store.JobCompleted, store.ConclCancelled, &now
				}
			}
		}
		var all []*store.Step
		for i, ss := range stepsPer {
			for _, st := range ss {
				st.JobID = jobs[i].ID
			}
			all = append(all, ss...)
		}
		if err := q.InsertRun(ctx, r, jobs, all); err != nil {
			return err
		}
		if r.CancelPrevious && r.ConcurrencyGroup != "" && r.Status != store.RunCompleted {
			open, err := q.OpenRuns(ctx)
			if err != nil {
				return err
			}
			for _, o := range open {
				if o.ID != r.ID && o.RepoID == r.RepoID && o.PipelineStem == r.PipelineStem && o.ConcurrencyGroup == r.ConcurrencyGroup && o.Number < r.Number {
					if err := s.cancelTx(ctx, q, o, fmt.Sprintf("superseded by #%d", r.Number)); err != nil {
						return err
					}
					cancelled = append(cancelled, o)
				}
			}
		}
		return s.emit(ctx, q, r, "run.queued")
	})
	if err != nil {
		return err
	}
	for _, o := range cancelled {
		s.changed(ctx, o)
	}
	s.changed(ctx, r)
	s.Kick()
	return nil
}

func (s *Service) emit(ctx context.Context, q *store.Q, r *store.Run, typ string) error {
	repo, err := q.RepoByID(ctx, r.RepoID)
	if err != nil {
		return err
	}
	data := map[string]any{"run": r.ID, "number": r.Number, "stem": r.PipelineStem, "sha": r.SHA, "ref": r.Ref}
	if r.Conclusion != "" {
		data["conclusion"] = r.Conclusion
	}
	return q.InsertEvent(ctx, typ, repo.OwnerID, r.RepoID, r.TriggerActorID, data, s.Now())
}

func (s *Service) changed(ctx context.Context, r *store.Run) {
	s.postStatus(ctx, r)
	if s.OnRunChanged != nil {
		s.OnRunChanged(ctx, r)
	}
}

// KV is an ordered key/value pair (environment variables keep their declaration order).
type KV [2]string

// StepSpec is a Step as stored in a Job's spec: scripts and environment are raw templates
// that are rendered when the Job is claimed.
type StepSpec struct {
	Name            string `json:"name"`
	Run             string `json:"run"`
	Env             []KV   `json:"env,omitempty"`
	Workdir         string `json:"workdir,omitempty"`
	Timeout         string `json:"timeout,omitempty"`
	When            string `json:"when,omitempty"`
	ContinueOnError bool   `json:"continue_on_error,omitempty"`
}

// ExecSpec is the per-Job execution data stored in jobs.spec.
type ExecSpec struct {
	Image    string     `json:"image"`
	Timeout  string     `json:"timeout"`
	When     string     `json:"when"`
	Services []string   `json:"services"`
	Runner   []string   `json:"runner"`
	Executor string     `json:"executor"`
	Retry    int        `json:"retry"`
	Env      []KV       `json:"env,omitempty"`
	Steps    []StepSpec `json:"steps"`
	CPUs     float64    `json:"cpus,omitempty"`
	Memory   string     `json:"memory,omitempty"`
	Depth    int        `json:"depth"`
	Shell    string     `json:"shell,omitempty"`
	Workdir  string     `json:"workdir,omitempty"`
	Notices  []string   `json:"notices,omitempty"`
	// Artifacts and Cache are the Job's declarations; names and keys are rendered at claim time.
	ServiceDecls []ServiceDecl  `json:"service_decls,omitempty"`
	Artifacts    []ArtifactDecl `json:"artifacts,omitempty"`
	Cache        []CacheDecl    `json:"cache,omitempty"`
	Reports      []ReportDecl   `json:"reports,omitempty"`
}

// ReportDecl is a `reports:` entry (M15).
type ReportDecl struct {
	Format string `json:"format"`
	Path   string `json:"path"`
}

// ServiceDecl is a `services:` entry; image and env values are rendered at claim time.
type ServiceDecl struct {
	Name        string      `json:"name"`
	Image       string      `json:"image"`
	Env         []KV        `json:"env,omitempty"`
	Ports       []int       `json:"ports,omitempty"`
	Command     []string    `json:"command,omitempty"`
	Healthcheck *HealthDecl `json:"healthcheck,omitempty"`
}

// HealthDecl is a service healthcheck declaration.
type HealthDecl struct {
	Command  []string `json:"command"`
	Interval string   `json:"interval,omitempty"`
	Retries  int      `json:"retries,omitempty"`
}

// ArtifactDecl is an `artifacts:` entry.
type ArtifactDecl struct {
	Name   string   `json:"name"`
	Paths  []string `json:"paths"`
	When   string   `json:"when,omitempty"`
	Expire string   `json:"expire,omitempty"`
}

// CacheDecl is a `cache:` entry.
type CacheDecl struct {
	Key         string   `json:"key"`
	Paths       []string `json:"paths"`
	RestoreKeys []string `json:"restore_keys,omitempty"`
}

func kvs(m model.OrderedMap[model.Expr]) []KV {
	var out []KV
	for _, e := range m {
		out = append(out, KV{e.Key, string(e.Value)})
	}
	return out
}

func execSpec(p *model.Pipeline, j model.Job, jp plan.JobPlan) ExecSpec {
	sp := ExecSpec{Image: jp.Image, Timeout: jp.Timeout, When: jp.When, Services: jp.Services, Runner: j.Runner, Executor: j.Executor, Retry: j.Retry, Depth: 1}
	if p != nil {
		sp.Env = append(kvs(p.Env), kvs(j.Env)...)
		if d := p.Defaults; d != nil {
			sp.Shell, sp.Workdir = d.Shell, d.Workdir
			if len(sp.Runner) == 0 {
				sp.Runner = d.Runner
			}
		}
	}
	if j.Resources != nil {
		sp.CPUs, sp.Memory = j.Resources.CPUs, j.Resources.Memory.Src
	}
	if j.Checkout != nil && j.Checkout.Depth != nil {
		sp.Depth = *j.Checkout.Depth
	}
	for _, st := range j.Steps {
		s := StepSpec{Name: stepName(st), Run: string(st.Run), Env: kvs(st.Env), Workdir: st.Workdir, Timeout: st.Timeout.Src, When: string(st.When), ContinueOnError: st.ContinueOnError}
		sp.Steps = append(sp.Steps, s)
	}
	for _, sv := range j.Services {
		d := ServiceDecl{Name: sv.Key, Image: string(sv.Value.Image), Env: kvs(sv.Value.Env), Ports: sv.Value.Ports, Command: sv.Value.Command}
		if h := sv.Value.Healthcheck; h != nil {
			d.Healthcheck = &HealthDecl{Command: h.Command, Interval: h.Interval.Src, Retries: h.Retries}
		}
		sp.ServiceDecls = append(sp.ServiceDecls, d)
	}
	for _, a := range j.Artifacts {
		sp.Artifacts = append(sp.Artifacts, ArtifactDecl{Name: string(a.Name), Paths: a.Paths, When: a.When, Expire: a.Expire.Src})
	}
	for _, c := range j.Cache {
		sp.Cache = append(sp.Cache, CacheDecl{Key: string(c.Key), Paths: c.Paths, RestoreKeys: c.RestoreKeys})
	}
	for _, r := range j.Reports {
		sp.Reports = append(sp.Reports, ReportDecl{Format: r.Format, Path: r.Path})
	}
	return sp
}
