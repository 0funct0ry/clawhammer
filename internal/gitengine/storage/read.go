package storage

import (
	"bytes"
	"container/heap"
	"errors"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/storer"
	"github.com/go-git/go-git/v6/storage/filesystem"

	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
)

// Read-side errors.
var (
	ErrRevNotFound  = errors.New("revision not found")
	ErrPathNotFound = errors.New("path not found")
	ErrNotBlob      = errors.New("path is not a file")
)

// Person is a commit author or committer.
type Person struct {
	Name  string
	Email string
	When  time.Time
}

// CommitDetail is a commit with its message.
type CommitDetail struct {
	SHA       string
	Tree      string
	Parents   []string
	Author    Person
	Committer Person
	Message   string
	Signature string // raw signature block, empty when unsigned
}

// Ref is a branch or tag.
type Ref struct {
	Name   string // short name
	Kind   string // "branch" | "tag"
	SHA    string // commit the ref points at (annotated tags are peeled)
	Object string // the ref's own object (tag object for annotated tags)
}

// Entry is one directory entry.
type Entry struct {
	Name string
	Mode string // octal, e.g. 100644
	Type string // "tree" | "blob" | "symlink" | "commit"
	SHA  string
	Size int64 // blobs only
}

// BlobData is a file read with a size cap.
type BlobData struct {
	SHA       string
	Size      int64
	Content   []byte
	Binary    bool
	Truncated bool
	Mode      string
}

func toPerson(s object.Signature) Person { return Person{Name: s.Name, Email: s.Email, When: s.When} }

func detail(c *object.Commit) CommitDetail {
	d := CommitDetail{
		SHA: c.Hash.String(), Tree: c.TreeHash.String(),
		Author: toPerson(c.Author), Committer: toPerson(c.Committer),
		Message: c.Message, Signature: c.Signature,
	}
	for _, p := range c.ParentHashes {
		d.Parents = append(d.Parents, p.String())
	}
	return d
}

func isHex(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

func peel(st storer.EncodedObjectStorer, h plumbing.Hash) (plumbing.Hash, bool) {
	for i := 0; i < 8; i++ {
		o, err := st.EncodedObject(plumbing.AnyObject, h)
		if err != nil {
			return h, false
		}
		switch o.Type() {
		case plumbing.CommitObject:
			return h, true
		case plumbing.TagObject:
			t, err := object.GetTag(st, h)
			if err != nil {
				return h, false
			}
			h = t.Target
		default:
			return h, false
		}
	}
	return h, false
}

// ResolveRev maps a branch, tag, full SHA or "" (HEAD) to a commit SHA and the
// kind of name that matched ("branch", "tag", "commit"). Empty repositories
// return ErrRevNotFound.
func (r *Repo) ResolveRev(rev string) (sha, kind string, err error) {
	st := r.Storer()
	defer st.Close()
	return resolveRev(st, rev)
}

func resolveRev(st *filesystem.Storage, rev string) (string, string, error) {
	try := func(name plumbing.ReferenceName, kind string) (string, string, bool) {
		ref, err := storer.ResolveReference(st, name)
		if err != nil {
			return "", "", false
		}
		if h, ok := peel(st, ref.Hash()); ok {
			return h.String(), kind, true
		}
		return "", "", false
	}
	if rev == "" || rev == "HEAD" {
		if s, k, ok := try(plumbing.HEAD, "branch"); ok {
			return s, k, nil
		}
		return "", "", ErrRevNotFound
	}
	rev = strings.TrimPrefix(rev, "refs/")
	if s, k, ok := try(plumbing.NewBranchReferenceName(strings.TrimPrefix(rev, "heads/")), "branch"); ok {
		return s, k, nil
	}
	if s, k, ok := try(plumbing.NewTagReferenceName(strings.TrimPrefix(rev, "tags/")), "tag"); ok {
		return s, k, nil
	}
	if isHex(rev) {
		if h, ok := peel(st, plumbing.NewHash(rev)); ok {
			return h.String(), "commit", nil
		}
	}
	return "", "", ErrRevNotFound
}

// Refs lists branches and tags, sorted by name.
func (r *Repo) Refs() (branches, tags []Ref, err error) {
	st := r.Storer()
	defer st.Close()
	it, err := st.IterReferences()
	if err != nil {
		return nil, nil, err
	}
	_ = it.ForEach(func(ref *plumbing.Reference) error {
		n := ref.Name()
		if ref.Type() != plumbing.HashReference || !(n.IsBranch() || n.IsTag()) {
			return nil
		}
		sha, ok := peel(st, ref.Hash())
		if !ok {
			return nil
		}
		x := Ref{Name: n.Short(), SHA: sha.String(), Object: ref.Hash().String()}
		if n.IsBranch() {
			x.Kind = "branch"
			branches = append(branches, x)
		} else {
			x.Kind = "tag"
			tags = append(tags, x)
		}
		return nil
	})
	sort.Slice(branches, func(i, j int) bool { return branches[i].Name < branches[j].Name })
	sort.Slice(tags, func(i, j int) bool { return tags[i].Name < tags[j].Name })
	return branches, tags, nil
}

// Commit loads one commit.
func (r *Repo) Commit(sha string) (CommitDetail, error) {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(sha))
	if err != nil {
		return CommitDetail{}, ErrRevNotFound
	}
	return detail(c), nil
}

