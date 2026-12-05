package transport

import (
	"fmt"
	"sort"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/storer"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

// PushedCommit is a commit received in a push, with what policy needs from it.
type PushedCommit struct {
	SHA            string
	Parents        []string
	AuthorEmail    string
	CommitterEmail string
	Message        string
	// Signature is the armored gpgsig header ("" when unsigned); Payload is the commit
	// bytes that were signed.
	Signature string
	Payload   []byte
}

// PushView lets the evaluate hook read quarantined objects before they become visible.
type PushView struct {
	store storer.EncodedObjectStorer
	main  storer.EncodedObjectStorer
}

func newPushView(ov *storage.Overlay) *PushView { return &PushView{store: ov, main: ov.Storage} }

// Commit reads one commit from the quarantine overlay.
func (v *PushView) Commit(sha string) (PushedCommit, error) {
	c, err := object.GetCommit(v.store, plumbing.NewHash(sha))
	if err != nil {
		return PushedCommit{}, err
	}
	out := PushedCommit{SHA: sha, AuthorEmail: c.Author.Email, CommitterEmail: c.Committer.Email, Message: c.Message, Signature: c.Signature}
	for _, p := range c.ParentHashes {
		out.Parents = append(out.Parents, p.String())
	}
	if c.Signature != "" {
		pl, err := storage.SignedPayload(c)
		if err != nil {
			return out, err
		}
		out.Payload = pl
	}
	return out, nil
}

// IsAncestor reports whether old is an ancestor of (or equal to) new, walking at most limit commits.
func (v *PushView) IsAncestor(old, new string, limit int) bool {
	if old == new {
		return true
	}
	target := plumbing.NewHash(old)
	seen := map[plumbing.Hash]bool{}
	queue := []plumbing.Hash{plumbing.NewHash(new)}
	for len(queue) > 0 && len(seen) < limit {
		h := queue[0]
		queue = queue[1:]
		if h == target {
			return true
		}
		if seen[h] {
			continue
		}
		seen[h] = true
		c, err := object.GetCommit(v.store, h)
		if err != nil {
			continue
		}
		queue = append(queue, c.ParentHashes...)
	}
	return false
}

// NewCommits returns commits reachable from tips that are not yet in the main store.
func (v *PushView) NewCommits(tips []string, limit int) ([]string, error) {
	var out []string
	seen := map[plumbing.Hash]bool{}
	queue := make([]plumbing.Hash, 0, len(tips))
	for _, t := range tips {
		queue = append(queue, plumbing.NewHash(t))
	}
	for len(queue) > 0 {
		h := queue[0]
		queue = queue[1:]
		if seen[h] {
			continue
		}
		seen[h] = true
		if v.main.HasEncodedObject(h) == nil {
			continue
		}
		if len(out) >= limit {
			return out, fmt.Errorf("push has more than %d new commits", limit)
		}
		c, err := object.GetCommit(v.store, h)
		if err != nil {
			return out, err
		}
		out = append(out, h.String())
		queue = append(queue, c.ParentHashes...)
	}
	return out, nil
}

// ChangedPaths returns the sorted paths touched by the commits a push adds on the way to tip: the
// union of each new commit's tree diff against its parent (rename detection off, so a rename counts
// both paths). A merge commit counts only paths that differ from every parent, so merging the default
// branch into a topic branch does not attribute the default branch's own changes to the pusher. For a
// new branch the new commits are exactly those beyond the default branch (SPEC §7.4 step 5).
func (v *PushView) ChangedPaths(tip string, limit int) ([]string, error) {
	news, err := v.NewCommits([]string{tip}, limit)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, sha := range news {
		c, err := object.GetCommit(v.store, plumbing.NewHash(sha))
		if err != nil {
			return nil, err
		}
		tree, err := c.Tree()
		if err != nil {
			return nil, err
		}
		var common map[string]bool
		for i, ph := range c.ParentHashes {
			pc, err := object.GetCommit(v.store, ph)
			if err != nil {
				return nil, err
			}
			ptree, err := pc.Tree()
			if err != nil {
				return nil, err
			}
			changes, err := object.DiffTree(ptree, tree)
			if err != nil {
				return nil, err
			}
			cur := map[string]bool{}
			for _, ch := range changes {
				if ch.From.Name != "" {
					cur[ch.From.Name] = true
				}
				if ch.To.Name != "" {
					cur[ch.To.Name] = true
				}
			}
			if i == 0 {
				common = cur
				continue
			}
			for p := range common {
				if !cur[p] {
					delete(common, p)
				}
			}
		}
		if len(c.ParentHashes) == 0 { // root commit: every file is new
			common = map[string]bool{}
			if err := tree.Files().ForEach(func(f *object.File) error { common[f.Name] = true; return nil }); err != nil {
				return nil, err
			}
		}
		for p := range common {
			set[p] = true
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}
