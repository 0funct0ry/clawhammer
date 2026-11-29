package parse

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

type binder struct {
	diags []Diag
	sm    SourceMap
}

func (b *binder) err(code, ptr string, p Pos, msg, hint string) {
	b.diags = append(b.diags, Diag{Severity: SevError, Code: code, Pointer: ptr, Line: p.Line, Col: p.Col, Message: msg, Hint: hint})
}

func article(s string) string {
	if strings.HasPrefix(s, "a") || strings.HasPrefix(s, "i") {
		return "an " + s
	}
	return "a " + s
}

func describe(n *Node) string {
	switch n.Kind {
	case Map:
		return "a table"
	case Seq:
		return "a list"
	}
	return article(n.SK.String())
}

func (b *binder) typeErr(n *Node, ptr, want string) {
	hint := ""
	if want == "a string" && n.Kind == Scalar && (n.SK == Int || n.SK == Float || n.SK == Bool) {
		lit := n.Str
		if n.SK == Bool {
			lit = fmt.Sprint(n.B)
		}
		hint = fmt.Sprintf("quote the value: %q", lit)
	}
	b.err("parse.type", ptr, n.Pos, fmt.Sprintf("Expected %s, found %s.", want, describe(n)), hint)
}

var (
	tDuration = reflect.TypeOf(model.Duration{})
	tSize     = reflect.TypeOf(model.Size{})
	tExpr     = reflect.TypeOf(model.Expr(""))
	tCond     = reflect.TypeOf(model.Cond(""))
	tMatrix   = reflect.TypeOf(model.Matrix{})
)

func scalarAny(n *Node) any {
	switch n.SK {
	case String:
		return n.Str
	case Int:
		return n.I
	case Float:
		return n.F
	case Bool:
		return n.B
	}
	return nil
}

func isScalarVal(n *Node) bool { return n.Kind == Scalar && n.SK != Null && n.SK != Other }

func (b *binder) bind(n *Node, v reflect.Value, ptr string, key Pos) {
	b.sm[ptr] = Span{n.Pos.Line, n.Pos.Col, key.Line, key.Col, n.Q}
	t := v.Type()
	if t.Kind() == reflect.Pointer {
		if n.Kind == Scalar && n.SK == Null {
			v.Set(reflect.New(t.Elem())) // `push:` enables the trigger with no filters
			return
		}
		nv := reflect.New(t.Elem())
		b.bind(n, nv.Elem(), ptr, key)
		v.Set(nv)
		return
	}
	switch t {
	case tDuration:
		if n.Kind != Scalar || n.SK != String {
			b.typeErr(n, ptr, "a duration string")
			return
		}
		d, err := model.ParseDuration(n.Str)
		if err != nil {
			b.err("duration.invalid", ptr, n.Pos, err.Error()+".", "")
			return
		}
		v.Set(reflect.ValueOf(d))
		return
	case tSize:
		if n.Kind != Scalar || n.SK != String {
			b.typeErr(n, ptr, "a size string")
			return
		}
		s, err := model.ParseSize(n.Str)
		if err != nil {
			b.err("size.invalid", ptr, n.Pos, err.Error()+".", "")
			return
		}
		v.Set(reflect.ValueOf(s))
		return
	case tMatrix:
		b.bindMatrix(n, v, ptr)
		return
	}
	if n.Kind == Scalar && n.SK == Null {
		return
	}
	switch {
	case t.Kind() == reflect.String: // string, Expr, Cond
		if n.Kind != Scalar || n.SK != String {
			b.typeErr(n, ptr, "a string")
			return
		}
		if len(n.Str) > maxStringBytes {
			b.err("parse.limit", ptr, n.Pos, "String is longer than 64 KiB.", "")
			return
		}
		v.SetString(n.Str)
	case t.Kind() == reflect.Bool:
		if n.Kind != Scalar || n.SK != Bool {
			b.typeErr(n, ptr, "a boolean")
			return
		}
		v.SetBool(n.B)
	case t.Kind() == reflect.Int || t.Kind() == reflect.Int64:
		if n.Kind != Scalar || n.SK != Int {
			b.typeErr(n, ptr, "an integer")
			return
		}
		v.SetInt(n.I)
	case t.Kind() == reflect.Float64:
		switch {
		case n.Kind == Scalar && n.SK == Int:
			v.SetFloat(float64(n.I))
		case n.Kind == Scalar && n.SK == Float:
			v.SetFloat(n.F)
		default:
			b.typeErr(n, ptr, "a number")
		}
	case t.Kind() == reflect.Interface:
		if !isScalarVal(n) {
			b.typeErr(n, ptr, "a string, number or boolean")
			return
		}
		v.Set(reflect.ValueOf(scalarAny(n)))
	case t.Kind() == reflect.Slice && strings.HasPrefix(t.Name(), "OrderedMap["):
		if n.Kind != Map {
			b.typeErr(n, ptr, "a table")
			return
		}
		for _, f := range n.Fields {
			ev := reflect.New(t.Elem()).Elem()
			ev.Field(0).SetString(f.Key)
			b.bind(f.Value, ev.Field(1), ptr+"/"+escape(f.Key), f.KeyPos)
			v.Set(reflect.Append(v, ev))
		}
	case t.Kind() == reflect.Slice:
		if n.Kind != Seq {
			b.typeErr(n, ptr, "a list")
			return
		}
		for i, it := range n.Items {
			ev := reflect.New(t.Elem()).Elem()
			b.bind(it, ev, fmt.Sprintf("%s/%d", ptr, i), it.Pos)
			v.Set(reflect.Append(v, ev))
		}
	case t.Kind() == reflect.Struct:
		b.bindStruct(n, v, ptr)
	default:
		panic("parse: unsupported model type " + t.String())
	}
}

