package expr

import "fmt"

type parser struct {
	toks  []token
	pos   int
	nodes int
}

// Parse parses a bare expression (a `when` condition or the inside of `${ }`).
func Parse(src string) (Node, *Error) {
	if len(src) > MaxSource {
		return nil, errf("expr.limit", MaxSource, "Expression is longer than %d characters.", MaxSource)
	}
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.expr(0, 1)
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind != tEOF {
		return nil, errf("expr.syntax", t.off, "Unexpected %s.", describe(t))
	}
	return n, nil
}

func describe(t token) string {
	switch t.kind {
	case tEOF:
		return "end of expression"
	case tStr:
		return "string"
	}
	return fmt.Sprintf("%q", t.text)
}

func (p *parser) peek() token { return p.toks[p.pos] }
func (p *parser) next() token { t := p.toks[p.pos]; p.pos++; return t }
func (p *parser) isP(s string) bool {
	t := p.peek()
	return t.kind == tPunct && t.text == s
}

// binding powers (higher binds tighter).
func binPower(t token) (int, string) {
	switch {
	case t.kind == tPunct && t.text == "||":
		return 1, "||"
	case t.kind == tPunct && t.text == "&&":
		return 2, "&&"
	case t.kind == tPunct && (t.text == "==" || t.text == "!="):
		return 3, t.text
	case t.kind == tIdent && t.text == "in":
		return 3, "in"
	case t.kind == tPunct && (t.text == "<" || t.text == "<=" || t.text == ">" || t.text == ">="):
		return 4, t.text
	}
	return 0, ""
}

func (p *parser) expr(minBP, depth int) (Node, *Error) {
	if depth > MaxDepth {
		return nil, errf("expr.limit", p.peek().off, "Expression is nested deeper than %d levels.", MaxDepth)
	}
	p.nodes++
	if p.nodes > MaxNodes {
		return nil, errf("expr.limit", p.peek().off, "Expression is too large.")
	}
	left, err := p.prefix(depth)
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		bp, op := binPower(t)
		if bp == 0 || bp < minBP {
			return left, nil
		}
		p.next()
		right, err := p.expr(bp+1, depth+1)
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op, L: left, R: right, Off: t.off}
	}
}

func (p *parser) prefix(depth int) (Node, *Error) {
	t := p.next()
	var n Node
	switch t.kind {
	case tNum:
		n = &Lit{Val: t.num, Off: t.off}
	case tStr:
		n = &Lit{Val: t.text, Off: t.off}
	case tIdent:
		switch t.text {
		case "true":
			n = &Lit{Val: true, Off: t.off}
		case "false":
			n = &Lit{Val: false, Off: t.off}
		case "null":
			n = &Lit{Val: nil, Off: t.off}
		case "in":
			return nil, errf("expr.syntax", t.off, "Unexpected \"in\".")
		default:
			if p.isP("(") {
				p.next()
				call := &Call{Fn: t.text, Off: t.off}
				for !p.isP(")") {
					if len(call.Args) > 0 {
						if !p.isP(",") {
							return nil, errf("expr.syntax", p.peek().off, "Expected \",\" or \")\".")
						}
						p.next()
					}
					a, err := p.expr(0, depth+1)
					if err != nil {
						return nil, err
					}
					call.Args = append(call.Args, a)
					if len(call.Args) > 64 {
						return nil, errf("expr.limit", t.off, "Too many arguments.")
					}
				}
				p.next()
				n = call
			} else {
				n = &Ident{Name: t.text, Off: t.off}
			}
		}
	case tPunct:
		switch t.text {
		case "!":
			x, err := p.expr(5, depth+1)
			if err != nil {
				return nil, err
			}
			return &Unary{Op: "!", X: x, Off: t.off}, nil
		case "-":
			nt := p.peek()
			if nt.kind != tNum {
				return nil, errf("expr.syntax", t.off, "\"-\" must be followed by a number.")
			}
			p.next()
			n = &Lit{Val: -nt.num, Off: t.off}
		case "(":
			x, err := p.expr(0, depth+1)
			if err != nil {
				return nil, err
			}
			if !p.isP(")") {
				return nil, errf("expr.syntax", p.peek().off, "Expected \")\".")
			}
			p.next()
			n = x
		case "[":
			l := &List{Off: t.off}
			for !p.isP("]") {
				if len(l.Items) > 0 {
					if !p.isP(",") {
						return nil, errf("expr.syntax", p.peek().off, "Expected \",\" or \"]\".")
					}
					p.next()
				}
				x, err := p.expr(0, depth+1)
				if err != nil {
					return nil, err
				}
				l.Items = append(l.Items, x)
			}
			p.next()
			n = l
		default:
			return nil, errf("expr.syntax", t.off, "Unexpected %s.", describe(t))
		}
	default:
		return nil, errf("expr.syntax", t.off, "Unexpected %s.", describe(t))
	}
	// postfix: .name and [index]
	for {
		switch {
		case p.isP("."):
			dot := p.next()
			id := p.next()
			if id.kind != tIdent {
				return nil, errf("expr.syntax", dot.off, "Expected a name after \".\".")
			}
			n = &Member{X: n, Name: id.text, Off: dot.off}
		case p.isP("["):
			br := p.next()
			idx, err := p.expr(0, depth+1)
			if err != nil {
				return nil, err
			}
			if !p.isP("]") {
				return nil, errf("expr.syntax", p.peek().off, "Expected \"]\".")
			}
			p.next()
			n = &Index{X: n, Idx: idx, Off: br.off}
		default:
			return n, nil
		}
	}
}
