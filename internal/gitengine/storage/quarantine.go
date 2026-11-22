package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-billy/v6/osfs"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/cache"
	"github.com/go-git/go-git/v6/plumbing/storer"
	"github.com/go-git/go-git/v6/storage/filesystem"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Quarantine is a push-scoped object store layered over the main store (SPEC §7.4 step 3).
// Objects written through Storer land in objects/quarantine/<id>/ inside the
// Repository and are invisible to every other reader until Commit moves them
// into the main store. Reads see the quarantine first and the main store
// (through git alternates) second. Refs, config and shallow data are the main
// store's.
type Quarantine struct {
	repo *Repo
	dir  string
	q    *filesystem.Storage
	main *filesystem.Storage
}

// NewQuarantine creates an empty quarantine for one push.
func (r *Repo) NewQuarantine() (*Quarantine, error) {
	dir := filepath.Join(r.Path, "objects", "quarantine", domain.NewID())
	if err := os.MkdirAll(filepath.Join(dir, "objects", "pack"), 0o750); err != nil {
		return nil, err
	}
	q := filesystem.NewStorageWithOptions(osfs.New(dir), cache.NewObjectLRUDefault(),
		filesystem.Options{AlternatesFS: osfs.Default})
	if err := q.AddAlternate(r.Path); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return &Quarantine{repo: r, dir: dir, q: q, main: r.Storer()}, nil
}

// Discard deletes the quarantine and everything in it.
func (qn *Quarantine) Discard() {
	_ = qn.q.Close()
	_ = qn.main.Close()
	_ = os.RemoveAll(qn.dir)
}

// Commit moves the quarantined packs and loose objects into the main store and
// deletes the quarantine. Packs move before their indexes so a reader never
// sees an index without its pack.
func (qn *Quarantine) Commit() error {
	defer qn.Discard()
	_ = qn.q.Close()
	obj := filepath.Join(qn.dir, "objects")
	mainObj := filepath.Join(qn.repo.Path, "objects")
	packs, _ := filepath.Glob(filepath.Join(obj, "pack", "pack-*.pack"))
	for _, p := range packs {
		base := strings.TrimSuffix(p, ".pack")
		for _, ext := range []string{".pack", ".rev", ".idx"} {
			src := base + ext
			if _, err := os.Stat(src); err != nil {
				continue
			}
			if err := os.Rename(src, filepath.Join(mainObj, "pack", filepath.Base(src))); err != nil {
				return err
			}
		}
	}
	entries, _ := os.ReadDir(obj)
	for _, e := range entries {
		if !e.IsDir() || len(e.Name()) != 2 {
			continue
		}
		dst := filepath.Join(mainObj, e.Name())
		if err := os.MkdirAll(dst, 0o750); err != nil {
			return err
		}
		files, _ := os.ReadDir(filepath.Join(obj, e.Name()))
		for _, f := range files {
			if err := os.Rename(filepath.Join(obj, e.Name(), f.Name()), filepath.Join(dst, f.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// SweepStale removes quarantine directories left by a crashed server.
func (r *Repo) SweepStale() {
	_ = os.RemoveAll(filepath.Join(r.Path, "objects", "quarantine"))
}

// Storer returns the overlay: object writes go to the quarantine, reads fall
// through to the main store, everything else is the main store's.
func (qn *Quarantine) Storer() *Overlay { return &Overlay{Storage: qn.main, q: qn.q} }

// Overlay is a go-git storer whose object storage is a Quarantine.
type Overlay struct {
	*filesystem.Storage
	q *filesystem.Storage
}

func (o *Overlay) RawObjectWriter(t plumbing.ObjectType, sz int64) (io.WriteCloser, error) {
	return o.q.RawObjectWriter(t, sz)
}
func (o *Overlay) NewEncodedObject() plumbing.EncodedObject { return o.q.NewEncodedObject() }
func (o *Overlay) SetEncodedObject(e plumbing.EncodedObject) (plumbing.Hash, error) {
	return o.q.SetEncodedObject(e)
}
func (o *Overlay) EncodedObject(t plumbing.ObjectType, h plumbing.Hash) (plumbing.EncodedObject, error) {
	return o.q.EncodedObject(t, h)
}
func (o *Overlay) IterEncodedObjects(t plumbing.ObjectType) (storer.EncodedObjectIter, error) {
	return o.q.IterEncodedObjects(t)
}
func (o *Overlay) HasEncodedObject(h plumbing.Hash) error { return o.q.HasEncodedObject(h) }
func (o *Overlay) EncodedObjectSize(h plumbing.Hash) (int64, error) {
	return o.q.EncodedObjectSize(h)
}
func (o *Overlay) AddAlternate(remote string) error        { return o.q.AddAlternate(remote) }
func (o *Overlay) PackfileWriter() (io.WriteCloser, error) { return o.q.PackfileWriter() }

// InQuarantine reports whether an object exists in the quarantine itself (not
// the main store behind it).
func (qn *Quarantine) InQuarantine(h plumbing.Hash) bool {
	if _, err := os.Stat(filepath.Join(qn.dir, "objects", h.String()[:2], h.String()[2:])); err == nil {
		return true
	}
	return qn.q.HasEncodedObject(h) == nil && qn.main.HasEncodedObject(h) != nil
}

// ErrMissing is returned by Connectivity when an object reachable from a new tip is absent.
var ErrMissing = errors.New("missing object")

func missing(h plumbing.Hash) error { return fmt.Errorf("%w: %s", ErrMissing, h) }

// SwitchToMain makes the overlay read and write the main store only. It is
// used after Commit, when the quarantined objects have moved there.
func (o *Overlay) SwitchToMain(main *filesystem.Storage) { o.q = main }
