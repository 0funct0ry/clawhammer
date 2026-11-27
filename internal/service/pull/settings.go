package pull

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Settings returns the Repository's pull request settings.
func (s *Service) Settings(ctx context.Context, actor *store.UserRow, r *domain.Repo) (domain.PullSettings, error) {
	if err := s.readable(ctx, actor, r); err != nil {
		return domain.PullSettings{}, err
	}
	return s.Store.Q().PullSettingsFor(ctx, r.ID)
}

// SetSettings changes the enabled merge strategies and the delete-branch default; it
// needs admin on the Repository and at least one strategy must stay enabled.
func (s *Service) SetSettings(ctx context.Context, actor *store.UserRow, r *domain.Repo, in domain.PullSettings) (domain.PullSettings, error) {
	if err := s.readable(ctx, actor, r); err != nil {
		return in, err
	}
	if !s.Access.Can(ctx, actor, r, access.Admin) {
		return in, denied("pull.settings_denied", "you need admin access to change merge settings")
	}
	seen := map[string]bool{}
	var clean []string
	for _, v := range in.MergeStrategies {
		if !domain.ValidStrategy(v) {
			return in, invalid("pull.bad_strategy", "unknown merge strategy: "+v)
		}
		if !seen[v] {
			seen[v] = true
			clean = append(clean, v)
		}
	}
	if len(clean) == 0 {
		return in, invalid("pull.no_strategy", "enable at least one merge strategy")
	}
	if len(in.Template) > 64<<10 {
		return in, invalid("pull.template_too_large", "the template can be at most 64 KB")
	}
	in.MergeStrategies = clean
	err := s.Store.Tx(ctx, func(q *store.Q) error { return q.SetPullSettings(ctx, r.ID, in) })
	return in, err
}
