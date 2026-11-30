package run

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/failures"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// failureHistory bounds "seen before" lookups (the Run retention bound).
const failureHistory = 90 * 24 * time.Hour

type pendingReports struct {
	findings []failures.Finding
	missing  []string
}

type failureState struct {
	mu      sync.Mutex
	pending map[string]*pendingReports
}

func reportSpecs(sp ExecSpec) []proto.ReportSpec {
	var out []proto.ReportSpec
	for _, r := range sp.Reports {
		out = append(out, proto.ReportSpec{Format: r.Format, Path: r.Path})
	}
	return out
}

// ReportFiles implements proto.Server: parse and mask the reports now (the Job's Secrets are still
// registered), keep the findings until Complete knows the conclusion. Parsing never fails the Job.
func (b *Backend) ReportFiles(ctx context.Context, jobID string, files []proto.ReportFile) error {
	if _, err := b.Store.Q().JobByID(ctx, jobID); err != nil {
		return err
	}
	pr := &pendingReports{}
	for _, f := range files {
		if f.Missing {
			pr.missing = append(pr.missing, f.Path)
			continue
		}
		fs, _ := failures.Parse(f.Format, f.Data)
		for i := range fs {
			fs[i].StepIndex = f.StepIndex
			if fs[i].Rule == "report.malformed" {
				fs[i].Path = ""
			}
			fs[i].Message = b.maskText(jobID, fs[i].Message)
			fs[i].Excerpt = b.maskText(jobID, fs[i].Excerpt)
			fs[i].Test = b.maskText(jobID, fs[i].Test)
		}
		pr.findings = append(pr.findings, fs...)
	}
	b.fail.mu.Lock()
	if b.fail.pending == nil {
		b.fail.pending = map[string]*pendingReports{}
	}
	b.fail.pending[jobID] = pr
	b.fail.mu.Unlock()
	return nil
}

func (b *Backend) maskText(jobID, s string) string {
	if b.Masker != nil && s != "" {
		return b.Masker.Mask(jobID, s)
	}
	return s
}

func (b *Backend) takePending(jobID string) *pendingReports {
	b.fail.mu.Lock()
	defer b.fail.mu.Unlock()
	p := b.fail.pending[jobID]
	delete(b.fail.pending, jobID)
	return p
}

// Complete concludes a Job attempt and then records its failures (best effort: findings are
// informational and never change the conclusion).
func (b *Backend) Complete(ctx context.Context, jobID string, res proto.Result) error {
	if err := b.Service.Complete(ctx, jobID, res); err != nil {
		return err
	}
	if err := b.recordFailures(ctx, jobID); err != nil && b.Logs != nil {
		_ = err // never fail the Job over findings
	}
	return nil
}

