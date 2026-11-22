package storage

import (
	"sort"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Seed writes a single root commit containing the given flat files to branch
// (used for "initialise with README / .gitignore / license / AGENTS.md").
func (r *Repo) Seed(branch string, files map[string]string, name, email, message string, when time.Time) (string, error) {
	st := r.Storer()
	defer st.Close()
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	tree := &object.Tree{}
	for _, n := range names {
		o := st.NewEncodedObject()
		o.SetType(plumbing.BlobObject)
		w, err := o.Writer()
		if err != nil {
			return "", err
		}
		if _, err := w.Write([]byte(files[n])); err != nil {
			return "", err
		}
		_ = w.Close()
		h, err := st.SetEncodedObject(o)
		if err != nil {
			return "", err
		}
		tree.Entries = append(tree.Entries, object.TreeEntry{Name: n, Mode: filemode.Regular, Hash: h})
	}
	to := st.NewEncodedObject()
	if err := tree.Encode(to); err != nil {
		return "", err
	}
	th, err := st.SetEncodedObject(to)
	if err != nil {
		return "", err
	}
	sig := object.Signature{Name: name, Email: email, When: when}
	c := &object.Commit{Author: sig, Committer: sig, Message: message, TreeHash: th}
	co := st.NewEncodedObject()
	if err := c.Encode(co); err != nil {
		return "", err
	}
	ch, err := st.SetEncodedObject(co)
	if err != nil {
		return "", err
	}
	if err := st.SetReference(plumbing.NewHashReference(plumbing.NewBranchReferenceName(branch), ch)); err != nil {
		return "", err
	}
	return ch.String(), nil
}
