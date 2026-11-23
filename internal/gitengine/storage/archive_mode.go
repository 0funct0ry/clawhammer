package storage

import (
	"errors"
	"io/fs"

	"github.com/go-git/go-git/v6/plumbing/filemode"
)

var errUnknownFormat = errors.New("unknown archive format")

// ErrUnknownArchiveFormat is returned for a format other than zip or tar.gz.
var ErrUnknownArchiveFormat = errUnknownFormat

func osMode(m filemode.FileMode) fs.FileMode {
	switch m {
	case filemode.Executable:
		return 0o755
	case filemode.Symlink:
		return fs.ModeSymlink | 0o777
	}
	return 0o644
}
