package gitengine

import (
	"github.com/0funct0ry/clawhammer/internal/gitengine/merge"
	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

// Merge engine types re-exported for callers (SPEC §9.5).
type (
	// MergeResult is a merge outcome: result tree and structured conflicts.
	MergeResult = merge.Result
	// MergeConflict is one unmerged path.
	MergeConflict = merge.Conflict
	// RebaseResult reports a rebase.
	RebaseResult = merge.RebaseResult
	// Sig is a commit author or committer.
	Sig = merge.Signature
)

// ErrRefMoved means a compare-and-swap ref update lost a race.
var ErrRefMoved = storage.ErrRefMoved

// UpdateRef moves a ref with compare-and-swap ("" old = must not exist, "" new = delete).
func (e *Engine) UpdateRef(ownerID, repoID, ref, old, new string) error {
	return e.repo(ownerID, repoID).UpdateRef(ref, old, new)
}

// Mergeability computes the merge of head into base entirely in memory.
func (e *Engine) Mergeability(ownerID, repoID, base, head string) (MergeResult, string, error) {
	r := e.repo(ownerID, repoID)
	st := r.Storer()
	defer st.Close()
	mem := merge.InMemory(st)
	res, err := merge.Trees(mem, base, head)
	if err != nil {
		return res, "", err
	}
	bases, err := merge.MergeBases(mem, base, head)
	mb := ""
	if err == nil && len(bases) > 0 {
		mb = bases[0]
	}
	return res, mb, nil
}

// CanFastForward reports whether base is an ancestor of head.
func (e *Engine) CanFastForward(ownerID, repoID, base, head string) (bool, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.FastForward(st, base, head)
}

// MergeCommit writes a merge commit of head into base and returns its SHA (no ref moves).
func (e *Engine) MergeCommit(ownerID, repoID, base, head string, who Sig, msg string) (string, MergeResult, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.Merge(st, base, head, who, msg)
}

// SquashCommit writes one commit on base carrying head's changes.
func (e *Engine) SquashCommit(ownerID, repoID, base, head string, author, committer Sig, msg string) (string, MergeResult, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.Squash(st, base, head, author, committer, msg)
}

// Rebase replays head's commits onto base.
func (e *Engine) Rebase(ownerID, repoID, base, head string, committer Sig) (RebaseResult, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.Rebase(st, base, head, committer)
}

// CherryPick replays commit onto onto.
func (e *Engine) CherryPick(ownerID, repoID, onto, commit string, committer Sig) (string, MergeResult, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.CherryPick(st, onto, commit, committer)
}

// CommitFiles writes a commit on parent that replaces the content of existing files
// (no ref moves); used to apply review suggestions.
func (e *Engine) CommitFiles(ownerID, repoID, parent string, edits map[string][]byte, author, committer Sig, msg string) (string, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.CommitEdits(st, parent, edits, author, committer, msg)
}

// TreeChange is one file edit for CommitTree.
type TreeChange = merge.Change

// CommitTree writes a commit on parent applying add/modify/delete changes (no ref moves); used
// by the web editor and uploads.
func (e *Engine) CommitTree(ownerID, repoID, parent string, changes []TreeChange, author, committer Sig, msg string) (string, error) {
	st := e.repo(ownerID, repoID).Storer()
	defer st.Close()
	return merge.CommitTree(st, parent, changes, author, committer, msg)
}
