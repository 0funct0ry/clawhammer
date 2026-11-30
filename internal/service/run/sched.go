package run

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/expr"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

var rank = map[string]int{store.ConclFailure: 5, store.ConclTimedOut: 4, store.ConclCancelled: 3, store.ConclSuccess: 2, store.ConclSkipped: 1}

// RunConclusion is the worst Job conclusion: failure > timed_out > cancelled > success > skipped.
func RunConclusion(jobs []*store.Job) string {
	best := store.ConclSkipped
	for _, j := range jobs {
		if rank[j.Conclusion] > rank[best] {
			best = j.Conclusion
		}
	}
	return best
}

func isBad(c string) bool {
	return c == store.ConclFailure || c == store.ConclTimedOut || c == store.ConclCancelled
}

type jobSpec struct {
	When     string   `json:"when"`
	Runner   []string `json:"runner"`
	Executor string   `json:"executor"`
	Retry    int      `json:"retry"`
	Timeout  string   `json:"timeout"`
}

func specOf(j *store.Job) jobSpec {
	var sp jobSpec
	_ = json.Unmarshal([]byte(j.Spec), &sp)
	return sp
}

// Schedule runs one scheduler pass over every open Run.
func (s *Service) Schedule(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	open, err := s.Store.Q().OpenRuns(ctx)
	if err != nil {
		return err
	}
	var done []*store.Run
	for _, r := range open {
		var fin bool
		err := s.Store.Tx(ctx, func(q *store.Q) error {
			var err error
			fin, err = s.pass(ctx, q, r, open)
			return err
		})
		if err != nil {
			return err
		}
		if fin {
			done = append(done, r)
		}
	}
	for _, r := range done {
		s.changed(ctx, r)
	}
	return nil
}

// gatedBy returns the number of an older open Run in the same concurrency scope, or 0.
func gatedBy(r *store.Run, open []*store.Run) int {
	if r.ConcurrencyGroup == "" || r.CancelPrevious {
		return 0
	}
	first := 0
	for _, o := range open {
		if o.ID != r.ID && o.RepoID == r.RepoID && o.PipelineStem == r.PipelineStem && o.ConcurrencyGroup == r.ConcurrencyGroup && o.Number < r.Number && o.Status != store.RunCompleted {
			if first == 0 || o.Number < first {
				first = o.Number
			}
		}
	}
	return first
}

func (s *Service) pass(ctx context.Context, q *store.Q, r *store.Run, open []*store.Run) (bool, error) {
	now := s.Now()
	jobs, err := q.JobsOfRun(ctx, r.ID)
	if err != nil {
		return false, err
	}
	reason := ""
	switch {
	case r.Approval == store.ApprovalRequired:
		reason = "waiting for approval"
	case gatedBy(r, open) > 0:
		reason = fmt.Sprintf("waiting for #%d", gatedBy(r, open))
	}
	if reason != r.QueuedReason && r.Status == store.RunQueued {
		r.QueuedReason = reason
		if err := q.UpdateRun(ctx, r); err != nil {
			return false, err
		}
	}
	if reason == "" {
		if err := s.release(ctx, q, jobs, now); err != nil {
			return false, err
		}
	}
	if err := s.watch(ctx, q, r, jobs, now); err != nil {
		return false, err
	}
	return s.finishIfDone(ctx, q, r, jobs, now)
}

func byInstance(jobs []*store.Job) map[string]*store.Job {
	m := map[string]*store.Job{}
	for _, j := range jobs {
		m[j.InstanceID] = j
	}
	return m
}

