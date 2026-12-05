package policy

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
)

// Requirement is one merge-box condition contributed by the Autonomy Policy.
type Requirement struct {
	Code string
	Met  bool
	Text string
}

// PullFacts are what the Pull Request service knows about a PR for policy decisions.
type PullFacts struct {
	Paths        []string // changed paths of the PR
	ChangedLines int
	GeneratedBy  []string // Generated-by values of the PR's commits
}

// AgentAuthored reports whether a Pull Request is agent-authored (SPEC §14.4): an Agent opened it or any
// commit carries a Generated-by trailer. The returned Agent is the one whose policy applies, when known.
func (s *Service) agentAuthored(ctx context.Context, i *domain.Issue, f PullFacts) (*domain.Agent, bool) {
	if s == nil {
		return nil, false
	}
	if ag, ok := s.AgentOf(ctx, i.Author.ID); ok {
		return ag, true
	}
	for _, v := range f.GeneratedBy {
		if v == "" {
			continue
		}
		name := v
		for k, c := range v {
			if c == ' ' {
				name = v[:k]
				break
			}
		}
		if ag, err := s.Store.Q().AgentBySlug(ctx, name); err == nil {
			return ag, true
		}
		return nil, true
	}
	return nil, false
}

// MergeRequirements returns the extra merge conditions of an agent-authored Pull Request: a human approval when
// it touches protected paths (always) or the policy asks for it (require.human_approval_on_merge). When the
// merging actor is an Agent, the merge rules (tier, merge.allowed, strategy, max_changed_lines) apply as well.
func (s *Service) MergeRequirements(ctx context.Context, r *domain.Repo, i *domain.Issue, f PullFacts) ([]Requirement, error) {
	ag, authored := s.agentAuthored(ctx, i, f)
	if !authored {
		return nil, nil
	}
	slug := ""
	if ag != nil {
		slug = ag.Slug
	}
	p, err := s.Effective(ctx, r.OwnerID, r.ID, slug)
	if err != nil {
		return nil, err
	}
	protected := TouchesProtected(p, f.Paths)
	if !protected && !p.Require.HumanApprovalOnMerge {
		return nil, nil
	}
	states, err := s.Store.Q().ReviewStates(ctx, i.ID)
	if err != nil {
		return nil, err
	}
	humans := 0
	for _, st := range states {
		if st.State != domain.ReviewApproved || st.Imported || st.Reviewer.Kind != domain.KindUser || st.Reviewer.ID == i.Author.ID {
			continue
		}
		u, err := s.Store.Q().UserByID(ctx, st.Reviewer.ID)
		if err == nil && u.DisabledAt == nil && s.Access.Can(ctx, u, r, access.Write) {
			humans++
		}
	}
	text := "Approved by a User with write access (agent-authored Pull Request)"
	if protected {
		text = "Approved by a User with write access (this agent-authored Pull Request changes protected paths)"
	}
	return []Requirement{{Code: "policy.human_approval", Met: humans > 0, Text: text}}, nil
}

// CheckMerge enforces the merge rules on an Agent that merges. Users always pass.
func (s *Service) CheckMerge(ctx context.Context, r *domain.Repo, actorID, strategy string, lines int) error {
	return s.Enforce(ctx, r, actorID, Request{Action: ActMerge, Strategy: strategy, ChangedLines: lines})
}
