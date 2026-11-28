// Package codeowners parses CODEOWNERS files (SPEC §9.3): gitignore-style patterns, last
// matching line wins, owners are @user, @org/team or @agent.
package codeowners

import (
	"regexp"
	"strings"
)

// Locations are the places a CODEOWNERS file is looked up, in order; the first found wins.
var Locations = []string{".clawhammer/CODEOWNERS", "CODEOWNERS", "docs/CODEOWNERS"}

type rule struct {
	pattern string
	re      *regexp.Regexp
	owners  []string
}

// File is a parsed CODEOWNERS file.
type File struct{ rules []rule }

// Parse reads CODEOWNERS text. Blank lines and # comments are ignored; owners that do not
// start with "@" (such as email addresses) are dropped.
func Parse(content string) *File {
	f := &File{}
	for _, line := range strings.Split(content, "\n") {
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		re, err := compile(fields[0])
		if err != nil {
			continue
		}
		var owners []string
		for _, o := range fields[1:] {
			if strings.HasPrefix(o, "@") && len(o) > 1 {
				owners = append(owners, strings.TrimPrefix(o, "@"))
			}
		}
		f.rules = append(f.rules, rule{pattern: fields[0], re: re, owners: owners})
	}
	return f
}

// compile turns a gitignore-style pattern into a regular expression over slash paths.
func compile(pat string) (*regexp.Regexp, error) {
	dirOnly := strings.HasSuffix(pat, "/")
	pat = strings.TrimSuffix(pat, "/")
	anchored := strings.Contains(pat, "/")
	pat = strings.TrimPrefix(pat, "/")
	var b strings.Builder
	if anchored {
		b.WriteString("^")
	} else {
		b.WriteString("^(?:.*/)?")
	}
	for i := 0; i < len(pat); i++ {
		switch c := pat[i]; {
		case c == '*' && strings.HasPrefix(pat[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 2
		case c == '*' && strings.HasPrefix(pat[i:], "**"):
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	if dirOnly {
		b.WriteString("/.*$")
	} else {
		b.WriteString("(?:/.*)?$")
	}
	return regexp.Compile(b.String())
}

// OwnersFor returns the owners of path (without the leading @); the last matching line
// wins, and a matching line without owners means "no owner".
func (f *File) OwnersFor(path string) []string {
	path = strings.TrimPrefix(path, "/")
	for i := len(f.rules) - 1; i >= 0; i-- {
		if f.rules[i].re.MatchString(path) {
			return f.rules[i].owners
		}
	}
	return nil
}

// ForPaths groups paths by owner: owner -> the paths they own, plus the sorted-by-first-seen owner order.
func (f *File) ForPaths(paths []string) (map[string][]string, []string) {
	by := map[string][]string{}
	var order []string
	for _, p := range paths {
		for _, o := range f.OwnersFor(p) {
			if _, ok := by[o]; !ok {
				order = append(order, o)
			}
			by[o] = append(by[o], p)
		}
	}
	return by, order
}

// Owners lists the distinct owners (without the leading "@") that content names, in first-seen order.
// The web editor checks them against real users, Teams and Agents before a CODEOWNERS commit.
func Owners(content string) []string {
	var out []string
	seen := map[string]bool{}
	for _, r := range Parse(content).rules {
		for _, o := range r.owners {
			if !seen[o] {
				seen[o] = true
				out = append(out, o)
			}
		}
	}
	return out
}
