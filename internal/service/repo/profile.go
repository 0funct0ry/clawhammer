package repo

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// MaxPins is the number of Repositories a user may pin to their profile.
const MaxPins = 6

func (s *Service) visible(ctx context.Context, viewer *store.UserRow, ids []string) []*domain.Repo {
	out := []*domain.Repo{}
	q := s.Store.Q()
	for _, id := range ids {
		if r, err := q.RepoByID(ctx, id); err == nil && s.Can(ctx, viewer, r, Read) {
			out = append(out, r)
		}
	}
	return out
}

// PinnedBy lists the Repositories `username` pinned that the viewer may read.
func (s *Service) PinnedBy(ctx context.Context, viewer *store.UserRow, username string) ([]*domain.Repo, error) {
	u, err := s.Store.Q().UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return nil, err
	}
	ids, err := s.Store.Q().PinnedRepoIDs(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return s.visible(ctx, viewer, ids), nil
}

// StarredBy lists the Repositories `username` starred that the viewer may read.
func (s *Service) StarredBy(ctx context.Context, viewer *store.UserRow, username string) ([]*domain.Repo, error) {
	u, err := s.Store.Q().UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return nil, err
	}
	ids, err := s.Store.Q().StarredRepoIDs(ctx, u.ID, 200)
	if err != nil {
		return nil, err
	}
	return s.visible(ctx, viewer, ids), nil
}

// Pin pins a readable Repository to the actor's profile (at most MaxPins).
func (s *Service) Pin(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if !s.Can(ctx, actor, r, Read) {
		return domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		ids, err := q.PinnedRepoIDs(ctx, actor.ID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if id == r.ID {
				return nil
			}
		}
		if len(ids) >= MaxPins {
			return domain.Err(domain.ErrConflict, "pins.full", "you can pin at most 6 Repositories; unpin one first")
		}
		return q.PinRepo(ctx, actor.ID, r.ID, s.Now())
	})
}

// Unpin removes a pin from the actor's profile.
func (s *Service) Unpin(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.UnpinRepo(ctx, actor.ID, r.ID) })
}

// Contributions returns per-day activity counts for the last 365 days. Non-public Repositories count only on the user's own profile.
func (s *Service) Contributions(ctx context.Context, viewer *store.UserRow, username string) ([]store.ContributionCounts, error) {
	u, err := s.Store.Q().UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return nil, err
	}
	m, err := s.Store.Q().Contributions(ctx, u.ID, s.Now().UTC().AddDate(-1, 0, 0).Truncate(24*time.Hour), viewer != nil && viewer.ID == u.ID)
	if err != nil {
		return nil, err
	}
	out := make([]store.ContributionCounts, 0, len(m))
	for _, c := range m {
		out = append(out, *c)
	}
	sortDays(out)
	return out, nil
}

func sortDays(d []store.ContributionCounts) {
	for i := 1; i < len(d); i++ {
		for j := i; j > 0 && d[j].Date < d[j-1].Date; j-- {
			d[j], d[j-1] = d[j-1], d[j]
		}
	}
}
