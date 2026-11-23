package merge

import (
	"errors"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/storer"
)

const (
	maxBaseDepth    = 5
	ancestorWalkCap = 500000
)

// ErrAmbiguousBase is the reason behind mergeable "unknown" (merge.base_ambiguous).
var ErrAmbiguousBase = errors.New("merge.base_ambiguous")

func ancestorSet(st storer.EncodedObjectStorer, tip plumbing.Hash) (map[plumbing.Hash]bool, error) {
	seen := map[plumbing.Hash]bool{}
	stack := []plumbing.Hash{tip}
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[h] {
			continue
		}
		seen[h] = true
		if len(seen) > ancestorWalkCap {
			return nil, errors.New("history too large")
		}
		c, err := object.GetCommit(st, h)
		if err != nil {
			return nil, err
		}
		stack = append(stack, c.ParentHashes...)
	}
	return seen, nil
}

// MergeBases returns every best common ancestor of a and b (more than one means
// criss-cross history), sorted by hash for determinism.
func MergeBases(st storer.EncodedObjectStorer, a, b string) ([]string, error) {
	ha, hb := plumbing.NewHash(a), plumbing.NewHash(b)
	aa, err := ancestorSet(st, ha)
	if err != nil {
		return nil, err
	}
	ba, err := ancestorSet(st, hb)
	if err != nil {
		return nil, err
	}
	common := map[plumbing.Hash]bool{}
	for h := range aa {
		if ba[h] {
			common[h] = true
		}
	}
	// A common ancestor reachable from another common ancestor's parents is not "best".
	redundant := map[plumbing.Hash]bool{}
	visited := map[plumbing.Hash]bool{}
	var stack []plumbing.Hash
	for h := range common {
		c, err := object.GetCommit(st, h)
		if err != nil {
			return nil, err
		}
		stack = append(stack, c.ParentHashes...)
	}
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[h] {
			continue
		}
		visited[h] = true
		if common[h] {
			redundant[h] = true
		}
		c, err := object.GetCommit(st, h)
		if err != nil {
			return nil, err
		}
		stack = append(stack, c.ParentHashes...)
	}
	var out []string
	for h := range common {
		if !redundant[h] {
			out = append(out, h.String())
		}
	}
	sortStrings(out)
	return out, nil
}

// IsAncestor reports whether anc is reachable from desc (or equal to it).
func IsAncestor(st storer.EncodedObjectStorer, anc, desc string) (bool, error) {
	s, err := ancestorSet(st, plumbing.NewHash(desc))
	if err != nil {
		return false, err
	}
	return s[plumbing.NewHash(anc)], nil
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func commitTree(st storer.EncodedObjectStorer, sha string) (plumbing.Hash, error) {
	c, err := object.GetCommit(st, plumbing.NewHash(sha))
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return c.TreeHash, nil
}

// baseTree returns the tree to use as the merge base of a and b, building a virtual base
// by merging several bases recursively (depth-limited).
func baseTree(st storer.EncodedObjectStorer, a, b string, depth int) (plumbing.Hash, error) {
	bases, err := MergeBases(st, a, b)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	switch len(bases) {
	case 0:
		_, err := writeTree(st, flat{})
		return emptyTree, err
	case 1:
		return commitTree(st, bases[0])
	}
	if depth >= maxBaseDepth {
		return plumbing.ZeroHash, ErrAmbiguousBase
	}
	acc := bases[0]
	var tree plumbing.Hash
	for _, next := range bases[1:] {
		r, err := mergeCommits(st, acc, next, depth+1)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		tree = plumbing.NewHash(r.Tree)
		sig := Signature{Name: "clawhammer", Email: "noreply@clawhammer"}
		vh, err := writeCommit(st, tree, nil, sig, sig, "virtual base")
		if err != nil {
			return plumbing.ZeroHash, err
		}
		acc = vh.String()
	}
	return tree, nil
}