func (b *Backend) recordFailures(ctx context.Context, jobID string) error {
	q := b.Store.Q()
	j, err := q.JobByID(ctx, jobID)
	if err != nil {
		return err
	}
	pend := b.takePending(jobID)
	if j.Status != store.JobCompleted {
		return nil // retried: the next attempt records
	}
	r, err := q.RunByID(ctx, j.RunID)
	if err != nil {
		return err
	}
	now := b.Now()
	if j.Conclusion == store.ConclCancelled || j.Conclusion == store.ConclSkipped {
		return q.ReplaceJobFailures(ctx, jobID, nil, now)
	}
	var fs []failures.Finding
	if pend != nil {
		fs = pend.findings
		if j.Conclusion == store.ConclSuccess {
			for _, m := range pend.missing {
				fs = append(fs, failures.Finding{Tool: "report", Kind: failures.KindReport, Severity: failures.SevWarning, Rule: "report.missing",
					Message: "declared report " + m + " was not produced", StepIndex: -1})
			}
		}
	}
	steps, _ := q.StepsOfJob(ctx, jobID)
	var failing *store.Step
	for _, st := range steps {
		if st.Conclusion == store.ConclFailure || st.Conclusion == store.ConclTimedOut {
			failing = st
			break
		}
	}
	var logRange []int
	failed := j.Conclusion == store.ConclFailure || j.Conclusion == store.ConclTimedOut
	if failed {
		hasErr := false
		for _, f := range fs {
			if f.Severity == failures.SevError {
				hasErr = true
			}
		}
		sf := failures.StepFailure{JobKey: j.Key, Name: "job", Index: -1, TimedOut: j.Conclusion == store.ConclTimedOut}
		var sp ExecSpec
		_ = json.Unmarshal([]byte(j.Spec), &sp)
		sf.Timeout = sp.Timeout
		var texts []string
		var nos []int
		if failing != nil {
			sf.Name, sf.Index, sf.ExitCode = failing.Name, failing.Idx, failing.ExitCode
			texts, nos, logRange = b.stepLines(ctx, j, failing.Idx)
			sf.First, sf.Last = rangeOf(logRange)
		}
		h := failures.Heuristic(texts, nos, sf)
		if hasErr {
			h = h[len(h)-1:] // reports explain the failure; keep only the Step-exit finding
		}
		fs = append(fs, h...)
	}
	rows, dropped := failures.Finalize(fs)
	if len(rows) == 0 {
		return q.ReplaceJobFailures(ctx, jobID, nil, now)
	}
	fps := make([]string, len(rows))
	for i, f := range rows {
		fps[i] = f.Fingerprint
	}
	seen, err := q.FirstSeenRuns(ctx, r.RepoID, r.PipelineStem, r.HeadRepoID, fps, now.Add(-failureHistory))
	if err != nil {
		return err
	}
	stepID := map[int]string{}
	for _, st := range steps {
		stepID[st.Idx] = st.ID
	}
	var dbRows []*store.FailureRow
	var entries []failures.Entry
	for _, f := range rows {
		first := seen[f.Fingerprint]
		if first == 0 || first > r.Number {
			first = r.Number
		}
		dbRows = append(dbRows, &store.FailureRow{RepoID: r.RepoID, RunID: r.ID, StepID: stepID[f.StepIndex], Attempt: j.Attempt, Tool: f.Tool, Kind: f.Kind,
			Severity: f.Severity, Test: f.Test, Path: f.Path, Line: f.Line, Col: f.Col, EndLine: f.EndLine, Rule: f.Rule, Message: f.Message,
			Excerpt: f.Excerpt, Occurrences: f.Occurrences, StepIndex: f.StepIndex, LogFirst: f.LogFirst, LogLast: f.LogLast, Fingerprint: f.Fingerprint, FirstSeenRun: first})
		entries = append(entries, EntryOf(j, f, first))
	}
	if err := q.ReplaceJobFailures(ctx, jobID, dbRows, now); err != nil {
		return err
	}
	return b.storeBundle(ctx, r, j, steps, failing, entries, dropped, logRange, now)
}

// EntryOf converts a finding to a bundle entry.
func EntryOf(j *store.Job, f failures.Finding, firstSeen int) failures.Entry {
	e := failures.Entry{Tool: f.Tool, Severity: f.Severity, Kind: f.Kind, Test: f.Test, Path: f.Path, Line: f.Line, Col: f.Col, EndLine: f.EndLine,
		Rule: f.Rule, Message: f.Message, Excerpt: f.Excerpt, Fingerprint: f.Fingerprint, FirstSeenRun: firstSeen}
	if f.Occurrences > 1 {
		e.Occurrences = f.Occurrences
	}
	if f.StepIndex >= 0 {
		si := f.StepIndex
		e.Step = &si
	}
	if f.LogFirst > 0 {
		e.LogRef = &failures.LogRef{JobID: j.ID, Attempt: j.Attempt, Lines: []int{f.LogFirst, f.LogLast}}
	}
	return e
}

