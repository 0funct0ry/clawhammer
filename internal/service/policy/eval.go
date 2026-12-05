package policy

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Actions the evaluator decides on.
const (
	ActPush       = "push"
	ActPROpen     = "pr.open"
	ActPRReady    = "pr.ready"
	ActMerge      = "merge"
	ActRunTrigger = "run.trigger"
)

// Rule codes (SPEC §14.4). Capability and pause reuse the M20 codes so every surface reports the same rule.
const (
	RuleTier          = "policy.tier"
	RuleBranch        = "policy.branch"
	RulePathDeny      = "policy.path.deny"
	RulePathProtected = "policy.path.protected"
	RuleMerge         = "policy.merge"
	RulePipeline      = "pipeline.trigger"
	RuleCapability    = "agent.capability"
	RulePaused        = "agent.paused"
	RuleQuotaPushes   = "quota.pushes"
	RuleQuotaOpenPRs  = "quota.open_prs"
	RuleQuotaRunner   = "quota.runner_minutes"
	RuleQuotaRuns     = "quota.concurrent_runs"
	RuleQuotaAPI      = "quota.api_calls"
)

// Path classes.
const (
	ClassDeny      = "deny"
	ClassProtected = "protected"
	ClassAllow     = "allow"
)

// Request is what an Agent wants to do.
type Request struct {
	Action       string
	Ref          string   // full ref (refs/heads/x) or a short branch name; empty when not applicable
	Paths        []string // changed paths (push, merge)
	Delete       bool     // a ref deletion
	Draft        bool     // pr.open: the PR is a draft
	ChangedLines int      // merge: total changed lines
	Strategy     string   // merge: strategy
}

// Decision is the verdict for one subject (a path, or the action as a whole when Subject is empty).
type Decision struct {
	Subject string `json:"subject,omitempty"`
	Allow   bool   `json:"allow"`
	Rule    string `json:"rule,omitempty"`
	Detail  string `json:"detail"`
	Match   string `json:"match,omitempty"` // the policy pattern or key that decided
}

// Result is the outcome: Allow is true when every decision allows.
type Result struct {
	Allow     bool       `json:"allow"`
	Decisions []Decision `json:"decisions"`
}

// First returns the first denying decision.
func (r Result) First() (Decision, bool) {
	for _, d := range r.Decisions {
		if !d.Allow {
			return d, true
		}
	}
	return Decision{}, false
}

// Branch strips refs/heads/ from a ref; ok is false for other ref kinds.
func Branch(ref string) (string, bool) {
	if b, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
		return b, true
	}
	if strings.HasPrefix(ref, "refs/") {
		return "", false
	}
	return ref, ref != ""
}

// OwnPrefix is the branch prefix reserved to an Agent, e.g. "agent/scout/".
func OwnPrefix(p domain.Policy, slug string) string {
	pre := p.Branches.OwnPrefix
	if pre == "" {
		pre = "agent/{agent}/"
	}
	pre = strings.ReplaceAll(pre, "{agent}", slug)
	if !strings.HasSuffix(pre, "/") {
		pre += "/"
	}
	return pre
}

// ClassifyPath returns the class of a path: deny > protected > allow; in act an unmatched path is protected (D-07).
func ClassifyPath(p domain.Policy, file string) (class, pattern string) {
	if m, ok := MatchAny(p.Paths.Deny, file); ok {
		return ClassDeny, m
	}
	if m, ok := MatchAny(p.Paths.Protected, file); ok {
		return ClassProtected, m
	}
	if m, ok := MatchAny(p.Paths.Allow, file); ok {
		return ClassAllow, m
	}
	return ClassProtected, ""
}

// TouchesProtected reports whether any path is protected or denied by the policy.
func TouchesProtected(p domain.Policy, paths []string) bool {
	for _, f := range paths {
		if c, _ := ClassifyPath(p, f); c != ClassAllow {
			return true
		}
	}
	return false
}

// SecretsAllowed reports whether Runs triggered by the Agent may receive Secrets: never below the act tier.
func SecretsAllowed(p domain.Policy) bool { return p.Tier == domain.TierAct && p.Runs.Secrets }

func capFor(action string) string {
	switch action {
	case ActPush:
		return domain.CapPush
	case ActPROpen, ActPRReady:
		return domain.CapPRsOpen
	case ActMerge:
		return domain.CapMerge
	case ActRunTrigger:
		return domain.CapRunsTrigger
	}
	return ""
}

func deny(rule, subject, match, format string, a ...any) Result {
	return Result{Decisions: []Decision{{Subject: subject, Rule: rule, Match: match, Detail: fmt.Sprintf(format, a...)}}}
}