func modeType(m filemode.FileMode) string {
	switch m {
	case filemode.Dir:
		return "tree"
	case filemode.Symlink:
		return "symlink"
	case filemode.Submodule:
		return "commit"
	}
	return "blob"
}

func modeString(m filemode.FileMode) string {
	s := m.String()
	return strings.TrimPrefix(s, "0")
}

// subtree finds the tree at path (empty = root) of the commit.
func subtree(st storer.EncodedObjectStorer, commit string, path string) (*object.Tree, error) {
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return nil, ErrRevNotFound
	}
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	path = strings.Trim(path, "/")
	if path == "" {
		return t, nil
	}
	e, err := t.FindEntry(path)
	if err != nil {
		return nil, ErrPathNotFound
	}
	if e.Mode != filemode.Dir {
		return nil, ErrPathNotFound
	}
	return object.GetTree(st, e.Hash)
}

// Tree lists a directory of a commit: directories first, then files, by name.
func (r *Repo) Tree(commit, path string) ([]Entry, error) {
	st := r.Storer()
	defer st.Close()
	t, err := subtree(st, commit, path)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(t.Entries))
	for _, e := range t.Entries {
		x := Entry{Name: e.Name, Mode: modeString(e.Mode), Type: modeType(e.Mode), SHA: e.Hash.String()}
		if x.Type == "blob" || x.Type == "symlink" {
			x.Size, _ = st.EncodedObjectSize(e.Hash)
		}
		out = append(out, x)
	}
	sort.SliceStable(out, func(i, j int) bool {
		di, dj := out[i].Type == "tree", out[j].Type == "tree"
		if di != dj {
			return di
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// Files lists every file path under the commit's root (for the file finder),
// capped at max entries.
func (r *Repo) Files(commit string, max int) ([]string, error) {
	st := r.Storer()
	defer st.Close()
	t, err := subtree(st, commit, "")
	if err != nil {
		return nil, err
	}
	var out []string
	w := object.NewTreeWalker(t, true, nil)
	defer w.Close()
	for len(out) < max {
		name, e, err := w.Next()
		if err != nil {
			break
		}
		if e.Mode != filemode.Dir && e.Mode != filemode.Submodule {
			out = append(out, name)
		}
	}
	return out, nil
}

func looksBinary(b []byte) bool {
	n := len(b)
	if n > 8000 {
		n = 8000
	}
	return bytes.IndexByte(b[:n], 0) >= 0
}

// Blob reads the file at path, returning at most max bytes of content.
func (r *Repo) Blob(commit, path string, max int64) (BlobData, error) {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return BlobData{}, ErrRevNotFound
	}
	t, err := c.Tree()
	if err != nil {
		return BlobData{}, err
	}
	e, err := t.FindEntry(strings.Trim(path, "/"))
	if err != nil {
		return BlobData{}, ErrPathNotFound
	}
	if e.Mode == filemode.Dir || e.Mode == filemode.Submodule {
		return BlobData{}, ErrNotBlob
	}
	return readBlob(st, e.Hash, modeString(e.Mode), max)
}

func readBlob(st storer.EncodedObjectStorer, h plumbing.Hash, mode string, max int64) (BlobData, error) {
	b, err := object.GetBlob(st, h)
	if err != nil {
		return BlobData{}, ErrPathNotFound
	}
	rc, err := b.Reader()
	if err != nil {
		return BlobData{}, err
	}
	defer rc.Close()
	buf, err := io.ReadAll(io.LimitReader(rc, max))
	if err != nil {
		return BlobData{}, err
	}
	return BlobData{SHA: h.String(), Size: b.Size, Content: buf, Binary: looksBinary(buf), Truncated: b.Size > int64(len(buf)), Mode: mode}, nil
}

// commitQueue orders commits newest-first.
type commitQueue []*object.Commit

func (q commitQueue) Len() int            { return len(q) }
func (q commitQueue) Less(i, j int) bool  { return q[i].Committer.When.After(q[j].Committer.When) }
func (q commitQueue) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *commitQueue) Push(x interface{}) { *q = append(*q, x.(*object.Commit)) }
func (q *commitQueue) Pop() interface{} {
	old := *q
	n := len(old)
	x := old[n-1]
	*q = old[:n-1]
	return x
}

// walk visits commits reachable from start, newest first, until fn returns false.
func walk(st storer.EncodedObjectStorer, start string, fn func(*object.Commit) bool) error {
	c, err := object.GetCommit(st, plumbing.NewHash(start))
	if err != nil {
		return ErrRevNotFound
	}
	seen := map[plumbing.Hash]bool{c.Hash: true}
	q := &commitQueue{c}
	for q.Len() > 0 {
		cur := heap.Pop(q).(*object.Commit)
		if !fn(cur) {
			return nil
		}
		for _, p := range cur.ParentHashes {
			if seen[p] {
				continue
			}
			seen[p] = true
			if pc, err := object.GetCommit(st, p); err == nil {
				heap.Push(q, pc)
			}
		}
	}
	return nil
}

func entryHash(st storer.EncodedObjectStorer, c *object.Commit, path string) (plumbing.Hash, bool) {
	t, err := c.Tree()
	if err != nil {
		return plumbing.ZeroHash, false
	}
	if path == "" {
		return t.Hash, true
	}
	e, err := t.FindEntry(path)
	if err != nil {
		return plumbing.ZeroHash, false
	}
	return e.Hash, true
}

// touches reports whether c changed path relative to all of its parents
// (git's default history simplification).
func touches(st storer.EncodedObjectStorer, c *object.Commit, path string) bool {
	h, ok := entryHash(st, c, path)
	if len(c.ParentHashes) == 0 {
		return ok
	}
	for _, p := range c.ParentHashes {
		pc, err := object.GetCommit(st, p)
		if err != nil {
			continue
		}
		ph, pok := entryHash(st, pc, path)
		if ok == pok && h == ph {
			return false
		}
	}
	return true
}

// LogFilter narrows a Log walk. Q matches the message, author name/email or a SHA prefix
// (case-insensitive); Author matches the author name or email; Since/Until bound the author date.
type LogFilter struct {
	Q, Author    string
	Since, Until time.Time
}

func (f LogFilter) empty() bool {
	return f.Q == "" && f.Author == "" && f.Since.IsZero() && f.Until.IsZero()
}

func (f LogFilter) match(c CommitDetail) bool {
	lc := strings.ToLower
	if f.Q != "" {
		q := lc(f.Q)
		if !strings.Contains(lc(c.Message), q) && !strings.Contains(lc(c.Author.Name), q) &&
			!strings.Contains(lc(c.Author.Email), q) && !strings.HasPrefix(c.SHA, q) {
			return false
		}
	}
	if f.Author != "" {
		a := lc(f.Author)
		if !strings.Contains(lc(c.Author.Name), a) && !strings.Contains(lc(c.Author.Email), a) {
			return false
		}
	}
	if !f.Since.IsZero() && c.Author.When.Before(f.Since) {
		return false
	}
	if !f.Until.IsZero() && c.Author.When.After(f.Until) {
		return false
	}
	return true
}

// Log returns up to limit commits reachable from start (newest first), after
// skipping skip of them. A non-empty path keeps only commits that changed it.
// more reports whether further commits exist.
func (r *Repo) Log(start, path string, skip, limit int) (out []CommitDetail, more bool, err error) {
	return r.LogFiltered(start, path, LogFilter{}, skip, limit)
}

// LogFiltered is Log restricted by f.
func (r *Repo) LogFiltered(start, path string, f LogFilter, skip, limit int) (out []CommitDetail, more bool, err error) {
	st := r.Storer()
	defer st.Close()
	path = strings.Trim(path, "/")
	i := 0
	err = walk(st, start, func(c *object.Commit) bool {
		if path != "" && !touches(st, c, path) {
			return true
		}
		var d CommitDetail
		if !f.empty() {
			d = detail(c)
			if !f.match(d) {
				return true
			}
		}
		if i >= skip+limit {
			more = true
			return false
		}
		if i >= skip {
			if f.empty() {
				d = detail(c)
			}
			out = append(out, d)
		}
		i++
		return true
	})
	return
}

// LastCommits finds, for each entry of the directory, the newest commit that
// changed it. Entries not resolved within maxCommits commits are omitted.
func (r *Repo) LastCommits(commit, dir string, maxCommits int) (map[string]CommitDetail, error) {
	st := r.Storer()
	defer st.Close()
	dir = strings.Trim(dir, "/")
	names := map[string]bool{}
	t0, err := subtree(st, commit, dir)
	if err != nil {
		return nil, err
	}
	for _, e := range t0.Entries {
		names[e.Name] = true
	}
	res := map[string]CommitDetail{}
	n := 0
	err = walk(st, commit, func(c *object.Commit) bool {
		n++
		if n > maxCommits || len(res) == len(names) {
			return false
		}
		ct, e1 := dirTree(st, c, dir)
		if e1 != nil {
			return true
		}
		cur := entriesMap(ct)
		parents := make([]map[string]plumbing.Hash, 0, len(c.ParentHashes))
		for _, p := range c.ParentHashes {
			if pc, e := object.GetCommit(st, p); e == nil {
				if pt, e := dirTree(st, pc, dir); e == nil {
					parents = append(parents, entriesMap(pt))
					continue
				}
			}
			parents = append(parents, map[string]plumbing.Hash{})
		}
		for name := range names {
			if _, done := res[name]; done {
				continue
			}
			h, ok := cur[name]
			if !ok {
				continue
			}
			changed := len(parents) == 0
			for _, pm := range parents {
				if ph, pok := pm[name]; !pok || ph != h {
					changed = true
				}
			}
			if changed {
				res[name] = detail(c)
			}
		}
		return len(res) < len(names)
	})
	return res, err
}

func dirTree(st storer.EncodedObjectStorer, c *object.Commit, dir string) (*object.Tree, error) {
	t, err := c.Tree()
	if err != nil || dir == "" {
		return t, err
	}
	e, err := t.FindEntry(dir)
	if err != nil || e.Mode != filemode.Dir {
		return nil, ErrPathNotFound
	}
	return object.GetTree(st, e.Hash)
}

func entriesMap(t *object.Tree) map[string]plumbing.Hash {
	m := make(map[string]plumbing.Hash, len(t.Entries))
	for _, e := range t.Entries {
		m[e.Name] = e.Hash
	}
	return m
}

// ancestors returns the set of commits reachable from sha (inclusive), capped.
func ancestors(st storer.EncodedObjectStorer, sha string, max int) (map[string]bool, error) {
	set := map[string]bool{}
	err := walk(st, sha, func(c *object.Commit) bool {
		set[c.Hash.String()] = true
		return len(set) < max
	})
	return set, err
}

const ancestorCap = 200000

// AheadBehind counts commits in head not in base (ahead) and in base not in
// head (behind).
func (r *Repo) AheadBehind(base, head string) (ahead, behind int, err error) {
	st := r.Storer()
	defer st.Close()
	a, err := ancestors(st, head, ancestorCap)
	if err != nil {
		return 0, 0, err
	}
	b, err := ancestors(st, base, ancestorCap)
	if err != nil {
		return 0, 0, err
	}
	for k := range a {
		if !b[k] {
			ahead++
		}
	}
	for k := range b {
		if !a[k] {
			behind++
		}
	}
	return
}

// MergeBase returns a best common ancestor of a and b, or "" when unrelated.
func (r *Repo) MergeBase(a, b string) (string, error) {
	st := r.Storer()
	defer st.Close()
	aa, err := ancestors(st, a, ancestorCap)
	if err != nil {
		return "", err
	}
	best := ""
	err = walk(st, b, func(c *object.Commit) bool {
		if aa[c.Hash.String()] {
			best = c.Hash.String()
			return false
		}
		return true
	})
	return best, err
}

// BlameLine attributes one line of a file to the commit that introduced it.
type BlameLine struct {
	Line   int
	SHA    string
	Text   string
	Author string
	When   time.Time
}

// BlameFile computes blame for path at commit, following first parents.
func (r *Repo) BlameFile(commit, path string) ([]BlameLine, error) {
	st := r.Storer()
	defer st.Close()
	path = strings.Trim(path, "/")
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return nil, ErrRevNotFound
	}
	text, err := fileLines(st, c, path)
	if err != nil {
		return nil, err
	}
	out := make([]BlameLine, len(text))
	for i := range out {
		out[i] = BlameLine{Line: i + 1, Text: text[i]}
	}
	return blameWalk(st, c, path, out)
}

