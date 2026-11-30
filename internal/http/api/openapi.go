package api

import (
	"encoding/json"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Op describes one /api/v1 operation for the OpenAPI document (M16 D11). Every route has exactly one row
// in openapi_ops.go; Req/Res (example values whose Go types are walked by reflection) and the other
// details are attached in openapi_types.go. Routes marked Internal (the Runner protocol) are registered
// but left out of the published document.
type Op struct {
	Method, Path, Summary, Tag string
	Scopes                     []string // PAT scopes a token needs (sessions always pass)
	Req, Res                   any      // zero values or examples; nil = free-form object
	Status                     int      // success status (default 200)
	Errors                     []string // stable `rule` codes the operation can return
	Query                      []Param  // query parameters
	Headers                    []Param  // extra request headers (e.g. Idempotency-Key)
	Paged                      bool     // response is {items, next_cursor}
	Internal                   bool
}

// Param is a documented query parameter or header.
type Param struct{ Name, Description string }

// Ops returns every registered operation (including internal ones).
func Ops() []Op {
	out := make([]Op, len(ops))
	copy(out, ops)
	for i := range out {
		if t, ok := typed[out[i].Method+" "+out[i].Path]; ok {
			t.Method, t.Path, t.Summary, t.Tag, t.Internal = out[i].Method, out[i].Path, firstNonEmpty(t.Summary, out[i].Summary), out[i].Tag, out[i].Internal
			out[i] = t
		}
	}
	return out
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

type schemaGen struct {
	comps map[string]any
	seen  map[reflect.Type]string
	names map[string]reflect.Type
}

var (
	timeType = reflect.TypeOf(time.Time{})
	rawType  = reflect.TypeOf(json.RawMessage{})
)

// schema returns the JSON Schema of v's Go type; named structs become components referenced by $ref.
func (g *schemaGen) schema(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch {
	case t == timeType:
		return map[string]any{"type": "string", "format": "date-time"}
	case t == rawType:
		return map[string]any{}
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": g.schema(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": g.schema(t.Elem())}
	case reflect.Interface:
		return map[string]any{}
	case reflect.Struct:
		if name, ok := g.seen[t]; ok {
			return map[string]any{"$ref": "#/components/schemas/" + name}
		}
		name := t.Name()
		if name == "" {
			name = "Object"
		}
		if o, clash := g.names[name]; clash && o != t {
			name = strings.ReplaceAll(t.PkgPath(), "/", "_") + "_" + name
		}
		g.seen[t], g.names[name] = name, t
		props, req := map[string]any{}, []string{}
		g.fields(t, props, &req)
		s := map[string]any{"type": "object", "properties": props}
		if len(req) > 0 {
			sort.Strings(req)
			s["required"] = req
		}
		g.comps[name] = s
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	return map[string]any{}
}

func (g *schemaGen) fields(t reflect.Type, props map[string]any, req *[]string) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			g.fields(f.Type, props, req)
			continue
		}
		if name == "" {
			name = f.Name
		}
		props[name] = g.schema(f.Type)
		if !strings.Contains(opts, "omitempty") && f.Type.Kind() != reflect.Ptr {
			*req = append(*req, name)
		}
	}
}

var pathParam = func(p string) []string {
	var out []string
	for _, seg := range strings.Split(p, "/") {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			out = append(out, seg[1:len(seg)-1])
		}
	}
	return out
}

