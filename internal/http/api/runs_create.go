package api

import (
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
)

// runCreate builds the creation parameters for a manual dispatch.
func runCreate(r *domain.Repo, d *pipelinesvc.Detail, pl *plan.Plan, ev plan.Event, ref, sha, actorID string) runsvc.CreateParams {
	return runsvc.CreateParams{Repo: r, Pipeline: d.Model, Plan: pl, Path: d.Path, Format: d.Format, BlobSHA: d.BlobSHA, Source: d.Source,
		Event: ev, Trigger: "manual", Ref: ref, SHA: sha, Title: "Manual run", ActorID: actorID, Inputs: pl.Inputs}
}
