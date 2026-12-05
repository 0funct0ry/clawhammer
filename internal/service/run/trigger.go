package run

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// CursorKey is the settings row that remembers the last processed outbox Event.
const CursorKey = "run_trigger_cursor"

var skipMarkers = []string{"[skip ci]", "[ci skip]", "[no ci]", "[skip clawhammer]", "[clawhammer skip]"}

// Skipped reports whether text contains a skip marker (case-insensitive).
func Skipped(text string) bool {
	l := strings.ToLower(text)
	for _, m := range skipMarkers {
		if strings.Contains(l, m) {
			return true
		}
	}
	return false
}

// Trigger turns outbox Events (push, pull.*) into Runs. It is a durable consumer: the cursor
// survives restarts, nothing is coalesced, and the unique (trigger_event_id, pipeline) index makes
// reprocessing harmless.
type Trigger struct {
	Runs      *Service
	Pipelines *pipelinesvc.Service
	Engine    *gitengine.Engine
	Access    *access.Service
	ServerURL string
	// MaxRefsPerPush caps how many refs of one push trigger Runs (default 3).
	MaxRefsPerPush int
	// Lag delays processing so Events from transactions that commit late are not skipped (default 1s).
	Lag time.Duration
	Log interface{ Error(msg string, args ...any) }
}

// Start processes Events until ctx ends.
func (t *Trigger) Start(ctx context.Context) {
	go func() {
		tk := time.NewTicker(time.Second)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tk.C:
				_ = t.Process(ctx)
			}
		}
	}()
}

type outboxEvent struct {
	ID, Type, OwnerID, RepoID, ActorID string
	Payload                            map[string]any
	CreatedAt                          time.Time
}

