package parse

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/token"
)

type yamlBuilder struct {
	anchors map[string]*Node
	nodes   int
	diags   []Diag
}

func pos(n ast.Node) (p Pos) {
	defer func() {
		if recover() != nil {
			p = Pos{1, 1}
		}
	}()
	t := n.GetToken()
	if t == nil || t.Position == nil {
		return Pos{1, 1}
	}
	return Pos{t.Position.Line, t.Position.Column}
}

// decodeYAML builds the generic tree from YAML 1.2 core text.
func decodeYAML(src []byte) (root *Node, diags []Diag, terr *treeErr) {
	defer func() {
		if r := recover(); r != nil {
			root, diags, terr = nil, nil, &treeErr{code: "parse.syntax", msg: "invalid YAML document", pos: Pos{1, 1}}
		}
	}()
	f, err := parser.ParseBytes(src, 0)
	if err != nil {
		code := "parse.syntax"
		if strings.Contains(yamlMsg(err), "already defined") {
			code = "parse.duplicate_key"
		}
		return nil, nil, &treeErr{code: code, msg: yamlMsg(err), pos: yamlErrPos(err)}
	}
	if len(f.Docs) > 1 {
		return nil, nil, &treeErr{code: "yaml.multi_document", msg: "A Pipeline file must contain exactly one YAML document.", hint: "Remove the extra `---` separator and everything after it.", pos: Pos{pos(f.Docs[1].Body).Line, 1}}
	}
	if len(f.Docs) == 0 || f.Docs[0].Body == nil {
		return &Node{Kind: Map, Pos: Pos{1, 1}}, nil, nil
	}
	b := &yamlBuilder{anchors: map[string]*Node{}}
	n, e := b.build(f.Docs[0].Body, 1)
	if e != nil {
		return nil, nil, e
	}
	return n, b.diags, nil
}

func (b *yamlBuilder) count(p Pos) *treeErr {
	b.nodes++
	if b.nodes > maxAliasNodes*3 {
		return &treeErr{code: "parse.alias_bomb", msg: "The file expands to too many nodes.", hint: "Remove the aliases that multiply large structures.", pos: p}
	}
	return nil
}

func (b *yamlBuilder) build(n ast.Node, depth int) (*Node, *treeErr) {
	p := pos(n)
	if depth > maxDepth {
		return nil, &treeErr{code: "parse.limit", msg: fmt.Sprintf("Nesting is deeper than %d levels.", maxDepth), pos: p}
	}
	if e := b.count(p); e != nil {
		return nil, e
	}
	switch v := n.(type) {
	case *ast.MappingNode:
		out := &Node{Kind: Map}
		for _, mv := range v.Values {
			if e := b.addPair(out, mv, depth); e != nil {
				return nil, e
			}
		}
		if len(out.Fields) > 0 {
			out.Pos = out.Fields[0].KeyPos
		} else {
			out.Pos = p
		}
		return out, nil
	case *ast.MappingValueNode:
		out := &Node{Kind: Map}
		if e := b.addPair(out, v, depth); e != nil {
			return nil, e
		}
		out.Pos = out.Fields[0].KeyPos
		return out, nil
	case *ast.SequenceNode:
		out := &Node{Kind: Seq, Pos: p}
		for _, it := range v.Values {
			c, e := b.build(it, depth+1)
			if e != nil {
				return nil, e
			}
			out.Items = append(out.Items, c)
		}
		return out, nil
	case *ast.StringNode:
		n := str(v.Value, p)
		if t := v.GetToken(); t.Type == token.DoubleQuoteType || t.Type == token.SingleQuoteType {
			n.Q = 1
		}
		return n, nil
	case *ast.LiteralNode:
		return str(v.Value.Value, pos(v.Value)), nil
	case *ast.IntegerNode:
		switch x := v.Value.(type) {
		case int64:
			return &Node{Kind: Scalar, SK: Int, I: x, Pos: p, Str: v.GetToken().Value}, nil
		case uint64:
			if x <= math.MaxInt64 {
				return &Node{Kind: Scalar, SK: Int, I: int64(x), Pos: p, Str: v.GetToken().Value}, nil
			}
		}
		return nil, &treeErr{code: "parse.value", msg: "Integer is out of range.", pos: p}
	case *ast.FloatNode:
		return &Node{Kind: Scalar, SK: Float, F: v.Value, Pos: p, Str: v.GetToken().Value}, nil
	case *ast.InfinityNode, *ast.NanNode:
		return &Node{Kind: Scalar, SK: Float, F: math.Inf(1), Pos: p, Str: v.GetToken().Value}, nil
	case *ast.BoolNode:
		return &Node{Kind: Scalar, SK: Bool, B: v.Value, Pos: p}, nil
	case *ast.NullNode:
		return &Node{Kind: Scalar, SK: Null, Pos: p}, nil
	case *ast.AnchorNode:
		c, e := b.build(v.Value, depth)
		if e != nil {
			return nil, e
		}
		b.anchors[v.Name.GetToken().Value] = c
		return c, nil
	case *ast.AliasNode:
		name := v.Value.GetToken().Value
		src, ok := b.anchors[name]
		if !ok {
			return nil, &treeErr{code: "parse.syntax", msg: fmt.Sprintf("Unknown alias *%s.", name), pos: p}
		}
		c, e := b.clone(src, p)
		if e != nil {
			return nil, e
		}
		return c, nil
	case *ast.TagNode:
		return nil, &treeErr{code: "yaml.tag", msg: fmt.Sprintf("Explicit tag %s is not allowed.", v.Start.Value), hint: "Remove the tag; values are typed by their YAML 1.2 core form.", pos: p}
	case *ast.MergeKeyNode:
		return nil, &treeErr{code: "yaml.merge_key", msg: "Merge keys (<<) are not allowed.", hint: "Merge keys have no TOML equivalent; use an anchor on a whole value or repeat the keys.", pos: p}
	}
	return nil, &treeErr{code: "parse.syntax", msg: fmt.Sprintf("Unsupported YAML construct (%T).", n), pos: p}
}