func (s *Service) release(ctx context.Context, q *store.Q, jobs []*store.Job, now time.Time) error {
	inst := byInstance(jobs)
	for changed := true; changed; {
		changed = false
		for _, j := range jobs {
			if j.Status != store.JobBlocked {
				continue
			}
			var needs []string
			_ = json.Unmarshal([]byte(j.Needs), &needs)
			ready, bad, skipped, badKey := true, false, false, ""
			for _, n := range needs {
				nj := inst[n]
				if nj == nil || nj.Status != store.JobCompleted {
					ready = false
					break
				}
				if isBad(nj.Conclusion) {
					bad, badKey = true, nj.Key
				}
				if nj.Conclusion == store.ConclSkipped {
					skipped = true
				}
			}
			if !ready {
				continue
			}
			when := specOf(j).When
			hasAlways, hasFailure := strings.Contains(when, "always()"), strings.Contains(when, "failure()")
			skip := ""
			switch {
			case when == "" && bad:
				skip = "needs " + badKey + " failed"
			case when == "" && skipped:
				skip = "needs a skipped Job"
			case when != "" && !hasAlways && skipped:
				skip = "needs a skipped Job"
			case when != "" && !hasAlways && !hasFailure && bad:
				skip = "needs " + badKey + " failed"
			case when != "":
				if !evalWhen(when, jobs, needs, inst) {
					skip = "when is false"
				}
			}
			if skip != "" {
				j.Status, j.Conclusion, j.Reason, j.CompletedAt = store.JobCompleted, store.ConclSkipped, skip, &now
				if err := s.skipSteps(ctx, q, j, store.ConclSkipped, now); err != nil {
					return err
				}
			} else {
				j.Status, j.QueuedAt = store.JobQueued, &now
			}
			if err := q.UpdateJob(ctx, j); err != nil {
				return err
			}
			changed = true
		}
	}
	return nil
}

func evalWhen(when string, jobs []*store.Job, needs []string, inst map[string]*store.Job) bool {
	n, perr := expr.Parse(when)
	if perr != nil {
		return false
	}
	out := map[string]any{}
	anyBad := false
	for _, j := range jobs {
		o := j.Conclusion
		if cur, ok := out[j.Key].(map[string]any); ok && rank[cur["outcome"].(string)] >= rank[o] {
			continue
		}
		out[j.Key] = map[string]any{"outcome": o, "result": o}
	}
	for _, nid := range needs {
		if nj := inst[nid]; nj != nil && isBad(nj.Conclusion) {
			anyBad = true
		}
	}
	env := &expr.Env{Ctx: map[string]any{"jobs": out}, Open: map[string]bool{"vars": true, "secrets": true, "env": true},
		Status: func(name string) (bool, bool) {
			switch name {
			case "always":
				return true, true
			case "failure":
				return anyBad, true
			case "success":
				return !anyBad, true
			}
			return false, false
		}}
	v, err := expr.Eval(n, env)
	return err == nil && expr.Truthy(v)
}

func (s *Service) skipSteps(ctx context.Context, q *store.Q, j *store.Job, concl string, now time.Time) error {
	steps, err := q.StepsOfJob(ctx, j.ID)
	if err != nil {
		return err
	}
	for _, st := range steps {
		if st.Status == store.StepCompleted {
			continue
		}
		c := store.ConclSkipped
		if st.Status == store.StepRunning {
			c = concl
		}
		st.Status, st.Conclusion, st.CompletedAt = store.StepCompleted, c, &now
		if err := q.UpdateStep(ctx, st); err != nil {
			return err
		}
	}
	return nil
}

