package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	format "github.com/go-git/go-git/v6/plumbing/format/config"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// MaintainOptions tunes Repo.Maintain (SPEC §7.6).
type MaintainOptions struct {
	// PruneGrace is how old an unreachable object or a superseded pack must be before it is deleted.
	PruneGrace time.Duration
	// MaxLoose and MaxPacks are the thresholds past which objects are consolidated into one pack.
	MaxLoose, MaxPacks int
	// Now is the clock; zero means time.Now.
	Now time.Time
}

// MaintainResult reports what one maintenance pass did.
type MaintainResult struct {
	Repacked    bool
	PacksBefore int
	PacksAfter  int
	LooseBefore int
	LooseAfter  int
	Quarantine  int // stale quarantine directories removed
	BytesBefore int64
	BytesAfter  int64
}

// Maintain runs one maintenance pass: stale quarantine removal, pack consolidation when the loose-object
// or pack count passes its threshold, pruning of unreachable loose objects older than the grace period,
// and ref packing. Packs younger than the grace period are never deleted, so a push whose objects have
// just landed but whose refs have not moved yet is safe.
func (r *Repo) Maintain(o MaintainOptions) (MaintainResult, error) {
	var res MaintainResult
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}
	cutoff := now.Add(-o.PruneGrace)
	res.BytesBefore = r.DiskSize()
	res.Quarantine = r.sweepQuarantineBefore(cutoff)

	repo, err := git.PlainOpen(r.Path)
	if err != nil {
		return res, fmt.Errorf("open: %w", err)
	}
	res.PacksBefore, res.LooseBefore = r.counts()
	if res.LooseBefore >= max(o.MaxLoose, 1) || res.PacksBefore >= max(o.MaxPacks, 2) {
		if err := repo.RepackObjects(&git.RepackConfig{OnlyDeletePacksOlderThan: cutoff}); err != nil {
			return res, fmt.Errorf("repack: %w", err)
		}
		res.Repacked = true
	}
	if err := repo.Prune(git.PruneOptions{OnlyObjectsOlderThan: cutoff, Handler: repo.DeleteObject}); err != nil {
		return res, fmt.Errorf("prune: %w", err)
	}
	r.removeEmptyFanout()
	if err := r.PackRefs(); err != nil {
		return res, fmt.Errorf("pack refs: %w", err)
	}
	res.PacksAfter, res.LooseAfter = r.counts()
	res.BytesAfter = r.DiskSize()
	return res, nil
}

// PackRefs packs loose refs into packed-refs under the Repository lock.
func (r *Repo) PackRefs() error {
	defer r.Lock()()
	st := r.Storer()
	defer st.Close()
	return st.PackRefs()
}

// counts returns the number of pack files and loose objects.
func (r *Repo) counts() (packs, loose int) {
	m, _ := filepath.Glob(filepath.Join(r.Path, "objects", "pack", "pack-*.pack"))
	packs = len(m)
	fan, _ := os.ReadDir(filepath.Join(r.Path, "objects"))
	for _, d := range fan {
		if d.IsDir() && len(d.Name()) == 2 {
			files, _ := os.ReadDir(filepath.Join(r.Path, "objects", d.Name()))
			loose += len(files)
		}
	}
	return
}

func (r *Repo) removeEmptyFanout() {
	fan, _ := os.ReadDir(filepath.Join(r.Path, "objects"))
	for _, d := range fan {
		if d.IsDir() && len(d.Name()) == 2 {
			_ = os.Remove(filepath.Join(r.Path, "objects", d.Name())) // fails if not empty
		}
	}
}

// sweepQuarantineBefore removes quarantine directories last modified before cutoff, so a push in flight is untouched.
func (r *Repo) sweepQuarantineBefore(cutoff time.Time) int {
	dir := filepath.Join(r.Path, "objects", "quarantine")
	ents, _ := os.ReadDir(dir)
	n := 0
	for _, e := range ents {
		if fi, err := e.Info(); err == nil && fi.ModTime().Before(cutoff) {
			if os.RemoveAll(filepath.Join(dir, e.Name())) == nil {
				n++
			}
		}
	}
	_ = os.Remove(dir)
	return n
}

