package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/schema"
)

// MaxSubscriptions is the per-session subscription cap (D10).
const MaxSubscriptions = 50

const (
	uriFailures = "clawhammer://{owner}/{repo}/runs/{n}/failures"
	uriRun      = "clawhammer://{owner}/{repo}/runs/{n}"
	uriPlan     = "clawhammer://{owner}/{repo}/issues/{n}/plan"
	uriSchema   = "clawhammer://schema/pipeline"
	uriAgents   = "clawhammer://{owner}/{repo}/agents-md{?path}"
)

// resURI is a parsed clawhammer:// resource URI.
type resURI struct {
	Kind        string // failures, run, plan, schema, agents
	Owner, Repo string
	Run         int
	Path        string
}

func parseResURI(raw string) (resURI, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "clawhammer" {
		return resURI{}, false
	}
	if u.Host == "schema" && strings.Trim(u.Path, "/") == "pipeline" {
		return resURI{Kind: "schema"}, true
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	r := resURI{Owner: u.Host, Repo: parts[0]}
	if r.Owner == "" || r.Repo == "" {
		return resURI{}, false
	}
	switch {
	case len(parts) == 2 && parts[1] == "agents-md":
		r.Kind, r.Path = "agents", strings.Trim(u.Query().Get("path"), "/")
	case len(parts) == 4 && parts[1] == "issues" && parts[3] == "plan":
		n, err := strconv.Atoi(parts[2])
		if err != nil || n < 1 {
			return resURI{}, false
		}
		r.Kind, r.Run = "plan", n
	case (len(parts) == 3 || len(parts) == 4) && parts[1] == "runs":
		n, err := strconv.Atoi(parts[2])
		if err != nil || n < 1 {
			return resURI{}, false
		}
		r.Run, r.Kind = n, "run"
		if len(parts) == 4 {
			if parts[3] != "failures" {
				return resURI{}, false
			}
			r.Kind = "failures"
		}
	default:
		return resURI{}, false
	}
	return r, true
}

func runURI(owner, repo string, n int, failures bool) string {
	s := "clawhammer://" + owner + "/" + repo + "/runs/" + strconv.Itoa(n)
	if failures {
		s += "/failures"
	}
	return s
}

// callTool runs a registered tool for the session's principal with all its checks and caps.
func (e *Env) callTool(ctx context.Context, p Principal, n Narrowing, name string, args any) (string, error) {
	t := e.Registry.Get(name)
	if t == nil || !e.Visible(t, p, n) {
		return "", &toolError{Rule: "repo.not_found", Message: "not available to this token"}
	}
	raw, _ := json.Marshal(args)
	out, _, err := e.invoke(ctx, t, p, n, raw, domain.NewID())
	return out, err
}

func resourceErr(uri string, err error) error {
	var te *toolError
	if errors.As(err, &te) && strings.HasSuffix(te.Rule, "not_found") {
		return sdk.ResourceNotFoundError(uri)
	}
	return err
}

// readResource serves one resource read with the same checks as the matching tool.
func (e *Env) readResource(ctx context.Context, info *sessInfo, uri string) (*sdk.ReadResourceResult, error) {
	r, ok := parseResURI(uri)
	if !ok {
		return nil, sdk.ResourceNotFoundError(uri)
	}
	one := func(mime, text string) (*sdk.ReadResourceResult, error) {
		return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{URI: uri, MIMEType: mime, Text: text}}}, nil
	}
	repoArgs := map[string]any{"owner": r.Owner, "repo": r.Repo}
	switch r.Kind {
	case "schema":
		return one("application/schema+json", string(schema.JSON))
	case "failures", "run":
		tool := "run_get"
		if r.Kind == "failures" {
			tool = "run_failures"
		}
		repoArgs["number"] = r.Run
		out, err := e.callTool(ctx, info.P, info.N, tool, repoArgs)
		if err != nil {
			return nil, resourceErr(uri, err)
		}
		return one("application/json", out)
	case "plan":
		repoArgs["number"] = r.Run
		out, err := e.callTool(ctx, info.P, info.N, "plan_get", repoArgs)
		if err != nil {
			return nil, resourceErr(uri, err)
		}
		return one("application/json", out)
	case "agents":
		if !e.Agents {
			return nil, sdk.ResourceNotFoundError(uri)
		}
		txt, err := e.agentsMD(ctx, info, r.Owner, r.Repo, r.Path)
		if err != nil {
			return nil, resourceErr(uri, err)
		}
		if txt == "" {
			return nil, sdk.ResourceNotFoundError(uri)
		}
		return one("text/markdown", txt)
	}
	return nil, sdk.ResourceNotFoundError(uri)
}

