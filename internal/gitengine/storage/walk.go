package storage

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Connectivity walks from every tip through the quarantine until it reaches
// objects already in the main store, and fails with ErrMissing if anything
// needed is absent (SPEC §7.4 step 4).
func (qn *Quarantine) Connectivity(tips []plumbing.Hash) error {
	ov := qn.Storer()
	seen := map[plumbing.Hash]bool{}
	stack := append([]plumbing.Hash(nil), tips...)
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if h.IsZero() || seen[h] {
			continue
		}
		seen[h] = true
		if qn.main.HasEncodedObject(h) == nil {
			continue // boundary: already in the main store, which is closed under reachability
		}
		o, err := ov.EncodedObject(plumbing.AnyObject, h)
		if err != nil {
			return missing(h)
		}
		switch o.Type() {
		case plumbing.CommitObject:
			c, err := object.DecodeCommit(ov, o)
			if err != nil {
				return fmt.Errorf("corrupt commit %s: %w", h, err)
			}
			stack = append(stack, c.TreeHash)
			stack = append(stack, c.ParentHashes...)
		case plumbing.TreeObject:
			t, err := object.DecodeTree(ov, o)
			if err != nil {
				return fmt.Errorf("corrupt tree %s: %w", h, err)
			}
			for _, e := range t.Entries {
				if e.Mode == filemode.Submodule {
					continue
				}
				stack = append(stack, e.Hash)
			}
		case plumbing.TagObject:
			t, err := object.DecodeTag(ov, o)
			if err != nil {
				return fmt.Errorf("corrupt tag %s: %w", h, err)
			}
			stack = append(stack, t.Target)
		}
	}
	return nil
}

// Stats summarises what a push put into the quarantine.
type Stats struct {
	Objects       int64
	MaxObjectSize int64
}

// Stats reads the pack indexes in the quarantine for the object count and
// asks the store for each object's size (header reads only).
func (qn *Quarantine) Stats() (Stats, error) {
	var s Stats
	idxs, _ := filepath.Glob(filepath.Join(qn.dir, "objects", "pack", "pack-*.idx"))
	for _, p := range idxs {
		b, err := os.ReadFile(p)
		if err != nil {
			return s, err
		}
		if len(b) < 8+1024 || binary.BigEndian.Uint32(b[0:4]) != 0xff744f63 {
			return s, fmt.Errorf("unsupported pack index %s", filepath.Base(p))
		}
		n := int64(binary.BigEndian.Uint32(b[8+255*4:]))
		s.Objects += n
		names := b[8+1024:]
		for i := int64(0); i < n && int((i+1)*20) <= len(names); i++ {
			var h plumbing.Hash
			h, _ = plumbing.FromBytes(names[i*20 : (i+1)*20])
			if sz, err := qn.q.EncodedObjectSize(h); err == nil && sz > s.MaxObjectSize {
				s.MaxObjectSize = sz
			}
		}
	}
	return s, nil
}

// CommitInfo is a commit as recorded in commit_index.
type CommitInfo struct {
	SHA         string
	Parents     []string
	Generation  int
	CommittedAt time.Time
	// AuthorEmail (lowercased) and AuthorAt come from the commit's author line.
	AuthorEmail string
	AuthorAt    time.Time
}

// NewCommits returns, parents before children, every commit reachable from
// tips that known does not already index. known reports a commit's generation
// number if it is indexed.
func (r *Repo) NewCommits(tips []string, known func(sha string) (gen int, ok bool)) ([]CommitInfo, error) {
	st := r.Storer()
	defer st.Close()
	gens := map[string]int{}
	var out []CommitInfo
	type frame struct {
		h       plumbing.Hash
		c       *object.Commit
		visited bool
	}
	for _, tip := range tips {
		stack := []frame{{h: plumbing.NewHash(tip)}}
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			sha := f.h.String()
			if _, done := gens[sha]; done {
				stack = stack[:len(stack)-1]
				continue
			}
			if !f.visited {
				if g, ok := known(sha); ok {
					gens[sha] = g
					stack = stack[:len(stack)-1]
					continue
				}
				c, err := object.GetCommit(st, f.h)
				if err != nil {
					// Tags and other non-commit tips are ignored.
					gens[sha] = 0
					stack = stack[:len(stack)-1]
					continue
				}
				f.c, f.visited = c, true
				for _, p := range c.ParentHashes {
					if _, done := gens[p.String()]; !done {
						stack = append(stack, frame{h: p})
					}
				}
				continue
			}
			gen := 1
			var parents []string
			for _, p := range f.c.ParentHashes {
				parents = append(parents, p.String())
				if g := gens[p.String()]; g+1 > gen {
					gen = g + 1
				}
			}
			gens[sha] = gen
			out = append(out, CommitInfo{SHA: sha, Parents: parents, Generation: gen, CommittedAt: f.c.Committer.When, AuthorEmail: strings.ToLower(strings.TrimSpace(f.c.Author.Email)), AuthorAt: f.c.Author.When})
			stack = stack[:len(stack)-1]
		}
	}
	return out, nil
}
