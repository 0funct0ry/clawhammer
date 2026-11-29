package run

import (
	"context"
	"fmt"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/store"
)

// StatusContext is the commit status context of a Pipeline (one per sha and Pipeline).
func StatusContext(stem string) string { return "clawhammer/" + stem }

// StatusFor derives the commit status of a Run from its Jobs: pending while queued or running,
// success, failure (failure or timed_out) or error (cancelled) when completed.
func StatusFor(r *store.Run, jobs []*store.Job) (state, desc string) {
	total, done, passed, failed := len(jobs), 0, 0, 0
	for _, j := range jobs {
		if j.Status == store.JobCompleted {
			done++
			switch j.Conclusion {
			case store.ConclSuccess:
				passed++
			case store.ConclFailure, store.ConclTimedOut:
				failed++
			}
		}
	}
	plural := func(n int) string {
		if n == 1 {
			return "1 Job"
		}
		return fmt.Sprintf("%d Jobs", n)
	}
	if r.Status != store.RunCompleted {
		switch {
		case r.Approval == store.ApprovalRequired:
			return store.StatusPending, "Waiting for approval"
		case r.Status == store.RunQueued:
			return store.StatusPending, "Queued"
		}
		return store.StatusPending, fmt.Sprintf("%d of %d Jobs completed", done, total)
	}
	switch r.Conclusion {
	case store.ConclSuccess:
		return store.StatusSuccess, fmt.Sprintf("%d of %d Jobs passed", passed, total)
	case store.ConclSkipped:
		return store.StatusSuccess, "All Jobs were skipped"
	case store.ConclCancelled:
		reason := ""
		if r.Reason != "" {
			reason = ": " + r.Reason
		}
		return store.StatusError, "Cancelled" + reason
	}
	if failed == 0 {
		failed = 1
	}
	return store.StatusFailure, plural(failed) + " failed"
}

// postStatus upserts clawhammer/<stem> on the Run's sha. Failures are not fatal to the Run.
func (s *Service) postStatus(ctx context.Context, r *store.Run) {
	q := s.Store.Q()
	repo, err := q.RepoByID(ctx, r.RepoID)
	if err != nil {
		return
	}
	jobs, err := q.JobsOfRun(ctx, r.ID)
	if err != nil {
		return
	}
	state, desc := StatusFor(r, jobs)
	url := fmt.Sprintf("%s/%s/%s/runs/%d", strings.TrimRight(s.ServerURL, "/"), repo.Owner, repo.Name, r.Number)
	_ = q.InsertCommitStatus(ctx, r.RepoID, store.CommitStatus{SHA: r.SHA, Context: StatusContext(r.PipelineStem), State: state, Description: desc, TargetURL: url}, "", s.Now())
}