// watch enforces Job deadlines, lost claims and heartbeats.
func (s *Service) watch(ctx context.Context, q *store.Q, r *store.Run, jobs []*store.Job, now time.Time) error {
	for _, j := range jobs {
		if j.Status != store.JobClaimed && j.Status != store.JobRunning {
			continue
		}
		if j.Status == store.JobRunning && j.DeadlineAt != nil && now.After(*j.DeadlineAt) && !j.CancelRequested {
			j.CancelRequested, j.Reason = true, "timeout"
			if err := q.UpdateJob(ctx, j); err != nil {
				return err
			}
			continue
		}
		last := j.HeartbeatAt
		if last == nil {
			last = j.ClaimedAt
		}
		if last != nil && now.Sub(*last) > HeartbeatLoss {
			if err := s.finishJob(ctx, q, r, j, proto.Result{Conclusion: store.ConclFailure, Infrastructure: true, Reason: "Runner lost"}, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) finishIfDone(ctx context.Context, q *store.Q, r *store.Run, jobs []*store.Job, now time.Time) (bool, error) {
	if r.Status == store.RunCompleted {
		return false, nil
	}
	for _, j := range jobs {
		if j.Status != store.JobCompleted {
			return false, nil
		}
	}
	r.Status, r.Conclusion, r.CompletedAt, r.QueuedReason = store.RunCompleted, RunConclusion(jobs), &now, ""
	if r.StartedAt == nil {
		r.StartedAt = &now
	}
	if err := q.UpdateRun(ctx, r); err != nil {
		return false, err
	}
	return true, s.emit(ctx, q, r, "run.completed")
}

// finishJob concludes a Job attempt, retrying infrastructure failures.
func (s *Service) finishJob(ctx context.Context, q *store.Q, r *store.Run, j *store.Job, res proto.Result, now time.Time) error {
	if j.Status == store.JobCompleted {
		return nil
	}
	s.RevokeJobTokens(j.ID)
	sp := specOf(j)
	retries := sp.Retry
	if retries <= 0 {
		retries = 1
	}
	if res.Infrastructure && !j.CancelRequested && j.Attempt <= retries {
		j.Attempt++
		j.Status, j.RunnerID, j.QueuedAt, j.ClaimedAt, j.StartedAt, j.HeartbeatAt, j.DeadlineAt = store.JobQueued, "", &now, nil, nil, nil, nil
		j.Reason = fmt.Sprintf("infrastructure failure, retrying (%d/%d): %s", j.Attempt, retries+1, res.Reason)
		steps, err := q.StepsOfJob(ctx, j.ID)
		if err != nil {
			return err
		}
		for _, st := range steps {
			st.Status, st.Conclusion, st.StartedAt, st.CompletedAt = store.StepPending, "", nil, nil
			if err := q.UpdateStep(ctx, st); err != nil {
				return err
			}
		}
		return q.UpdateJob(ctx, j)
	}
	concl := res.Conclusion
	if concl == store.ConclCancelled && j.Reason == "timeout" {
		concl = store.ConclTimedOut
	}
	if res.Infrastructure && res.Reason != "" {
		j.Reason = "infrastructure: " + res.Reason
	}
	j.Status, j.Conclusion, j.CompletedAt = store.JobCompleted, concl, &now
	if err := s.skipSteps(ctx, q, j, concl, now); err != nil {
		return err
	}
	if err := q.UpdateJob(ctx, j); err != nil {
		return err
	}
	return s.emit(ctx, q, r, "job.completed")
}

// ClaimOptions describe a claiming Runner.
type ClaimOptions struct {
	RunnerID   string
	Labels     []string
	AllowShell bool
	// Scope and ScopeID restrict the Runner to the Repositories of one Owner or to one Repository
	// (site or empty = every Repository). MaxConcurrency (> 0) caps claimed + running Jobs.
	Scope, ScopeID string
	MaxConcurrency int
	// Executor is the Runner's executor: "docker" runs container Jobs (and shell Jobs when AllowShell);
	// "shell" runs shell Jobs only. Empty means docker.
	Executor string
}

// Claim hands the oldest eligible queued Job to a Runner; nil when none is eligible.
func (s *Service) Claim(ctx context.Context, o ClaimOptions) (*store.Job, *store.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	open, err := s.Store.Q().OpenRuns(ctx)
	if err != nil {
		return nil, nil, err
	}
	runs := map[string]*store.Run{}
	for _, r := range open {
		runs[r.ID] = r
	}
	cand, err := s.Store.Q().QueuedJobs(ctx, 200)
	if err != nil {
		return nil, nil, err
	}
	have := map[string]bool{}
	for _, l := range o.Labels {
		have[l] = true
	}
	if o.MaxConcurrency > 0 {
		if n, err := s.Store.Q().ActiveJobCountOfRunner(ctx, o.RunnerID); err != nil || n >= o.MaxConcurrency {
			return nil, nil, err
		}
	}
	owners := map[string]string{} // repo id -> owner id, for scope matching
	for _, j := range cand {
		r := runs[j.RunID]
		if r == nil || r.Approval == store.ApprovalRequired || gatedBy(r, open) > 0 {
			continue
		}
		sp := specOf(j)
		ok := true
		for _, l := range sp.Runner {
			ok = ok && have[l]
		}
		if !executorEligible(sp.Executor, o) {
			ok = false
		}
		if ok && o.Scope != "" && o.Scope != "site" {
			owner, seen := owners[r.RepoID]
			if !seen {
				if repo, err := s.Store.Q().RepoByID(ctx, r.RepoID); err == nil {
					owner = repo.OwnerID
				}
				owners[r.RepoID] = owner
			}
			ok = scopeMatches(o.Scope, o.ScopeID, r.RepoID, owner)
		}
		if !ok {
			continue
		}
		now := s.Now()
		var won bool
		err := s.Store.Tx(ctx, func(q *store.Q) error {
			var err error
			if won, err = q.ClaimJob(ctx, j.ID, o.RunnerID, now); err != nil || !won {
				return err
			}
			if r.Status == store.RunQueued {
				r.Status, r.StartedAt, r.QueuedReason = store.RunRunning, &now, ""
				if err := q.UpdateRun(ctx, r); err != nil {
					return err
				}
				return s.emit(ctx, q, r, "run.started")
			}
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		if !won {
			continue
		}
		s.changed(ctx, r)
		nj, err := s.Store.Q().JobByID(ctx, j.ID)
		return nj, r, err
	}
	return nil, nil, nil
}

func (s *Service) withJob(ctx context.Context, jobID string, fn func(q *store.Q, r *store.Run, j *store.Job, now time.Time) error) (*store.Run, error) {
	var run *store.Run
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		j, err := q.JobByID(ctx, jobID)
		if err != nil {
			return err
		}
		if run, err = q.RunByID(ctx, j.RunID); err != nil {
			return err
		}
		return fn(q, run, j, s.Now())
	})
	return run, err
}

// StartJob marks a claimed Job running and sets its deadline from the timeout.
func (s *Service) StartJob(ctx context.Context, jobID string, timeout time.Duration) error {
	_, err := s.withJob(ctx, jobID, func(q *store.Q, r *store.Run, j *store.Job, now time.Time) error {
		if j.Status != store.JobClaimed {
			return domain.Err(domain.ErrConflict, "job.not_claimed", "the Job is not claimed")
		}
		j.Status, j.StartedAt, j.HeartbeatAt = store.JobRunning, &now, &now
		if timeout > 0 {
			d := now.Add(timeout)
			j.DeadlineAt = &d
		}
		if err := q.UpdateJob(ctx, j); err != nil {
			return err
		}
		return s.emit(ctx, q, r, "job.started")
	})
	return err
}

// Heartbeat records liveness and reports whether the Job must stop.
func (s *Service) Heartbeat(ctx context.Context, jobID string) (bool, error) {
	var cancel bool
	_, err := s.withJob(ctx, jobID, func(q *store.Q, r *store.Run, j *store.Job, now time.Time) error {
		cancel = j.CancelRequested
		if j.Status == store.JobCompleted {
			return nil
		}
		j.HeartbeatAt = &now
		return q.UpdateJob(ctx, j)
	})
	return cancel, err
}

// StepUpdate records a Step state change.
func (s *Service) StepUpdate(ctx context.Context, jobID string, u proto.StepUpdate) error {
	var attempt int
	_, err := s.withJob(ctx, jobID, func(q *store.Q, r *store.Run, j *store.Job, now time.Time) error {
		steps, err := q.StepsOfJob(ctx, j.ID)
		if err != nil {
			return err
		}
		for _, st := range steps {
			if st.Idx != u.Idx {
				continue
			}
			st.Status, st.Conclusion, st.Ignored, st.ExitCode = u.Status, u.Conclusion, u.Ignored, u.ExitCode
			if u.Status == store.StepRunning && st.StartedAt == nil {
				st.StartedAt = &now
			}
			if u.Status == store.StepCompleted {
				st.CompletedAt = &now
			}
			attempt = j.Attempt
			return q.UpdateStep(ctx, st)
		}
		return domain.Err(domain.ErrNotFound, "step.not_found", "step not found")
	})
	if err == nil && s.Logs != nil {
		s.Logs.PublishStep(jobID, attempt, u)
	}
	return err
}

// Complete concludes a Job attempt; completing a finished Job is a no-op.
func (s *Service) Complete(ctx context.Context, jobID string, res proto.Result) error {
	var fin bool
	r, err := s.withJob(ctx, jobID, func(q *store.Q, r *store.Run, j *store.Job, now time.Time) error {
		if err := s.finishJob(ctx, q, r, j, res, now); err != nil {
			return err
		}
		jobs, err := q.JobsOfRun(ctx, r.ID)
		if err != nil {
			return err
		}
		fin, err = s.finishIfDone(ctx, q, r, jobs, now)
		return err
	})
	if err != nil {
		return err
	}
	_ = fin
	s.changed(ctx, r) // job progress changes the status description even when the Run is still going
	if j, err := s.Store.Q().JobByID(ctx, jobID); err == nil && j.Status == store.JobCompleted {
		s.RevokeJobTokens(jobID)
		if s.Logs != nil {
			s.Logs.End(jobID, j.Attempt, store.JobCompleted, j.Conclusion)
		}
	}
	s.Kick()
	return nil
}

// AppendLogs stores a batch of lines sent by a Runner (the remote-Runner path; the embedded Runner writes through the Hub directly).
func (s *Service) AppendLogs(_ context.Context, jobID string, attempt int, batch []proto.LogLine) error {
	if s.Logs == nil {
		return nil
	}
	for _, l := range batch {
		s.Logs.Append(jobID, attempt, l.Step, l.Stream, l.Text)
	}
	return nil
}

// Cancel cancels a Run (or rejects one awaiting approval).
func (s *Service) Cancel(ctx context.Context, runID, reason string) (*store.Run, error) {
	var run *store.Run
	var fin bool
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		r, err := q.RunByID(ctx, runID)
		if err != nil {
			return err
		}
		if r.Status == store.RunCompleted {
			return domain.Err(domain.ErrConflict, "run.completed", "the Run is already completed")
		}
		if r.Approval == store.ApprovalRequired {
			reason = "rejected"
		}
		if err := s.cancelTx(ctx, q, r, reason); err != nil {
			return err
		}
		run, fin = r, r.Status == store.RunCompleted
		return nil
	})
	if err != nil {
		return nil, err
	}
	if fin {
		s.changed(ctx, run)
	}
	s.Kick()
	return run, nil
}

func (s *Service) cancelTx(ctx context.Context, q *store.Q, r *store.Run, reason string) error {
	now := s.Now()
	jobs, err := q.JobsOfRun(ctx, r.ID)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		switch j.Status {
		case store.JobBlocked, store.JobQueued:
			j.Status, j.Conclusion, j.CompletedAt, j.Reason = store.JobCompleted, store.ConclCancelled, &now, reason
			if err := s.skipSteps(ctx, q, j, store.ConclCancelled, now); err != nil {
				return err
			}
			if err := q.UpdateJob(ctx, j); err != nil {
				return err
			}
		case store.JobClaimed, store.JobRunning:
			j.CancelRequested = true
			if err := q.UpdateJob(ctx, j); err != nil {
				return err
			}
		}
	}
	r.Reason = reason
	if _, err := s.finishIfDone(ctx, q, r, jobs, now); err != nil {
		return err
	}
	if r.Status != store.RunCompleted {
		return q.UpdateRun(ctx, r)
	}
	return nil
}

