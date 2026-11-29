package expr

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/glob"
)

// Files gives hash_files access to the tree at the event commit.
type Files interface {
	// List returns the paths of all regular files.
	List() ([]string, error)
	// Read returns one file's content.
	Read(path string) ([]byte, error)
}

// Env is the evaluation environment.
type Env struct {
	// Ctx maps context names (git, pr, run, repo, matrix, inputs, vars, env, ...) to values.
	Ctx map[string]any
	// Open lists contexts whose missing fields evaluate to null instead of an error.
	Open map[string]bool
	// Files enables hash_files; nil makes it return "<unresolved>".
	Files Files
	// Status resolves success(), failure() and always(); nil makes them an error.
	Status func(name string) (bool, bool)

	budget int
}

// Unresolved is what hash_files yields without a Files resolver.
const Unresolved = "<unresolved>"

// Eval evaluates a parsed expression.
func Eval(n Node, env *Env) (v any, err *Error) {
	env.budget = MaxNodes
	defer func() {
		if r := recover(); r != nil {
			err = errf("expr.limit", n.Offset(), "Internal evaluation error.")
		}
	}()
	return env.eval(n)
}

// Truthy reports the truthiness of a value: false, null, 0, "" and NaN are falsy.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	case string:
		return x != ""
	}
	return true
}

func (e *Env) eval(n Node) (any, *Error) {
	e.budget--
	if e.budget < 0 {
		return nil, errf("expr.limit", n.Offset(), "Evaluation budget exceeded.")
	}
	switch x := n.(type) {
	case *Lit:
		return x.Val, nil
	case *Ident:
		v, ok := e.Ctx[x.Name]
		if !ok {
			if e.Open[x.Name] {
				return nil, nil
			}
			return nil, errf("expr.unknown_context", x.Off, "Unknown context %q.", x.Name)
		}
		return v, nil
	case *Member:
		base, err := e.eval(x.X)
		if err != nil {
			return nil, err
		}
		return e.member(x, base)
	case *Index:
		base, err := e.eval(x.X)
		if err != nil {
			return nil, err
		}
		idx, err := e.eval(x.Idx)
		if err != nil {
			return nil, err
		}
		switch b := base.(type) {
		case []any:
			f, ok := idx.(float64)
			if !ok {
				return nil, errf("expr.type", x.Off, "List index must be a number.")
			}
			i := int(f)
			if float64(i) != f || i < 0 || i >= len(b) {
				return nil, nil
			}
			return b[i], nil
		case map[string]any:
			s, ok := idx.(string)
			if !ok {
				return nil, errf("expr.type", x.Off, "Map index must be a string.")
			}
			return b[s], nil
		case nil:
			return nil, nil
		}
		return nil, errf("expr.type", x.Off, "Cannot index this value.")
	case *Unary:
		v, err := e.eval(x.X)
		if err != nil {
			return nil, err
		}
		return !Truthy(v), nil
	case *List:
		out := make([]any, 0, len(x.Items))
		for _, it := range x.Items {
			v, err := e.eval(it)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case *Binary:
		return e.binary(x)
	case *Call:
		return e.call(x)
	}
	return nil, errf("expr.syntax", n.Offset(), "Unsupported expression.")
}

func (e *Env) member(x *Member, base any) (any, *Error) {
	switch b := base.(type) {
	case map[string]any:
		return b[x.Name], nil
	case nil:
		return nil, nil
	}
	return nil, errf("expr.type", x.Off, "Cannot read %q of a non-map value.", x.Name)
}

func (e *Env) binary(x *Binary) (any, *Error) {
	l, err := e.eval(x.L)
	if err != nil {
		return nil, err
	}
	switch x.Op {
	case "&&":
		if !Truthy(l) {
			return l, nil
		}
		return e.eval(x.R)
	case "||":
		if Truthy(l) {
			return l, nil
		}
		return e.eval(x.R)
	}
	r, err := e.eval(x.R)
	if err != nil {
		return nil, err
	}
	switch x.Op {
	case "==":
		return reflect.DeepEqual(l, r), nil
	case "!=":
		return !reflect.DeepEqual(l, r), nil
	case "in":
		list, ok := r.([]any)
		if !ok {
			return nil, errf("expr.type", x.Off, "The right side of \"in\" must be a list.")
		}
		for _, it := range list {
			if reflect.DeepEqual(l, it) {
				return true, nil
			}
		}
		return false, nil
	}
	switch a := l.(type) {
	case float64:
		if b, ok := r.(float64); ok {
			switch x.Op {
			case "<":
				return a < b, nil
			case "<=":
				return a <= b, nil
			case ">":
				return a > b, nil
			default:
				return a >= b, nil
			}
		}
	case string:
		if b, ok := r.(string); ok {
			c := strings.Compare(a, b)
			switch x.Op {
			case "<":
				return c < 0, nil
			case "<=":
				return c <= 0, nil
			case ">":
				return c > 0, nil
			default:
				return c >= 0, nil
			}
		}
	}
	return nil, errf("expr.type", x.Off, "Cannot compare %s with %s using %q.", typeName(l), typeName(r), x.Op)
}

func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "list"
	}
	return "map"
}

