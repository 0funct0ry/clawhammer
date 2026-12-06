package glob

import "strings"

// LiteralPrefix returns the part of the pattern before its first wildcard
// metacharacter (`*`, `?`, `[`, `{`, `\`).
func LiteralPrefix(p string) string {
	if i := strings.IndexAny(p, `*?[{\`); i >= 0 {
		return p[:i]
	}
	return p
}

// Overlap is the conservative overlap test used by Leases (SPEC §14.5): two
// globs overlap when their literal prefixes are prefix-related, or when either
// glob matches the other's literal prefix. False positives are acceptable;
// false negatives are not, so any path matched by both globs implies Overlap.
func Overlap(a, b string) bool {
	pa, pb := LiteralPrefix(a), LiteralPrefix(b)
	if strings.HasPrefix(pa, pb) || strings.HasPrefix(pb, pa) {
		return true
	}
	return Match(a, pb) || Match(b, pa)
}