// Approve releases a Run awaiting approval (fork pull requests, M13 §6).
func (s *Service) Approve(ctx context.Context, runID, actorID string) (*store.Run, error) {
	var run *store.Run
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		r, err := q.RunByID(ctx, runID)
		if err != nil {
			return err
		}
		if r.Approval != store.ApprovalRequired || r.Status == store.RunCompleted {
			return domain.Err(domain.ErrConflict, "run.not_awaiting_approval", "the Run is not waiting for approval")
		}
		now := s.Now()
		r.Approval, r.ApprovedBy, r.ApprovedAt, r.QueuedReason = store.ApprovalApproved, actorID, &now, ""
		run = r
		return q.UpdateRun(ctx, r)
	})
	if err == nil {
		s.changed(ctx, run)
		s.Kick()
	}
	return run, err
}

// Rerun creates a new Run from a completed one, reusing its frozen snapshot.
func (s *Service) Rerun(ctx context.Context, repo *domain.Repo, number int, failedOnly bool, actorID string) (*store.Run, error) {
	q := s.Store.Q()
	o, err := q.RunByNumber(ctx, repo.ID, number)
	if err != nil {
		return nil, err
	}
	if o.Status != store.RunCompleted {
		return nil, domain.Err(domain.ErrConflict, "run.not_completed", "only completed Runs can be re-run")
	}
	if o.Approval == store.ApprovalRequired {
		return nil, domain.Err(domain.ErrConflict, "run.not_approved", "the Run was never approved; approve it instead")
	}
	oj, err := q.JobsOfRun(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	now := s.Now()
	nr := *o
	nr.ID, nr.TriggerEventID, nr.TriggerActorID, nr.RerunOfRunID = "", "", actorID, o.ID
	nr.Status, nr.Conclusion, nr.Reason, nr.QueuedReason, nr.CreatedAt = store.RunQueued, "", "", "", now
	nr.StartedAt, nr.CompletedAt = nil, nil
	if o.Approval != store.ApprovalNone {
		nr.Approval, nr.ApprovedBy, nr.ApprovedAt = store.ApprovalApproved, actorID, &now
	}
	var jobs []*store.Job
	var steps [][]*store.Step
	allDone := true
	for _, j := range oj {
		nj := &store.Job{ID: domain.NewID(), Key: j.Key, InstanceID: j.InstanceID, Name: j.Name, CheckName: j.CheckName, Matrix: j.Matrix, Needs: j.Needs, Spec: j.Spec, Attempt: 1}
		os, err := q.StepsOfJob(ctx, j.ID)
		if err != nil {
			return nil, err
		}
		reuse := failedOnly && j.Conclusion == store.ConclSuccess && j.ReusedFromJobID == ""
		if failedOnly && j.Conclusion == store.ConclSuccess && j.ReusedFromJobID != "" {
			reuse = true
		}
		if reuse {
			nj.Status, nj.Conclusion, nj.CompletedAt, nj.ReusedFromJobID, nj.Reason = store.JobCompleted, store.ConclSuccess, &now, j.ID, "reused from a previous Run"
			if j.ReusedFromJobID != "" {
				nj.ReusedFromJobID = j.ReusedFromJobID
			}
		} else {
			nj.Status = store.JobBlocked
			allDone = false
		}
		var ns []*store.Step
		for _, st := range os {
			x := &store.Step{ID: domain.NewID(), Idx: st.Idx, Name: st.Name, Status: store.StepPending}
			if reuse {
				x.Status, x.Conclusion, x.Ignored, x.CompletedAt = store.StepCompleted, st.Conclusion, st.Ignored, &now
			}
			ns = append(ns, x)
		}
		jobs, steps = append(jobs, nj), append(steps, ns)
	}
	if allDone && len(jobs) > 0 {
		nr.Status, nr.Conclusion, nr.CompletedAt = store.RunCompleted, store.ConclSuccess, &now
	}
	if err := s.insert(ctx, repo, &nr, jobs, steps, now); err != nil {
		return nil, err
	}
	return &nr, nil
}

// Reconcile treats every claimed/running Job as lost (boot after a crash, M13 §5.4).
func (s *Service) Reconcile(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	jobs, err := s.Store.Q().ActiveJobs(ctx)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		jid := j.ID
		r, err := s.withJob(ctx, jid, func(q *store.Q, r *store.Run, j *store.Job, now time.Time) error {
			return s.finishJob(ctx, q, r, j, proto.Result{Conclusion: store.ConclFailure, Infrastructure: true, Reason: "server restarted"}, now)
		})
		_ = r
		if err != nil {
			return err
		}
	}
	s.Kick()
	return nil
}