// RowEntry converts a stored row to a bundle entry.
func RowEntry(f *store.FailureRow) failures.Entry {
	fi := failures.Finding{Tool: f.Tool, Severity: f.Severity, Kind: f.Kind, Test: f.Test, Path: f.Path, Line: f.Line, Col: f.Col, EndLine: f.EndLine,
		Rule: f.Rule, Message: f.Message, Excerpt: f.Excerpt, StepIndex: f.StepIndex, LogFirst: f.LogFirst, LogLast: f.LogLast,
		Fingerprint: f.Fingerprint, Occurrences: f.Occurrences}
	return EntryOf(&store.Job{ID: f.JobID, Attempt: f.Attempt}, fi, f.FirstSeenRun)
}

func rangeOf(r []int) (int, int) {
	if len(r) == 2 {
		return r[0], r[1]
	}
	return 0, 0
}

// stepLines reads a Step's stored log lines (last 400) with their numbers and the Step's full range.
func (b *Backend) stepLines(ctx context.Context, j *store.Job, idx int) (texts []string, nos []int, rng []int) {
	if b.Logs == nil {
		return
	}
	var all []string
	var allNos []int
	after := 0
	for {
		ls, err := b.Logs.Read(ctx, j.ID, j.Attempt, after, 5000)
		if err != nil || len(ls) == 0 {
			break
		}
		for _, l := range ls {
			after = l.N
			if l.Step == idx {
				all, allNos = append(all, l.Text), append(allNos, l.N)
			}
		}
	}
	if len(allNos) == 0 {
		return
	}
	rng = []int{allNos[0], allNos[len(allNos)-1]}
	if len(all) > failures.HeuristicWindow {
		all, allNos = all[len(all)-failures.HeuristicWindow:], allNos[len(allNos)-failures.HeuristicWindow:]
	}
	return all, allNos, rng
}

func matrixOf(j *store.Job) map[string]string {
	var m map[string]any
	_ = json.Unmarshal([]byte(j.Matrix), &m)
	if len(m) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, v := range m {
		out[k] = fmt.Sprint(v)
	}
	return out
}

// JobInfoOf describes a Job for bundles; the exit code is the failing Step's.
func JobInfoOf(j *store.Job, steps []*store.Step) (failures.JobInfo, *failures.StepInfo) {
	info := failures.JobInfo{Key: j.Key, Matrix: matrixOf(j), Conclusion: j.Conclusion}
	var si *failures.StepInfo
	for _, st := range steps {
		if st.Conclusion == store.ConclFailure || st.Conclusion == store.ConclTimedOut {
			c := st.ExitCode
			info.ExitCode = &c
			si = &failures.StepInfo{Index: st.Idx, Name: st.Name}
			break
		}
	}
	return info, si
}

