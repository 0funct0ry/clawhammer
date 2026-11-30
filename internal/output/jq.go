package output

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// UsageError is a malformed or unsupported --jq expression; the CLI exits with code 2.
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

func usage(format string, a ...any) error { return &UsageError{Msg: fmt.Sprintf(format, a...)} }

// JQSubset documents the supported --jq language (shown in `--help` and the CLI reference).
const JQSubset = "paths (.a.b, .[0], .[], .a[].b), select(A == B | != | > | < | >= | <= | and | or), |, length, keys, map(f), string/number/true/false/null literals"

type node func(in any) ([]any, error)

// Jq evaluates a jq expression from the documented subset (JQSubset) against decoded JSON and returns its outputs.
// Anything else is a *UsageError.
func Jq(v any, expr string) ([]any, error) {
	toks, err := lex(expr)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, src: expr}
	n, err := p.pipe()
	if err != nil {
		return nil, err
	}
	if p.i < len(p.toks) {
		return nil, usage("unsupported jq expression %q: unexpected %q (supported: %s)", expr, p.toks[p.i].s, JQSubset)
	}
	return n(v)
}

type token struct {
	kind byte // p path, s string, n number, i ident, o operator/punct
	s    string
	num  float64
}

func lex(src string) ([]token, error) {
	var out []token
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n':
			i++
		case c == '.':
			j := i + 1
			for j < len(src) {
				switch {
				case isIdent(src[j]) || src[j] == '.' || src[j] == '-':
					j++
					continue
				case src[j] == '[':
					k := strings.IndexByte(src[j:], ']')
					if k < 0 {
						return nil, usage("unsupported jq expression %q: unterminated [", src)
					}
					j += k + 1
					continue
				}
				break
			}
			out = append(out, token{kind: 'p', s: src[i:j]})
			i = j
		case c == '"':
			j := i + 1
			for j < len(src) && src[j] != '"' {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(src) {
				return nil, usage("unsupported jq expression %q: unterminated string", src)
			}
			str, err := strconv.Unquote(src[i : j+1])
			if err != nil {
				return nil, usage("unsupported jq expression %q: bad string", src)
			}
			out = append(out, token{kind: 's', s: str})
			i = j + 1
		case c >= '0' && c <= '9' || c == '-' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9':
			j := i + 1
			for j < len(src) && (src[j] >= '0' && src[j] <= '9' || src[j] == '.') {
				j++
			}
			f, err := strconv.ParseFloat(src[i:j], 64)
			if err != nil {
				return nil, usage("unsupported jq expression %q: bad number", src)
			}
			out = append(out, token{kind: 'n', s: src[i:j], num: f})
			i = j
		case isIdent(c):
			j := i
			for j < len(src) && isIdent(src[j]) {
				j++
			}
			out = append(out, token{kind: 'i', s: src[i:j]})
			i = j
		default:
			two := ""
			if i+1 < len(src) {
				two = src[i : i+2]
			}
			switch {
			case two == "==" || two == "!=" || two == ">=" || two == "<=":
				out = append(out, token{kind: 'o', s: two})
				i += 2
			case strings.ContainsRune("|()<>", rune(c)):
				out = append(out, token{kind: 'o', s: string(c)})
				i++
			default:
				return nil, usage("unsupported jq expression %q: unexpected %q (supported: %s)", src, string(c), JQSubset)
			}
		}
	}
	return out, nil
}

