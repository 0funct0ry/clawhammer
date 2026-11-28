// Package storage manages bare repositories on disk, the quarantine overlay
// store used while a push is being checked, and the per-Repository ref lock
// (SPEC §7.2, §7.4).
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/go-git/go-billy/v6/osfs"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/cache"
	gstorage "github.com/go-git/go-git/v6/storage"
	"github.com/go-git/go-git/v6/storage/filesystem"
)

// Repo is a bare repository at a fixed path. It is safe for concurrent use;
// ref updates must hold Lock.
type Repo struct {
	Path string
	lock *sync.Mutex
}

// Locker hands out one mutex per repository path (a single server process owns
// the on-disk repositories, §7.4).
type Locker struct{ m sync.Map }

// Open returns a handle for the bare repository at path.
func (l *Locker) Open(path string) *Repo {
	mu, _ := l.m.LoadOrStore(path, &sync.Mutex{})
	return &Repo{Path: path, lock: mu.(*sync.Mutex)}
}

// Lock takes the Repository's ref lock; the returned func releases it.
func (r *Repo) Lock() (unlock func()) {
	r.lock.Lock()
	return r.lock.Unlock
}

// Init creates an empty bare repository whose HEAD points at defaultBranch.
func Init(path, defaultBranch string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("repository path already exists")
	}
	_, err := git.PlainInit(path, true, git.WithDefaultBranch(plumbing.NewBranchReferenceName(defaultBranch)))
	return err
}

// Storer opens the repository's go-git storage. Callers share nothing: each call returns a
// fresh handle, which is cheap for the filesystem storer.
func (r *Repo) Storer() *filesystem.Storage {
	return filesystem.NewStorage(osfs.New(r.Path), cache.NewObjectLRUDefault())
}

// SetHead points HEAD at a branch.
func (r *Repo) SetHead(branch string) error {
	st := r.Storer()
	defer st.Close()
	return st.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName(branch)))
}

// DiskSize returns the total size in bytes of the repository directory.
func (r *Repo) DiskSize() int64 {
	var n int64
	_ = filepath.WalkDir(r.Path, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, e := d.Info(); e == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

var _ gstorage.Storer = (*filesystem.Storage)(nil)

// ErrRefMoved is returned by UpdateRef when the ref no longer holds the expected value.
var ErrRefMoved = fmt.Errorf("ref moved")

// UpdateRef moves ref from old to new with compare-and-swap under the Repository lock.
// old "" means the ref must not exist; new "" deletes it.
func (r *Repo) UpdateRef(ref, old, new string) error {
	defer r.Lock()()
	st := r.Storer()
	defer st.Close()
	name := plumbing.ReferenceName(ref)
	cur, err := st.Reference(name)
	switch {
	case err != nil && old != "":
		return ErrRefMoved
	case err == nil && (old == "" || cur.Hash().String() != old):
		return ErrRefMoved
	}
	if new == "" {
		return st.RemoveReference(name)
	}
	return st.SetReference(plumbing.NewHashReference(name, plumbing.NewHash(new)))
}

// ForceRef points ref at sha regardless of its current value, under the Repository lock.
func (r *Repo) ForceRef(ref, sha string) error {
	defer r.Lock()()
	st := r.Storer()
	defer st.Close()
	return st.SetReference(plumbing.NewHashReference(plumbing.ReferenceName(ref), plumbing.NewHash(sha)))
}
