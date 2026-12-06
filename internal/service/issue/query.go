package issue

import (
	"strings"

	"github.com/0funct0ry/clawhammer/internal/store"
)

// ParseQuery turns the search syntax of SPEC §9.2 into a store filter. me is the viewer's
// slug (for assignee:@me). Filters for features that do not exist yet (plan:) parse
// but match nothing; unknown "key:value" tokens are treated as free text.
func ParseQuery(q, me string) store.IssueFilter {
	f := store.IssueFilter{Kind: "issue"}
	for _, tok := range splitTokens(q) {
		key, val, ok := strings.Cut(tok, ":")
		if ok && !strings.HasPrefix(tok, `"`) {
			val = unquote(val)
			switch strings.ToLower(key) {
			case "is":
				switch strings.ToLower(val) {
				case "open", "closed":
					f.State = strings.ToLower(val)
				case "issue":
					f.Kind = "issue"
				case "pr":
					f.Kind = "pr"
				}
				continue
			case "label":
				f.Labels = append(f.Labels, val)
				continue
			case "assignee":
				if val == "@me" {
					if me == "" {
						f.Empty = true
					}
					val = me
				}
				f.Assignee = strings.TrimPrefix(val, "@")
				continue
			case "author":
				if val == "@me" {
					if me == "" {
						f.Empty = true
					}
					val = me
				}
				f.Author = strings.TrimPrefix(val, "@")
				continue
			case "mentions", "review-requested", "reviewed-by":
				if val == "@me" {
					if me == "" {
						f.Empty = true
					}
					val = me
				}
				val = strings.ToLower(strings.TrimPrefix(val, "@"))
				switch strings.ToLower(key) {
				case "mentions":
					f.Mentions = val
				case "review-requested":
					f.ReviewRequested = val
				default:
					f.ReviewedBy = val
				}
				continue
			case "repo":
				f.RepoPath = strings.ToLower(val)
				continue
			case "milestone":
				f.Milestone = val
				continue
			case "sort":
				f.Sort = strings.ToLower(val)
				continue
			case "lease":
				if strings.EqualFold(val, "held") {
					f.LeaseHeld = true
				} else {
					f.Empty = true
				}
				continue
			case "plan":
				f.Empty = true
				continue
			}
		}
		if strings.HasPrefix(tok, `"`) {
			if p := strings.TrimSpace(unquote(tok)); p != "" {
				f.Phrases = append(f.Phrases, p)
			}
			continue
		}
		f.Terms = append(f.Terms, tok)
	}
	return f
}

func unquote(s string) string {
	s = strings.TrimPrefix(s, `"`)
	return strings.TrimSuffix(s, `"`)
}

// splitTokens splits on whitespace, keeping "quoted runs" (also after key:) together.
func splitTokens(s string) []string {
	var out []string
	var cur strings.Builder
	inQ := false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case r == '"':
			inQ = !inQ
			cur.WriteRune(r)
		case (r == ' ' || r == '\t' || r == '\n') && !inQ:
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}