// agentsMD concatenates the AGENTS.md files from the root down to dir (nearest last), SPEC §8.3.
func (e *Env) agentsMD(ctx context.Context, info *sessInfo, owner, repo, dir string) (string, error) {
	dirs := []string{""}
	if dir != "" {
		acc := ""
		for _, seg := range strings.Split(dir, "/") {
			acc = path.Join(acc, seg)
			dirs = append(dirs, acc)
		}
	}
	var parts []string
	for _, d := range dirs {
		p := path.Join(d, "AGENTS.md")
		out, err := e.callTool(ctx, info.P, info.N, "file_read", map[string]any{"owner": owner, "repo": repo, "path": p})
		if err != nil {
			var te *toolError
			if errors.As(err, &te) && strings.HasSuffix(te.Rule, "not_found") && d != "" || (errors.As(err, &te) && te.Rule == "path.not_found") {
				continue
			}
			if d == "" && errors.As(err, &te) && strings.Contains(te.Rule, "not_found") {
				if _, rerr := e.callTool(ctx, info.P, info.N, "repo_get", map[string]any{"owner": owner, "repo": repo}); rerr != nil {
					return "", rerr
				}
				continue
			}
			return "", err
		}
		var f fileView
		if json.Unmarshal([]byte(out), &f) != nil || f.Binary {
			continue
		}
		parts = append(parts, fmt.Sprintf("<!-- %s -->\n%s", p, strings.Join(f.Lines, "\n")))
	}
	return strings.Join(parts, "\n\n"), nil
}

// addResources registers the templates visible to the session.
func (e *Env) addResources(srv *sdk.Server, info *sessInfo) {
	h := func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		return e.readResource(ctx, info, req.Params.URI)
	}
	if t := e.Registry.Get("run_failures"); t != nil && e.Visible(t, info.P, info.N) {
		srv.AddResourceTemplate(&sdk.ResourceTemplate{Name: "run-failures", Title: "Run failures", URITemplate: uriFailures, MIMEType: "application/json",
			Description: "Structured failures of a Run (max 50 entries). Subscribe to be told when the Run completes."}, h)
	}
	if t := e.Registry.Get("run_get"); t != nil && e.Visible(t, info.P, info.N) {
		srv.AddResourceTemplate(&sdk.ResourceTemplate{Name: "run", Title: "Run", URITemplate: uriRun, MIMEType: "application/json",
			Description: "A Run with its Jobs. Subscribe to be told when it completes."}, h)
	}
	if t := e.Registry.Get("plan_get"); t != nil && e.Visible(t, info.P, info.N) {
		srv.AddResourceTemplate(&sdk.ResourceTemplate{Name: "plan", Title: "Plan", URITemplate: uriPlan, MIMEType: "application/json",
			Description: "The latest Plan on an Issue with its revisions. Subscribe to be told when a User decides it."}, h)
	}
	srv.AddResource(&sdk.Resource{Name: "pipeline-schema", Title: "Pipeline JSON Schema", URI: uriSchema, MIMEType: "application/schema+json",
		Description: "JSON Schema of Pipeline files."}, h)
	if e.Agents {
		if t := e.Registry.Get("file_read"); t != nil && e.Visible(t, info.P, info.N) {
			srv.AddResourceTemplate(&sdk.ResourceTemplate{Name: "agents-md", Title: "Effective AGENTS.md", URITemplate: uriAgents, MIMEType: "text/markdown",
				Description: "AGENTS.md files from the root to a directory, nearest last."}, h)
		}
	}
}

// rpcErr turns the package's errors into JSON-RPC errors for non-tool methods.
func rpcErr(err error) error {
	var pe *protoError
	if errors.As(err, &pe) {
		return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: pe.msg}
	}
	return err
}
