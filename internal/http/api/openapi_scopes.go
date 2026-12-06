package api

// mcpScopes declares the token scopes of the REST operations that MCP tools
// mirror (M19, D3). The MCP registry test requires each tool's declared scopes
// to equal the entry here, so a tool and its REST twin cannot drift apart.
// Handlers enforce these same scopes (scopeOK / issuesWrite / runsWrite).
var mcpScopes = map[string][]string{
	"GET /repos":                                           {"repo:read"},
	"GET /repos/{owner}/{name}":                            {"repo:read"},
	"GET /repos/{owner}/{name}/tree/*rest":                 {"repo:read"},
	"GET /repos/{owner}/{name}/blob/*rest":                 {"repo:read"},
	"GET /repos/{owner}/{name}/commits":                    {"repo:read"},
	"GET /repos/{owner}/{name}/commits/{sha}":              {"repo:read"},
	"GET /repos/{owner}/{name}/compare/*range":             {"repo:read"},
	"GET /repos/{owner}/{name}/grep":                       {"repo:read"},
	"GET /repos/{owner}/{name}/issues":                     {"repo:read"},
	"GET /repos/{owner}/{name}/issues/{n}":                 {"repo:read"},
	"POST /repos/{owner}/{name}/issues":                    {"issues:write", "repo:write"},
	"PATCH /repos/{owner}/{name}/issues/{n}":               {"issues:write", "repo:write"},
	"POST /repos/{owner}/{name}/issues/{n}/comments":       {"issues:write", "repo:write"},
	"GET /repos/{owner}/{name}/pulls":                      {"repo:read"},
	"GET /repos/{owner}/{name}/pulls/{n}":                  {"repo:read"},
	"GET /repos/{owner}/{name}/pulls/{n}/compare":          {"repo:read"},
	"POST /repos/{owner}/{name}/pulls":                     {"issues:write", "repo:write"},
	"PATCH /repos/{owner}/{name}/pulls/{n}":                {"issues:write", "repo:write"},
	"POST /repos/{owner}/{name}/pulls/{n}/reviews":         {"issues:write", "repo:write"},
	"POST /repos/{owner}/{name}/pulls/{n}/merge":           {"issues:write", "repo:write"},
	"GET /repos/{owner}/{name}/policy/explain":             {"repo:read"},
	"GET /plans/awaiting":                                  {"repo:read"},
	"GET /repos/{owner}/{name}/issues/{n}/plans":           {"repo:read"},
	"POST /repos/{owner}/{name}/issues/{n}/plans":          {"repo:write"},
	"POST /repos/{owner}/{name}/issues/{n}/plans/decision": {"repo:write"},
	"GET /repos/{owner}/{name}/pulls/{n}/trajectory":       {"repo:read"},
	"PUT /repos/{owner}/{name}/pulls/{n}/trajectory":       {"repo:write"},
	"GET /repos/{owner}/{name}/runs/{n}/trajectory":        {"repo:read"},
	"PUT /repos/{owner}/{name}/runs/{n}/trajectory":        {"repo:write"},
	"POST /repos/{owner}/{name}/leases/{id}/break":         {"repo:write"},
	"GET /repos/{owner}/{name}/leases":                     {"repo:read"},
	"POST /repos/{owner}/{name}/leases":                    {"repo:write"},
	"POST /repos/{owner}/{name}/leases/{id}/renew":         {"repo:write"},
	"DELETE /repos/{owner}/{name}/leases/{id}":             {"repo:write"},
	"GET /repos/{owner}/{name}/pipelines":                  {"repo:read"},
	"POST /pipelines/validate":                             {"repo:read"},
	"GET /repos/{owner}/{name}/runs":                       {"repo:read"},
	"GET /repos/{owner}/{name}/runs/{n}":                   {"repo:read"},
	"GET /repos/{owner}/{name}/runs/{n}/failures":          {"repo:read"},
	"GET /jobs/{id}/logs":                                  {"repo:read"},
	"GET /repos/{owner}/{name}/releases":                   {"repo:read"},
	"GET /repos/{owner}/{name}/releases/{tag}":             {"repo:read"},
	"POST /repos/{owner}/{name}/pipelines/{stem}/runs":     {"pipelines:write", "repo:write"},
	"POST /repos/{owner}/{name}/runs/{n}/cancel":           {"pipelines:write", "repo:write"},
}

func init() {
	for k, s := range mcpScopes {
		t := typed[k]
		t.Scopes = s
		typed[k] = t
	}
}
