package merge

import (
	"errors"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"sort"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/storer"
)

// Result is the outcome of merging two commits. Tree is always set (conflicting paths
// carry the "ours" side); the merge is clean when Conflicts is empty and Unknown false.
type Result struct {
	Tree      string     `json:"tree"`
	Conflicts []Conflict `json:"conflicts"`
	Unknown   bool       `json:"unknown,omitempty"`
	Reason    string     `json:"reason,omitempty"`
}

// Clean reports whether the merge produced no conflicts and a known result.
func (r Result) Clean() bool { return !r.Unknown && len(r.Conflicts) == 0 }

func mergeTrees(st storer.EncodedObjectStorer, base, ours, theirs plumbing.Hash) (Result, error) {
	fb, err := flatten(st, base)
	if err != nil {
		return Result{}, err
	}
	fo, err := flatten(st, ours)
	if err != nil {
		return Result{}, err
	}
	ft, err := flatten(st, theirs)
	if err != nil {
		return Result{}, err
	}
	res, conf := mergeFlat(st, fb, fo, ft)
	th, err := writeTree(st, res)
	if err != nil {
		return Result{}, err
	}
	return Result{Tree: th.String(), Conflicts: conf}, nil
}

func mergeCommits(st storer.EncodedObjectStorer, ours, theirs string, depth int) (Result, error) {
	bt, err := baseTree(st, ours, theirs, depth)
	if err != nil {
		return Result{}, err
	}
	ot, err := commitTree(st, ours)
	if err != nil {
		return Result{}, err
	}
	tt, err := commitTree(st, theirs)
	if err != nil {
		return Result{}, err
	}
	return mergeTrees(st, bt, ot, tt)
}

// Trees merges two commits (ours = target, theirs = head). A base that stays ambiguous
// beyond the recursion limit yields Unknown with reason merge.base_ambiguous.
func Trees(st storer.EncodedObjectStorer, ours, theirs string) (Result, error) {
	r, err := mergeCommits(st, ours, theirs, 0)
	if errors.Is(err, ErrAmbiguousBase) {
		return Result{Unknown: true, Reason: ErrAmbiguousBase.Error()}, nil
	}
	return r, err
}

// Merge creates a two-parent merge commit of theirs into ours. Nothing moves a ref.
func Merge(st storer.EncodedObjectStorer, ours, theirs string, who Signature, msg string) (string, Result, error) {
	r, err := Trees(st, ours, theirs)
	if err != nil || !r.Clean() {
		return "", r, err
	}
	h, err := writeCommit(st, plumbing.NewHash(r.Tree), []plumbing.Hash{plumbing.NewHash(ours), plumbing.NewHash(theirs)}, who, who, msg)
	return h.String(), r, err
}

// Squash creates one commit on top of base holding all of head's changes.
func Squash(st storer.EncodedObjectStorer, base, head string, author, committer Signature, msg string) (string, Result, error) {
	r, err := Trees(st, base, head)
	if err != nil || !r.Clean() {
		return "", r, err
	}
	h, err := writeCommit(st, plumbing.NewHash(r.Tree), []plumbing.Hash{plumbing.NewHash(base)}, author, committer, msg)
	return h.String(), r, err
}

// FastForward reports whether base is an ancestor of head; the new tip is then head.
func FastForward(st storer.EncodedObjectStorer, base, head string) (bool, error) {
	return IsAncestor(st, base, head)
}

// CherryPick replays commit onto onto, returning the new commit.
func CherryPick(st storer.EncodedObjectStorer, onto, commit string, committer Signature) (string, Result, error) {
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return "", Result{}, err
	}
	var baseT plumbing.Hash
	switch len(c.ParentHashes) {
	case 0:
		baseT = emptyTree
		if _, err := writeTree(st, flat{}); err != nil {
			return "", Result{}, err
		}
	case 1:
		if baseT, err = commitTree(st, c.ParentHashes[0].String()); err != nil {
			return "", Result{}, err
		}
	default:
		return "", Result{}, errors.New("cannot cherry-pick a merge commit")
	}
	ot, err := commitTree(st, onto)
	if err != nil {
		return "", Result{}, err
	}
	r, err := mergeTrees(st, baseT, ot, c.TreeHash)
	if err != nil || !r.Clean() {
		return "", r, err
	}
	h, err := writeCommit(st, plumbing.NewHash(r.Tree), []plumbing.Hash{plumbing.NewHash(onto)}, signatureOf(c.Author), committer, c.Message)
	return h.String(), r, err
}

func signatureOf(s object.Signature) Signature {
	return Signature{Name: s.Name, Email: s.Email, When: s.When}
}

