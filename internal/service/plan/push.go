package plan

import (
	"context"
	"fmt"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/glob"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// ScopeExtras returns the changed paths a Plan does not cover: not in its file list and not matching slack.
func ScopeExtras(doc domain.PlanDoc, slack, changed []string) []string {
	listed := map[string]bool{}
	for _, f := range doc.Files {
		listed[f.Path] = true
	}
	var extra []string
	for _, p := range changed {
		if !listed[p] && !glob.MatchList(slack, p) {
			extra = append(extra, p)
		}
	}
	return extra
}

// CheckPush is the receive-pack hook for the Plan gate (SPEC §14.6, rules plan.required and plan.scope).
// It applies to Agent pushes to branches linked to an Issue (`agent/<slug>/42-…`) when the Agent's effective
// policy sets require.plan_before_code.
func (s *Service) CheckPush(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command, v *gitengine.PushView) error {
	if s == nil || s.Policy == nil || actorID == "" || strings.HasPrefix(actorID, "deploy:") {
		return nil
	}
	ag, err := s.Store.Q().AgentByID(ctx, actorID)
	if err != nil || ag == nil {
		return nil // Users are never gated
	}
	p, err := s.Policy(ctx, r, ag.Slug)
	if err != nil || !p.Require.PlanBeforeCode {
		return err
	}
	for _, c := range cmds {
		if c.IsDelete() {
			continue
		}
		n, ok := lease.IssueFromBranch(c.Ref)
		if !ok {
			continue
		}
		pl, err := s.Store.Q().LatestPlan(ctx, r.ID, n)
		if err != nil {
			return err
		}
		if pl == nil || pl.Status != domain.PlanApproved {
			return s.deny(ctx, r, actorID, ag, RuleRequired, fmt.Sprintf("#%d", n),
				fmt.Sprintf("pushes to branches for #%d are refused until a Plan is approved%s", n, state(pl)))
		}
		if v == nil {
			continue
		}
		changed, err := v.ChangedPaths(c.New, 5000)
		if err != nil {
			return err
		}
		if extra := ScopeExtras(pl.Doc, p.Paths.PlanSlack, changed); len(extra) > 0 {
			return s.deny(ctx, r, actorID, ag, RuleScope, extra[0],
				fmt.Sprintf("files outside Plan r%d of #%d: %s. Propose a revised Plan to include them", pl.Revision, n, strings.Join(extra, ", ")))
		}
	}
	return nil
}

func state(pl *domain.Plan) string {
	if pl == nil {
		return " (none proposed)"
	}
	return fmt.Sprintf(" (r%d is %s)", pl.Revision, strings.ReplaceAll(pl.Status, "_", " "))
}

func (s *Service) deny(ctx context.Context, r *domain.Repo, actorID string, ag *domain.Agent, rule, subject, detail string) error {
	_ = s.Store.Q().WriteAudit(ctx, store.AuditEntry{ActorID: actorID, OnBehalfOf: ag.SponsorID, Action: "plan.denied",
		Subject: r.Owner + "/" + r.Name + "#" + strings.TrimPrefix(subject, "#"), Rule: rule, Deny: true}, s.Now())
	return &gitengine.Denial{Rule: rule, Path: subject, Detail: detail, Help: HelpURL}
}
