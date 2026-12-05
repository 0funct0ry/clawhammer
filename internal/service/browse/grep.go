package browse

import (
	"context"
	"errors"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine/grep"
)

// GrepDoc is the result of an in-tree search.
type GrepDoc struct {
	Ref          string     `json:"ref"`
	Commit       string     `json:"commit"`
	Hits         []grep.Hit `json:"hits"`
	Truncated    bool       `json:"truncated,omitempty"`
	Reason       string     `json:"reason,omitempty"`
	FilesScanned int        `json:"files_scanned"`
}

// Grep searches the tree at ref (default branch when empty) without a worktree.
func (v *View) Grep(ctx context.Context, ref string, o grep.Options) (*GrepDoc, error) {
	res, err := v.Resolve(ref)
	if err != nil {
		return nil, err
	}
	r, err := grep.Search(ctx, v.R, res.SHA, o)
	if err != nil {
		if errors.Is(err, grep.ErrPattern) {
			return nil, domain.Err(domain.ErrInvalid, "grep.invalid", err.Error())
		}
		return nil, mapErr(err)
	}
	if r.Hits == nil {
		r.Hits = []grep.Hit{}
	}
	return &GrepDoc{Ref: res.Ref, Commit: res.SHA, Hits: r.Hits, Truncated: r.Truncated, Reason: r.Reason, FilesScanned: r.FilesScanned}, nil
}