// Process handles every pending Event once and advances the cursor; it returns the number handled.
func (t *Trigger) Process(ctx context.Context) error {
	q := t.Runs.Store.Q()
	for {
		cur, _, err := q.GetSetting(ctx, CursorKey)
		if err != nil {
			return err
		}
		evs, err := q.EventsAfter(ctx, cur, t.Runs.Now().Add(-t.Lag), 100, []string{"push", "pull.opened", "pull.updated", "pull.ready", "issue.reopened"})
		if err != nil || len(evs) == 0 {
			return err
		}
		for _, e := range evs {
			var p map[string]any
			_ = json.Unmarshal([]byte(e.Payload), &p)
			if err := t.handle(ctx, outboxEvent{e.ID, e.Type, e.OwnerID, e.RepoID, e.ActorID, p, e.CreatedAt}); err != nil {
				return err // cursor stays: retried next tick
			}
			if err := q.SetSetting(ctx, CursorKey, e.ID); err != nil {
				return err
			}
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func str(m map[string]any, k string) string { s, _ := m[k].(string); return s }

func (t *Trigger) handle(ctx context.Context, e outboxEvent) error {
	q := t.Runs.Store.Q()
	r, err := q.RepoByID(ctx, e.RepoID)
	if err != nil || r.IsArchived {
		return nil
	}
	if f, err := q.RepoFeaturesFor(ctx, r.ID); err != nil || !f.Pipelines {
		return nil
	}
	if e.Type == "push" && e.ActorID == "" && r.IsMirror {
		// A pull Mirror's pushes come from the system actor: Pipelines run only when opted in.
		if m, err := q.PullMirrorOfRepo(ctx, r.ID); err != nil || m == nil || !m.TriggerPipelines {
			return nil
		}
	}
	cfg := plan.DefaultConfig()
	cfg.RepoOwner, cfg.RepoName = r.Owner, r.Name
	cfg.RepoURL = strings.TrimRight(t.ServerURL, "/") + "/" + r.Owner + "/" + r.Name
	actor := ""
	if u, err := q.UserByID(ctx, e.ActorID); err == nil {
		actor = u.Username
	}
	rd := t.Engine.Reader(r.OwnerID, r.ID)
	var ev plan.Event
	var cp CreateParams
	cp.Repo, cp.EventID, cp.ActorID = r, e.ID, e.ActorID
	var sha string
	if e.Type == "push" {
		ref, after, before := str(e.Payload, "ref"), str(e.Payload, "after"), str(e.Payload, "before")
		if after == "" || strings.Trim(after, "0") == "" {
			return nil // branch or tag deleted
		}
		if !strings.HasPrefix(ref, "refs/heads/") && !strings.HasPrefix(ref, "refs/tags/") {
			return nil
		}
		max := t.MaxRefsPerPush
		if max <= 0 {
			max = 3
		}
		if rank, err := q.PushEventRank(ctx, e.RepoID, e.CreatedAt, e.ID); err == nil && rank >= max {
			return nil
		}
		sha = after
		ev = plan.Event{Kind: plan.KindPush, Ref: ref, Before: before, After: after, Actor: actor, DefaultBranch: r.DefaultBranch}
		if strings.Trim(before, "0") != "" {
			if ds, err := rd.Diff(before, after, gitengine.DiffOptions{MaxFiles: 1 << 30}); err == nil {
				ev.PathsKnown = true
				for _, d := range ds {
					ev.ChangedPaths = append(ev.ChangedPaths, d.Path)
					if d.OldPath != "" {
						ev.ChangedPaths = append(ev.ChangedPaths, d.OldPath)
					}
				}
			}
		}
		cp.Trigger, cp.Ref, cp.SHA = "push", ref, after
		if strings.HasPrefix(ref, "refs/tags/") {
			cp.Trigger = "tag"
		}
	} else {
		n, _ := e.Payload["number"].(float64)
		i, err := q.IssueByNumber(ctx, r.ID, int(n))
		if err != nil || i.Kind != "pr" || i.Pull == nil || i.State != domain.IssueOpen {
			return nil
		}
		action := map[string]string{"pull.opened": "opened", "pull.updated": "synchronized", "pull.ready": "ready", "issue.reopened": "reopened"}[e.Type]
		sha = str(e.Payload, "head_sha")
		if sha == "" {
			sha = i.Pull.HeadSHA
		}
		if Skipped(i.Title) {
			return nil
		}
		var labels []string
		for _, l := range i.Labels {
			labels = append(labels, l.Name)
		}
		ev = plan.Event{Kind: plan.KindPullRequest, Ref: "refs/pull/" + itoa(i.Number) + "/head", After: sha, Actor: actor, DefaultBranch: r.DefaultBranch,
			PR: &plan.PREvent{Number: i.Number, Base: i.Pull.BaseRef, Head: i.Pull.HeadRef, Draft: i.Pull.IsDraft, Labels: labels, Action: action}}
		if ds, err := rd.Diff(i.Pull.BaseSHA, sha, gitengine.DiffOptions{MaxFiles: 1 << 30}); err == nil {
			ev.PathsKnown = true
			for _, d := range ds {
				ev.ChangedPaths = append(ev.ChangedPaths, d.Path)
			}
		}
		cp.Trigger, cp.Ref, cp.SHA, cp.PRID, cp.Title, cp.HeadRepoID = "pr", ev.Ref, sha, i.ID, i.Title, i.Pull.HeadRepoID
		if i.Pull.HeadRepoID != r.ID {
			author, err := q.UserByID(ctx, i.Author.ID)
			cp.NeedsApproval = err != nil || !t.Access.Can(ctx, author, r, access.Write)
		}
		cp.ActorID = e.ActorID
	}
	c, err := rd.Commit(sha)
	if err != nil {
		return nil // commit not readable (gone): nothing to run
	}
	if Skipped(c.Message) {
		return nil
	}
	if cp.Title == "" {
		cp.Title, _, _ = strings.Cut(strings.TrimSpace(c.Message), "\n")
	}
	found, err := t.Pipelines.EvaluateSHA(ctx, r, sha)
	if err != nil {
		return nil
	}
	for _, f := range found {
		if !f.OK || f.Pipeline == nil {
			continue
		}
		pl, _, err := plan.Build(f.Pipeline, f.Stem, ev, cfg, nil)
		if err != nil || pl == nil || !pl.Matched {
			continue
		}
		p := cp
		p.Event = ev
		p.Pipeline, p.PipelineID, p.Plan, p.Path, p.Format, p.BlobSHA, p.Source, p.Inputs = f.Pipeline, f.Stem, pl, f.Path, f.Format, f.BlobSHA, f.Source, pl.Inputs
		if _, err := t.Runs.Create(ctx, p); err != nil && !store.IsUniqueViolation(err) {
			var de *domain.Error
			if errors.As(err, &de) && (de.Kind == domain.ErrDenied || de.Kind == domain.ErrQuota || de.Kind == domain.ErrLocked) {
				continue // an Autonomy Policy refused this Agent's trigger; the denial is already recorded
			}
			return err
		}
	}
	return nil
}
