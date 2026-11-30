package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Run status, conclusion and approval values (M13 §5.1, §6).
const (
	RunQueued    = "queued"
	RunRunning   = "running"
	RunCompleted = "completed"

	JobBlocked   = "blocked"
	JobQueued    = "queued"
	JobClaimed   = "claimed"
	JobRunning   = "running"
	JobCompleted = "completed"

	StepPending   = "pending"
	StepRunning   = "running"
	StepCompleted = "completed"

	ConclSuccess   = "success"
	ConclFailure   = "failure"
	ConclCancelled = "cancelled"
	ConclTimedOut  = "timed_out"
	ConclSkipped   = "skipped"

	ApprovalNone     = "none"
	ApprovalRequired = "required"
	ApprovalApproved = "approved"
)

// Run is one execution of a Pipeline.
type Run struct {
	ID, RepoID           string
	Number               int
	PipelineID           string
	PipelineStem         string
	PipelineName         string
	Title, Trigger       string
	TriggerEventID       string // empty when not event-triggered
	TriggerActorID       string
	Ref, SHA, PRID       string
	HeadRepoID           string
	Inputs, SpecSnapshot string // JSON
	Status, Conclusion   string
	ConcurrencyGroup     string
	CancelPrevious       bool
	RerunOfRunID         string
	Approval             string
	ApprovedBy           string
	ApprovedAt           *time.Time
	Reason, QueuedReason string
	CreatedAt            time.Time
	StartedAt            *time.Time
	CompletedAt          *time.Time
}

// Job is one unit of a Run (a matrix instance is its own Job).
type Job struct {
	ID, RunID, Key, InstanceID string
	Ord                        int
	Name, CheckName            string
	Matrix, Needs              string // JSON
	RunnerID                   string
	Attempt                    int
	Status, Conclusion, Reason string
	Spec                       string // JSON
	QueuedAt, ClaimedAt        *time.Time
	StartedAt, HeartbeatAt     *time.Time
	DeadlineAt, CompletedAt    *time.Time
	CancelRequested            bool
	LogLines, LogBytes         int64
	LogTruncated               bool
	ReusedFromJobID            string
}

// Step is one command of a Job.
type Step struct {
	ID, JobID          string
	Idx                int
	Name               string
	Status, Conclusion string
	Ignored            bool
	Reason             string
	ExitCode           int
	StartedAt          *time.Time
	CompletedAt        *time.Time
}

const runCols = `id, repo_id, number, pipeline_id, pipeline_stem, pipeline_name, title, trigger, trigger_event_id, trigger_actor_id, ref, sha, pr_id, head_repo_id, inputs, spec_snapshot, status, conclusion, concurrency_group, cancel_previous, rerun_of_run_id, approval, approved_by, approved_at, reason, queued_reason, created_at, started_at, completed_at`

type scanner interface{ Scan(...any) error }

