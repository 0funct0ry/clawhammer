package lease

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func (s *Service) agentOf(ctx context.Context, actorID string) *domain.Agent {
	if actorID == "" || strings.HasPrefix(actorID, "deploy:") {
		return nil
	}
	a, err := s.Store.Q().AgentByID(ctx, actorID)
	if err != nil {
		return nil
	}
	return a
}

// pushTouches returns the branches and changed paths a push touches. Paths are read only when a path
// Lease exists, since the tree diff is the expensive part.
func (s *Service) pushTouches(ctx context.Context, r *domain.Repo, cmds []gitengine.Command, v *gitengine.PushView) (branches, paths []string, err error) {
	active, err := s.Store.Q().ActiveLeases(ctx, r.ID, s.Now().UTC())
	if err != nil || len(active) == 0 {
		return nil, nil, err
	}
	wantPaths := false
	for _, l := range active {
		wantPaths = wantPaths || l.TargetKind == domain.LeasePath
	}
	for _, c := range cmds {
		b, ok := strings.CutPrefix(c.Ref, "refs/heads/")
		if !ok {
			continue
		}
		branches = append(branches, b)
		if wantPaths && !c.IsDelete() && v != nil {
			ps, err := v.ChangedPaths(c.New, 5000)
			if err != nil {
				return nil, nil, err
			}
			paths = append(paths, ps...)
		}
	}
	return branches, paths, nil
}

func describe(ls []*domain.Lease, s *Service) string {
	now := s.Now().UTC()
	var parts []string
	for _, l := range ls {
		parts = append(parts, fmt.Sprintf("%s %s leased by @%s until %s (%s left)", l.TargetKind, display(l), l.Holder,
			l.ExpiresAt.UTC().Format("15:04:05Z"), l.ExpiresAt.Sub(now).Round(time.Second)))
	}
	return strings.Join(parts, "; ")
}

// CheckPush is the receive-pack hook for Leases (SPEC §7.4 step 5, §14.5). Agents are refused when they
// touch a branch or path leased by another Principal, or push an Agent branch for an Issue without holding
// its Lease while require.issue_lease is on. Users are refused only with leases.enforce_on_users.
func (s *Service) CheckPush(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command, v *gitengine.PushView) error {
	if s == nil {
		return nil
	}
	ag := s.agentOf(ctx, actorID)
	if ag == nil && !s.Settings.EnforceOnUsers {
		return nil
	}
	if ag != nil {
		var nums []int
		for _, c := range cmds {
			if c.IsDelete() {
				continue
			}
			if n, ok := IssueFromBranch(c.Ref); ok {
				nums = append(nums, n)
			}
		}
		if n, miss, err := s.MissingIssueLease(ctx, r, ag, nums); err != nil {
			return err
		} else if miss {
			s.audit(ctx, r, actorID, RuleRequired, fmt.Sprintf("#%d", n))
			return &gitengine.Denial{Rule: RuleRequired, Path: fmt.Sprintf("#%d", n), Detail: RequiredError(n).(*domain.Error).Msg, Help: HelpURL}
		}
	}
	branches, paths, err := s.pushTouches(ctx, r, cmds, v)
	if err != nil {
		return err
	}
	cs, err := s.Conflicts(ctx, r, actorID, branches, paths)
	if err != nil || len(cs) == 0 {
		return err
	}
	s.audit(ctx, r, actorID, RuleConflict, cs[0].Target)
	return &gitengine.Denial{Rule: RuleConflict, Path: display(cs[0]), Detail: describe(cs, s), Help: HelpURL}
}

// PushWarnings returns the notices printed in the push output for a User whose push touches a Lease held by
// another Principal (leases.enforce_on_users = false).
func (s *Service) PushWarnings(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command, v *gitengine.PushView) []string {
	if s == nil || s.Settings.EnforceOnUsers || s.agentOf(ctx, actorID) != nil {
		return nil
	}
	branches, paths, err := s.pushTouches(ctx, r, cmds, v)
	if err != nil {
		return nil
	}
	cs, err := s.Conflicts(ctx, r, actorID, branches, paths)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range cs {
		out = append(out, fmt.Sprintf("warning: %s %s is leased by @%s until %s", l.TargetKind, display(l), l.Holder, l.ExpiresAt.UTC().Format("15:04:05Z")))
	}
	return out
}

func (s *Service) audit(ctx context.Context, r *domain.Repo, actorID, rule, subject string) {
	on := ""
	if ag := s.agentOf(ctx, actorID); ag != nil {
		on = ag.SponsorID
	}
	_ = s.Store.Q().WriteAudit(ctx, store.AuditEntry{ActorID: actorID, OnBehalfOf: on, Action: "lease.denied", Subject: r.Owner + "/" + r.Name + "#" + subject, Rule: rule, Deny: true}, s.Now())
}

// CheckMerge refuses an Agent merge while another Principal holds the base or head branch (rule lease.conflict).
func (s *Service) CheckMerge(ctx context.Context, r *domain.Repo, actorID, baseRef, headRef string) error {
	if s == nil {
		return nil
	}
	if s.agentOf(ctx, actorID) == nil && !s.Settings.EnforceOnUsers {
		return nil
	}
	cs, err := s.Conflicts(ctx, r, actorID, []string{baseRef, headRef}, nil)
	if err != nil || len(cs) == 0 {
		return err
	}
	return conflictErr(cs[0], s.Now())
}

// CheckPROpen enforces require.issue_lease when an Agent opens a Pull Request whose text says `Fixes #N`.
func (s *Service) CheckPROpen(ctx context.Context, r *domain.Repo, actorID, text string) error {
	if s == nil {
		return nil
	}
	ag := s.agentOf(ctx, actorID)
	if ag == nil {
		return nil
	}
	n, miss, err := s.MissingIssueLease(ctx, r, ag, issue.ClosingNumbers(text))
	if err != nil {
		return err
	}
	if miss {
		s.audit(ctx, r, actorID, RuleRequired, fmt.Sprintf("#%d", n))
		return RequiredError(n)
	}
	return nil
}
