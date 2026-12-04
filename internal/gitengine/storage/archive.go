package storage

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// ArchiveFormats are the formats Archive writes.
const (
	ArchiveZip   = "zip"
	ArchiveTarGz = "tar.gz"
)

// Archive writes the tree of commit to w as a zip or tar.gz, every entry under prefix/.
// Symlinks are kept as symlinks (tar) or small files holding the target (zip); submodules
// are skipped. Entry times are the commit time, so the output is reproducible.
func (r *Repo) Archive(commit, prefix, format string, w io.Writer) error {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return ErrRevNotFound
	}
	t, err := c.Tree()
	if err != nil {
		return err
	}
	when := c.Committer.When
	if when.IsZero() {
		when = time.Unix(0, 0)
	}
	prefix = strings.Trim(prefix, "/")
	if prefix != "" {
		prefix += "/"
	}

	var add func(name string, e object.TreeEntry, b *object.Blob) error
	var addDir func(name string) error
	var closeFn func() error
	switch format {
	case ArchiveZip:
		zw := zip.NewWriter(w)
		closeFn = zw.Close
		add = func(name string, e object.TreeEntry, b *object.Blob) error {
			h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: when}
			h.SetMode(osMode(e.Mode))
			fw, err := zw.CreateHeader(h)
			if err != nil {
				return err
			}
			return copyBlob(fw, b)
		}
		addDir = func(name string) error {
			h := &zip.FileHeader{Name: name, Method: zip.Store, Modified: when}
			h.SetMode(fs.ModeDir | 0o755)
			_, err := zw.CreateHeader(h)
			return err
		}
	case ArchiveTarGz:
		gz := gzip.NewWriter(w) // zero Header: no name, no mtime
		tw := tar.NewWriter(gz)
		closeFn = func() error {
			if err := tw.Close(); err != nil {
				return err
			}
			return gz.Close()
		}
		add = func(name string, e object.TreeEntry, b *object.Blob) error {
			h := &tar.Header{Name: name, ModTime: when.Truncate(time.Second), Mode: int64(osMode(e.Mode).Perm()), Format: tar.FormatPAX}
			if e.Mode == filemode.Symlink {
				rd, err := b.Reader()
				if err != nil {
					return err
				}
				defer rd.Close()
				target, err := io.ReadAll(rd)
				if err != nil {
					return err
				}
				h.Typeflag, h.Linkname = tar.TypeSymlink, string(target)
				return tw.WriteHeader(h)
			}
			h.Typeflag, h.Size = tar.TypeReg, b.Size
			if err := tw.WriteHeader(h); err != nil {
				return err
			}
			return copyBlob(tw, b)
		}
		addDir = func(name string) error {
			return tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeDir, Mode: 0o755, ModTime: when.Truncate(time.Second), Format: tar.FormatPAX})
		}
	default:
		return errUnknownFormat
	}

	// Collect entries and write them sorted by path: the output is byte-deterministic.
	type ent struct {
		name string
		e    object.TreeEntry
	}
	var ents []ent
	walker := object.NewTreeWalker(t, true, nil)
	for {
		name, e, err := walker.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			walker.Close()
			return err
		}
		if e.Mode == filemode.Dir {
			continue
		}
		ents = append(ents, ent{name, e})
	}
	walker.Close()
	sort.Slice(ents, func(i, j int) bool { return ents[i].name < ents[j].name })
	for _, en := range ents {
		if en.e.Mode == filemode.Submodule {
			// a submodule becomes an empty directory
			if err := addDir(prefix + en.name + "/"); err != nil {
				return err
			}
			continue
		}
		b, err := object.GetBlob(st, en.e.Hash)
		if err != nil {
			return err
		}
		if err := add(prefix+en.name, en.e, b); err != nil {
			return err
		}
	}
	return closeFn()
}

func copyBlob(w io.Writer, b *object.Blob) error {
	rd, err := b.Reader()
	if err != nil {
		return err
	}
	defer rd.Close()
	_, err = io.Copy(w, rd)
	return err
}

// TreeOf returns the tree SHA of a commit (the archive cache key).
func (r *Repo) TreeOf(commit string) (string, error) {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return "", ErrRevNotFound
	}
	return c.TreeHash.String(), nil
}

// CommitTime returns a commit's committer time.
func (r *Repo) CommitTime(commit string) (time.Time, error) {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return time.Time{}, ErrRevNotFound
	}
	return c.Committer.When, nil
}
