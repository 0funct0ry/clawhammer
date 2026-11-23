package merge

import (
	"bytes"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/storer"
)

// Signature identifies a commit author or committer.
type Signature struct {
	Name, Email string
	When        time.Time
}

func (s Signature) sig() object.Signature {
	return object.Signature{Name: s.Name, Email: s.Email, When: s.When}
}

// entry is a non-directory tree entry.
type entry struct {
	Mode filemode.FileMode
	Hash plumbing.Hash
}

type flat map[string]entry

// memOverlay keeps written objects in memory and reads through to the base store, so
// mergeability checks never write to the repository (§9.3 "entirely in memory").
type memOverlay struct {
	storer.EncodedObjectStorer
	mem map[plumbing.Hash]plumbing.EncodedObject
}

// InMemory wraps st so every object written by the engine stays in memory.
func InMemory(st storer.EncodedObjectStorer) storer.EncodedObjectStorer {
	return &memOverlay{EncodedObjectStorer: st, mem: map[plumbing.Hash]plumbing.EncodedObject{}}
}

func (m *memOverlay) NewEncodedObject() plumbing.EncodedObject { return &plumbing.MemoryObject{} }

func (m *memOverlay) SetEncodedObject(o plumbing.EncodedObject) (plumbing.Hash, error) {
	m.mem[o.Hash()] = o
	return o.Hash(), nil
}

func (m *memOverlay) EncodedObject(t plumbing.ObjectType, h plumbing.Hash) (plumbing.EncodedObject, error) {
	if o, ok := m.mem[h]; ok {
		if t == plumbing.AnyObject || o.Type() == t {
			return o, nil
		}
		return nil, plumbing.ErrObjectNotFound
	}
	return m.EncodedObjectStorer.EncodedObject(t, h)
}

func (m *memOverlay) HasEncodedObject(h plumbing.Hash) error {
	if _, ok := m.mem[h]; ok {
		return nil
	}
	return m.EncodedObjectStorer.HasEncodedObject(h)
}

func readBlob(st storer.EncodedObjectStorer, h plumbing.Hash) ([]byte, error) {
	o, err := st.EncodedObject(plumbing.BlobObject, h)
	if err != nil {
		return nil, err
	}
	r, err := o.Reader()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func writeBlob(st storer.EncodedObjectStorer, data []byte) (plumbing.Hash, error) {
	o := st.NewEncodedObject()
	o.SetType(plumbing.BlobObject)
	w, err := o.Writer()
	if err != nil {
		return plumbing.ZeroHash, err
	}
	if _, err := io.Copy(w, bytes.NewReader(data)); err != nil {
		return plumbing.ZeroHash, err
	}
	if err := w.Close(); err != nil {
		return plumbing.ZeroHash, err
	}
	return st.SetEncodedObject(o)
}

// flatten lists every non-directory entry of a tree by full path.
func flatten(st storer.EncodedObjectStorer, tree plumbing.Hash) (flat, error) {
	out := flat{}
	t, err := object.GetTree(st, tree)
	if err != nil {
		return nil, err
	}
	w := object.NewTreeWalker(t, true, nil)
	defer w.Close()
	for {
		name, e, err := w.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if e.Mode == filemode.Dir {
			continue
		}
		out[name] = entry{Mode: e.Mode, Hash: e.Hash}
	}
	return out, nil
}

type node struct {
	files map[string]entry
	dirs  map[string]*node
}

func newNode() *node { return &node{files: map[string]entry{}, dirs: map[string]*node{}} }

func writeTree(st storer.EncodedObjectStorer, f flat) (plumbing.Hash, error) {
	root := newNode()
	for p, e := range f {
		parts := strings.Split(p, "/")
		n := root
		for _, d := range parts[:len(parts)-1] {
			c := n.dirs[d]
			if c == nil {
				c = newNode()
				n.dirs[d] = c
			}
			n = c
		}
		n.files[parts[len(parts)-1]] = e
	}
	return writeNode(st, root)
}

func writeNode(st storer.EncodedObjectStorer, n *node) (plumbing.Hash, error) {
	t := &object.Tree{}
	for name, e := range n.files {
		t.Entries = append(t.Entries, object.TreeEntry{Name: name, Mode: e.Mode, Hash: e.Hash})
	}
	for name, c := range n.dirs {
		h, err := writeNode(st, c)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		t.Entries = append(t.Entries, object.TreeEntry{Name: name, Mode: filemode.Dir, Hash: h})
	}
	key := func(e object.TreeEntry) string {
		if e.Mode == filemode.Dir {
			return e.Name + "/"
		}
		return e.Name
	}
	sort.Slice(t.Entries, func(i, j int) bool { return key(t.Entries[i]) < key(t.Entries[j]) })
	o := st.NewEncodedObject()
	if err := t.Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return st.SetEncodedObject(o)
}

func writeCommit(st storer.EncodedObjectStorer, tree plumbing.Hash, parents []plumbing.Hash, author, committer Signature, msg string) (plumbing.Hash, error) {
	c := &object.Commit{Author: author.sig(), Committer: committer.sig(), Message: msg, TreeHash: tree, ParentHashes: parents}
	o := st.NewEncodedObject()
	if err := c.Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return st.SetEncodedObject(o)
}
