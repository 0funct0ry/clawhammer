package release

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/semver"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Caps for generated notes (R8).
const (
	MaxNotePRs      = 500
	MaxNoteCommits  = 10000
	MaxOtherCommits = 50
	MaxNewcomers    = 20
)

// NotesInput selects the range for generated notes.
type NotesInput struct {
	Tag, Target, PreviousTag string
}

// Notes is the output of GenerateNotes.
type Notes struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Truncated bool   `json:"truncated"`
	PRs       int    `json:"pull_requests"`
}

// Credit renders the byline of one Pull Request author. Agents are credited separately with their
// Sponsor and are never merged into the human count.
func Credit(kind, slug, sponsor string) string {
	if kind == domain.KindAgent {
		if sponsor != "" {
			return fmt.Sprintf("by **%s**, sponsored by %s", slug, sponsor)
		}
		return fmt.Sprintf("by **%s**", slug)
	}
	return "by @" + slug
}

var groups = []struct {
	Heading string
	Labels  []string
}{
	{"## Features", []string{"feature", "enhancement"}},
	{"## Fixes", []string{"fix", "bug"}},
	{"## Documentation", []string{"docs", "documentation"}},
}

func hasAny(have []string, want ...string) bool {
	for _, h := range have {
		for _, w := range want {
			if strings.EqualFold(h, w) {
				return true
			}
		}
	}
	return false
}

