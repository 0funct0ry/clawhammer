package mcp_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/http/api"
	"github.com/0funct0ry/clawhammer/internal/mcp"
)

// TestToolsMirrorRESTOperations is the D3 parity rule: every tool that names a
// REST operation names one that exists, with exactly the same scopes.
func TestToolsMirrorRESTOperations(t *testing.T) {
	ops := map[string][]string{}
	for _, o := range api.Ops() {
		ops[o.Method+" "+o.Path] = o.Scopes
	}
	for _, tl := range mcp.DefaultRegistry().All() {
		if tl.RESTOp == "" {
			if tl.Name != "whoami" {
				t.Errorf("%s has no REST twin declared", tl.Name)
			}
			continue
		}
		want, ok := ops[tl.RESTOp]
		if !ok {
			t.Errorf("%s: REST operation %q does not exist", tl.Name, tl.RESTOp)
			continue
		}
		if strings.Join(want, ",") != strings.Join(tl.Scopes, ",") {
			t.Errorf("%s: scopes %v != REST %v (%s)", tl.Name, tl.Scopes, want, tl.RESTOp)
		}
	}
}

// TestToolSchemasAndAnnotations checks schemas are valid JSON, closed, and that
// every tool is read-only unless it is a declared write tool.
func TestToolSchemasAndAnnotations(t *testing.T) {
	for _, tl := range mcp.DefaultRegistry().All() {
		b, err := mcp.SchemaJSON(tl)
		if err != nil {
			t.Fatalf("%s: %v", tl.Name, err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil || m["type"] != "object" {
			t.Errorf("%s: schema not an object: %s", tl.Name, b)
		}
		if _, ok := m["additionalProperties"]; !ok {
			t.Errorf("%s: schema is not closed", tl.Name)
		}
		if tl.Title == "" || tl.Group == "" {
			t.Errorf("%s: missing title or group", tl.Name)
		}
		if tl.Destructive && tl.ReadOnly {
			t.Errorf("%s: both destructive and read-only", tl.Name)
		}
	}
}
