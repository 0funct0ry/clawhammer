package notify

import (
	"regexp"
	"strings"
)

var (
	fenced   = regexp.MustCompile("(?s)(```|~~~).*?(```|~~~|$)")
	inline   = regexp.MustCompile("`[^`\n]*`")
	mentionR = regexp.MustCompile(`(^|[^\w/@.-])@([A-Za-z0-9][A-Za-z0-9-]*)(?:/([A-Za-z0-9][A-Za-z0-9_-]*))?`)
)

// Mentioned is `@slug` (Team empty) or `@org/team`.
type Mentioned struct{ Slug, Team string }

// ParseMentions finds @slug and @org/team mentions, ignoring fenced code blocks and inline code spans.
// Results are lower-cased and de-duplicated in order of appearance.
func ParseMentions(body string) []Mentioned {
	body = fenced.ReplaceAllString(body, " ")
	body = inline.ReplaceAllString(body, " ")
	var out []Mentioned
	seen := map[Mentioned]bool{}
	for _, m := range mentionR.FindAllStringSubmatch(body, -1) {
		x := Mentioned{Slug: strings.ToLower(m[2]), Team: strings.ToLower(m[3])}
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
