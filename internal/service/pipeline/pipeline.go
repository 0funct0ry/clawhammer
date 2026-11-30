// Package pipeline is the Pipeline service: it validates Pipeline files after
// refs move, keeps the default-branch `pipelines` index, posts the red
// `clawhammer/pipelines` commit status, and serves definitions and plans.
// Validation is advisory: a push is never delayed or rejected because of it.
package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/pipeline/cron"
	"log/slog"
	"path"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// StatusContext is the commit-status context this service writes.
const StatusContext = "clawhammer/pipelines"

type pending struct {
	repo    *domain.Repo
	refs    map[string]string // ref -> newest sha
	reindex bool
}

// Service manages the Pipeline index and statuses.
type Service struct {
	Store  *store.Store
	Engine *gitengine.Engine
	Log    *slog.Logger
	Now    func() time.Time
	// MaxFileBytes is `pipelines.max_file_bytes`.
	MaxFileBytes int
	// Sync processes work inline instead of on the worker (tests).
	Sync bool

	mu      sync.Mutex
	pend    map[string]*pending
	wake    chan struct{}
	busy    sync.WaitGroup
	parsed  atomic.Int64 // trees parsed, for coalescing tests
	started bool
}

// New returns a Pipeline service.
func New(st *store.Store, e *gitengine.Engine, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{Store: st, Engine: e, Log: log, Now: time.Now, MaxFileBytes: 256 << 10,
		pend: map[string]*pending{}, wake: make(chan struct{}, 1)}
}

// Parsed returns how many ref trees were validated so far.
func (s *Service) Parsed() int64 { return s.parsed.Load() }

func (s *Service) enabled(ctx context.Context, r *domain.Repo) bool {
	f, err := s.Store.Q().RepoFeaturesFor(ctx, r.ID)
	return err == nil && f.Pipelines
}

// RefsMoved queues validation of the moved refs, coalesced per repository (the
// newest sha per ref wins). It returns immediately.
func (s *Service) RefsMoved(ctx context.Context, r *domain.Repo, cmds []gitengine.Command) {
	s.enqueue(r, func(p *pending) {
		for _, c := range cmds {
			if c.IsDelete() {
				delete(p.refs, c.Ref)
				continue
			}
			p.refs[c.Ref] = c.New
		}
	})
}

// Reindex queues a rebuild of the default-branch index (default branch changed,
// new or restored Repository, feature switched on).
func (s *Service) Reindex(ctx context.Context, r *domain.Repo) {
	s.enqueue(r, func(p *pending) { p.reindex = true })
}

func (s *Service) enqueue(r *domain.Repo, f func(*pending)) {
	s.mu.Lock()
	p := s.pend[r.ID]
	if p == nil {
		p = &pending{refs: map[string]string{}}
		s.pend[r.ID] = p
		s.busy.Add(1)
	}
	cp := *r
	p.repo = &cp
	f(p)
	s.mu.Unlock()
	if s.Sync {
		s.RunPending(context.Background())
		return
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Start runs the background worker until ctx is done.
func (s *Service) Start(ctx context.Context) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.wake:
				s.RunPending(ctx)
			}
		}
	}()
}

// RunPending processes all queued work now, one repository at a time.
func (s *Service) RunPending(ctx context.Context) {
	for {
		s.mu.Lock()
		var id string
		var p *pending
		for k, v := range s.pend {
			id, p = k, v
			break
		}
		if p != nil {
			delete(s.pend, id)
		}
		s.mu.Unlock()
		if p == nil {
			return
		}
		func() {
			defer s.busy.Done()
			defer func() {
				if r := recover(); r != nil && s.Log != nil {
					s.Log.Error("pipeline validation panicked", "repo", id, "panic", r)
				}
			}()
			if err := s.process(ctx, p); err != nil && s.Log != nil {
				s.Log.Error("pipeline validation failed", "repo", id, "err", err)
			}
		}()
	}
}

// Wait blocks until the queue is empty (tests).
func (s *Service) Wait() { s.busy.Wait() }

