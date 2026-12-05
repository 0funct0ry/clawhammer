package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/mcp"
)

var mcpGroups = []struct{ id, title string }{
	{"identity", "Identity"}, {"repos", "Repositories"}, {"issues", "Issues"}, {"pulls", "Pull Requests"}, {"cicd", "CI/CD"}, {"releases", "Releases"},
}

// mcpTools renders the MCP tools reference from the registry, so it cannot drift from the code.
func mcpTools() string {
	var b strings.Builder
	b.WriteString("---\ntitle: \"MCP tools\"\n---\n\n" + generated)
	b.WriteString("Every tool is also reachable over REST with the same permissions: the **REST** column names the operation it mirrors. A tool is **hidden** (not listed, not callable) when the token lacks all of its scopes, the Repository feature is off, the tool group is not in `mcp.toolsets` / `?toolsets=`, or the server or connection is read-only and the tool writes. Scopes are *any of*. See the [MCP guide](/guides/mcp/) for connecting a client.\n\n")
	reg := mcp.DefaultRegistry()
	for _, g := range mcpGroups {
		var tools []*mcp.Tool
		for _, t := range reg.All() {
			if t.Group == g.id {
				tools = append(tools, t)
			}
		}
		if len(tools) == 0 {
			continue
		}
		sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
		fmt.Fprintf(&b, "## %s\n\n", g.title)
		for _, t := range tools {
			kind := "read-only"
			switch {
			case t.Destructive:
				kind = "writes, destructive"
			case !t.ReadOnly:
				kind = "writes"
			}
			scopes, rest := "any token with the `mcp` scope", "none"
			if len(t.Scopes) > 0 {
				scopes = "`" + strings.Join(t.Scopes, "`, `") + "`"
			}
			if t.RESTOp != "" {
				rest = "`" + t.RESTOp + "`"
			}
			fmt.Fprintf(&b, "### `%s`\n\n%s\n\n- **Kind:** %s\n- **Scopes (any of):** %s\n- **REST:** %s\n\n", t.Name, t.Description, kind, scopes, rest)
			b.WriteString(argTable(t))
		}
	}
	return b.String()
}

func argTable(t *mcp.Tool) string {
	raw, err := mcp.SchemaJSON(t)
	if err != nil {
		return ""
	}
	var s struct {
		Properties map[string]struct {
			Type        any    `json:"type"`
			Description string `json:"description"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	if json.Unmarshal(raw, &s) != nil || len(s.Properties) == 0 {
		return "No arguments.\n\n"
	}
	req := map[string]bool{}
	for _, r := range s.Required {
		req[r] = true
	}
	names := make([]string, 0, len(s.Properties))
	for n := range s.Properties {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("| Argument | Type | Required | Description |\n|---|---|---|---|\n")
	for _, n := range names {
		p := s.Properties[n]
		typ := fmt.Sprint(p.Type)
		if ts, ok := p.Type.([]any); ok {
			parts := make([]string, 0, len(ts))
			for _, x := range ts {
				if x != "null" {
					parts = append(parts, fmt.Sprint(x))
				}
			}
			typ = strings.Join(parts, " or ")
		}
		r := ""
		if req[n] {
			r = "yes"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", n, typ, r, strings.ReplaceAll(p.Description, "|", "\\|"))
	}
	b.WriteString("\n")
	return b.String()
}
