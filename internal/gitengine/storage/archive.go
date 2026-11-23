package storage

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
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
	case ArchiveTarGz:
		gz := gzip.NewWriter(w)
		gz.ModTime = when
		tw := tar.NewWriter(gz)
		closeFn = func() error {
			if err := tw.Close(); err != nil {
				return err
			}
			return gz.Close()
		}
		add = func(name string, e object.TreeEntry, b *object.Blob) error {
			h := &tar.Header{Name: name, ModTime: when, Mode: int64(osMode(e.Mode).Perm()), Format: tar.FormatPAX}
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
	default:
		return errUnknownFormat
	}

	walker := object.NewTreeWalker(t, true, nil)
	defer walker.Close()
	for {
		name, e, err := walker.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if e.Mode == filemode.Dir || e.Mode == filemode.Submodule {
			continue
		}
		b, err := object.GetBlob(st, e.Hash)
		if err != nil {
			return err
		}
		if err := add(prefix+name, e, b); err != nil {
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