// blameWalk is the iterative attribution loop. pos maps a line index in the
// current commit's file to the output slot it still has to fill.
func blameWalk(st storer.EncodedObjectStorer, c *object.Commit, path string, out []BlameLine) ([]BlameLine, error) {
	pos := make(map[int]int, len(out)) // line index in c's file -> out slot
	for i := range out {
		pos[i] = i
	}
	fill := func(c *object.Commit, slots map[int]int) {
		for _, o := range slots {
			out[o].SHA = c.Hash.String()
			out[o].Author = c.Author.Name
			out[o].When = c.Author.When
		}
	}
	for steps := 0; len(pos) > 0; steps++ {
		if steps > 5000 || len(c.ParentHashes) == 0 {
			fill(c, pos)
			break
		}
		pc, err := object.GetCommit(st, c.ParentHashes[0])
		if err != nil {
			fill(c, pos)
			break
		}
		ptext, err := fileLines(st, pc, path)
		if err != nil {
			fill(c, pos)
			break
		}
		ctext, _ := fileLines(st, c, path)
		m := diff.EqualMap(ptext, ctext)
		next := make(map[int]int, len(pos))
		own := map[int]int{}
		for ci, o := range pos {
			if pi, same := m[ci]; same {
				next[pi] = o
			} else {
				own[ci] = o
			}
		}
		fill(c, own)
		pos, c = next, pc
	}
	return out, nil
}