// RebaseResult reports a rebase. When it stopped on a conflict, FailedCommit names the
// commit that did not apply and Result holds the conflicts.
type RebaseResult struct {
	Head         string `json:"head"`
	Replayed     int    `json:"replayed"`
	FailedCommit string `json:"failed_commit,omitempty"`
	Result       Result `json:"result"`
}

// Rebase replays the commits of head that are not in base (oldest first, merge commits
// skipped) onto base, stopping at the first conflict.
func Rebase(st storer.EncodedObjectStorer, base, head string, committer Signature) (RebaseResult, error) {
	bs, err := ancestorSet(st, plumbing.NewHash(base))
	if err != nil {
		return RebaseResult{}, err
	}
	// Collect head's own commits and order them parents-first.
	own := map[plumbing.Hash]*object.Commit{}
	stack := []plumbing.Hash{plumbing.NewHash(head)}
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if bs[h] || own[h] != nil {
			continue
		}
		c, err := object.GetCommit(st, h)
		if err != nil {
			return RebaseResult{}, err
		}
		own[h] = c
		stack = append(stack, c.ParentHashes...)
	}
	var order []*object.Commit
	done := map[plumbing.Hash]bool{}
	var visit func(h plumbing.Hash)
	visit = func(h plumbing.Hash) {
		c := own[h]
		if c == nil || done[h] {
			return
		}
		done[h] = true
		for _, p := range c.ParentHashes {
			visit(p)
		}
		order = append(order, c)
	}
	keys := make([]string, 0, 1)
	keys = append(keys, head)
	sort.Strings(keys)
	for _, k := range keys {
		visit(plumbing.NewHash(k))
	}
	tip := base
	out := RebaseResult{Head: base}
	for _, c := range order {
		if len(c.ParentHashes) > 1 {
			continue
		}
		nh, r, err := CherryPick(st, tip, c.Hash.String(), committer)
		if err != nil {
			return out, err
		}
		if !r.Clean() {
			out.FailedCommit, out.Result = c.Hash.String(), r
			return out, nil
		}
		tip = nh
		out.Head = nh
		out.Replayed++
	}
	return out, nil
}

// CommitEdits writes a commit on parent whose tree replaces the content of existing files
// (path -> new bytes), keeping each file's mode. It works on objects only; a path that is
// not a regular file in parent is an error.
func CommitEdits(st storer.EncodedObjectStorer, parent string, edits map[string][]byte, author, committer Signature, msg string) (string, error) {
	tree, err := commitTree(st, parent)
	if err != nil {
		return "", err
	}
	f, err := flatten(st, tree)
	if err != nil {
		return "", err
	}
	for p, data := range edits {
		old, ok := f[p]
		if !ok {
			return "", errors.New("no such file: " + p)
		}
		h, err := writeBlob(st, data)
		if err != nil {
			return "", err
		}
		f[p] = entry{Mode: old.Mode, Hash: h}
	}
	th, err := writeTree(st, f)
	if err != nil {
		return "", err
	}
	h, err := writeCommit(st, th, []plumbing.Hash{plumbing.NewHash(parent)}, author, committer, msg)
	return h.String(), err
}

// Change is one path edit for CommitTree: write Data (creating or replacing the file), or Delete it.
type Change struct {
	Path   string
	Data   []byte
	Delete bool
	// Mode keeps an existing file's mode when zero; new files are regular (0644).
	Mode filemode.FileMode
}

// CommitTree writes a commit on parent that applies changes (add, modify, delete) to its tree.
// Directories appear and vanish with their files. It works on objects only and moves no ref.
func CommitTree(st storer.EncodedObjectStorer, parent string, changes []Change, author, committer Signature, msg string) (string, error) {
	tree, err := commitTree(st, parent)
	if err != nil {
		return "", err
	}
	f, err := flatten(st, tree)
	if err != nil {
		return "", err
	}
	for _, c := range changes {
		if c.Delete {
			if _, ok := f[c.Path]; !ok {
				return "", errors.New("no such file: " + c.Path)
			}
			delete(f, c.Path)
			continue
		}
		h, err := writeBlob(st, c.Data)
		if err != nil {
			return "", err
		}
		mode := c.Mode
		if mode == 0 {
			mode = filemode.Regular
			if old, ok := f[c.Path]; ok && old.Mode != filemode.Dir {
				mode = old.Mode
			}
		}
		f[c.Path] = entry{Mode: mode, Hash: h}
	}
	th, err := writeTree(st, f)
	if err != nil {
		return "", err
	}
	h, err := writeCommit(st, th, []plumbing.Hash{plumbing.NewHash(parent)}, author, committer, msg)
	return h.String(), err
}