// StuckAfter is how long a Job waits in the queue before the UI explains why no Runner took it.
const StuckAfter = 30 * time.Second

// StuckReason explains why a queued Job is not being claimed once it has waited StuckAfter: no usable
// Runner offers its labels or executor. It returns "" when some Runner could take it. Scope is not considered.
func StuckReason(j *store.Job, runners []*store.RunnerRow, now time.Time) string {
	return StuckReasonFor(j, runners, "", "", now)
}

// StuckReasonFor is StuckReason for a Job of the Repository repoID owned by ownerID: a Runner whose
// scope does not cover the Repository does not count, and the answer names the missing scope,
// executor capability or labels. Empty ids skip the scope check.
func StuckReasonFor(j *store.Job, runners []*store.RunnerRow, repoID, ownerID string, now time.Time) string {
	if j.Status != store.JobQueued || j.QueuedAt == nil || now.Sub(*j.QueuedAt) < StuckAfter {
		return ""
	}
	sp := specOf(j)
	var usable []*store.RunnerRow
	for _, r := range runners {
		if r.EffectiveStatus(now) == store.RunnerOnline {
			usable = append(usable, r)
		}
	}
	if len(usable) == 0 {
		return "No Runner is online to take this Job"
	}
	if repoID != "" {
		var inScope []*store.RunnerRow
		for _, r := range usable {
			if scopeMatches(r.Scope, r.ScopeID, repoID, ownerID) {
				inScope = append(inScope, r)
			}
		}
		if len(inScope) == 0 {
			return "No online Runner is registered for this Repository, its Owner or the whole site"
		}
		usable = inScope
	}
	executorOK := false // some usable Runner has the right executor, so labels are what is missing
	for _, r := range usable {
		have := map[string]bool{}
		for _, l := range r.Labels {
			have[l] = true
		}
		eok := executorEligible(sp.Executor, ClaimOptions{AllowShell: r.AllowShell, Executor: r.Executor})
		ok := eok
		for _, l := range sp.Runner {
			ok = ok && have[l]
		}
		if ok {
			return ""
		}
		executorOK = executorOK || eok
	}
	if sp.Executor == "shell" && !executorOK {
		return "No Runner supports executor shell"
	}
	if sp.Executor != "shell" && !executorOK {
		return "No Runner supports the container executor"
	}
	return "No Runner with labels [" + strings.Join(sp.Runner, ", ") + "]"
}