func (s *Service) process(ctx context.Context, p *pending) error {
	r, err := s.Store.Q().RepoByID(ctx, p.repo.ID)
	if err != nil {
		return nil // deleted meanwhile
	}
	if !s.enabled(ctx, r) {
		return nil
	}
	refs := make([]string, 0, len(p.refs))
	for ref := range p.refs {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	defRef := "refs/heads/" + r.DefaultBranch
	indexed := false
	for _, ref := range refs {
		sha := p.refs[ref]
		if !strings.HasPrefix(ref, "refs/heads/") && !strings.HasPrefix(ref, "refs/tags/") {
			continue
		}
		files, blobs, err := s.discover(r, sha)
		if err != nil {
			s.Log.Error("pipeline discovery failed", "repo", r.ID, "ref", ref, "err", err)
			continue
		}
		s.parsed.Add(1)
		rs := validate.Files(files)
		if ref == defRef {
			if err := s.index(ctx, r, sha, rs, blobs); err != nil {
				return err
			}
			indexed = true
		}
		if validate.HasErrors(rs) {
			if err := s.postInvalid(ctx, r, sha, rs); err != nil {
				return err
			}
		}
	}
	if p.reindex && !indexed {
		return s.IndexDefault(ctx, r)
	}
	return nil
}

// IndexDefault rebuilds the index from the default branch tip.
func (s *Service) IndexDefault(ctx context.Context, r *domain.Repo) error {
	sha, _, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev(r.DefaultBranch)
	if err != nil || sha == "" {
		return nil // empty repository
	}
	files, blobs, err := s.discover(r, sha)
	if err != nil {
		return err
	}
	s.parsed.Add(1)
	return s.index(ctx, r, sha, validate.Files(files), blobs)
}

// discover reads the Pipeline files of a commit; blobs maps path to blob sha.
func (s *Service) discover(r *domain.Repo, sha string) ([]validate.File, map[string]string, error) {
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	var files []validate.File
	blobs := map[string]string{}
	for _, dir := range []string{".clawhammer", ".clawhammer/pipelines"} {
		ents, err := rd.Tree(sha, dir)
		if err != nil {
			continue // directory absent
		}
		for _, e := range ents {
			p := dir + "/" + e.Name
			if e.Type != "blob" || e.Mode == "120000" || !validate.IsPipelinePath(p) {
				continue
			}
			if len(files) > validate.MaxFiles {
				break
			}
			blobs[p] = e.SHA
			if e.Size > int64(s.MaxFileBytes) {
				files = append(files, validate.File{Path: p, Oversize: true})
				continue
			}
			b, err := rd.Blob(sha, p, int64(s.MaxFileBytes)+1)
			if err != nil {
				return nil, nil, err
			}
			files = append(files, validate.File{Path: p, Content: string(b.Content)})
		}
	}
	return files, blobs, nil
}

func (s *Service) index(ctx context.Context, r *domain.Repo, sha string, rs []*validate.Result, blobs map[string]string) error {
	now := s.Now()
	return s.Store.Tx(ctx, func(q *store.Q) error {
		keep := make([]string, 0, len(rs))
		for _, res := range rs {
			row := rowOf(r.ID, sha, res, blobs[res.Path], now)
			if err := q.UpsertPipeline(ctx, row); err != nil {
				return err
			}
			keep = append(keep, res.Path)
		}
		if err := q.HidePipelinesExcept(ctx, r.ID, keep, now); err != nil {
			return err
		}
		if err := syncSchedules(ctx, q, r, rs, now); err != nil {
			return err
		}
		return q.SetPipelineIndex(ctx, r.ID, sha, now)
	})
}

func jsonOf(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// TriggerKinds lists the trigger kinds a Pipeline declares ("manual" when `on` is absent).
func TriggerKinds(res *validate.Result) []string {
	out := []string{}
	if res.Pipeline == nil {
		return out
	}
	t := res.Pipeline.On
	if t == nil {
		return []string{"manual"}
	}
	if t.Push != nil {
		out = append(out, "push")
	}
	if t.PullRequest != nil {
		out = append(out, "pull_request")
	}
	if len(t.Schedule) > 0 {
		out = append(out, "schedule")
	}
	if t.Manual != nil {
		out = append(out, "manual")
	}
	if t.Webhook != nil {
		out = append(out, "webhook")
	}
	if t.Agent != nil {
		out = append(out, "agent")
	}
	return out
}

// JobCount counts Job instances after matrix expansion.
func JobCount(res *validate.Result) int {
	if res.Pipeline == nil || !res.OK {
		return 0
	}
	n := 0
	for _, j := range res.Pipeline.Jobs {
		if ex, err := plan.Expand(j.Value.Matrix); err == nil {
			n += len(ex.Combos)
		} else {
			n++
		}
	}
	return n
}

func rowOf(repoID, sha string, res *validate.Result, blob string, now time.Time) *store.PipelineRow {
	name := res.Stem
	if res.Pipeline != nil && res.Pipeline.Name != "" {
		name = string(res.Pipeline.Name)
	}
	last := ""
	if len(res.Errors) > 0 {
		e := res.Errors[0]
		last = fmt.Sprintf("%d:%d %s: %s", e.Line, e.Col, e.Code, e.Message)
	}
	return &store.PipelineRow{RepoID: repoID, Path: res.Path, Stem: res.Stem, Name: name, Format: res.Format,
		LastParsedSHA: sha, BlobSHA: blob, LastError: last, Triggers: jsonOf(TriggerKinds(res)), JobCount: JobCount(res),
		Errors: jsonOf(res.Errors), Warnings: jsonOf(res.Warnings), ParsedAt: now}
}

func plural(n int, w string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, w)
	}
	return fmt.Sprintf("%d %ss", n, w)
}

