package expr

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type tokKind int

const (
	tEOF tokKind = iota
	tIdent
	tNum
	tStr
	tPunct
)

type token struct {
	kind tokKind
	text string // identifier, punctuation, or decoded string
	num  float64
	off  int
}

func lex(src string) ([]token, *Error) {
	var out []token
	i := 0
	for i < len(src) {
		c := rune(src[i])
		if c >= utf8.RuneSelf {
			c, _ = utf8.DecodeRuneInString(src[i:])
		}
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '_' || unicode.IsLetter(c):
			j := i
			for j < len(src) {
				r, w := utf8.DecodeRuneInString(src[j:])
				if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
					j += w
				} else {
					break
				}
			}
			out = append(out, token{kind: tIdent, text: src[i:j], off: i})
			i = j
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			if j+1 < len(src) && src[j] == '.' && src[j+1] >= '0' && src[j+1] <= '9' {
				j++
				for j < len(src) && src[j] >= '0' && src[j] <= '9' {
					j++
				}
			}
			f, _ := strconv.ParseFloat(src[i:j], 64)
			out = append(out, token{kind: tNum, num: f, text: src[i:j], off: i})
			i = j
		case c == '"' || c == '\'':
			s, n, err := lexString(src, i)
			if err != nil {
				return nil, err
			}
			out = append(out, token{kind: tStr, text: s, off: i})
			i = n
		default:
			two := ""
			if i+1 < len(src) {
				two = src[i : i+2]
			}
			switch two {
			case "==", "!=", "<=", ">=", "&&", "||":
				out = append(out, token{kind: tPunct, text: two, off: i})
				i += 2
				continue
			}
			if strings.ContainsRune(".[](),!<>-", c) {
				out = append(out, token{kind: tPunct, text: string(c), off: i})
				i++
				continue
			}
			if c == '=' || c == '&' || c == '|' {
				return nil, errf("expr.syntax", i, "Unexpected %q; did you mean %q?", string(c), string(c)+string(c))
			}
			return nil, errf("expr.syntax", i, "Unexpected character %q.", string(c))
		}
	}
	out = append(out, token{kind: tEOF, off: len(src)})
	return out, nil
}

func lexString(src string, start int) (string, int, *Error) {
	q := src[start]
	var b strings.Builder
	for i := start + 1; i < len(src); i++ {
		c := src[i]
		switch {
		case c == q:
			return b.String(), i + 1, nil
		case c == '\\':
			i++
			if i >= len(src) {
				return "", 0, errf("expr.syntax", start, "Unterminated string.")
			}
			switch src[i] {
			case '\\', '"', '\'':
				b.WriteByte(src[i])
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'u':
				if i+4 >= len(src) {
					return "", 0, errf("expr.syntax", i-1, "Invalid \\u escape.")
				}
				n, err := strconv.ParseUint(src[i+1:i+5], 16, 32)
				if err != nil {
					return "", 0, errf("expr.syntax", i-1, "Invalid \\u escape.")
				}
				b.WriteRune(rune(n))
				i += 4
			default:
				return "", 0, errf("expr.syntax", i-1, "Unknown escape \\%c.", src[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", 0, errf("expr.syntax", start, "Unterminated string.")
}
