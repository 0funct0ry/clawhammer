package mcp

import (
	"context"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/trajectory"
)

func plansOn(e *Env) bool { return e.Agents && e.Plans != nil }

type planSubmitArgs struct {
	RepoArgs
	Number                int               `json:"number" jsonschema:"Issue or Pull Request number the Plan is for"`
	Summary               string            `json:"summary" jsonschema:"one line: what will change"`
	Approach              string            `json:"approach,omitempty" jsonschema:"how you will do it"`
	Files                 []domain.PlanFile `json:"files" jsonschema:"every file you will touch, with change add|modify|delete|rename and a reason"`
	Tests                 domain.PlanTests  `json:"tests,omitempty" jsonschema:"test strategy and commands"`
	Risks                 []string          `json:"risks,omitempty"`
	OutOfScope            []string          `json:"out_of_scope,omitempty"`
	EstimatedChangedLines int               `json:"estimated_changed_lines,omitempty"`
}

func planSubmit() *Tool {
	return &Tool{
		Name: "plan_submit", Group: GroupAgents, Title: "Submit a Plan",
		Description: "Propose a Plan (or a revised Plan) on an Issue before writing code. A User approves, requests changes or rejects it; with plan_before_code on, pushes are refused until it is approved and files outside the Plan are refused (plan.scope). Subscribe to the plan resource to hear the decision.",
		RESTOp:      "POST /repos/{owner}/{name}/issues/{n}/plans", Scopes: leaseWriteScopes,
		Feature: plansOn, Args: planSubmitArgs{}, View: domain.Plan{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a planSubmitArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, leaseWriteScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			doc := domain.PlanDoc{Summary: a.Summary, Approach: a.Approach, Files: a.Files, Tests: a.Tests, Risks: a.Risks, OutOfScope: a.OutOfScope, EstimatedChangedLines: a.EstimatedChangedLines}
			return c.Env.Plans.Propose(ctx, c.P.User, r, a.Number, doc)
		},
	}
}

type planGetArgs struct {
	RepoArgs
	Number int `json:"number" jsonschema:"Issue or Pull Request number"`
}

type planGetView struct {
	Latest    *domain.Plan   `json:"latest"`
	Revisions []*domain.Plan `json:"revisions"`
}

func planGet() *Tool {
	return &Tool{
		Name: "plan_get", Group: GroupAgents, Title: "Get a Plan",
		Description: "Read the latest Plan revision on an Issue and every earlier revision with its decision and note.",
		RESTOp:      "GET /repos/{owner}/{name}/issues/{n}/plans", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true,
		Feature: plansOn, Args: planGetArgs{}, View: planGetView{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a planGetArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, domain.ScopeRepoRead)
			if err != nil {
				return nil, err
			}
			revs, err := c.Env.Plans.Revisions(ctx, r, a.Number)
			if err != nil {
				return nil, err
			}
			v := planGetView{Revisions: revs}
			if revs == nil {
				v.Revisions = []*domain.Plan{}
			} else {
				v.Latest = revs[len(revs)-1]
			}
			return v, nil
		},
	}
}

type trajectoryUploadArgs struct {
	RepoArgs
	PR         int    `json:"pr,omitempty" jsonschema:"Pull Request number (give pr or run)"`
	Run        int    `json:"run,omitempty" jsonschema:"Run number (give pr or run)"`
	Trajectory string `json:"trajectory" jsonschema:"JSON Lines: a clawhammer.trajectory/v1 header line, then one step per line"`
}

func trajectoryUpload() *Tool {
	return &Tool{
		Name: "trajectory_upload", Group: GroupAgents, Title: "Upload a Trajectory",
		Description: "Attach a record of your session (notes, tool calls, edits, commands, tests) to a Pull Request or Run. The server redacts secrets and replaces an earlier upload.",
		RESTOp:      "PUT /repos/{owner}/{name}/pulls/{n}/trajectory", Scopes: leaseWriteScopes, Idempotent: true,
		Feature: plansOn, Args: trajectoryUploadArgs{}, View: domain.Trajectory{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a trajectoryUploadArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			r, err := c.Env.repoFor(ctx, c.P, a.Owner, a.Repo, leaseWriteScopes...)
			if err != nil {
				return nil, err
			}
			if err := c.Env.Guard.Before(ctx, c.P, c.Tool.Name, r.Owner+"/"+r.Name, c.Raw); err != nil {
				return nil, err
			}
			tr, err := c.Env.Trajectories.Upload(ctx, c.P.User, r, trajectory.Target{PR: a.PR, Run: a.Run}, []byte(strings.TrimSpace(a.Trajectory)+"\n"))
			if err != nil {
				return nil, err
			}
			tr.Steps = nil
			return tr, nil
		},
	}
}