func scanRun(r scanner) (*Run, error) {
	var x Run
	var ev sql.NullString
	var cp int
	var appr, st, co NullTime
	var cr Time
	if err := r.Scan(&x.ID, &x.RepoID, &x.Number, &x.PipelineID, &x.PipelineStem, &x.PipelineName, &x.Title, &x.Trigger, &ev, &x.TriggerActorID,
		&x.Ref, &x.SHA, &x.PRID, &x.HeadRepoID, &x.Inputs, &x.SpecSnapshot, &x.Status, &x.Conclusion, &x.ConcurrencyGroup, &cp, &x.RerunOfRunID,
		&x.Approval, &x.ApprovedBy, &appr, &x.Reason, &x.QueuedReason, &cr, &st, &co); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "run.not_found", "run not found")
		}
		return nil, err
	}
	x.TriggerEventID, x.CancelPrevious = ev.String, cp != 0
	x.ApprovedAt, x.CreatedAt, x.StartedAt, x.CompletedAt = appr.T, cr.T, st.T, co.T
	return &x, nil
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// InsertRun allocates the next number for the Repository and inserts the Run, its Jobs and Steps.
// Call inside Tx; on a number conflict the caller retries the transaction.
func (q *Q) InsertRun(ctx context.Context, r *Run, jobs []*Job, steps []*Step) error {
	if r.ID == "" {
		r.ID = domain.NewID()
	}
	if err := q.row(ctx, `SELECT COALESCE(MAX(number), 0) + 1 FROM runs WHERE repo_id = ?`, r.RepoID).Scan(&r.Number); err != nil {
		return err
	}
	if r.Inputs == "" {
		r.Inputs = "{}"
	}
	if r.SpecSnapshot == "" {
		r.SpecSnapshot = "{}"
	}
	if r.Approval == "" {
		r.Approval = ApprovalNone
	}
	_, err := q.exec(ctx, `INSERT INTO runs (`+runCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.RepoID, r.Number, r.PipelineID, r.PipelineStem, r.PipelineName, r.Title, r.Trigger, nullStr(r.TriggerEventID), r.TriggerActorID,
		r.Ref, r.SHA, r.PRID, r.HeadRepoID, r.Inputs, r.SpecSnapshot, r.Status, r.Conclusion, r.ConcurrencyGroup, Bool(r.CancelPrevious), r.RerunOfRunID,
		r.Approval, r.ApprovedBy, q.tsPtr(r.ApprovedAt), r.Reason, r.QueuedReason, q.ts(r.CreatedAt), q.tsPtr(r.StartedAt), q.tsPtr(r.CompletedAt))
	if err != nil {
		return err
	}
	for i, j := range jobs {
		j.RunID, j.Ord = r.ID, i
		if err := q.insertJob(ctx, j); err != nil {
			return err
		}
	}
	for _, s := range steps {
		if err := q.insertStep(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// RunByNumber loads a Run by Repository and number.
func (q *Q) RunByNumber(ctx context.Context, repoID string, n int) (*Run, error) {
	return scanRun(q.row(ctx, `SELECT `+runCols+` FROM runs WHERE repo_id = ? AND number = ?`, repoID, n))
}

// RunByID loads a Run by id.
func (q *Q) RunByID(ctx context.Context, id string) (*Run, error) {
	return scanRun(q.row(ctx, `SELECT `+runCols+` FROM runs WHERE id = ?`, id))
}

// RunFilter narrows ListRuns.
type RunFilter struct {
	RepoID, Pipeline, Status, Conclusion, Trigger, Actor, PRID, Ref string
	BeforeNumber, Limit                                             int
	// BeforeID pages the global (RepoID empty) listing, newest first.
	BeforeID string
}

// ListRuns lists Runs of a Repository newest first.
func (q *Q) ListRuns(ctx context.Context, f RunFilter) ([]*Run, error) {
	w, args := `1 = 1`, []any{}
	if f.RepoID != "" {
		w, args = `repo_id = ?`, []any{f.RepoID}
	}
	add := func(col, v string) {
		if v != "" {
			w += ` AND ` + col + ` = ?`
			args = append(args, v)
		}
	}
	add("pipeline_stem", f.Pipeline)
	add("status", f.Status)
	add("conclusion", f.Conclusion)
	add("trigger", f.Trigger)
	add("trigger_actor_id", f.Actor)
	add("pr_id", f.PRID)
	add("ref", f.Ref)
	if f.BeforeNumber > 0 {
		w += ` AND number < ?`
		args = append(args, f.BeforeNumber)
	}
	if f.BeforeID != "" {
		w += ` AND id < ?`
		args = append(args, f.BeforeID)
	}
	if f.Limit <= 0 || f.Limit > 300 {
		f.Limit = 30
	}
	args = append(args, f.Limit)
	order := `number DESC`
	if f.RepoID == "" {
		order = `id DESC`
	}
	rs, err := q.rows(ctx, `SELECT `+runCols+` FROM runs WHERE `+w+` ORDER BY `+order+` LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Run
	for rs.Next() {
		r, err := scanRun(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// OpenRuns lists every non-completed Run (scheduler input), oldest first.
func (q *Q) OpenRuns(ctx context.Context) ([]*Run, error) {
	rs, err := q.rows(ctx, `SELECT `+runCols+` FROM runs WHERE status <> ? ORDER BY created_at, number`, RunCompleted)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Run
	for rs.Next() {
		r, err := scanRun(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

// CountOpenRuns counts non-completed Runs of a Repository.
func (q *Q) CountOpenRuns(ctx context.Context, repoID string) (n int, err error) {
	err = q.row(ctx, `SELECT COUNT(*) FROM runs WHERE repo_id = ? AND status <> ?`, repoID, RunCompleted).Scan(&n)
	return
}

// UpdateRun writes the mutable state of a Run.
func (q *Q) UpdateRun(ctx context.Context, r *Run) error {
	_, err := q.exec(ctx, `UPDATE runs SET status=?, conclusion=?, approval=?, approved_by=?, approved_at=?, reason=?, queued_reason=?, started_at=?, completed_at=? WHERE id=?`,
		r.Status, r.Conclusion, r.Approval, r.ApprovedBy, q.tsPtr(r.ApprovedAt), r.Reason, r.QueuedReason, q.tsPtr(r.StartedAt), q.tsPtr(r.CompletedAt), r.ID)
	return err
}

const jobCols = `id, run_id, ord, key, instance_id, name, check_name, matrix, needs, runner_id, attempt, status, conclusion, reason, spec, queued_at, claimed_at, started_at, heartbeat_at, deadline_at, completed_at, cancel_requested, log_lines, log_bytes, log_truncated, reused_from_job_id`

func scanJob(r scanner) (*Job, error) {
	var j Job
	var qa, ca, sa, ha, da, co NullTime
	var cr, lt int
	if err := r.Scan(&j.ID, &j.RunID, &j.Ord, &j.Key, &j.InstanceID, &j.Name, &j.CheckName, &j.Matrix, &j.Needs, &j.RunnerID, &j.Attempt, &j.Status, &j.Conclusion,
		&j.Reason, &j.Spec, &qa, &ca, &sa, &ha, &da, &co, &cr, &j.LogLines, &j.LogBytes, &lt, &j.ReusedFromJobID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "job.not_found", "job not found")
		}
		return nil, err
	}
	j.QueuedAt, j.ClaimedAt, j.StartedAt, j.HeartbeatAt, j.DeadlineAt, j.CompletedAt = qa.T, ca.T, sa.T, ha.T, da.T, co.T
	j.CancelRequested, j.LogTruncated = cr != 0, lt != 0
	return &j, nil
}

func (q *Q) insertJob(ctx context.Context, j *Job) error {
	if j.ID == "" {
		j.ID = domain.NewID()
	}
	if j.Attempt == 0 {
		j.Attempt = 1
	}
	for _, p := range []*string{&j.Matrix, &j.Spec} {
		if *p == "" {
			*p = "{}"
		}
	}
	if j.Needs == "" {
		j.Needs = "[]"
	}
	_, err := q.exec(ctx, `INSERT INTO jobs (`+jobCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		j.ID, j.RunID, j.Ord, j.Key, j.InstanceID, j.Name, j.CheckName, j.Matrix, j.Needs, j.RunnerID, j.Attempt, j.Status, j.Conclusion, j.Reason, j.Spec,
		q.tsPtr(j.QueuedAt), q.tsPtr(j.ClaimedAt), q.tsPtr(j.StartedAt), q.tsPtr(j.HeartbeatAt), q.tsPtr(j.DeadlineAt), q.tsPtr(j.CompletedAt),
		Bool(j.CancelRequested), j.LogLines, j.LogBytes, Bool(j.LogTruncated), j.ReusedFromJobID)
	return err
}

// JobByID loads a Job.
func (q *Q) JobByID(ctx context.Context, id string) (*Job, error) {
	return scanJob(q.row(ctx, `SELECT `+jobCols+` FROM jobs WHERE id = ?`, id))
}

// JobsOfRun lists a Run's Jobs in creation order.
func (q *Q) JobsOfRun(ctx context.Context, runID string) ([]*Job, error) {
	return q.jobsWhere(ctx, `run_id = ? ORDER BY ord, id`, runID)
}

func (q *Q) jobsWhere(ctx context.Context, where string, args ...any) ([]*Job, error) {
	rs, err := q.rows(ctx, `SELECT `+jobCols+` FROM jobs WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Job
	for rs.Next() {
		j, err := scanJob(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rs.Err()
}

// ActiveJobs lists claimed/running Jobs (timeouts and lost-claim detection).
func (q *Q) ActiveJobs(ctx context.Context) ([]*Job, error) {
	return q.jobsWhere(ctx, `status IN ('claimed','running') ORDER BY id`)
}

// QueuedJobs lists queued Jobs FIFO.
func (q *Q) QueuedJobs(ctx context.Context, limit int) ([]*Job, error) {
	return q.jobsWhere(ctx, `status = 'queued' ORDER BY queued_at, id LIMIT `+itoa(limit))
}

// UpdateJob writes the mutable state of a Job.
func (q *Q) UpdateJob(ctx context.Context, j *Job) error {
	_, err := q.exec(ctx, `UPDATE jobs SET runner_id=?, attempt=?, status=?, conclusion=?, reason=?, queued_at=?, claimed_at=?, started_at=?, heartbeat_at=?, deadline_at=?, completed_at=?, cancel_requested=?, log_lines=?, log_bytes=?, log_truncated=? WHERE id=?`,
		j.RunnerID, j.Attempt, j.Status, j.Conclusion, j.Reason, q.tsPtr(j.QueuedAt), q.tsPtr(j.ClaimedAt), q.tsPtr(j.StartedAt), q.tsPtr(j.HeartbeatAt),
		q.tsPtr(j.DeadlineAt), q.tsPtr(j.CompletedAt), Bool(j.CancelRequested), j.LogLines, j.LogBytes, Bool(j.LogTruncated), j.ID)
	return err
}

// ClaimJob atomically moves a queued Job to claimed; ok is false when another claimer won.
func (q *Q) ClaimJob(ctx context.Context, id, runnerID string, now time.Time) (bool, error) {
	res, err := q.exec(ctx, `UPDATE jobs SET status='claimed', runner_id=?, claimed_at=?, heartbeat_at=? WHERE id=? AND status='queued'`,
		runnerID, q.ts(now), q.ts(now), id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (q *Q) insertStep(ctx context.Context, s *Step) error {
	if s.ID == "" {
		s.ID = domain.NewID()
	}
	_, err := q.exec(ctx, `INSERT INTO steps (id, job_id, idx, name, status, conclusion, ignored, reason, exit_code, started_at, completed_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		s.ID, s.JobID, s.Idx, s.Name, s.Status, s.Conclusion, Bool(s.Ignored), s.Reason, s.ExitCode, q.tsPtr(s.StartedAt), q.tsPtr(s.CompletedAt))
	return err
}

// InsertSteps adds Steps (used when a Job row is created separately).
func (q *Q) InsertSteps(ctx context.Context, steps []*Step) error {
	for _, s := range steps {
		if err := q.insertStep(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// StepsOfJob lists a Job's Steps by index.
func (q *Q) StepsOfJob(ctx context.Context, jobID string) ([]*Step, error) {
	rs, err := q.rows(ctx, `SELECT id, job_id, idx, name, status, conclusion, ignored, reason, exit_code, started_at, completed_at FROM steps WHERE job_id = ? ORDER BY idx`, jobID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Step
	for rs.Next() {
		var s Step
		var ig int
		var st, co NullTime
		if err := rs.Scan(&s.ID, &s.JobID, &s.Idx, &s.Name, &s.Status, &s.Conclusion, &ig, &s.Reason, &s.ExitCode, &st, &co); err != nil {
			return nil, err
		}
		s.Ignored, s.StartedAt, s.CompletedAt = ig != 0, st.T, co.T
		out = append(out, &s)
	}
	return out, rs.Err()
}

// UpdateStep writes the mutable state of a Step.
func (q *Q) UpdateStep(ctx context.Context, s *Step) error {
	_, err := q.exec(ctx, `UPDATE steps SET status=?, conclusion=?, ignored=?, reason=?, exit_code=?, started_at=?, completed_at=? WHERE id=?`,
		s.Status, s.Conclusion, Bool(s.Ignored), s.Reason, s.ExitCode, q.tsPtr(s.StartedAt), q.tsPtr(s.CompletedAt), s.ID)
	return err
}

func itoa(n int) string {
	if n <= 0 {
		n = 50
	}
	b := []byte{}
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// LogSegment is one stored chunk of a Job attempt's log.
type LogSegment struct {
	JobID                  string
	Attempt, Seq           int
	BlobKey                string
	FirstLine, LastLine    int
	Bytes, CompressedBytes int
}

// InsertLogSegment records a stored segment.
func (q *Q) InsertLogSegment(ctx context.Context, s LogSegment) error {
	_, err := q.exec(ctx, `INSERT INTO log_segments (job_id, attempt, seq, blob_key, first_line, last_line, bytes, compressed_bytes) VALUES (?,?,?,?,?,?,?,?)`,
		s.JobID, s.Attempt, s.Seq, s.BlobKey, s.FirstLine, s.LastLine, s.Bytes, s.CompressedBytes)
	return err
}

const segCols = `job_id, attempt, seq, blob_key, first_line, last_line, bytes, compressed_bytes`

func scanSegs(rs *sql.Rows, err error) ([]LogSegment, error) {
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []LogSegment
	for rs.Next() {
		var s LogSegment
		if err := rs.Scan(&s.JobID, &s.Attempt, &s.Seq, &s.BlobKey, &s.FirstLine, &s.LastLine, &s.Bytes, &s.CompressedBytes); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rs.Err()
}

// LogSegments lists a Job attempt's segments that contain lines after n, in order.
func (q *Q) LogSegments(ctx context.Context, jobID string, attempt, after int) ([]LogSegment, error) {
	return scanSegs(q.rows(ctx, `SELECT `+segCols+` FROM log_segments WHERE job_id = ? AND attempt = ? AND last_line > ? ORDER BY seq`, jobID, attempt, after))
}

// ExpiredLogSegments lists segments of Jobs completed before cutoff.
func (q *Q) ExpiredLogSegments(ctx context.Context, cutoff time.Time) ([]LogSegment, error) {
	return scanSegs(q.rows(ctx, `SELECT s.job_id, s.attempt, s.seq, s.blob_key, s.first_line, s.last_line, s.bytes, s.compressed_bytes
 FROM log_segments s JOIN jobs j ON j.id = s.job_id WHERE j.completed_at IS NOT NULL AND j.completed_at < ?`, q.ts(cutoff)))
}

// DeleteLogSegments removes segment rows.
func (q *Q) DeleteLogSegments(ctx context.Context, segs []LogSegment) error {
	for _, s := range segs {
		if _, err := q.exec(ctx, `DELETE FROM log_segments WHERE job_id = ? AND attempt = ? AND seq = ?`, s.JobID, s.Attempt, s.Seq); err != nil {
			return err
		}
	}
	return nil
}

// SetJobLogStats updates the log counters of a Job without touching its state.
func (q *Q) SetJobLogStats(ctx context.Context, jobID string, lines, bytes int64, truncated bool) error {
	_, err := q.exec(ctx, `UPDATE jobs SET log_lines = ?, log_bytes = ?, log_truncated = ? WHERE id = ?`, lines, bytes, Bool(truncated), jobID)
	return err
}

// JobHasSegments reports whether any log segment exists for the Job.
func (q *Q) JobHasSegments(ctx context.Context, jobID string) (bool, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM log_segments WHERE job_id = ?`, jobID).Scan(&n)
	return n > 0, err
}

// OutboxEvent is one row of the events table.
type OutboxEvent struct {
	ID, Type, OwnerID, RepoID, ActorID, Payload string
	CreatedAt                                   time.Time
}

// EventsAfter lists Events of the given types with id > after and created before cutoff, oldest first.
func (q *Q) EventsAfter(ctx context.Context, after string, cutoff time.Time, limit int, types []string) ([]OutboxEvent, error) {
	in, args := "", []any{after, q.ts(cutoff)}
	for i, t := range types {
		if i > 0 {
			in += ","
		}
		in += "?"
		args = append(args, t)
	}
	args = append(args, limit)
	rs, err := q.rows(ctx, `SELECT id, type, owner_id, repo_id, actor_id, payload, created_at FROM events WHERE id > ? AND created_at <= ? AND type IN (`+in+`) ORDER BY id LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []OutboxEvent
	for rs.Next() {
		var e OutboxEvent
		var ts Time
		var owner, repo, actor sql.NullString
		if err := rs.Scan(&e.ID, &e.Type, &owner, &repo, &actor, &e.Payload, &ts); err != nil {
			return nil, err
		}
		e.OwnerID, e.RepoID, e.ActorID, e.CreatedAt = owner.String, repo.String, actor.String, ts.T
		out = append(out, e)
	}
	return out, rs.Err()
}

// PushEventRank counts `push` Events of the same Repository and instant that sort before id: the
// position of a ref within one push (all refs of a push share one timestamp).
func (q *Q) PushEventRank(ctx context.Context, repoID string, at time.Time, id string) (n int, err error) {
	err = q.row(ctx, `SELECT COUNT(*) FROM events WHERE type = 'push' AND repo_id = ? AND created_at = ? AND id < ?`, repoID, q.ts(at), id).Scan(&n)
	return
}

// LatestRunFor returns the newest Run (by creation) of a Pipeline stem on a commit, any trigger kind.
func (q *Q) LatestRunFor(ctx context.Context, repoID, stem, sha string) (*Run, error) {
	return scanRun(q.row(ctx, `SELECT `+runCols+` FROM runs WHERE repo_id = ? AND pipeline_stem = ? AND sha = ? ORDER BY created_at DESC, number DESC LIMIT 1`, repoID, stem, sha))
}

// AutoMergeCandidate is an open Pull Request armed for "merge when checks pass".
type AutoMergeCandidate struct {
	RepoID   string
	Number   int
	Strategy string
	ByID     string
}

// AutoMergeCandidates lists armed, open Pull Requests whose head is sha.
func (q *Q) AutoMergeCandidates(ctx context.Context, sha string) ([]AutoMergeCandidate, error) {
	rs, err := q.rows(ctx, `SELECT i.repo_id, i.number, p.auto_merge_strategy, COALESCE(p.auto_merge_by, '')
 FROM pull_requests p JOIN issues i ON i.id = p.issue_id
 WHERE p.head_sha = ? AND p.auto_merge = 1 AND i.state = 'open' AND p.merged_at IS NULL`, sha)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []AutoMergeCandidate
	for rs.Next() {
		var c AutoMergeCandidate
		if err := rs.Scan(&c.RepoID, &c.Number, &c.Strategy, &c.ByID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rs.Err()
}

// RunsOnSHA lists the newest Run of each Pipeline on a commit (any trigger kind), by stem.
func (q *Q) RunsOnSHA(ctx context.Context, repoID, sha string) ([]*Run, error) {
	rs, err := q.rows(ctx, `SELECT `+runCols+` FROM runs WHERE repo_id = ? AND sha = ? ORDER BY created_at DESC, number DESC`, repoID, sha)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	seen := map[string]bool{}
	var out []*Run
	for rs.Next() {
		r, err := scanRun(rs)
		if err != nil {
			return nil, err
		}
		if !seen[r.PipelineStem] {
			seen[r.PipelineStem] = true
			out = append(out, r)
		}
	}
	return out, rs.Err()
}

// RunByTriggerEvent finds the Run created for a trigger event of one Pipeline (idempotent triggers).
func (q *Q) RunByTriggerEvent(ctx context.Context, repoID, eventID, stem string) (*Run, error) {
	return scanRun(q.row(ctx, `SELECT `+runCols+` FROM runs WHERE repo_id = ? AND trigger_event_id = ? AND pipeline_id = ?`, repoID, eventID, stem))
}
