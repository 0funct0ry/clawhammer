package mcp

import (
	"context"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/release"
)

// releaseRepo mirrors REST's release repo gate: Get, scope, and the Releases switch.
func (e *Env) releaseRepo(ctx context.Context, p Principal, owner, name string) (*domain.Repo, error) {
	r, err := e.repoFor(ctx, p, owner, name, domain.ScopeRepoRead)
	if err != nil {
		return nil, err
	}
	if f, err := e.Repos.Features(ctx, r); err == nil && !f.Releases {
		return nil, domain.Err(domain.ErrNotFound, "feature.disabled", "releases are switched off for this Repository")
	}
	return r, nil
}

type assetItem struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Downloads int64  `json:"downloads"`
	Generated bool   `json:"generated,omitempty"`
}

type releaseItem struct {
	Tag         string     `json:"tag"`
	Title       string     `json:"title"`
	TargetSHA   string     `json:"target_sha"`
	Draft       bool       `json:"draft,omitempty"`
	Prerelease  bool       `json:"prerelease,omitempty"`
	Latest      bool       `json:"latest,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

type releaseDetail struct {
	releaseItem
	Notes     string      `json:"notes"`
	Truncated bool        `json:"truncated,omitempty"`
	TagMoved  bool        `json:"tag_moved,omitempty"`
	TagGone   bool        `json:"tag_missing,omitempty"`
	SourceRun string      `json:"source_run,omitempty"`
	Assets    []assetItem `json:"assets"`
}

func toReleaseItem(v *release.View) releaseItem {
	return releaseItem{Tag: v.Tag, Title: v.Title, TargetSHA: v.TargetSHA, Draft: v.Draft, Prerelease: v.Prerelease, Latest: v.Latest, PublishedAt: v.PublishedAt}
}

type releaseListArgs struct {
	RepoArgs
	IncludeDrafts bool   `json:"include_drafts,omitempty" jsonschema:"include drafts (only visible to writers)"`
	Cursor        string `json:"cursor,omitempty"`
	Limit         int    `json:"limit,omitempty" jsonschema:"default 20, max 100"`
}

func releaseList() *Tool {
	return &Tool{
		Name: "release_list", Group: GroupReleases, Title: "List Releases",
		Description: "List a Repository's Releases, newest first. Drafts appear only for writers with include_drafts.",
		RESTOp:      "GET /repos/{owner}/{name}/releases", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: releaseListArgs{}, View: releaseItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a releaseListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			off, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			r, err := c.Env.releaseRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			limit := ClampLimit(a.Limit)
			vs, err := c.Env.Releases.List(ctx, c.P.User, r, off, limit+1)
			if err != nil {
				return nil, err
			}
			l := &List{Items: []any{}, Offset: off}
			n := 0
			for _, v := range vs {
				if v.Draft && !a.IncludeDrafts {
					continue
				}
				if n == limit {
					l.NextCursor = EncodeCursor(off + len(vs) - 1)
					break
				}
				l.Items = append(l.Items, toReleaseItem(v))
				n++
			}
			if l.NextCursor == "" && len(vs) > limit && n == limit {
				l.NextCursor = EncodeCursor(off + limit)
			}
			return l, nil
		},
	}
}

type releaseGetArgs struct {
	RepoArgs
	Tag string `json:"tag" jsonschema:"tag name, or latest"`
}

func releaseGet() *Tool {
	return &Tool{
		Name: "release_get", Group: GroupReleases, Title: "Get a Release",
		Description: "One Release by tag (or `latest`) with notes and assets (name, size, sha256, downloads; no bytes).",
		RESTOp:      "GET /repos/{owner}/{name}/releases/{tag}", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: releaseGetArgs{}, View: releaseDetail{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a releaseGetArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.Tag == "" {
				return nil, invalidArg("tag is required")
			}
			r, err := c.Env.releaseRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			var v *release.View
			if a.Tag == "latest" {
				v, err = c.Env.Releases.Latest(ctx, r)
			} else {
				v, err = c.Env.Releases.Get(ctx, c.P.User, r, a.Tag)
			}
			if err != nil {
				return nil, err
			}
			notes, cut := CutText(v.Notes)
			d := releaseDetail{releaseItem: toReleaseItem(v), Notes: notes, Truncated: cut, TagMoved: v.TagMoved, TagGone: v.TagMissing, SourceRun: v.SourceRunID, Assets: []assetItem{}}
			if as, err := c.Env.Releases.Assets(ctx, v.ReleaseRow); err == nil {
				for _, x := range as {
					d.Assets = append(d.Assets, assetItem{Name: x.Name, Size: x.Size, SHA256: x.SHA256, Downloads: x.Downloads, Generated: x.Generated})
				}
			}
			return d, nil
		},
	}
}