// InvalidDescription renders "Pipeline invalid: 3 errors in ci.yaml and 1 more file".
func InvalidDescription(rs []*validate.Result) (string, *validate.Result) {
	total, files := 0, 0
	var first *validate.Result
	for _, r := range rs {
		if len(r.Errors) > 0 {
			total += len(r.Errors)
			files++
			if first == nil {
				first = r
			}
		}
	}
	if first == nil {
		return "", nil
	}
	d := fmt.Sprintf("Pipeline invalid: %s in %s", plural(total, "error"), path.Base(first.Path))
	if files > 1 {
		d += fmt.Sprintf(" and %s", plural(files-1, "more file"))
	}
	return d, first
}

func (s *Service) postInvalid(ctx context.Context, r *domain.Repo, sha string, rs []*validate.Result) error {
	desc, first := InvalidDescription(rs)
	if first == nil {
		return nil
	}
	url := fmt.Sprintf("/%s/%s/runs/pipelines/%s?ref=%s", r.Owner, r.Name, first.Stem, sha)
	return s.Store.Tx(ctx, func(q *store.Q) error {
		return q.InsertCommitStatus(ctx, r.ID, store.CommitStatus{SHA: sha, Context: StatusContext, State: store.StatusFailure, Description: desc, TargetURL: url}, "", s.Now())
	})
}

// Backfill indexes Repositories that were never indexed, in batches of 20 (startup task).
func (s *Service) Backfill(ctx context.Context) (int, error) {
	done := 0
	for {
		batch, err := s.Store.Q().ReposWithoutPipelineIndex(ctx, 20)
		if err != nil || len(batch) == 0 {
			return done, err
		}
		for _, r := range batch {
			if ctx.Err() != nil {
				return done, ctx.Err()
			}
			if s.enabled(ctx, r) {
				if err := s.IndexDefault(ctx, r); err != nil && s.Log != nil {
					s.Log.Error("pipeline backfill failed", "repo", r.ID, "err", err)
				}
			}
			// mark as seen even when empty or disabled so the batch loop terminates
			sha, _ := s.Store.Q().PipelineIndexSHA(ctx, r.ID)
			if sha == "" {
				_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.SetPipelineIndex(ctx, r.ID, "-", s.Now()) })
			}
			done++
		}
	}
}

var _ = parse.Format

// MaxSchedules is the number of schedule entries registered per Repository (more are not registered).
const MaxSchedules = 50

// syncSchedules registers the `on.schedule` entries of the valid Pipelines of the default branch.
// Rows of invalid Pipelines are kept (they simply fire nothing); rows of Pipelines that no longer
// exist and of removed entries are deleted; an entry whose cron, timezone and branch are
// unchanged keeps its next_at.
func syncSchedules(ctx context.Context, q *store.Q, r *domain.Repo, rs []*validate.Result, now time.Time) error {
	var present, valid []string
	var want []*store.ScheduleRow
	count := 0
	for _, res := range rs {
		present = append(present, res.Stem)
		if !res.OK || res.Pipeline == nil {
			continue
		}
		valid = append(valid, res.Stem)
		if res.Pipeline.On == nil {
			continue
		}
		for i, sc := range res.Pipeline.On.Schedule {
			count++
			if count > MaxSchedules {
				continue // reported by the trigger.schedule.limit warning
			}
			spec, err := cron.Parse(sc.Cron)
			if err != nil {
				continue
			}
			loc, err := cron.Location(sc.Timezone)
			if err != nil {
				continue
			}
			tz := sc.Timezone
			if tz == "" {
				tz = "UTC"
			}
			next := spec.Next(now.In(loc)).UTC()
			row := &store.ScheduleRow{Stem: res.Stem, EntryIndex: i, Cron: sc.Cron, Timezone: tz, Branch: sc.Branch}
			if !next.IsZero() {
				row.NextAt = &next
			}
			want = append(want, row)
		}
	}
	if err := q.DeleteSchedulesExcept(ctx, r.ID, present); err != nil {
		return err
	}
	return q.SyncSchedules(ctx, r.ID, valid, want)
}