func (e *Env) call(x *Call) (any, *Error) {
	sig, ok := funcs[x.Fn]
	if !ok {
		return nil, errf("expr.unknown_function", x.Off, "Unknown function %q.", x.Fn)
	}
	if len(x.Args) < sig.min || len(x.Args) > sig.max {
		return nil, errf("expr.arity", x.Off, "%s() takes %s argument(s), got %d.", x.Fn, sig.arity(), len(x.Args))
	}
	switch x.Fn {
	case "success", "failure", "always":
		if e.Status == nil {
			return nil, errf("expr.status_function_context", x.Off, "%s() is only known at run time.", x.Fn)
		}
		v, _ := e.Status(x.Fn)
		return v, nil
	}
	args := make([]any, len(x.Args))
	for i, a := range x.Args {
		v, err := e.eval(a)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	str := func(i int) (string, *Error) {
		s, ok := args[i].(string)
		if !ok {
			return "", errf("expr.type", x.Args[i].Offset(), "%s() argument %d must be a string, got %s.", x.Fn, i+1, typeName(args[i]))
		}
		return s, nil
	}
	switch x.Fn {
	case "contains":
		switch a := args[0].(type) {
		case []any:
			for _, it := range a {
				if reflect.DeepEqual(it, args[1]) {
					return true, nil
				}
			}
			return false, nil
		case string:
			s, ok := args[1].(string)
			if !ok {
				return nil, errf("expr.type", x.Args[1].Offset(), "contains() on a string needs a string second argument.")
			}
			return strings.Contains(a, s), nil
		}
		return nil, errf("expr.type", x.Args[0].Offset(), "contains() needs a list or a string, got %s.", typeName(args[0]))
	case "starts_with", "ends_with", "matches":
		a, err := str(0)
		if err != nil {
			return nil, err
		}
		b, err := str(1)
		if err != nil {
			return nil, err
		}
		switch x.Fn {
		case "starts_with":
			return strings.HasPrefix(a, b), nil
		case "ends_with":
			return strings.HasSuffix(a, b), nil
		}
		return glob.Match(b, a), nil
	case "default":
		if args[0] == nil || args[0] == "" {
			return args[1], nil
		}
		return args[0], nil
	case "hash_files":
		var pats []string
		for i := range args {
			s, err := str(i)
			if err != nil {
				return nil, err
			}
			pats = append(pats, s)
		}
		return e.hashFiles(x, pats)
	}
	return nil, errf("expr.unknown_function", x.Off, "Unknown function %q.", x.Fn)
}

func (e *Env) hashFiles(x *Call, pats []string) (any, *Error) {
	if e.Files == nil {
		return Unresolved, nil
	}
	all, err := e.Files.List()
	if err != nil {
		return nil, errf("expr.limit", x.Off, "Cannot list files: %v.", err)
	}
	var match []string
	for _, p := range all {
		for _, g := range pats {
			if glob.Match(g, p) {
				match = append(match, p)
				break
			}
		}
	}
	sort.Strings(match)
	if len(match) > 10000 {
		return nil, errf("expr.limit", x.Off, "hash_files matched more than 10000 files.")
	}
	h := sha256.New()
	total := 0
	for _, p := range match {
		b, err := e.Files.Read(p)
		if err != nil {
			return nil, errf("expr.limit", x.Off, "Cannot read %s: %v.", p, err)
		}
		total += len(b)
		if total > 64<<20 {
			return nil, errf("expr.limit", x.Off, "hash_files read more than 64 MiB.")
		}
		h.Write([]byte(p))
		h.Write([]byte{0})
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type sig struct{ min, max int }

func (s sig) arity() string {
	if s.min == s.max {
		return strconv.Itoa(s.min)
	}
	return strconv.Itoa(s.min) + "-" + strconv.Itoa(s.max)
}

var funcs = map[string]sig{
	"contains": {2, 2}, "starts_with": {2, 2}, "ends_with": {2, 2}, "matches": {2, 2},
	"hash_files": {1, 8}, "default": {2, 2}, "success": {0, 0}, "failure": {0, 0}, "always": {0, 0},
}

// Stringify renders a value for interpolation: null is empty, lists and maps are errors.
func Stringify(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", true
	case string:
		return x, true
	case bool:
		return strconv.FormatBool(x), true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	}
	return "", false
}
