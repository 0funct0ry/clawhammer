package expr

import (
	"regexp"
	"strings"
)

// Part is a literal chunk or an expression of a Template.
type Part struct {
	Lit  string
	Expr Node // nil for literals
	Off  int  // byte offset of the part's expression source in the string
}

// Template is a string with `${ expr }` interpolations.
type Template struct {
	Parts []Part
	Warns []*Error
}

var dottedRef = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

// HasInterpolation reports whether s contains `${` followed by whitespace.
func HasInterpolation(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '$' && s[i+1] == '{' && isSpace(s[i+2]) {
			return true
		}
	}
	return false
}

func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }

// ParseTemplate splits s into literals and expressions. `${` starts an
// expression only when followed by whitespace; `${NAME}` is left for the
// shell; `$${ ` yields a literal `${ `.
func ParseTemplate(s string) (*Template, *Error) {
	t := &Template{}
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			t.Parts = append(t.Parts, Part{Lit: lit.String()})
			lit.Reset()
		}
	}
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "$${") && i+3 < len(s) && isSpace(s[i+3]) {
			lit.WriteString("${")
			i += 3
			continue
		}
		if s[i] == '$' && i+2 < len(s) && s[i+1] == '{' {
			if !isSpace(s[i+2]) {
				if j := strings.IndexByte(s[i:], '}'); j > 0 && dottedRef.MatchString(s[i+2:i+j]) {
					t.Warns = append(t.Warns, &Error{Code: "expr.missing_space", Warning: true, Off: i,
						Msg: "`" + s[i:i+j+1] + "` is not valid shell and is not an expression.", Hint: "Write `${ " + s[i+2:i+j] + " }` (with spaces) to interpolate."})
				}
				lit.WriteByte(s[i])
				i++
				continue
			}
			end, err := findClose(s, i+2)
			if err != nil {
				return nil, err
			}
			src := s[i+2 : end]
			n, perr := Parse(src)
			if perr != nil {
				perr.Off += i + 2
				return nil, perr
			}
			flush()
			t.Parts = append(t.Parts, Part{Expr: n, Off: i + 2})
			i = end + 1
			continue
		}
		lit.WriteByte(s[i])
		i++
	}
	flush()
	return t, nil
}

// findClose returns the index of the `}` closing an expression, skipping string literals.
func findClose(s string, from int) (int, *Error) {
	for i := from; i < len(s); i++ {
		switch s[i] {
		case '"', '\'':
			_, n, err := lexString(s, i)
			if err != nil {
				return 0, err
			}
			i = n - 1
		case '}':
			return i, nil
		}
	}
	return 0, errf("expr.syntax", from-2, "Unterminated \"${ \" (missing \"}\").")
}

// Render evaluates a template to a string.
func (t *Template) Render(env *Env) (string, *Error) {
	var b strings.Builder
	for _, p := range t.Parts {
		if p.Expr == nil {
			b.WriteString(p.Lit)
			continue
		}
		v, err := Eval(p.Expr, env)
		if err != nil {
			err.Off += p.Off
			return "", err
		}
		s, ok := Stringify(v)
		if !ok {
			return "", errf("expr.type", p.Expr.Offset()+p.Off, "A list or map cannot be interpolated into a string.")
		}
		b.WriteString(s)
	}
	return b.String(), nil
}