// RenderNotes builds the Markdown body (deterministic for a given input). prs must be ordered by
// merged time then number. sponsor maps an Agent slug to its Sponsor name (may be nil).
func RenderNotes(prs []*store.MergedPull, newcomers []*store.MergedPull, direct []gitengine.CommitDetail, compareURL string, truncatedMore int, sponsor func(string) string) string {
	buckets := make([][]*store.MergedPull, len(groups)+1)
	for _, p := range prs {
		if hasAny(p.Labels, "skip-changelog") {
			continue
		}
		placed := false
		for i, g := range groups {
			if hasAny(p.Labels, g.Labels...) {
				buckets[i] = append(buckets[i], p)
				placed = true
				break
			}
		}
		if !placed {
			buckets[len(groups)] = append(buckets[len(groups)], p)
		}
	}
	var b strings.Builder
	line := func(p *store.MergedPull) {
		sp := ""
		if sponsor != nil && p.AuthorKind == domain.KindAgent {
			sp = sponsor(p.AuthorSlug)
		}
		fmt.Fprintf(&b, "- %s (#%d, %s)\n", p.Title, p.Number, Credit(p.AuthorKind, p.AuthorSlug, sp))
	}
	headings := []string{groups[0].Heading, groups[1].Heading, groups[2].Heading, "## Other changes"}
	for i, bk := range buckets {
		if len(bk) == 0 {
			continue
		}
		b.WriteString(headings[i] + "\n\n")
		for _, p := range bk {
			line(p)
		}
		b.WriteString("\n")
	}
	if truncatedMore > 0 {
		fmt.Fprintf(&b, "… and %d more\n\n", truncatedMore)
	}
	if len(newcomers) > 0 {
		b.WriteString("## New contributors\n\n")
		for i, p := range newcomers {
			if i == MaxNewcomers {
				break
			}
			fmt.Fprintf(&b, "- @%s made their first contribution in #%d\n", p.AuthorSlug, p.Number)
		}
		b.WriteString("\n")
	}
	if len(direct) > 0 {
		b.WriteString("<details>\n<summary>Other commits</summary>\n\n")
		for i, c := range direct {
			if i == MaxOtherCommits {
				break
			}
			subject, _, _ := strings.Cut(strings.TrimSpace(c.Message), "\n")
			fmt.Fprintf(&b, "- %s (%s)\n", subject, c.SHA[:7])
		}
		b.WriteString("\n</details>\n\n")
	}
	if compareURL != "" {
		b.WriteString("**Full changelog**: " + compareURL + "\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// PickPrevious chooses the previous published Release for the range (R8): for a stable tag the
// highest-precedence published non-pre-release strictly lower than the new tag; for a pre-release
// tag any published Release strictly lower. Candidates must satisfy ok (an ancestor of the target).
func PickPrevious(newTag string, newPre bool, rows []*store.ReleaseRow, ok func(*store.ReleaseRow) bool) *store.ReleaseRow {
	nv, nsem := semver.Parse(newTag)
	type c struct {
		r *store.ReleaseRow
		v semver.Version
	}
	var sem []c
	var other []*store.ReleaseRow
	for _, r := range rows {
		if r.Tag == newTag || r.Draft || r.PublishedAt == nil || (!newPre && r.Prerelease) || !ok(r) {
			continue
		}
		if v, isSem := semver.Parse(r.Tag); isSem && nsem {
			if semver.Compare(v, nv) < 0 {
				sem = append(sem, c{r, v})
			}
		} else if !nsem {
			other = append(other, r)
		}
	}
	if len(sem) > 0 {
		sort.SliceStable(sem, func(i, j int) bool { return semver.Compare(sem[i].v, sem[j].v) > 0 })
		return sem[0].r
	}
	if len(other) > 0 {
		sort.SliceStable(other, func(i, j int) bool { return other[i].PublishedAt.After(*other[j].PublishedAt) })
		return other[0]
	}
	return nil
}

// GenerateNotes builds Release notes from merged Pull Requests in the range previous..target (R8).
// It never writes.
func (s *Service) GenerateNotes(ctx context.Context, actor *store.UserRow, r *domain.Repo, in NotesInput) (*Notes, error) {
	if err := s.writer(ctx, actor, r); err != nil {
		return nil, err
	}
	return s.generateNotes(ctx, r, in)
}

func (s *Service) generateNotes(ctx context.Context, r *domain.Repo, in NotesInput) (*Notes, error) {
	in.Tag = strings.TrimSpace(in.Tag)
	if !ValidTag(in.Tag) {
		return nil, domain.Err(domain.ErrInvalid, "release.tag_invalid", "invalid tag name")
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	target, ok := s.tagSHA(r, in.Tag)
	if !ok {
		var err error
		if target, err = s.resolveTarget(r, in.Target); err != nil {
			return nil, err
		}
	}
	prevTag, prevSHA := in.PreviousTag, ""
	if prevTag != "" {
		sha, ok := s.tagSHA(r, prevTag)
		if !ok {
			return nil, domain.Err(domain.ErrInvalid, "release.tag_invalid", "the previous tag does not exist")
		}
		prevSHA = sha
	} else {
		rows, err := s.Store.Q().ListReleases(ctx, r.ID, false, 0, 5000)
		if err != nil {
			return nil, err
		}
		pre := false
		if v, isSem := semver.Parse(in.Tag); isSem && v.Prerelease() {
			pre = true
		}
		prev := PickPrevious(in.Tag, pre, rows, func(x *store.ReleaseRow) bool {
			sha := x.TargetSHA
			if cur, ok := s.tagSHA(r, x.Tag); ok {
				sha = cur
			}
			if sha == "" {
				return false
			}
			mb, err := rd.MergeBase(target, sha)
			return err == nil && mb == sha
		})
		if prev != nil {
			prevTag, prevSHA = prev.Tag, prev.TargetSHA
			if cur, ok := s.tagSHA(r, prev.Tag); ok {
				prevSHA = cur
			}
		}
	}
	commits, err := rd.RangeLog(prevSHA, target, MaxNoteCommits)
	if err != nil {
		return nil, domain.Err(domain.ErrInvalid, "release.target_invalid", "could not read the commit range")
	}
	inRange := map[string]gitengine.CommitDetail{}
	for _, c := range commits {
		inRange[c.SHA] = c
	}
	all, err := s.Store.Q().MergedPulls(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	var prs []*store.MergedPull
	covered := map[string]bool{}
	for _, p := range all {
		if _, in := inRange[p.MergeSHA]; !in {
			continue
		}
		prs = append(prs, p)
		covered[p.MergeSHA] = true
		mc := inRange[p.MergeSHA]
		switch p.Strategy {
		case "merge":
			if len(mc.Parents) == 2 {
				if side, err := rd.RangeLog(mc.Parents[0], mc.Parents[1], MaxNoteCommits); err == nil {
					for _, c := range side {
						covered[c.SHA] = true
					}
				}
			}
		case "rebase":
			n := 1
			if side, err := rd.RangeLog(p.BaseSHA, p.HeadSHA, MaxNoteCommits); err == nil && len(side) > 0 {
				n = len(side)
			}
			cur := mc
			for i := 1; i < n && len(cur.Parents) > 0; i++ {
				covered[cur.Parents[0]] = true
				cur = inRange[cur.Parents[0]]
			}
		}
	}
	// new contributors: the first merged PR of a human author in this Repository lies in the range
	first := map[string]*store.MergedPull{}
	for _, p := range all {
		if p.AuthorKind != domain.KindAgent && first[p.AuthorSlug] == nil {
			first[p.AuthorSlug] = p
		}
	}
	var newcomers []*store.MergedPull
	for _, p := range prs {
		if f := first[p.AuthorSlug]; f == p {
			newcomers = append(newcomers, p)
		}
	}
	var direct []gitengine.CommitDetail
	for _, c := range commits {
		if covered[c.SHA] || len(c.Parents) > 1 {
			continue
		}
		direct = append(direct, c)
	}
	more := 0
	if len(prs) > MaxNotePRs {
		more = len(prs) - MaxNotePRs
		prs = prs[:MaxNotePRs]
	}
	compare := ""
	if prevTag != "" {
		compare = s.BaseURL + "/" + r.Owner + "/" + r.Name + "/compare/" + prevTag + "..." + in.Tag
	}
	body := RenderNotes(prs, newcomers, direct, compare, more, s.Sponsor)
	return &Notes{Title: in.Tag, Body: body, Truncated: more > 0, PRs: len(prs) + more}, nil
}
