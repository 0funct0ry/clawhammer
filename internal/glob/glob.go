// Package glob is the one glob matcher shared by branch-protection patterns and
// Pipelines: `*` matches within a path segment, `**` across segments, `?` one
// character, `[abc]`/`[a-z]` classes, `{a,b}` alternation and `\` escapes.
// Lists support a leading `!` negation with last match wins.
package glob

import (
	"regexp"
	"strings"
	"sync"
)

var cache sync.Map // pattern -> *regexp.Regexp or error

type entry struct {
	re  *regexp.Regexp
	err error
}

func compile(p string) (*regexp.Regexp, error) {
	if v, ok := cache.Load(p); ok {
		e := v.(entry)
		return e.re, e.err
	}
	re, err := translate(p)
	cache.Store(p, entry{re, err})
	return re, err
}

// Valid reports whether the pattern is well formed.
func Valid(p string) error {
	_, err := compile(p)
	return err
}

// Match reports whether name matches the single pattern. An invalid pattern never matches.
func Match(pattern, name string) bool {
	re, err := compile(pattern)
	return err == nil && re.MatchString(name)
}

// MatchList applies patterns in order; a pattern starting with `!` negates.
// The last matching pattern decides. A list made only of negations means
// "everything except", so it starts out matching.
func MatchList(patterns []string, name string) bool {
	allNeg := len(patterns) > 0
	for _, p := range patterns {
		if !strings.HasPrefix(p, "!") {
			allNeg = false
		}
	}
	res := allNeg
	for _, p := range patterns {
		if neg := strings.HasPrefix(p, "!"); neg {
			if Match(p[1:], name) {
				res = false
			}
		} else if Match(p, name) {
			res = true
		}
	}
	return res
}

type syntaxError string

func (e syntaxError) Error() string { return string(e) }

func translate(p string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString(`^`)
	depth := 0
	rs := []rune(p)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch c {
		case '*':
			if i+1 < len(rs) && rs[i+1] == '*' {
				i++
				if i+1 < len(rs) && rs[i+1] == '/' {
					i++
					b.WriteString(`(?:.*/)?`)
				} else {
					b.WriteString(`.*`)
				}
			} else {
				b.WriteString(`[^/]*`)
			}
		case '?':
			b.WriteString(`[^/]`)
		case '[':
			j := i + 1
			if j < len(rs) && (rs[j] == '!' || rs[j] == '^') {
				j++
			}
			if j < len(rs) && rs[j] == ']' {
				j++
			}
			for j < len(rs) && rs[j] != ']' {
				j++
			}
			if j >= len(rs) {
				return nil, syntaxError("unclosed [ in pattern")
			}
			class := string(rs[i+1 : j])
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i = j
		case '{':
			depth++
			b.WriteString(`(?:`)
		case '}':
			if depth == 0 {
				return nil, syntaxError("unmatched } in pattern")
			}
			depth--
			b.WriteString(`)`)
		case ',':
			if depth > 0 {
				b.WriteString(`|`)
			} else {
				b.WriteString(`,`)
			}
		case '\\':
			if i+1 >= len(rs) {
				return nil, syntaxError("trailing backslash in pattern")
			}
			i++
			b.WriteString(regexp.QuoteMeta(string(rs[i])))
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	if depth != 0 {
		return nil, syntaxError("unclosed { in pattern")
	}
	b.WriteString(`$`)
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, syntaxError("invalid pattern")
	}
	return re, nil
}

// SplitAsset splits a release asset glob "<artifact-glob>/<path-glob>" at its first slash (M17).
// A pattern without a slash, or with an empty half, is malformed (ok is false).
func SplitAsset(p string) (artifact, file string, ok bool) {
	i := strings.Index(p, "/")
	if i <= 0 || i == len(p)-1 {
		return "", "", false
	}
	return p[:i], p[i+1:], true
}
