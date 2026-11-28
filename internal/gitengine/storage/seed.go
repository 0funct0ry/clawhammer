package storage

import (
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/storage/filesystem"
)

// Seed writes a single root commit containing the given flat files to branch
// (used for "initialise with README / .gitignore / license / AGENTS.md").
func (r *Repo) Seed(branch string, files map[string]string, name, email, message string, when time.Time) (string, error) {
	st := r.Storer()
	defer st.Close()
	th, err := seedTree(st, files, "")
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

// seedTree writes the tree for every file under prefix, recursing into directories.
func seedTree(st *filesystem.Storage, files map[string]string, prefix string) (plumbing.Hash, error) {
	leaves := map[string]string{}
	dirs := map[string]bool{}
	for n, c := range files {
		rest := strings.TrimPrefix(n, prefix)
		if !strings.HasPrefix(n, prefix) || rest == "" {
			continue
		}
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			dirs[rest[:i]] = true
		} else {
			leaves[rest] = c
		}
	}
	var entries []object.TreeEntry
	for n, c := range leaves {
		o := st.NewEncodedObject()
		o.SetType(plumbing.BlobObject)
		w, err := o.Writer()
		if err != nil {
			return plumbing.ZeroHash, err
		}
		if _, err := w.Write([]byte(c)); err != nil {
			return plumbing.ZeroHash, err
		}
		_ = w.Close()
		h, err := st.SetEncodedObject(o)
		if err != nil {
			return plumbing.ZeroHash, err
		}
		entries = append(entries, object.TreeEntry{Name: n, Mode: filemode.Regular, Hash: h})
	}
	for d := range dirs {
		h, err := seedTree(st, files, prefix+d+"/")
		if err != nil {
			return plumbing.ZeroHash, err
		}
		entries = append(entries, object.TreeEntry{Name: d, Mode: filemode.Dir, Hash: h})
	}
	// Git orders tree entries by name, with directories compared as "name/".
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i].Name, entries[j].Name
		if entries[i].Mode == filemode.Dir {
			a += "/"
		}
		if entries[j].Mode == filemode.Dir {
			b += "/"
		}
		return a < b
	})
	tree := &object.Tree{Entries: entries}
	to := st.NewEncodedObject()
	if err := tree.Encode(to); err != nil {
		return plumbing.ZeroHash, err
	}
	return st.SetEncodedObject(to)
}
