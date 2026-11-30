// Package ci holds the transport-agnostic halves of Artifacts and caches (M14 §5, §6): selecting
// files out of a container (or work directory) with Go globs and streaming them as tar → zstd,
// and restoring such streams. Nothing here needs a tar binary or the Docker API directly.
package ci

import (
	"archive/tar"
	"context"
	"errors"
	"io"
	"path"
	"strings"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/glob"
)

// Workspace is the Job's working directory inside the container.
const Workspace = "/workspace"

// ArchiveFunc returns the tar stream of a container path (docker GET /containers/{id}/archive).
// Entry names are relative to the parent of the requested path. A missing path returns ErrNoPath.
type ArchiveFunc func(ctx context.Context, containerPath string) (io.ReadCloser, error)

// ErrNoPath means the requested path does not exist.
var ErrNoPath = errors.New("ci: no such path")

// ErrLimit is returned when the stream exceeds its byte limit.
var ErrLimit = errors.New("ci: size limit exceeded")

// NameMode selects how entry names are written.
type NameMode int

const (
	// RelWorkspace names entries relative to /workspace (outside paths lose their leading "/"). Artifacts.
	RelWorkspace NameMode = iota
	// Absolute names entries by their absolute container path without the leading "/". Caches.
	Absolute
)

// Result describes a finished collection.
type Result struct {
	Files int   // regular files and symlinks written
	Bytes int64 // compressed bytes written
}

