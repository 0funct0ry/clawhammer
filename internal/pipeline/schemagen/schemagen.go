// Package schemagen generates the JSON Schema (draft 2020-12) of a Pipeline
// file from the Go model: reflection gives the shape, go/parser over the
// model package source gives the descriptions.
package schemagen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// ID is the schema's $id.
const ID = "https://clawhammer.dev/schema/pipeline-v1.json"

type gen struct {
	docs map[string]string // "Type" or "Type.Field" -> comment
	defs map[string]any
}

// Generate returns the schema JSON. modelDir is the directory of the model package.
func Generate(modelDir string) ([]byte, error) {
	g := &gen{docs: map[string]string{}, defs: map[string]any{}}
	if err := g.loadDocs(modelDir); err != nil {
		return nil, err
	}
	root := g.typeSchema(reflect.TypeOf(model.Pipeline{}))
	root["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	root["$id"] = ID
	root["title"] = "clawhammer Pipeline"
	if len(g.defs) > 0 {
		root["$defs"] = g.defs
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (g *gen) loadDocs(dir string) error {
	fset := token.NewFileSet()
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, ent := range ents {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, ent.Name()), nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range gd.Specs {
				ts, ok := s.(*ast.TypeSpec)
				if !ok {
					continue
				}
				doc := ts.Doc
				if doc == nil {
					doc = gd.Doc
				}
				if doc != nil {
					g.docs[ts.Name.Name] = clean(doc.Text(), ts.Name.Name)
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				for _, fl := range st.Fields.List {
					if fl.Doc == nil {
						continue
					}
					for _, n := range fl.Names {
						g.docs[ts.Name.Name+"."+n.Name] = clean(fl.Doc.Text(), n.Name)
					}
				}
			}
		}
	}
	return nil
}

func clean(s, _ string) string {
	s = strings.TrimSpace(s)
	if s != "" {
		s = strings.ToUpper(s[:1]) + s[1:]
	}
	return strings.Join(strings.Fields(s), " ")
}

func (g *gen) ref(t reflect.Type) map[string]any {
	name := t.Name()
	if _, ok := g.defs[name]; !ok {
		g.defs[name] = map[string]any{} // reserve against recursion
		g.defs[name] = g.structSchema(t)
	}
	return map[string]any{"$ref": "#/$defs/" + name}
}

func (g *gen) typeSchema(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t {
	case reflect.TypeOf(model.Duration{}):
		return map[string]any{"type": "string", "pattern": `^(\d+(\.\d+)?(d|h|m|s|ms))+$`, "description": "Duration such as 90s, 20m, 1h30m or 7d (1s to 30d)."}
	case reflect.TypeOf(model.Size{}):
		return map[string]any{"type": "string", "pattern": `^\d+(B|KiB|MiB|GiB|TiB)$`, "description": "Size such as 512MiB."}
	case reflect.TypeOf(model.Expr("")), reflect.TypeOf(model.Cond("")):
		return map[string]any{"type": "string"}
	case reflect.TypeOf(model.Matrix{}):
		return g.matrix()
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int64:
		return map[string]any{"type": "integer"}
	case reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Interface:
		return map[string]any{"type": []string{"string", "number", "boolean"}}
	case reflect.Slice:
		if strings.HasPrefix(t.Name(), "OrderedMap[") {
			return map[string]any{"type": "object", "additionalProperties": g.typeSchema(t.Elem().Field(1).Type)}
		}
		return map[string]any{"type": "array", "items": g.typeSchema(t.Elem())}
	case reflect.Struct:
		return g.ref(t)
	}
	panic(fmt.Sprintf("schemagen: unsupported type %s", t))
}

func (g *gen) matrix() map[string]any {
	entry := map[string]any{"type": "object", "additionalProperties": map[string]any{"type": []string{"string", "number", "boolean"}}}
	return map[string]any{
		"type":        "object",
		"description": g.docs["Matrix"],
		"properties": map[string]any{
			"include": map[string]any{"type": "array", "items": entry, "description": g.docs["Matrix.Include"]},
			"exclude": map[string]any{"type": "array", "items": entry, "description": g.docs["Matrix.Exclude"]},
		},
		"patternProperties": map[string]any{
			`^[a-z][a-z0-9_]{0,63}$`: map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"type": []string{"string", "number", "boolean"}}},
		},
		"additionalProperties": false,
	}
}

func (g *gen) structSchema(t reflect.Type) map[string]any {
	props := map[string]any{}
	var required []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("pipeline")
		if tag == "" || tag == "-" {
			continue
		}
		parts := strings.Split(tag, ",")
		s := g.typeSchema(f.Type)
		// $ref siblings are allowed in 2020-12, so description and enum are added unconditionally.
		if d := g.docs[t.Name()+"."+f.Name]; d != "" {
			s["description"] = d
		}
		if e := f.Tag.Get("enum"); e != "" {
			vals := strings.Split(e, ",")
			if f.Type.Kind() == reflect.Int {
				var ints []int
				for _, v := range vals {
					var n int
					_, _ = fmt.Sscan(v, &n)
					ints = append(ints, n)
				}
				s["enum"] = ints
			} else if f.Type.Kind() == reflect.Slice {
				s["items"] = map[string]any{"type": "string", "enum": vals}
			} else {
				s["enum"] = vals
			}
		}
		props[parts[0]] = s
		if len(parts) > 1 && parts[1] == "required" {
			required = append(required, parts[0])
		}
	}
	out := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if d := g.docs[t.Name()]; d != "" {
		out["description"] = d
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}
