package run

import (
	"context"
	"errors"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ErrDuplicate means a Run for this trigger event already exists (idempotent triggers).
var ErrDuplicate = errors.New("a Run for this trigger event already exists")

// Starter creates Runs for system-initiated triggers (schedule, webhook): it reads the Pipeline
// file at the target ref's tip, plans it for the event and creates the Run. Skip markers are not consulted.
type Starter struct {
	Runs      *Service
	Pipelines *pipelinesvc.Service
	Engine    *gitengine.Engine
	ServerURL string
}

// StartRequest describes one trigger firing.
type StartRequest struct {
	Repo *domain.Repo
	Stem string
	// Ref is a branch or tag name that must exist.
	Ref string
	// Kind is the plan event kind (plan.KindSchedule or plan.KindWebhook); Trigger is the Run's trigger.
	Kind, Trigger string
	// EventID makes the trigger idempotent (unique per Pipeline).
	EventID string
	// ActorID is the User behind the firing ("" for system triggers); Actor and ActorKind fill git.actor and git.actor_kind.
	ActorID, Actor, ActorKind string
	Title                     string
	ScheduleIndex             int
}

// Start creates the Run. Errors are domain errors: not found (ref, Pipeline, schedule entry),
// invalid (the Pipeline has validation errors, or does not have the trigger), or ErrDuplicate.
func (s *Starter) Start(ctx context.Context, rq StartRequest) (*store.Run, error) {
	r := rq.Repo
	sha, kind, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev(rq.Ref)
	if err != nil || (kind != "branch" && kind != "tag") {
		return nil, domain.Err(domain.ErrNotFound, "ref.not_found", "the branch or tag does not exist")
	}
	detail, res, err := s.Pipelines.Get(ctx, r, rq.Ref, rq.Stem)
	if err != nil {
		return nil, err
	}
	if !res.OK || detail.Model == nil {
		return nil, domain.Err(domain.ErrInvalid, "pipeline.invalid", "the Pipeline has validation errors at this ref")
	}
	full := "refs/heads/" + rq.Ref
	if kind == "tag" {
		full = "refs/tags/" + rq.Ref
	}
	cfg := plan.DefaultConfig()
	cfg.RepoOwner, cfg.RepoName = r.Owner, r.Name
	cfg.RepoURL = strings.TrimRight(s.ServerURL, "/") + "/" + r.Owner + "/" + r.Name
	ev := plan.Event{Kind: rq.Kind, Ref: full, After: sha, Actor: rq.Actor, ActorKind: rq.ActorKind, ScheduleIndex: rq.ScheduleIndex, DefaultBranch: r.DefaultBranch}
	pl, _, err := plan.Build(detail.Model, rq.Stem, ev, cfg, nil)
	if err != nil {
		return nil, err
	}
	if !pl.Matched {
		return nil, domain.Err(domain.ErrInvalid, "pipeline.not_triggerable", "the Pipeline does not have this trigger at this ref")
	}
	run, err := s.Runs.Create(ctx, CreateParams{Repo: r, Pipeline: detail.Model, PipelineID: rq.Stem, Plan: pl, Path: detail.Path, Format: detail.Format, BlobSHA: detail.BlobSHA,
		Source: detail.Source, Event: ev, Trigger: rq.Trigger, Ref: full, SHA: sha, Title: rq.Title, EventID: rq.EventID, ActorID: rq.ActorID, Inputs: pl.Inputs})
	if err != nil {
		if store.IsUniqueViolation(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return run, nil
}

// DispatchRequest is a manual start of a Pipeline (REST dispatch and the MCP run_trigger tool).
type DispatchRequest struct {
	Repo   *domain.Repo
	Stem   string
	Ref    string // branch or tag; the default branch when empty
	Inputs map[string]string
	// ActorID and Actor identify the User who started it.
	ActorID, Actor string
}

// Dispatch plans and creates a manual Run (M13 §4.3). Errors are domain errors with rules
// ref.not_found, pipeline.invalid, the Pipeline's input error code, or pipeline.not_manual (all invalid).
func (s *Starter) Dispatch(ctx context.Context, rq DispatchRequest) (*store.Run, error) {
	r := rq.Repo
	if rq.Ref == "" {
		rq.Ref = r.DefaultBranch
	}
	sha, kind, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev(rq.Ref)
	if err != nil || (kind != "branch" && kind != "tag") {
		return nil, domain.Err(domain.ErrInvalid, "ref.not_found", "the branch or tag does not exist")
	}
	detail, res, err := s.Pipelines.Get(ctx, r, rq.Ref, rq.Stem)
	if err != nil {
		return nil, err
	}
	if !res.OK || detail.Model == nil {
		return nil, domain.Err(domain.ErrInvalid, "pipeline.invalid", "the Pipeline has validation errors at this ref")
	}
	full := "refs/heads/" + rq.Ref
	if kind == "tag" {
		full = "refs/tags/" + rq.Ref
	}
	cfg := plan.DefaultConfig()
	cfg.RepoOwner, cfg.RepoName = r.Owner, r.Name
	cfg.RepoURL = strings.TrimRight(s.ServerURL, "/") + "/" + r.Owner + "/" + r.Name
	ev := plan.Event{Kind: plan.KindManual, Ref: full, After: sha, Inputs: rq.Inputs, DefaultBranch: r.DefaultBranch, Actor: rq.Actor}
	pl, ierrs, err := plan.Build(detail.Model, rq.Stem, ev, cfg, nil)
	if err != nil {
		return nil, err
	}
	if len(ierrs) > 0 {
		return nil, domain.Err(domain.ErrInvalid, ierrs[0].Code, ierrs[0].Msg)
	}
	if !pl.Matched {
		return nil, domain.Err(domain.ErrInvalid, "pipeline.not_manual", "this Pipeline cannot be started manually")
	}
	return s.Runs.Create(ctx, CreateParams{Repo: r, Pipeline: detail.Model, Plan: pl, Path: detail.Path, Format: detail.Format, BlobSHA: detail.BlobSHA, Source: detail.Source,
		Event: ev, Trigger: "manual", Ref: full, SHA: sha, Title: "Manual run", ActorID: rq.ActorID, Inputs: pl.Inputs})
}