// hasMeta reports whether a path segment contains glob syntax.
func hasMeta(s string) bool { return strings.ContainsAny(s, `*?[]{}\`) }

// Absolutize resolves a pattern against /workspace.
func Absolutize(pattern string) string {
	if strings.HasPrefix(pattern, "/") {
		return path.Clean(pattern)
	}
	return path.Join(Workspace, pattern)
}

// LiteralPrefix returns the longest glob-free directory prefix of an absolute pattern: the
// path to fetch. A pattern with no glob syntax at all returns itself.
func LiteralPrefix(abs string) string {
	segs := strings.Split(strings.TrimPrefix(abs, "/"), "/")
	var keep []string
	for _, s := range segs {
		if hasMeta(s) {
			break
		}
		keep = append(keep, s)
	}
	return "/" + strings.Join(keep, "/")
}

// matches reports whether entry (absolute path) is selected by pattern (absolute): the path
// matches, or one of its ancestor directories does (a pattern naming a directory takes its contents).
func matches(pattern, abs string) bool {
	for p := abs; p != "/" && p != "."; p = path.Dir(p) {
		if glob.Match(pattern, p) {
			return true
		}
	}
	return false
}

type countWriter struct {
	w     io.Writer
	n     int64
	limit int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	if c.limit > 0 && c.n+int64(len(p)) > c.limit {
		return 0, ErrLimit
	}
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// Collect writes the entries selected by patterns as tar → zstd to dst. limit (> 0) caps the
// compressed size and aborts with ErrLimit. Overlapping patterns never duplicate an entry.
// With no match it returns Files == 0 and writes a valid empty archive.
func Collect(ctx context.Context, fetch ArchiveFunc, patterns []string, mode NameMode, limit int64, dst io.Writer) (Result, error) {
	cw := &countWriter{w: dst, limit: limit}
	zw, err := zstd.NewWriter(cw, zstd.WithEncoderConcurrency(1))
	if err != nil {
		return Result{}, err
	}
	tw := tar.NewWriter(zw)
	seen := map[string]bool{}
	var files int
	var abs []string
	for _, p := range patterns {
		abs = append(abs, Absolutize(p))
	}
	for _, pat := range abs {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		base := LiteralPrefix(pat)
		rc, err := fetch(ctx, base)
		if errors.Is(err, ErrNoPath) {
			continue
		}
		if err != nil {
			return Result{}, err
		}
		n, err := copyMatching(rc, path.Dir(base), pat, mode, seen, tw)
		rc.Close()
		files += n
		if err != nil {
			return Result{}, err
		}
	}
	if err := tw.Close(); err != nil {
		return Result{}, err
	}
	if err := zw.Close(); err != nil {
		return Result{}, err
	}
	return Result{Files: files, Bytes: cw.n}, nil
}

func copyMatching(src io.Reader, parent, pattern string, mode NameMode, seen map[string]bool, tw *tar.Writer) (int, error) {
	tr := tar.NewReader(src)
	files := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return files, err
		}
		full := path.Join(parent, strings.TrimPrefix(h.Name, "/"))
		if !matches(pattern, full) || seen[full] {
			continue
		}
		name := strings.TrimPrefix(full, "/")
		if mode == RelWorkspace && strings.HasPrefix(full, Workspace+"/") {
			name = strings.TrimPrefix(full, Workspace+"/")
		}
		if name == "" || name == "." {
			continue
		}
		switch h.Typeflag {
		case tar.TypeReg, tar.TypeSymlink, tar.TypeDir:
		default:
			continue // devices, fifos, hard links are not stored
		}
		seen[full] = true
		nh := *h
		nh.Name, nh.Uname, nh.Gname = name, "", ""
		if h.Typeflag == tar.TypeDir {
			nh.Name += "/"
		}
		if err := tw.WriteHeader(&nh); err != nil {
			return files, err
		}
		if h.Typeflag == tar.TypeReg {
			if _, err := io.Copy(tw, tr); err != nil {
				return files, err
			}
		}
		if h.Typeflag != tar.TypeDir {
			files++
		}
	}
}

// Decompress returns the tar stream inside a tar.zst object.
func Decompress(r io.Reader) (io.ReadCloser, error) {
	zr, err := zstd.NewReader(r)
	if err != nil {
		return nil, err
	}
	return zr.IOReadCloser(), nil
}

// Report limits (M15).
const (
	MaxReportFiles = 20
	MaxReportFile  = 20 << 20
	MaxReportTotal = 50 << 20
)

// RawFile is one file read out of an archive.
type RawFile struct {
	Path string // path relative to /workspace when inside it, else absolute
	Data []byte
}

// CollectFiles reads regular files selected by patterns (globs allowed) as raw bytes, applying the
// report limits. Files over a limit are skipped and described in notices. missing lists patterns
// without glob syntax that matched nothing.
func CollectFiles(ctx context.Context, fetch ArchiveFunc, patterns []string) (files []RawFile, notices, missing []string, err error) {
	seen := map[string]bool{}
	var total int64
	for _, pat := range patterns {
		abs := Absolutize(pat)
		base := LiteralPrefix(abs)
		rc, ferr := fetch(ctx, base)
		if errors.Is(ferr, ErrNoPath) {
			if !hasMeta(pat) {
				missing = append(missing, pat)
			}
			continue
		}
		if ferr != nil {
			return files, notices, missing, ferr
		}
		before := len(files)
		tr := tar.NewReader(rc)
		for {
			h, terr := tr.Next()
			if terr != nil {
				break
			}
			full := path.Join(path.Dir(base), strings.TrimPrefix(h.Name, "/"))
			if h.Typeflag != tar.TypeReg || !matches(abs, full) || seen[full] {
				continue
			}
			rel := full
			if strings.HasPrefix(full, Workspace+"/") {
				rel = strings.TrimPrefix(full, Workspace+"/")
			}
			switch {
			case len(files) >= MaxReportFiles:
				notices = append(notices, "report "+rel+": skipped, more than 20 report files")
				continue
			case h.Size > MaxReportFile:
				notices = append(notices, "report "+rel+": skipped, larger than 20 MiB")
				continue
			case total+h.Size > MaxReportTotal:
				notices = append(notices, "report "+rel+": skipped, 50 MiB per Job exceeded")
				continue
			}
			data, rerr := io.ReadAll(io.LimitReader(tr, MaxReportFile+1))
			if rerr != nil || len(data) > MaxReportFile {
				continue
			}
			seen[full] = true
			total += int64(len(data))
			files = append(files, RawFile{Path: rel, Data: data})
		}
		rc.Close()
		if len(files) == before && !hasMeta(pat) {
			missing = append(missing, pat)
		}
	}
	return files, notices, missing, nil
}
