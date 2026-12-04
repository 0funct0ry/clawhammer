package pull

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// SetAutoMerge arms or disarms "merge when checks pass". The merge itself runs when Runs
// report success (M13); until then the flag only records the intent. Needs write access.
func (s *Service) SetAutoMerge(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, on bool, strategy string) (*domain.Issue, error) {
	if actor == nil {
		return nil, denied("auth.required", "sign in to do that")
	}
	if r.IsArchived {
		return nil, denied("repo.archived", "this Repository is archived")
	}
	if err := r.ReadOnlyErr(); err != nil {
		return nil, err
	}
	if !s.Access.Can(ctx, actor, r, access.Write) {
		return nil, denied("pull.merge_denied", "you need write access to merge")
	}
	q := s.Store.Q()
	i, err := s.load(ctx, q, r, number)
	if err != nil {
		return nil, err
	}
	if i.Pull.MergedAt != nil || i.State != domain.IssueOpen {
		return nil, conflict("pull.closed", "this Pull Request is not open")
	}
	if on {
		set, err := q.PullSettingsFor(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		ok := false
		for _, m := range set.MergeStrategies {
			ok = ok || m == strategy
		}
		if !ok {
			return nil, domain.Err(domain.ErrInvalid, "pull.strategy", "that merge strategy is not enabled for this Repository")
		}
	}
	if err := q.SetPullAutoMerge(ctx, i.ID, on, strategy, actor.ID); err != nil {
		return nil, err
	}
	return s.load(ctx, q, r, number)
}

// SetViewed marks a file of the diff as viewed (or not) for the actor at the current head.
func (s *Service) SetViewed(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, path string, viewed bool) ([]string, error) {
	if actor == nil {
		return nil, denied("auth.required", "sign in to do that")
	}
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	if path == "" {
		return nil, domain.Err(domain.ErrInvalid, "pull.path", "a file path is required")
	}
	q := s.Store.Q()
	i, err := s.load(ctx, q, r, number)
	if err != nil {
		return nil, err
	}
	if err := q.SetPullViewed(ctx, i.ID, actor.ID, path, i.Pull.HeadSHA, viewed); err != nil {
		return nil, err
	}
	return q.PullViewed(ctx, i.ID, actor.ID, i.Pull.HeadSHA)
}

// Viewed lists the files the actor marked as viewed at the current head.
func (s *Service) Viewed(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) ([]string, error) {
	if actor == nil {
		return []string{}, nil
	}
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	q := s.Store.Q()
	i, err := s.load(ctx, q, r, number)
	if err != nil {
		return nil, err
	}
	return q.PullViewed(ctx, i.ID, actor.ID, i.Pull.HeadSHA)
}

// AutoMergeFor merges every armed, open Pull Request whose head is sha once its merge
// requirements pass (called when a Run completes, is approved or is cancelled). A Pull Request
// that cannot merge yet stays armed.
func (s *Service) AutoMergeFor(ctx context.Context, sha string) {
	q := s.Store.Q()
	cands, err := q.AutoMergeCandidates(ctx, sha)
	if err != nil {
		return
	}
	for _, c := range cands {
		r, err := q.RepoByID(ctx, c.RepoID)
		if err != nil {
			continue
		}
		u, err := q.UserByID(ctx, c.ByID)
		if err != nil || u.DisabledAt != nil {
			continue
		}
		if _, err := s.Merge(ctx, u, r, c.Number, MergeInput{Strategy: c.Strategy}); err != nil {
			s.logErr("auto-merge not performed", "repo", r.ID, "pull", c.Number, "err", err)
		}
	}
}