func fileLines(st storer.EncodedObjectStorer, c *object.Commit, path string) ([]string, error) {
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	e, err := t.FindEntry(path)
	if err != nil {
		return nil, ErrPathNotFound
	}
	if e.Mode == filemode.Dir || e.Mode == filemode.Submodule {
		return nil, ErrNotBlob
	}
	b, err := readBlob(st, e.Hash, "", 4<<20)
	if err != nil {
		return nil, err
	}
	s := string(b.Content)
	if s == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n"), nil
}

// FlatEntry is one file in a flattened tree.
type FlatEntry struct {
	Mode string
	SHA  string
}

// FlatTree flattens the commit's tree to path -> entry ("" commit = empty tree).
func flatTree(st storer.EncodedObjectStorer, commit string) (map[string]FlatEntry, error) {
	out := map[string]FlatEntry{}
	if commit == "" {
		return out, nil
	}
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return nil, ErrRevNotFound
	}
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	w := object.NewTreeWalker(t, true, nil)
	defer w.Close()
	for {
		name, e, err := w.Next()
		if err != nil {
			break
		}
		if e.Mode == filemode.Dir {
			continue
		}
		out[name] = FlatEntry{Mode: modeString(e.Mode), SHA: e.Hash.String()}
	}
	return out, nil
}

// RangeLog lists commits reachable from head but not from base (base may be
// ""), newest first, up to limit.
func (r *Repo) RangeLog(base, head string, limit int) ([]CommitDetail, error) {
	st := r.Storer()
	defer st.Close()
	exclude := map[string]bool{}
	if base != "" {
		var err error
		if exclude, err = ancestors(st, base, ancestorCap); err != nil {
			return nil, err
		}
	}
	var out []CommitDetail
	err := walk(st, head, func(c *object.Commit) bool {
		if exclude[c.Hash.String()] {
			return true
		}
		out = append(out, detail(c))
		return len(out) < limit
	})
	return out, err
}
