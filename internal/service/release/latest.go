package release

import (
	"sort"

	"github.com/0funct0ry/clawhammer/internal/semver"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// PickLatest implements the one "latest" rule (M17 R4). rows are the candidates: published,
// not pre-release, latest_mode != never. A pin wins; otherwise the highest semver; ties break by
// published_at descending then id; non-semver tags only compete when no candidate is semver.
func PickLatest(rows []*store.ReleaseRow) *store.ReleaseRow {
	var cands []*store.ReleaseRow
	for _, r := range rows {
		if !r.Draft && !r.Prerelease && r.LatestMode != "never" && r.PublishedAt != nil {
			cands = append(cands, r)
		}
	}
	for _, r := range cands {
		if r.LatestMode == "pin" {
			return r
		}
	}
	type sv struct {
		r *store.ReleaseRow
		v semver.Version
	}
	var sems []sv
	for _, r := range cands {
		if v, ok := semver.Parse(r.Tag); ok {
			sems = append(sems, sv{r, v})
		}
	}
	newer := func(a, b *store.ReleaseRow) bool {
		if !a.PublishedAt.Equal(*b.PublishedAt) {
			return a.PublishedAt.After(*b.PublishedAt)
		}
		return a.ID > b.ID
	}
	if len(sems) > 0 {
		sort.SliceStable(sems, func(i, j int) bool {
			if c := semver.Compare(sems[i].v, sems[j].v); c != 0 {
				return c > 0
			}
			return newer(sems[i].r, sems[j].r)
		})
		return sems[0].r
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool { return newer(cands[i], cands[j]) })
	return cands[0]
}
