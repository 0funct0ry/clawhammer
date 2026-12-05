package mcp

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
)

type policyExplainArgs struct {
	RepoArgs
	Agent    string   `json:"agent,omitempty" jsonschema:"Agent slug to explain; defaults to the calling Agent"`
	Action   string   `json:"action,omitempty" jsonschema:"push, pr.open, pr.ready, merge or run.trigger (default push)"`
	Ref      string   `json:"ref,omitempty" jsonschema:"branch the action targets, e.g. main or agent/scout/fix"`
	Paths    []string `json:"paths,omitempty" jsonschema:"changed paths to check against the path rules"`
	Strategy string   `json:"strategy,omitempty" jsonschema:"merge strategy, for action merge"`
	Lines    int      `json:"lines,omitempty" jsonschema:"changed lines, for action merge"`
	Draft    bool     `json:"draft,omitempty" jsonschema:"for pr.open: the Pull Request is a draft"`
}

// policyExplain tells an Agent (or its Sponsor) what the Autonomy Policy allows, with the same rule codes the
// enforcement points return.
func policyExplain() *Tool {
	return &Tool{
		Name: "policy_explain", Group: GroupIdentity, Title: "Explain the Autonomy Policy",
		Description: "Explain whether an Agent may do an action here (push, pr.open, pr.ready, merge, run.trigger) on a branch and paths: the decision per path with the matching rule, plus quota usage.",
		RESTOp:      "GET /repos/{owner}/{name}/policy/explain", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Feature: func(e *Env) bool { return e.Agents && e.Policy != nil },
		Args:    policyExplainArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a policyExplainArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			if a.Action == "" {
				a.Action = policy.ActPush
			}
			return c.Env.Policy.Explain(ctx, c.P.User, r, a.Agent, policy.Request{
				Action: a.Action, Ref: a.Ref, Paths: a.Paths, Strategy: a.Strategy, ChangedLines: a.Lines, Draft: a.Draft})
		},
	}
}
