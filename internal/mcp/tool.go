package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Groups are the SPEC §15 tool groups usable in `toolsets`.
const (
	GroupIdentity = "identity"
	GroupRepos    = "repos"
	GroupIssues   = "issues"
	GroupPulls    = "pulls"
	GroupCICD     = "cicd"
	GroupReleases = "releases"
	GroupAgents   = "agents" // Agent collaboration: lease_*
)

// Principal is who a session acts as: the token's User plus the token.
type Principal struct {
	User  *store.UserRow
	Token *domain.Token
}

// Tool is one registry entry.
type Tool struct {
	Name, Group, Title, Description string
	// RESTOp is "METHOD /path" of the REST operation this tool mirrors ("" for
	// tools with no REST twin, such as whoami); Scopes (any of) must equal its scopes.
	RESTOp string
	Scopes []string
	// Annotations (D4).
	ReadOnly, Destructive, Idempotent bool
	// Feature reports whether the tool's global feature is on (nil: always).
	Feature func(*Env) bool
	// Args is a zero value of the argument struct (schema source); View is a
	// zero value of the result item, used to validate `fields` (nil: none).
	Args, View any
	// Run does the work. It must call a service function and return a view.
	Run func(ctx context.Context, c *Call) (any, error)
}

// Call carries one invocation to Run.
type Call struct {
	Env *Env
	P   Principal
	N   Narrowing
	// Fields is the validated `fields` selector (nil: defaults); tools use it to
	// include optional heavy fields only when asked.
	Fields []string
	Tool   *Tool
	Raw    json.RawMessage
}

// Decode strictly decodes the arguments into v (unknown field = invalid).
func (c *Call) Decode(v any) error {
	raw := c.Raw
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return invalidArg(err.Error())
	}
	return nil
}

// Registry is the ordered set of tools.
type Registry struct{ tools []*Tool }

// Add registers a tool; duplicate names panic (programming error).
func (r *Registry) Add(t *Tool) {
	for _, o := range r.tools {
		if o.Name == t.Name {
			panic("mcp: duplicate tool " + t.Name)
		}
	}
	r.tools = append(r.tools, t)
}

// All returns every registered tool.
func (r *Registry) All() []*Tool { return r.tools }

// Get finds a tool by name.
func (r *Registry) Get(name string) *Tool {
	for _, t := range r.tools {
		if t.Name == name {
			return t
		}
	}
	return nil
}

// Narrowing restricts what a session may see: it can only remove tools.
type Narrowing struct {
	Toolsets []string // empty: all
	ReadOnly bool
}

// Visible reports whether p may see t under env config and n. A tool is never
// listed for a missing scope or a disabled feature (hidden, not denied).
func (e *Env) Visible(t *Tool, p Principal, n Narrowing) bool {
	if t.Feature != nil && !t.Feature(e) {
		return false
	}
	if !inSet(e.Cfg.Toolsets, t.Group) || !inSet(n.Toolsets, t.Group) {
		return false
	}
	if (e.Cfg.ReadOnly || n.ReadOnly) && !t.ReadOnly {
		return false
	}
	if p.Token == nil {
		return false
	}
	if !p.Token.HasScope(domain.ScopeMCP) {
		return false
	}
	return hasAny(p.Token, t.Scopes)
}

func inSet(set []string, g string) bool {
	if len(set) == 0 {
		return true
	}
	for _, s := range set {
		if strings.TrimSpace(s) == g {
			return true
		}
	}
	return false
}

// schemaFor builds the input schema from the Args struct (additionalProperties
// false); tools with a View also accept `fields`.
func schemaFor(t *Tool) (*jsonschema.Schema, error) {
	var typ reflect.Type
	if t.Args == nil {
		typ = reflect.TypeOf(struct{}{})
	} else {
		typ = reflect.TypeOf(t.Args)
	}
	s, err := jsonschema.ForType(typ, &jsonschema.ForOptions{})
	if err != nil {
		return nil, fmt.Errorf("tool %s: %w", t.Name, err)
	}
	s.AdditionalProperties = &jsonschema.Schema{Not: &jsonschema.Schema{}}
	if t.View != nil {
		if s.Properties == nil {
			s.Properties = map[string]*jsonschema.Schema{}
		}
		s.Properties["fields"] = &jsonschema.Schema{
			Type: "array", Items: &jsonschema.Schema{Type: "string", Enum: anySlice(viewFields(t.View))},
			Description: "Return only these top-level fields of each item.",
		}
	}
	return s, nil
}

func anySlice(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// viewFields lists the JSON names of a view struct's top-level fields.
func viewFields(v any) []string {
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var out []string
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name == "-" || !t.Field(i).IsExported() {
			continue
		}
		if name == "" {
			name = t.Field(i).Name
		}
		out = append(out, name)
	}
	return out
}

// SchemaJSON returns the tool's input schema as JSON (used by tests and docs).
func SchemaJSON(t *Tool) ([]byte, error) {
	s, err := schemaFor(t)
	if err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

// hasAny reports whether t holds at least one of scopes (an empty list needs none).
func hasAny(t *domain.Token, scopes []string) bool {
	if len(scopes) == 0 {
		return true
	}
	for _, s := range scopes {
		if t.HasScope(s) {
			return true
		}
	}
	return false
}