func isIdent(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

type parser struct {
	toks []token
	i    int
	src  string
}

func (p *parser) peek() *token {
	if p.i < len(p.toks) {
		return &p.toks[p.i]
	}
	return nil
}

func (p *parser) accept(kind byte, s string) bool {
	if t := p.peek(); t != nil && t.kind == kind && t.s == s {
		p.i++
		return true
	}
	return false
}

func (p *parser) fail(msg string) error {
	return usage("unsupported jq expression %q: %s (supported: %s)", p.src, msg, JQSubset)
}

// pipe := or ('|' or)*
func (p *parser) pipe() (node, error) {
	first, err := p.or()
	if err != nil {
		return nil, err
	}
	stages := []node{first}
	for p.accept('o', "|") {
		n, err := p.or()
		if err != nil {
			return nil, err
		}
		stages = append(stages, n)
	}
	if len(stages) == 1 {
		return first, nil
	}
	return func(in any) ([]any, error) {
		cur := []any{in}
		for _, st := range stages {
			var next []any
			for _, c := range cur {
				o, err := st(c)
				if err != nil {
					return nil, err
				}
				next = append(next, o...)
			}
			cur = next
		}
		return cur, nil
	}, nil
}

func truthy(v any) bool { b, ok := v.(bool); return v != nil && (!ok || b) }

func firstOf(n node, in any) (any, error) {
	o, err := n(in)
	if err != nil || len(o) == 0 {
		return nil, err
	}
	return o[0], nil
}

func (p *parser) or() (node, error) {
	l, err := p.and()
	if err != nil {
		return nil, err
	}
	for p.accept('i', "or") {
		r, err := p.and()
		if err != nil {
			return nil, err
		}
		l0, r0 := l, r
		l = func(in any) ([]any, error) {
			a, err := firstOf(l0, in)
			if err != nil {
				return nil, err
			}
			if truthy(a) {
				return []any{true}, nil
			}
			b, err := firstOf(r0, in)
			return []any{truthy(b)}, err
		}
	}
	return l, nil
}

func (p *parser) and() (node, error) {
	l, err := p.cmp()
	if err != nil {
		return nil, err
	}
	for p.accept('i', "and") {
		r, err := p.cmp()
		if err != nil {
			return nil, err
		}
		l0, r0 := l, r
		l = func(in any) ([]any, error) {
			a, err := firstOf(l0, in)
			if err != nil {
				return nil, err
			}
			if !truthy(a) {
				return []any{false}, nil
			}
			b, err := firstOf(r0, in)
			return []any{truthy(b)}, err
		}
	}
	return l, nil
}

func (p *parser) cmp() (node, error) {
	l, err := p.primary()
	if err != nil {
		return nil, err
	}
	t := p.peek()
	if t == nil || t.kind != 'o' || !strings.Contains("== != > < >= <=", t.s) || t.s == "|" || t.s == "(" || t.s == ")" {
		return l, nil
	}
	op := t.s
	p.i++
	r, err := p.primary()
	if err != nil {
		return nil, err
	}
	return func(in any) ([]any, error) {
		a, err := firstOf(l, in)
		if err != nil {
			return nil, err
		}
		b, err := firstOf(r, in)
		if err != nil {
			return nil, err
		}
		ok, err := compare(op, a, b)
		return []any{ok}, err
	}, nil
}

func compare(op string, a, b any) (bool, error) {
	switch op {
	case "==":
		return reflect.DeepEqual(a, b), nil
	case "!=":
		return !reflect.DeepEqual(a, b), nil
	}
	switch x := a.(type) {
	case float64:
		if y, ok := b.(float64); ok {
			return ord(op, cmpF(x, y)), nil
		}
	case string:
		if y, ok := b.(string); ok {
			return ord(op, strings.Compare(x, y)), nil
		}
	case nil:
		return false, nil
	}
	if b == nil {
		return false, nil
	}
	return false, usage("cannot compare %T with %T using %s", a, b, op)
}

func cmpF(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func ord(op string, c int) bool {
	switch op {
	case ">":
		return c > 0
	case "<":
		return c < 0
	case ">=":
		return c >= 0
	}
	return c <= 0
}

func (p *parser) primary() (node, error) {
	t := p.peek()
	if t == nil {
		return nil, p.fail("unexpected end")
	}
	p.i++
	switch t.kind {
	case 'p':
		return pathNode(t.s, p)
	case 's':
		v := t.s
		return func(any) ([]any, error) { return []any{v}, nil }, nil
	case 'n':
		v := t.num
		return func(any) ([]any, error) { return []any{v}, nil }, nil
	case 'o':
		if t.s == "(" {
			n, err := p.pipe()
			if err != nil {
				return nil, err
			}
			if !p.accept('o', ")") {
				return nil, p.fail("missing )")
			}
			return n, nil
		}
	case 'i':
		switch t.s {
		case "true", "false", "null":
			var v any
			if t.s != "null" {
				v = t.s == "true"
			}
			return func(any) ([]any, error) { return []any{v}, nil }, nil
		case "length":
			return func(in any) ([]any, error) { return one(length(in)) }, nil
		case "keys":
			return func(in any) ([]any, error) { return one(keys(in)) }, nil
		case "select", "map":
			if !p.accept('o', "(") {
				return nil, p.fail(t.s + " needs (...)")
			}
			arg, err := p.pipe()
			if err != nil {
				return nil, err
			}
			if !p.accept('o', ")") {
				return nil, p.fail("missing )")
			}
			if t.s == "select" {
				return func(in any) ([]any, error) {
					o, err := arg(in)
					if err != nil {
						return nil, err
					}
					for _, c := range o {
						if truthy(c) {
							return []any{in}, nil
						}
					}
					return nil, nil
				}, nil
			}
			return func(in any) ([]any, error) {
				arr, ok := in.([]any)
				if !ok {
					return nil, usage("map needs an array, got %T", in)
				}
				out := []any{}
				for _, e := range arr {
					o, err := arg(e)
					if err != nil {
						return nil, err
					}
					out = append(out, o...)
				}
				return []any{out}, nil
			}, nil
		}
	}
	return nil, p.fail(fmt.Sprintf("unexpected %q", t.s))
}

func one(v any, err error) ([]any, error) {
	if err != nil {
		return nil, err
	}
	return []any{v}, nil
}

func length(v any) (any, error) {
	switch x := v.(type) {
	case nil:
		return 0.0, nil
	case []any:
		return float64(len(x)), nil
	case map[string]any:
		return float64(len(x)), nil
	case string:
		return float64(utf8.RuneCountInString(x)), nil
	case float64:
		return math.Abs(x), nil
	}
	return nil, usage("%T has no length", v)
}

func keys(v any) (any, error) {
	switch x := v.(type) {
	case map[string]any:
		ks := make([]string, 0, len(x))
		for k := range x {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		out := make([]any, len(ks))
		for i, k := range ks {
			out[i] = k
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = float64(i)
		}
		return out, nil
	}
	return nil, usage("%T has no keys", v)
}

// pathNode compiles `.a.b[0][]` into a node.
func pathNode(s string, p *parser) (node, error) {
	var steps []func(cur []any) ([]any, error)
	i := 1
	for i < len(s) {
		switch s[i] {
		case '.':
			i++
		case '[':
			j := strings.IndexByte(s[i:], ']')
			idx := strings.TrimSpace(s[i+1 : i+j])
			i += j + 1
			steps = append(steps, indexStep(idx))
		default:
			j := i
			for j < len(s) && s[j] != '.' && s[j] != '[' {
				j++
			}
			key := s[i:j]
			i = j
			steps = append(steps, func(cur []any) ([]any, error) {
				var next []any
				for _, c := range cur {
					if c == nil {
						next = append(next, nil)
						continue
					}
					m, ok := c.(map[string]any)
					if !ok {
						return nil, usage("cannot read .%s of %T", key, c)
					}
					next = append(next, m[key])
				}
				return next, nil
			})
		}
	}
	return func(in any) ([]any, error) {
		cur := []any{in}
		for _, st := range steps {
			var err error
			if cur, err = st(cur); err != nil {
				return nil, err
			}
		}
		return cur, nil
	}, nil
}

func indexStep(idx string) func([]any) ([]any, error) {
	return func(cur []any) ([]any, error) {
		var next []any
		for _, c := range cur {
			arr, ok := c.([]any)
			if !ok {
				return nil, usage("cannot index %T with [%s]", c, idx)
			}
			if idx == "" {
				next = append(next, arr...)
				continue
			}
			n, err := strconv.Atoi(idx)
			if err != nil || n < -len(arr) || n >= len(arr) {
				next = append(next, nil)
				continue
			}
			if n < 0 {
				n += len(arr)
			}
			next = append(next, arr[n])
		}
		return next, nil
	}
}