func allowAll(detail string) Result {
	return Result{Allow: true, Decisions: []Decision{{Allow: true, Detail: detail}}}
}

// Evaluate decides a request for an Agent under a merged Policy. It is pure: quotas are checked separately.
// The effective permission is capabilities ∩ tier ∩ branch rules ∩ path rules (SPEC §14.3).
func Evaluate(p domain.Policy, ag *domain.Agent, req Request) Result {
	if ag.Paused {
		return deny(RulePaused, "", "", "Agent %q is paused; its Sponsor must resume it.", ag.Slug)
	}
	if c := capFor(req.Action); c != "" && !ag.Has(c) {
		return deny(RuleCapability, "", "capabilities", "Agent %q lacks the %q capability.", ag.Slug, c)
	}
	tier := p.Tier
	if tier != domain.TierAct && tier != domain.TierSuggest {
		return deny(RuleTier, "", "tier", "Agents in the %q tier may only read.", tier)
	}
	own := OwnPrefix(p, ag.Slug)
	branch, isBranch := Branch(req.Ref)
	onOwn := isBranch && strings.HasPrefix(branch, own)

	switch req.Action {
	case ActPush:
		return evalPush(p, req, tier, own, branch, isBranch, onOwn)
	case ActPROpen:
		if tier != domain.TierAct && !req.Draft {
			return deny(RuleTier, "", "tier", "Agents in the %q tier may only open draft Pull Requests.", tier)
		}
		return allowAll("allowed")
	case ActPRReady:
		if tier != domain.TierAct {
			return deny(RuleTier, "", "tier", "Agents in the %q tier may not mark Pull Requests ready.", tier)
		}
		return allowAll("allowed")
	case ActMerge:
		if tier != domain.TierAct {
			return deny(RuleTier, "", "tier", "Agents in the %q tier may not merge.", tier)
		}
		if !p.Merge.Allowed {
			return deny(RuleMerge, "", "merge.allowed", "The Autonomy Policy does not let Agents merge.")
		}
		if req.Strategy != "" && len(p.Merge.Strategies) > 0 && !slices.Contains(p.Merge.Strategies, req.Strategy) {
			return deny(RuleMerge, "", "merge.strategies", "Agents may only merge with: %s.", strings.Join(p.Merge.Strategies, ", "))
		}
		if p.Merge.MaxChangedLines > 0 && req.ChangedLines > p.Merge.MaxChangedLines {
			return deny(RuleMerge, "", "merge.max_changed_lines", "This change touches %d lines; Agents may merge at most %d.", req.ChangedLines, p.Merge.MaxChangedLines)
		}
		return allowAll("allowed")
	case ActRunTrigger:
		if !p.Runs.Trigger {
			return deny(RulePipeline, "", "runs.trigger", "The Autonomy Policy does not let Agents trigger Runs.")
		}
		if tier != domain.TierAct && req.Ref != "" && !onOwn {
			return deny(RulePipeline, "", "tier", "Agents in the %q tier may only trigger Runs on %s**.", tier, own)
		}
		return allowAll("allowed")
	}
	return allowAll("no policy rule applies")
}

func evalPush(p domain.Policy, req Request, tier, own, branch string, isBranch, onOwn bool) Result {
	if !isBranch {
		return deny(RuleBranch, req.Ref, "branches.push_allow", "Agents may not push %s; only branches are allowed.", req.Ref)
	}
	if !onOwn {
		if tier != domain.TierAct {
			return deny(RuleBranch, branch, "tier", "Agents in the %q tier may only push to %s**.", tier, own)
		}
		if _, ok := MatchAny(p.Branches.PushAllow, branch); !ok {
			return deny(RuleBranch, branch, "branches.push_allow", "Agents may only push to %s or %s**.", strings.Join(p.Branches.PushAllow, ", "), own)
		}
	}
	if req.Delete {
		return allowAll("branch deletion allowed")
	}
	res := Result{Allow: true}
	for _, f := range req.Paths {
		class, pat := ClassifyPath(p, f)
		d := Decision{Subject: f, Allow: true, Match: pat, Detail: "allowed"}
		switch {
		case class == ClassDeny:
			d.Allow, d.Rule = false, RulePathDeny
			d.Detail = "Agents may never change this path."
		case class == ClassProtected && !onOwn:
			d.Allow, d.Rule = false, RulePathProtected
			d.Detail = `Agents in "act" tier need a Pull Request approved by a User for this path.`
		case class == ClassProtected:
			d.Detail = "protected path on the Agent's own branch; merging needs a User's approval"
		}
		if !d.Allow {
			res.Allow = false
		}
		res.Decisions = append(res.Decisions, d)
	}
	if len(res.Decisions) == 0 {
		return allowAll("no paths changed")
	}
	return res
}
