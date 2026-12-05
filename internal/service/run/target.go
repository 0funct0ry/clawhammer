package run

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ErrJobNotFound answers every Job the caller cannot read, so existence never leaks.
func ErrJobNotFound() error { return domain.Err(domain.ErrNotFound, "job.not_found", "job not found") }

// JobTarget loads a Job with its Run and Repository after the read-access check
// (canRead decides access to the Repository; the Pipelines feature switch must be on).
// Anything unreadable is job.not_found. Token scopes are the caller's concern.
func JobTarget(ctx context.Context, q *store.Q, canRead func(*domain.Repo) bool, jobID string) (*store.Job, *store.Run, *domain.Repo, error) {
	j, err := q.JobByID(ctx, jobID)
	if err != nil {
		return nil, nil, nil, ErrJobNotFound()
	}
	run, err := q.RunByID(ctx, j.RunID)
	if err != nil {
		return nil, nil, nil, ErrJobNotFound()
	}
	r, err := q.RepoByID(ctx, run.RepoID)
	if err != nil || !canRead(r) {
		return nil, nil, nil, ErrJobNotFound()
	}
	if f, err := q.RepoFeaturesFor(ctx, r.ID); err != nil || !f.Pipelines {
		return nil, nil, nil, ErrJobNotFound()
	}
	return j, run, r, nil
}