// RunnerNotice is the banner text for the Runs pages: set when the embedded Runner cannot reach a container runtime.
func RunnerNotice(runners []*store.RunnerRow) string {
	for _, r := range runners {
		if r.Kind == "embedded" && r.Status == store.RunnerUnavailable {
			return r.StatusDetail
		}
	}
	return ""
}

// executorEligible implements the capability model: a shell Job needs allow_shell, and a
// container Job cannot run on a shell-only Runner.
func executorEligible(jobExecutor string, o ClaimOptions) bool {
	if jobExecutor == "shell" {
		return o.AllowShell
	}
	return o.Executor != "shell"
}

// scopeMatches implements Runner scopes: a site Runner serves every Repository, an owner Runner
// only the Repositories of that Owner, a repo Runner only that Repository.
func scopeMatches(scope, scopeID, repoID, ownerID string) bool {
	switch scope {
	case "", "site":
		return true
	case "owner":
		return scopeID != "" && scopeID == ownerID
	case "repo":
		return scopeID != "" && scopeID == repoID
	}
	return false
}

// ReleaseRunner ends every claimed or running Job of a Runner as an infrastructure failure, so the
// normal retry rule requeues them (used when a Runner is removed).
func (s *Service) ReleaseRunner(ctx context.Context, runnerID, reason string) error {
	jobs, err := s.Store.Q().ActiveJobsOfRunner(ctx, runnerID)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if _, err := s.withJob(ctx, j.ID, func(q *store.Q, r *store.Run, jj *store.Job, now time.Time) error {
			if jj.RunnerID != runnerID {
				return nil
			}
			if err := s.finishJob(ctx, q, r, jj, proto.Result{Conclusion: store.ConclFailure, Infrastructure: true, Reason: reason}, now); err != nil {
				return err
			}
			jobs, err := q.JobsOfRun(ctx, r.ID)
			if err != nil {
				return err
			}
			_, err = s.finishIfDone(ctx, q, r, jobs, now)
			return err
		}); err != nil {
			return err
		}
	}
	s.Kick()
	return nil
}
