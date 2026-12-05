// Package policy evaluates Autonomy Policies (SPEC §14.3, §14.4) and enforces them at every enforcement point.
package policy

import (
	"path"
	"strings"
)

// Match reports whether a gitignore-style pattern matches a slash-separated Repository path.
// "*" and "?" stay inside one path segment, "**" spans segments, a pattern without a "/" matches at any depth,
// a pattern with one is anchored at the root, and a pattern also matches everything below a matching directory.
func Match(pattern, p string) bool {
	pattern = strings.TrimSpace(pattern)
	p = strings.Trim(p, "/")
	if pattern == "" || p == "" {
		return false
	}
	pattern = strings.TrimSuffix(pattern, "/")
	anchored := strings.HasPrefix(pattern, "/") || strings.Contains(pattern, "/")
	pattern = strings.TrimPrefix(pattern, "/")
	psegs := strings.Split(pattern, "/")
	if !anchored {
		psegs = append([]string{"**"}, psegs...)
	}
	segs := strings.Split(p, "/")
	// The pattern may match the whole path or any leading directory of it.
	for n := len(segs); n >= 1; n-- {
		if matchSegs(psegs, segs[:n]) {
			return true
		}
	}
	return false
}

func matchSegs(pat, segs []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for len(pat) > 1 && pat[1] == "**" {
				pat = pat[1:]
			}
			if len(pat) == 1 {
				return true
			}
			for i := 0; i <= len(segs); i++ {
				if matchSegs(pat[1:], segs[i:]) {
					return true
				}
			}
			return false
		}
		if len(segs) == 0 {
			return false
		}
		if ok, err := path.Match(pat[0], segs[0]); err != nil || !ok {
			return false
		}
		pat, segs = pat[1:], segs[1:]
	}
	return len(segs) == 0
}

// MatchAny returns the first pattern that matches p.
func MatchAny(patterns []string, p string) (string, bool) {
	for _, pat := range patterns {
		if Match(pat, p) {
			return pat, true
		}
	}
	return "", false
}