func opID(method, path string) string {
	var b strings.Builder
	b.WriteString(strings.ToLower(method))
	for _, seg := range strings.Split(strings.Trim(path, "/"), "/") {
		seg = strings.Trim(seg, "{}")
		for _, w := range strings.FieldsFunc(seg, func(r rune) bool { return r == '-' || r == '_' || r == '.' || r == '*' }) {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

// OpenAPI builds the OpenAPI 3.1 document of the public API.
func OpenAPI(version string) map[string]any {
	g := &schemaGen{comps: map[string]any{}, seen: map[reflect.Type]string{}, names: map[string]reflect.Type{}}
	g.comps["Problem"] = map[string]any{"type": "object", "description": "RFC 9457 problem document; `rule` is the stable machine-readable code.",
		"properties": map[string]any{"type": map[string]any{"type": "string"}, "title": map[string]any{"type": "string"}, "status": map[string]any{"type": "integer"},
			"rule": map[string]any{"type": "string"}, "detail": map[string]any{"type": "string"}}, "required": []string{"title", "status", "rule"}}
	paths := map[string]any{}
	tagSet := map[string]bool{}
	for _, op := range Ops() {
		if op.Internal {
			continue
		}
		tagSet[op.Tag] = true
		o := map[string]any{"operationId": opID(op.Method, op.Path), "summary": op.Summary, "tags": []string{op.Tag}}
		var params []any
		for _, p := range pathParam(op.Path) {
			params = append(params, map[string]any{"name": p, "in": "path", "required": true, "schema": map[string]any{"type": "string"}})
		}
		for _, q := range op.Query {
			params = append(params, map[string]any{"name": q.Name, "in": "query", "description": q.Description, "schema": map[string]any{"type": "string"}})
		}
		for _, h := range op.Headers {
			params = append(params, map[string]any{"name": h.Name, "in": "header", "description": h.Description, "schema": map[string]any{"type": "string"}})
		}
		if op.Method == http.MethodPost {
			params = append(params, map[string]any{"name": "Idempotency-Key", "in": "header", "description": "Makes the request safe to retry for 24 h; the same key with a different body answers 422 idempotency.mismatch.", "schema": map[string]any{"type": "string"}})
		}
		if op.Method == http.MethodPatch && (strings.Contains(op.Path, "/issues/{") || strings.Contains(op.Path, "/pulls/{")) && strings.Count(op.Path, "/") == 5 {
			params = append(params, map[string]any{"name": "If-Match", "in": "header", "description": "ETag of the document being edited; a stale value answers 412.", "schema": map[string]any{"type": "string"}})
		}
		if len(params) > 0 {
			o["parameters"] = params
		}
		if op.Req != nil {
			o["requestBody"] = map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": g.schema(reflect.TypeOf(op.Req))}}}
		}
		status := op.Status
		if status == 0 {
			status = 200
		}
		resp := map[string]any{"description": "Success"}
		if status == 204 {
			resp["description"] = "No content"
		} else if op.Res != nil {
			resp["content"] = map[string]any{"application/json": map[string]any{"schema": g.schema(reflect.TypeOf(op.Res))}}
		} else {
			resp["content"] = map[string]any{"application/json": map[string]any{"schema": map[string]any{"type": "object"}}}
		}
		responses := map[string]any{itoa(status): resp, "default": map[string]any{"description": "Error", "content": map[string]any{"application/problem+json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/Problem"}}}}}
		if len(op.Errors) > 0 {
			errs := append([]string(nil), op.Errors...)
			sort.Strings(errs)
			o["x-rules"] = errs
		}
		o["responses"] = responses
		if op.Paged {
			o["x-paged"] = true
		}
		sec := []any{map[string]any{"sessionCookie": []string{}}, map[string]any{"bearerToken": append([]string{}, op.Scopes...)}}
		o["security"] = sec
		if paths[op.Path] == nil {
			paths[op.Path] = map[string]any{}
		}
		paths[op.Path].(map[string]any)[strings.ToLower(op.Method)] = o
	}
	var tags []any
	names := make([]string, 0, len(tagSet))
	for t := range tagSet {
		names = append(names, t)
	}
	sort.Strings(names)
	for _, t := range names {
		tags = append(tags, map[string]any{"name": t})
	}
	return map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "clawhammer REST API", "version": version, "description": "Cursor pagination returns {items, next_cursor}; errors are RFC 9457 problem documents with a stable `rule` code."},
		"servers": []any{map[string]any{"url": "/api/v1"}},
		"tags":    tags,
		"paths":   paths,
		"components": map[string]any{"schemas": g.comps, "securitySchemes": map[string]any{
			"sessionCookie": map[string]any{"type": "apiKey", "in": "cookie", "name": CookieName},
			"bearerToken":   map[string]any{"type": "http", "scheme": "bearer", "description": "Personal Access Token; scopes are listed per operation."},
		}},
	}
}

// APIVersion is the document version (the REST API's major version).
const APIVersion = "1"

func (d *Deps) openapiJSON(c *gin.Context) {
	b, err := json.Marshal(OpenAPI(APIVersion))
	if err != nil {
		Problem(c, http.StatusInternalServerError, "internal", "Internal error", "could not encode the document")
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, "application/json", b)
}
