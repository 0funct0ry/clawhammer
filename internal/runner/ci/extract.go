package ci

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"
)

// maxExtractBytes bounds one artifact's extracted size (zip-bomb guard).
const maxExtractBytes = 8 << 30

// ExtractTarZstd extracts a tar.zst into dir. It refuses (and stops at) any entry that could
// write outside dir: absolute names, "..", symlinks whose target leaves dir, and entries that
// would be written through an existing symlink. Only regular files, directories and in-tree
// symlinks are created; modes are masked to 0755/0644.
func ExtractTarZstd(r io.Reader, dir string) (files int, err error) {
	return ExtractTarZstdFiltered(r, dir, nil)
}

// ExtractTarZstdFiltered is ExtractTarZstd that only extracts entries for which keep(name) is true
// (nil keeps everything); the safety checks still apply to every extracted entry.
func ExtractTarZstdFiltered(r io.Reader, dir string, keep func(name string) bool) (files int, err error) {
	zr, err := zstd.NewReader(r)
	if err != nil {
		return 0, err
	}
	defer zr.Close()
	root, err := filepath.Abs(dir)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return 0, err
	}
	tr := tar.NewReader(zr)
	var total int64
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return files, err
		}
		name := h.Name
		clean := path.Clean(name)
		if name == "" || path.IsAbs(name) || filepath.IsAbs(name) || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(name, "\\") && filepath.Separator == '\\' {
			return files, fmt.Errorf("unsafe path in archive: %q", name)
		}
		if clean == "." || (keep != nil && !keep(clean)) {
			continue
		}
		dst := filepath.Join(root, filepath.FromSlash(clean))
		if err := noSymlinkParents(root, dst); err != nil {
			return files, fmt.Errorf("unsafe path in archive: %q: %w", name, err)
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return files, err
			}
		case tar.TypeReg:
			total += h.Size
			if total > maxExtractBytes {
				return files, errors.New("archive is too large")
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return files, err
			}
			if fi, err := os.Lstat(dst); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				return files, fmt.Errorf("refusing to write through symlink %q", name)
			}
			mode := os.FileMode(0o644)
			if h.Mode&0o111 != 0 {
				mode = 0o755
			}
			f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
			if err != nil {
				return files, err
			}
			if _, err := io.Copy(f, io.LimitReader(tr, h.Size)); err != nil {
				f.Close()
				return files, err
			}
			if err := f.Close(); err != nil {
				return files, err
			}
			files++
		case tar.TypeSymlink:
			target := h.Linkname
			resolved := target
			if !path.IsAbs(target) {
				resolved = path.Join(path.Dir(clean), target)
			}
			if path.IsAbs(target) || resolved == ".." || strings.HasPrefix(resolved, "../") {
				return files, fmt.Errorf("symlink %q escapes the output directory", name)
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return files, err
			}
			_ = os.Remove(dst)
			if err := os.Symlink(target, dst); err != nil {
				return files, err
			}
			files++
		default:
			// devices, fifos and hard links are skipped
		}
	}
}

// noSymlinkParents fails when an existing parent of dst (below root) is a symlink.
func noSymlinkParents(root, dst string) error {
	rel, err := filepath.Rel(root, filepath.Dir(dst))
	if err != nil || strings.HasPrefix(rel, "..") {
		return errors.New("outside the output directory")
	}
	cur := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "." || part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%q is a symlink", part)
		}
	}
	return nil
}
