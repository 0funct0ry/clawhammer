package release

import (
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func rel(tag string, ageMin int, mut func(*store.ReleaseRow)) *store.ReleaseRow {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(ageMin) * time.Minute)
	r := &store.ReleaseRow{ID: tag, Tag: tag, LatestMode: "auto", PublishedAt: &t}
	if mut != nil {
		mut(r)
	}
	return r
}

func TestPickLatest(t *testing.T) {
	cases := []struct {
		name string
		rows []*store.ReleaseRow
		want string
	}{
		{"none", nil, ""},
		{"semver beats date", []*store.ReleaseRow{rel("v1.10.0", 1, nil), rel("v1.9.0", 99, nil)}, "v1.10.0"},
		{"v prefix equal, newer published wins tie", []*store.ReleaseRow{rel("v1.0.0", 1, nil), rel("1.0.0", 2, nil)}, "1.0.0"},
		{"prerelease flag excluded", []*store.ReleaseRow{rel("v2.0.0", 5, func(r *store.ReleaseRow) { r.Prerelease = true }), rel("v1.0.0", 1, nil)}, "v1.0.0"},
		{"semver prerelease below release", []*store.ReleaseRow{rel("v1.0.0-rc.1", 9, nil), rel("v1.0.0", 1, nil)}, "v1.0.0"},
		{"draft excluded", []*store.ReleaseRow{rel("v3.0.0", 1, func(r *store.ReleaseRow) { r.Draft = true }), rel("v1.0.0", 1, nil)}, "v1.0.0"},
		{"never excluded", []*store.ReleaseRow{rel("v3.0.0", 1, func(r *store.ReleaseRow) { r.LatestMode = "never" }), rel("v1.0.0", 1, nil)}, "v1.0.0"},
		{"pin wins over higher semver", []*store.ReleaseRow{rel("v3.0.0", 9, nil), rel("v1.0.0", 1, func(r *store.ReleaseRow) { r.LatestMode = "pin" })}, "v1.0.0"},
		{"non-semver only when no semver", []*store.ReleaseRow{rel("nightly", 99, nil), rel("v0.1.0", 1, nil)}, "v0.1.0"},
		{"non-semver fallback by date", []*store.ReleaseRow{rel("a", 1, nil), rel("b", 5, nil)}, "b"},
		{"shorthand is non-semver", []*store.ReleaseRow{rel("v2", 99, nil), rel("v1.0.0", 1, nil)}, "v1.0.0"},
	}
	for _, c := range cases {
		got := PickLatest(c.rows)
		g := ""
		if got != nil {
			g = got.Tag
		}
		if g != c.want {
			t.Errorf("%s: got %q want %q", c.name, g, c.want)
		}
	}
}
