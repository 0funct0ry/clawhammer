package parse

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
)

type tomlBuilder struct {
	p  *unstable.Parser
	li *lineIndex
}

func (b *tomlBuilder) at(n *unstable.Node) Pos { return b.li.pos(int(n.Raw.Offset)) }

// decodeTOML builds the generic tree from TOML text using the low-level parser.
func decodeTOML(src []byte) (root *Node, terr *treeErr) {
	defer func() {
		if r := recover(); r != nil {
			terr = &treeErr{code: "parse.syntax", msg: fmt.Sprint("invalid TOML: ", r), pos: Pos{1, 1}}
		}
	}()
	li := newLineIndex(src)
	p := &unstable.Parser{}
	p.Reset(src)
	b := &tomlBuilder{p: p, li: li}
	root = &Node{Kind: Map, Pos: Pos{1, 1}, defined: true}
	cur := root
	for p.NextExpression() {
		e := p.Expression()
		switch e.Kind {
		case unstable.Table, unstable.ArrayTable:
			var keys []*unstable.Node
			it := e.Key()
			for it.Next() {
				keys = append(keys, it.Node())
			}
			t, err := b.header(root, keys, e.Kind == unstable.ArrayTable)
			if err != nil {
				return nil, err
			}
			cur = t
		case unstable.KeyValue:
			if err := b.keyValue(cur, e, 1); err != nil {
				return nil, err
			}
		}
	}
	if err := p.Error(); err != nil {
		pe := &treeErr{code: "parse.syntax", msg: err.Error(), pos: Pos{1, 1}}
		if perr, ok := err.(*unstable.ParserError); ok {
			pe.msg = perr.Message
			if len(perr.Highlight) > 0 {
				pe.pos = li.pos(int(p.Range(perr.Highlight).Offset))
			}
		}
		return nil, pe
	}
	return root, nil
}

func (b *tomlBuilder) header(root *Node, keys []*unstable.Node, array bool) (*Node, *treeErr) {
	cur := root
	for i, k := range keys {
		name := string(k.Data)
		kp := b.at(k)
		last := i == len(keys)-1
		child, idx := cur.get(name)
		switch {
		case child == nil:
			if last && array {
				child = &Node{Kind: Seq, Pos: kp}
			} else {
				child = &Node{Kind: Map, Pos: kp}
			}
			cur.Fields = append(cur.Fields, Field{name, kp, child})
		case child.Kind == Scalar || (child.Kind == Seq && child.Items != nil && len(child.Items) > 0 && child.Items[0].Kind != Map):
			return nil, &treeErr{code: "parse.duplicate_key", msg: fmt.Sprintf("Key %q is already defined as a value.", name), hint: fmt.Sprintf("First defined on line %d.", cur.Fields[idx].KeyPos.Line), pos: kp}
		}
		if last {
			if array {
				if child.Kind != Seq {
					return nil, &treeErr{code: "parse.duplicate_key", msg: fmt.Sprintf("Key %q is already defined as a table.", name), pos: kp}
				}
				el := &Node{Kind: Map, Pos: kp, defined: true}
				child.Items = append(child.Items, el)
				return el, nil
			}
			if child.Kind != Map || child.defined || child.sealed {
				return nil, &treeErr{code: "parse.duplicate_key", msg: fmt.Sprintf("Table %q is defined more than once.", name), hint: fmt.Sprintf("First defined on line %d.", child.Pos.Line), pos: kp}
			}
			child.defined = true
			child.Pos = kp
			return child, nil
		}
		if child.Kind == Seq {
			if len(child.Items) == 0 {
				return nil, &treeErr{code: "parse.syntax", msg: "invalid table path", pos: kp}
			}
			child = child.Items[len(child.Items)-1]
		}
		cur = child
	}
	return cur, nil
}

func (b *tomlBuilder) keyValue(cur *Node, e *unstable.Node, depth int) *treeErr {
	if depth > maxDepth {
		return &treeErr{code: "parse.limit", msg: fmt.Sprintf("Nesting is deeper than %d levels.", maxDepth), pos: b.at(e)}
	}
	val := e.Value()
	var keys []*unstable.Node
	it := e.Key()
	for it.Next() {
		keys = append(keys, it.Node())
	}
	t := cur
	for i, k := range keys {
		name := string(k.Data)
		kp := b.at(k)
		if i == len(keys)-1 {
			if _, j := t.get(name); j >= 0 {
				return &treeErr{code: "parse.duplicate_key", msg: fmt.Sprintf("Duplicate key %q.", name), hint: fmt.Sprintf("First defined on line %d.", t.Fields[j].KeyPos.Line), pos: kp}
			}
			v, err := b.value(val, depth)
			if err != nil {
				return err
			}
			t.Fields = append(t.Fields, Field{name, kp, v})
			return nil
		}
		child, _ := t.get(name)
		if child == nil {
			child = &Node{Kind: Map, Pos: kp}
			t.Fields = append(t.Fields, Field{name, kp, child})
		} else if child.Kind != Map || child.sealed {
			return &treeErr{code: "parse.duplicate_key", msg: fmt.Sprintf("Key %q is already defined.", name), pos: kp}
		}
		t = child
	}
	return nil
}

func (b *tomlBuilder) value(n *unstable.Node, depth int) (*Node, *treeErr) {
	if depth > maxDepth {
		return nil, &treeErr{code: "parse.limit", msg: fmt.Sprintf("Nesting is deeper than %d levels.", maxDepth), pos: b.at(n)}
	}
	p := b.at(n)
	switch n.Kind {
	case unstable.String:
		sn := str(string(n.Data), p)
		if raw := b.p.Raw(n.Raw); len(raw) > 0 && (raw[0] == '"' || raw[0] == '\'') {
			sn.Q = 1
		}
		return sn, nil
	case unstable.Bool:
		return &Node{Kind: Scalar, SK: Bool, B: string(n.Data) == "true", Pos: p}, nil
	case unstable.Integer:
		i, err := strconv.ParseInt(strings.ReplaceAll(string(n.Data), "_", ""), 0, 64)
		if err != nil {
			return nil, &treeErr{code: "parse.value", msg: "Integer is out of range.", pos: p}
		}
		return &Node{Kind: Scalar, SK: Int, I: i, Pos: p, Str: string(n.Data)}, nil
	case unstable.Float:
		f, err := strconv.ParseFloat(strings.ReplaceAll(string(n.Data), "_", ""), 64)
		if err != nil {
			return nil, &treeErr{code: "parse.value", msg: "Invalid float.", pos: p}
		}
		return &Node{Kind: Scalar, SK: Float, F: f, Pos: p, Str: string(n.Data)}, nil
	case unstable.LocalDate, unstable.LocalTime, unstable.LocalDateTime, unstable.DateTime:
		return &Node{Kind: Scalar, SK: Other, Str: string(n.Data), Pos: p}, nil
	case unstable.Array:
		out := &Node{Kind: Seq, Pos: p}
		it := n.Children()
		for it.Next() {
			c, err := b.value(it.Node(), depth+1)
			if err != nil {
				return nil, err
			}
			out.Items = append(out.Items, c)
		}
		return out, nil
	case unstable.InlineTable:
		out := &Node{Kind: Map, Pos: p, sealed: true}
		it := n.Children()
		for it.Next() {
			if err := b.keyValue(out, it.Node(), depth+1); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	return nil, &treeErr{code: "parse.syntax", msg: "unsupported TOML value", pos: p}
}