func (b *Backend) storeBundle(ctx context.Context, r *store.Run, j *store.Job, steps []*store.Step, failing *store.Step, entries []failures.Entry, dropped int, logRange []int, now time.Time) error {
	if b.Blobs == nil {
		return nil
	}
	info, si := JobInfoOf(j, steps)
	jb := failures.JobBundle{Run: failures.RunInfo{ID: r.ID, Number: r.Number, SHA: r.SHA, Ref: r.Ref}, Job: info, Step: si,
		Summary: failures.Summary{Truncated: dropped}, Failures: entries}
	if len(logRange) == 2 {
		jb.LogRef = &failures.LogRef{JobID: j.ID, Attempt: j.Attempt, Lines: logRange}
	}
	data, _, err := failures.BuildJobBundle(jb)
	if err != nil {
		return err
	}
	key := "artifacts/" + r.ID + "/" + j.ID + "/failures.json"
	n, err := b.Blobs.PutStream(ctx, key, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	var exp *time.Time
	if ret := b.limits().ArtifactRetention; ret > 0 {
		t := now.Add(ret)
		exp = &t
	}
	row := &store.ArtifactRow{RepoID: r.RepoID, RunID: r.ID, JobID: j.ID, Name: "failures.json", Kind: "failure_bundle", BlobKey: key, Size: n, FileCount: 1, ExpiresAt: exp}
	if err := b.Store.Q().InsertArtifact(ctx, row, now); err != nil && !store.IsUniqueViolation(err) {
		return err
	}
	return nil
}

// SortedJobs orders Jobs for bundles: by Ord then key.
func SortedJobs(js []*store.Job) []*store.Job {
	out := append([]*store.Job(nil), js...)
	sort.SliceStable(out, func(i, k int) bool {
		if out[i].Ord != out[k].Ord {
			return out[i].Ord < out[k].Ord
		}
		return strings.Compare(out[i].Key, out[k].Key) < 0
	})
	return out
}

// FailureFilter narrows a Run bundle (also used by the MCP run_failures tool).
type FailureFilter struct {
	Job         string // job key or id
	MinSeverity string // error|warning|note
	PathPrefix  string
	OnlyNew     bool
	Limit       int // total entries; 0 = 200
}

// MaxFailureLimit is the largest accepted limit.
const MaxFailureLimit = 1000

// BuildRunBundle merges the stored findings of a Run's Jobs (no Run-level table).
func BuildRunBundle(ctx context.Context, q *store.Q, r *store.Run, f FailureFilter) (*failures.RunBundle, error) {
	if f.Limit <= 0 {
		f.Limit = 200
	}
	if f.Limit > MaxFailureLimit {
		f.Limit = MaxFailureLimit
	}
	jobs, err := q.JobsOfRun(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	rows, err := q.FailuresOfRun(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	byJob := map[string][]*store.FailureRow{}
	for _, row := range rows {
		byJob[row.JobID] = append(byJob[row.JobID], row)
	}
	minRank := 2
	if f.MinSeverity != "" {
		minRank = failures.SevRank(f.MinSeverity)
	}
	b := &failures.RunBundle{Schema: failures.Schema, Run: failures.RunInfo{ID: r.ID, Number: r.Number, SHA: r.SHA, Ref: r.Ref},
		Partial: r.Status != store.RunCompleted, Jobs: []failures.RunJob{}}
	left := f.Limit
	for _, j := range SortedJobs(jobs) {
		if f.Job != "" && f.Job != j.Key && f.Job != j.ID {
			continue
		}
		if j.Status != store.JobCompleted {
			continue
		}
		steps, _ := q.StepsOfJob(ctx, j.ID)
		info, si := JobInfoOf(j, steps)
		rj := failures.RunJob{Key: j.Key, Matrix: info.Matrix, JobID: j.ID, Conclusion: j.Conclusion, ExitCode: info.ExitCode, Step: si, Failures: []failures.Entry{}}
		for _, row := range byJob[j.ID] {
			if failures.SevRank(row.Severity) > minRank || (f.PathPrefix != "" && !strings.HasPrefix(row.Path, f.PathPrefix)) ||
				(f.OnlyNew && row.FirstSeenRun != r.Number) {
				continue
			}
			if left == 0 {
				b.Next = "limit"
				rj.Summary.Truncated++
				continue
			}
			left--
			rj.Failures = append(rj.Failures, RowEntry(row))
		}
		failures.SortEntries(rj.Failures)
		s := failures.Summarize(rj.Failures, rj.Summary.Truncated)
		rj.Summary = s
		b.Jobs = append(b.Jobs, rj)
		b.Summary = b.Summary.Merge(s)
	}
	return b, nil
}

// JobFailureBundle returns one Job's bundle as stored (rebuilt from rows).
func JobFailureBundle(ctx context.Context, q *store.Q, r *store.Run, j *store.Job) (*failures.JobBundle, error) {
	rows, err := q.FailuresOfJob(ctx, j.ID)
	if err != nil {
		return nil, err
	}
	steps, _ := q.StepsOfJob(ctx, j.ID)
	info, si := JobInfoOf(j, steps)
	jb := &failures.JobBundle{Schema: failures.Schema, Run: failures.RunInfo{ID: r.ID, Number: r.Number, SHA: r.SHA, Ref: r.Ref}, Job: info, Step: si, Failures: []failures.Entry{}}
	for _, row := range rows {
		jb.Failures = append(jb.Failures, RowEntry(row))
	}
	failures.SortEntries(jb.Failures)
	jb.Summary = failures.Summarize(jb.Failures, 0)
	return jb, nil
}