func (b *binder) bindStruct(n *Node, v reflect.Value, ptr string) {
	t := v.Type()
	if n.Kind != Map {
		b.typeErr(n, ptr, "a table")
		return
	}
	keys := map[string]int{}
	var names []string
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("pipeline")
		if tag == "" || tag == "-" {
			continue
		}
		k := strings.Split(tag, ",")[0]
		keys[k] = i
		names = append(names, k)
	}
	seen := map[string]bool{}
	for _, f := range n.Fields {
		i, ok := keys[f.Key]
		cp := ptr + "/" + escape(f.Key)
		if !ok {
			hint := ""
			if s := Suggest(f.Key, names); s != "" {
				hint = fmt.Sprintf("Did you mean %q?", s)
			} else if len(names) > 0 {
				hint = "Valid keys: " + strings.Join(names, ", ") + "."
			}
			b.err("parse.unknown_key", cp, f.KeyPos, fmt.Sprintf("Unknown key %q.", f.Key), hint)
			continue
		}
		seen[f.Key] = true
		before := len(b.diags)
		b.bind(f.Value, v.Field(i), cp, f.KeyPos)
		if enum := t.Field(i).Tag.Get("enum"); enum != "" && len(b.diags) == before {
			b.checkEnum(f.Value, cp, enum, t.Field(i).Tag.Get("enumcode"))
		}
	}
	for _, k := range names {
		tag := t.Field(keys[k]).Tag.Get("pipeline")
		if strings.HasSuffix(tag, ",required") && !seen[k] && !(ptr == "" && k == "version") {
			b.err("parse.required", ptr, n.Pos, fmt.Sprintf("Missing required key %q.", k), "")
		}
	}
}

func (b *binder) checkEnum(n *Node, ptr, enum, enumCode string) {
	vals := strings.Split(enum, ",")
	check := func(n *Node, p string) {
		if n.Kind != Scalar {
			return
		}
		got := n.Str
		if n.SK == Int {
			got = fmt.Sprint(n.I)
		}
		for _, v := range vals {
			if v == got {
				return
			}
		}
		code, hint := "parse.value", ""
		if enumCode != "" {
			code = enumCode
		}
		if s := Suggest(got, vals); s != "" {
			hint = fmt.Sprintf("Did you mean %q?", s)
		} else {
			hint = "Allowed: " + strings.Join(vals, ", ") + "."
		}
		msg := fmt.Sprintf("Invalid value %q.", got)
		if p == "/version" {
			code, msg, hint = "schema.version_unsupported", fmt.Sprintf("Unsupported schema version %s.", got), "Set `version` to 1."
		}
		b.err(code, p, n.Pos, msg, hint)
	}
	if n.Kind == Seq {
		for i, it := range n.Items {
			check(it, fmt.Sprintf("%s/%d", ptr, i))
		}
		return
	}
	check(n, ptr)
}

func (b *binder) bindMatrix(n *Node, v reflect.Value, ptr string) {
	if n.Kind != Map {
		b.typeErr(n, ptr, "a table")
		return
	}
	var m model.Matrix
	entry := func(it *Node, p string) (model.OrderedMap[any], bool) {
		if it.Kind != Map {
			b.typeErr(it, p, "a table")
			return nil, false
		}
		var om model.OrderedMap[any]
		for _, f := range it.Fields {
			cp := p + "/" + escape(f.Key)
			b.sm[cp] = Span{Line: f.Value.Pos.Line, Col: f.Value.Pos.Col, KeyLine: f.KeyPos.Line, KeyCol: f.KeyPos.Col}
			if !isScalarVal(f.Value) {
				b.typeErr(f.Value, cp, "a string, number or boolean")
				continue
			}
			om = append(om, model.Entry[any]{Key: f.Key, Value: scalarAny(f.Value)})
		}
		return om, true
	}
	for _, f := range n.Fields {
		cp := ptr + "/" + escape(f.Key)
		b.sm[cp] = Span{Line: f.Value.Pos.Line, Col: f.Value.Pos.Col, KeyLine: f.KeyPos.Line, KeyCol: f.KeyPos.Col}
		if f.Value.Kind != Seq {
			b.typeErr(f.Value, cp, "a list")
			continue
		}
		switch f.Key {
		case "include", "exclude":
			for i, it := range f.Value.Items {
				ip := fmt.Sprintf("%s/%d", cp, i)
				b.sm[ip] = Span{Line: it.Pos.Line, Col: it.Pos.Col, KeyLine: it.Pos.Line, KeyCol: it.Pos.Col}
				if om, ok := entry(it, ip); ok {
					if f.Key == "include" {
						m.Include = append(m.Include, om)
					} else {
						m.Exclude = append(m.Exclude, om)
					}
				}
			}
		default:
			var vals []any
			for i, it := range f.Value.Items {
				ip := fmt.Sprintf("%s/%d", cp, i)
				b.sm[ip] = Span{Line: it.Pos.Line, Col: it.Pos.Col, KeyLine: it.Pos.Line, KeyCol: it.Pos.Col}
				if !isScalarVal(it) {
					b.typeErr(it, ip, "a string, number or boolean")
					continue
				}
				vals = append(vals, scalarAny(it))
			}
			if vals == nil {
				vals = []any{}
			}
			m.Axes = append(m.Axes, model.Entry[[]any]{Key: f.Key, Value: vals})
		}
	}
	v.Set(reflect.ValueOf(m))
}
