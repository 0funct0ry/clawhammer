package mcp

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0funct0ry/clawhammer/internal/mcp/prompts"
)

func userText(s string) *sdk.GetPromptResult {
	return &sdk.GetPromptResult{Messages: []*sdk.PromptMessage{{Role: "user", Content: &sdk.TextContent{Text: s}}}}
}

func promptArgs(names ...string) []*sdk.PromptArgument {
	var out []*sdk.PromptArgument
	for _, n := range names {
		out = append(out, &sdk.PromptArgument{Name: n, Required: !strings.HasPrefix(n, "?")})
		out[len(out)-1].Name = strings.TrimPrefix(n, "?")
	}
	return out
}

// addPrompts registers fix-failing-run and review-pr when their tools are visible.
func (e *Env) addPrompts(srv *sdk.Server, info *sessInfo) {
	vis := func(n string) bool { t := e.Registry.Get(n); return t != nil && e.Visible(t, info.P, info.N) }
	if vis("run_failures") && vis("job_log") {
		srv.AddPrompt(&sdk.Prompt{Name: "fix-failing-run", Title: "Fix a failing Run",
			Description: "Investigate a failing Run and open a Pull Request with the fix.",
			Arguments:   promptArgs("owner", "repo", "?run")}, func(ctx context.Context, req *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
			a := req.Params.Arguments
			if a["owner"] == "" || a["repo"] == "" {
				return nil, rpcErr(&protoError{"owner and repo are required"})
			}
			res, err := e.fixFailingRun(ctx, info, a["owner"], a["repo"], a["run"])
			return res, rpcErr(err)
		})
	}
	if vis("plan_submit") && vis("issue_get") {
		srv.AddPrompt(&sdk.Prompt{Name: "propose-plan", Title: "Propose a Plan",
			Description: "Propose a Plan on an Issue and wait for a User's decision before writing code.",
			Arguments:   promptArgs("owner", "repo", "number")}, func(ctx context.Context, req *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
			a := req.Params.Arguments
			n, err := strconv.Atoi(a["number"])
			if err != nil || n < 1 || a["owner"] == "" || a["repo"] == "" {
				return nil, rpcErr(&protoError{"owner, repo and a positive number are required"})
			}
			out, err := e.callTool(ctx, info.P, info.N, "issue_get", map[string]any{"owner": a["owner"], "repo": a["repo"], "number": n})
			if err != nil {
				return nil, rpcErr(err)
			}
			txt, err := prompts.Render("propose-plan", prompts.Data{Owner: a["owner"], Repo: a["repo"], Number: n, PR: out})
			if err != nil {
				return nil, err
			}
			return userText(txt), nil
		})
	}
	if vis("pr_get") && vis("pr_diff") {
		srv.AddPrompt(&sdk.Prompt{Name: "review-pr", Title: "Review a Pull Request",
			Description: "Review a Pull Request and submit one review.",
			Arguments:   promptArgs("owner", "repo", "number")}, func(ctx context.Context, req *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
			a := req.Params.Arguments
			n, err := strconv.Atoi(a["number"])
			if err != nil || n < 1 || a["owner"] == "" || a["repo"] == "" {
				return nil, rpcErr(&protoError{"owner, repo and a positive number are required"})
			}
			out, err := e.callTool(ctx, info.P, info.N, "pr_get", map[string]any{"owner": a["owner"], "repo": a["repo"], "number": n})
			if err != nil {
				return nil, rpcErr(err)
			}
			txt, err := prompts.Render("review-pr", prompts.Data{Owner: a["owner"], Repo: a["repo"], Number: n, PR: out})
			if err != nil {
				return nil, err
			}
			return userText(txt), nil
		})
	}
}

func (e *Env) fixFailingRun(ctx context.Context, info *sessInfo, owner, repo, run string) (*sdk.GetPromptResult, error) {
	n, _ := strconv.Atoi(run)
	if run != "" && n < 1 {
		return nil, &protoError{"run must be a positive number"}
	}
	if n == 0 {
		out, err := e.callTool(ctx, info.P, info.N, "run_list", map[string]any{"owner": owner, "repo": repo, "conclusion": "failure", "limit": 1, "fields": []string{"number"}})
		if err != nil {
			return nil, err
		}
		var l struct{ Items []struct{ Number int } }
		_ = json.Unmarshal([]byte(out), &l)
		if len(l.Items) == 0 {
			return nil, &protoError{"no failed Run found; pass run"}
		}
		n = l.Items[0].Number
	}
	fails, err := e.callTool(ctx, info.P, info.N, "run_failures", map[string]any{"owner": owner, "repo": repo, "number": n})
	if err != nil {
		return nil, err
	}
	d := prompts.Data{Owner: owner, Repo: repo, Run: n, Failures: fails, AgentsOn: e.Agents}
	if e.Agents {
		d.AgentsMD, _ = e.agentsMD(ctx, info, owner, repo, "")
	}
	txt, err := prompts.Render("fix-failing-run", d)
	if err != nil {
		return nil, err
	}
	return userText(txt), nil
}