func str(s string, p Pos) *Node { return &Node{Kind: Scalar, SK: String, Str: s, Pos: p} }

// clone deep-copies an anchored node, charging the alias budget; positions point at the alias.
func (b *yamlBuilder) clone(n *Node, at Pos) (*Node, *treeErr) {
	if e := b.count(at); e != nil {
		return nil, e
	}
	b.nodes += 0
	c := *n
	c.Pos = at
	c.Fields = nil
	c.Items = nil
	for _, f := range n.Fields {
		v, e := b.clone(f.Value, at)
		if e != nil {
			return nil, e
		}
		c.Fields = append(c.Fields, Field{f.Key, at, v})
	}
	for _, it := range n.Items {
		v, e := b.clone(it, at)
		if e != nil {
			return nil, e
		}
		c.Items = append(c.Items, v)
	}
	return &c, nil
}

func (b *yamlBuilder) addPair(out *Node, mv *ast.MappingValueNode, depth int) *treeErr {
	kp := pos(mv.Key)
	var key string
	switch k := mv.Key.(type) {
	case *ast.MergeKeyNode:
		return &treeErr{code: "yaml.merge_key", msg: "Merge keys (<<) are not allowed.", hint: "Merge keys have no TOML equivalent; use an anchor on a whole value or repeat the keys.", pos: kp}
	case *ast.StringNode:
		key = k.Value
	default:
		key = mv.Key.GetToken().Value
	}
	if _, i := out.get(key); i >= 0 {
		return &treeErr{code: "parse.duplicate_key", msg: fmt.Sprintf("Duplicate key %q.", key), hint: fmt.Sprintf("First defined on line %d.", out.Fields[i].KeyPos.Line), pos: kp}
	}
	v, e := b.build(mv.Value, depth+1)
	if e != nil {
		return e
	}
	out.Fields = append(out.Fields, Field{key, kp, v})
	return nil
}

func yamlMsg(err error) string {
	var se *yaml.SyntaxError
	if errors.As(err, &se) {
		return se.GetMessage()
	}
	s := err.Error()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

func yamlErrPos(err error) Pos {
	var se *yaml.SyntaxError
	if errors.As(err, &se) && se.GetToken() != nil {
		t := se.GetToken().Position
		return Pos{t.Line, t.Column}
	}
	return Pos{1, 1}
}
