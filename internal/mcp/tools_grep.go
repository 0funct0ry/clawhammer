package mcp

import (
	"context"
	"errors"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine/grep"
)

type grepArgs struct {
	RepoArgs
	Pattern    string   `json:"pattern" jsonschema:"RE2 regular expression, or literal text with fixed=true"`
	Fixed      bool     `json:"fixed,omitempty"`
	IgnoreCase bool     `json:"ignore_case,omitempty"`
	Ref        string   `json:"ref,omitempty"`
	Include    []string `json:"include,omitempty" jsonschema:"glob patterns a path must match"`
	Exclude    []string `json:"exclude,omitempty" jsonschema:"glob patterns to skip"`
	Context    int      `json:"context,omitempty" jsonschema:"lines before and after each hit, 0-3"`
	MaxHits    int      `json:"max_hits,omitempty" jsonschema:"default 50, max 200"`
}

type grepView struct {
	Ref          string     `json:"ref"`
	Commit       string     `json:"commit"`
	Hits         []grep.Hit `json:"hits"`
	Truncated    bool       `json:"truncated,omitempty"`
	Reason       string     `json:"reason,omitempty"`
	FilesScanned int        `json:"files_scanned"`
}

func codeGrep() *Tool {
	return &Tool{
		Name: "code_grep", Group: GroupRepos, Title: "Search code",
		Description: "Search file contents at a ref (RE2 regex or fixed text), no checkout. Max 200 hits; skips binary and >1 MiB files; stops at 10 s or 20 000 files (truncated + reason).",
		RESTOp:      "GET /repos/{owner}/{name}/grep", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: grepArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a grepArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.Pattern == "" {
				return nil, invalidArg("pattern is required")
			}
			v, r, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			doc, err := v.Grep(ctx, restRest(r, a.Ref, ""), grep.Options{Pattern: a.Pattern, Fixed: a.Fixed, IgnoreCase: a.IgnoreCase,
				Include: a.Include, Exclude: a.Exclude, Context: a.Context, MaxHits: a.MaxHits})
			if err != nil {
				var de *domain.Error
				if errors.As(err, &de) && de.Rule == "grep.invalid" {
					return nil, invalidArg(de.Msg)
				}
				return nil, err
			}
			return grepView(*doc), nil
		},
	}
}