// FsckReport is the outcome of Repo.Fsck.
type FsckReport struct {
	Objects  int
	Refs     int
	Problems []string
}

// OK reports whether no problem was found.
func (f FsckReport) OK() bool { return len(f.Problems) == 0 }

// Fsck verifies the Repository: every stored object hashes to its name, every ref points at an existing
// object (branches at commits), and everything reachable from the refs exists (an in-tree `git fsck`).
func (r *Repo) Fsck() (FsckReport, error) {
	var rep FsckReport
	st := r.Storer()
	defer st.Close()
	bad := func(format string, a ...any) { rep.Problems = append(rep.Problems, fmt.Sprintf(format, a...)) }

	it, err := st.IterEncodedObjects(plumbing.AnyObject)
	if err != nil {
		return rep, err
	}
	err = it.ForEach(func(o plumbing.EncodedObject) error {
		rep.Objects++
		rd, err := o.Reader()
		if err != nil {
			bad("object %s: unreadable: %v", o.Hash(), err)
			return nil
		}
		defer rd.Close()
		h := plumbing.NewHasher(format.SHA1, o.Type(), o.Size())
		if _, err := io.Copy(h, rd); err != nil {
			bad("object %s: corrupt: %v", o.Hash(), err)
			return nil
		}
		if got := h.Sum(); got != o.Hash() {
			bad("object %s: content hashes to %s", o.Hash(), got)
		}
		return nil
	})
	if err != nil {
		return rep, err
	}

	refs, err := st.IterReferences()
	if err != nil {
		return rep, err
	}
	var tips []plumbing.Hash
	_ = refs.ForEach(func(ref *plumbing.Reference) error {
		if ref.Type() != plumbing.HashReference {
			return nil
		}
		rep.Refs++
		o, err := st.EncodedObject(plumbing.AnyObject, ref.Hash())
		if err != nil {
			bad("ref %s: target %s is missing", ref.Name(), ref.Hash())
			return nil
		}
		if ref.Name().IsBranch() && o.Type() != plumbing.CommitObject {
			bad("ref %s: points at a %s, not a commit", ref.Name(), o.Type())
			return nil
		}
		tips = append(tips, ref.Hash())
		return nil
	})

	seen := map[plumbing.Hash]bool{}
	stack := tips
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[h] {
			continue
		}
		seen[h] = true
		o, err := st.EncodedObject(plumbing.AnyObject, h)
		if err != nil {
			bad("object %s is reachable but missing", h)
			continue
		}
		switch o.Type() {
		case plumbing.CommitObject:
			c, err := object.DecodeCommit(st, o)
			if err != nil {
				bad("commit %s: %v", h, err)
				continue
			}
			stack = append(stack, c.TreeHash)
			stack = append(stack, c.ParentHashes...)
		case plumbing.TreeObject:
			t, err := object.DecodeTree(st, o)
			if err != nil {
				bad("tree %s: %v", h, err)
				continue
			}
			for _, e := range t.Entries {
				if e.Mode != filemode.Submodule {
					stack = append(stack, e.Hash)
				}
			}
		case plumbing.TagObject:
			t, err := object.DecodeTag(st, o)
			if err != nil {
				bad("tag %s: %v", h, err)
				continue
			}
			stack = append(stack, t.Target)
		}
	}
	return rep, nil
}

// Tips returns the target of every hash ref (branches, tags, ...), deduplicated.
func (r *Repo) Tips() ([]string, error) {
	st := r.Storer()
	defer st.Close()
	it, err := st.IterReferences()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	_ = it.ForEach(func(ref *plumbing.Reference) error {
		if ref.Type() == plumbing.HashReference && !seen[ref.Hash().String()] {
			seen[ref.Hash().String()] = true
			out = append(out, ref.Hash().String())
		}
		return nil
	})
	return out, nil
}
