// Package semver implements strict SemVer 2.0.0 parsing and precedence for Release "latest" (M17 R4).
//
// A tag is semver only if, after one optional leading v/V, it matches the grammar strictly:
// no leading zeros in numeric parts, no 1.2 or v1 shorthand. Numbers beyond int64 are kept as
// digit strings and compared by length then lexically.
package semver

import "strings"

// Version is a parsed semantic version. Build metadata is dropped (it never affects precedence).
type Version struct {
	Major, Minor, Patch string
	Pre                 []string
}

// Prerelease reports whether the version has pre-release identifiers.
func (v Version) Prerelease() bool { return len(v.Pre) > 0 }

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func validNumeric(s string) bool { return isDigits(s) && (s == "0" || s[0] != '0') }

func validIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '-') {
			return false
		}
	}
	return true
}

// Parse parses tag as strict semver with an optional leading v or V.
func Parse(tag string) (Version, bool) {
	s := tag
	if s != "" && (s[0] == 'v' || s[0] == 'V') {
		s = s[1:]
	}
	var v Version
	if i := strings.IndexByte(s, '+'); i >= 0 {
		for _, id := range strings.Split(s[i+1:], ".") {
			if !validIdent(id) {
				return v, false
			}
		}
		s = s[:i]
	}
	pre := ""
	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre, s = s[i+1:], s[:i]
		for _, id := range strings.Split(pre, ".") {
			if !validIdent(id) || (isDigits(id) && !validNumeric(id)) {
				return v, false
			}
			v.Pre = append(v.Pre, id)
		}
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, false
	}
	for _, p := range parts {
		if !validNumeric(p) {
			return Version{}, false
		}
	}
	v.Major, v.Minor, v.Patch = parts[0], parts[1], parts[2]
	return v, true
}

func cmpNum(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// Compare returns -1, 0 or 1 by semver.org precedence.
func Compare(a, b Version) int {
	for _, p := range [][2]string{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if c := cmpNum(p[0], p[1]); c != 0 {
			return c
		}
	}
	switch {
	case len(a.Pre) == 0 && len(b.Pre) == 0:
		return 0
	case len(a.Pre) == 0:
		return 1
	case len(b.Pre) == 0:
		return -1
	}
	for i := 0; i < len(a.Pre) && i < len(b.Pre); i++ {
		x, y := a.Pre[i], b.Pre[i]
		xn, yn := isDigits(x), isDigits(y)
		var c int
		switch {
		case xn && yn:
			c = cmpNum(x, y)
		case xn:
			c = -1
		case yn:
			c = 1
		default:
			c = strings.Compare(x, y)
		}
		if c != 0 {
			return c
		}
	}
	switch {
	case len(a.Pre) < len(b.Pre):
		return -1
	case len(a.Pre) > len(b.Pre):
		return 1
	}
	return 0
}
