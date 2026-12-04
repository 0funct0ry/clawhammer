// Package archive builds, caches and serves source archives (SPEC §7.2, M17 R5).
//
// An archive is keyed by (repo, tree SHA, format, prefix hash), so two refs with one tree share
// bytes. Output is byte-deterministic for a cache entry: the tree is walked in path order, entry
// times are the committer time of the commit that first built the entry, and gzip carries no name
// or mtime. Builds stream (tree walk -> zip/tar -> gzip -> blob store) and never buffer the archive.
package archive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Formats.
const (
	Zip   = gitengine.ArchiveZip
	TarGz = gitengine.ArchiveTarGz
)

// Defaults for the archives.* config keys.
const (
	DefaultMaxSize       = int64(1) << 30
	DefaultMaxConcurrent = 2
	DefaultRetention     = 30 * 24 * time.Hour
	BuildTimeout         = 5 * time.Minute
	WaitTimeout          = 30 * time.Second
)

// Service builds and caches archives.
type Service struct {
	Engine        *gitengine.Engine
	Store         *store.Store
	Blobs         blob.Store
	MaxSize       int64
	MaxConcurrent int
	Retention     time.Duration
	Now           func() time.Time
	// Wait overrides WaitTimeout (tests).
	Wait time.Duration

	mu      sync.Mutex
	flights map[string]*flight
	sem     chan struct{}
}

type flight struct {
	done chan struct{}
	row  *store.ArchiveRow
	err  error
}

// New returns an archive service with default limits.
func New(e *gitengine.Engine, st *store.Store, b blob.Store) *Service {
	return &Service{Engine: e, Store: st, Blobs: b, MaxSize: DefaultMaxSize, MaxConcurrent: DefaultMaxConcurrent,
		Retention: DefaultRetention, Now: time.Now}
}

// Target is a resolved archive source.
type Target struct {
	SHA    string // commit
	Name   string // tag without one leading v, branch with / -> -, or 12-char sha
	Kind   string // tag|branch|commit
	Prefix string // top-level directory: <repo>-<name>
}

// Filename is the download name for a format.
func (t Target) Filename(format string) string { return t.Prefix + "." + format }

// Immutable reports whether the bytes can never change for this ref (tags and SHAs).
func (t Target) Immutable() bool { return t.Kind != "branch" }

// Resolve maps ref (extension already stripped) to a Target: tag first, then branch, then full SHA.
func (s *Service) Resolve(r *domain.Repo, ref string) (Target, error) {
	ref = strings.Trim(strings.TrimPrefix(ref, "refs/"), "/")
	ref = strings.TrimPrefix(ref, "tags/")
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	nf := domain.Err(domain.ErrNotFound, "repo.ref_not_found", "that tag, branch or commit does not exist")
	if ref == "" {
		return Target{}, nf
	}
	if sha, kind, err := rd.ResolveRev("refs/tags/" + ref); err == nil && kind == "tag" {
		name := strings.TrimPrefix(ref, "v")
		return Target{SHA: sha, Name: name, Kind: "tag", Prefix: r.Name + "-" + name}, nil
	}
	if sha, kind, err := rd.ResolveRev("refs/heads/" + ref); err == nil && kind == "branch" {
		name := strings.ReplaceAll(ref, "/", "-")
		return Target{SHA: sha, Name: name, Kind: "branch", Prefix: r.Name + "-" + name}, nil
	}
	if len(ref) == 40 {
		if sha, kind, err := rd.ResolveRev(ref); err == nil && kind == "commit" {
			return Target{SHA: sha, Name: sha[:12], Kind: "commit", Prefix: r.Name + "-" + sha[:12]}, nil
		}
	}
	return Target{}, nf
}

func prefixHash(prefix string) string {
	h := sha256.Sum256([]byte(prefix))
	return hex.EncodeToString(h[:8])
}

func blobKey(repoID, tree, phash, format string) string {
	ext := "zip"
	if format == TarGz {
		ext = "tar.gz"
	}
	return "archives/" + repoID + "/" + tree + "/" + phash + "." + ext
}

type countWriter struct {
	w   io.Writer
	h   interface{ Write([]byte) (int, error) }
	n   int64
	max int64
}

var errTooLarge = errors.New("archive too large")

func (c *countWriter) Write(p []byte) (int, error) {
	if c.max > 0 && c.n+int64(len(p)) > c.max {
		return 0, errTooLarge
	}
	n, err := c.w.Write(p)
	c.n += int64(n)
	_, _ = c.h.Write(p[:n])
	return n, err
}

// Ensure returns the cache entry for the target, building it when absent. pin keeps the entry
// from eviction (published Releases).
func (s *Service) Ensure(ctx context.Context, r *domain.Repo, t Target, format string, pin bool) (*store.ArchiveRow, error) {
	if format != Zip && format != TarGz {
		return nil, domain.Err(domain.ErrInvalid, "archive.format", "archive format must be zip or tar.gz")
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	tree, err := rd.TreeOf(t.SHA)
	if err != nil {
		return nil, domain.Err(domain.ErrNotFound, "repo.ref_not_found", "commit not found")
	}
	ph := prefixHash(t.Prefix)
	q := s.Store.Q()
	if row, err := q.ArchiveGet(ctx, r.ID, tree, format, ph); err == nil {
		if _, serr := s.Blobs.Stat(ctx, row.BlobKey); serr == nil {
			_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.ArchiveTouch(ctx, r.ID, tree, format, ph, pin, s.Now()) })
			return row, nil
		}
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.ArchiveDelete(ctx, r.ID, tree, format, ph) })
	}
	key := r.ID + "/" + tree + "/" + format + "/" + ph
	s.mu.Lock()
	if s.flights == nil {
		s.flights = map[string]*flight{}
		n := s.MaxConcurrent
		if n < 1 {
			n = DefaultMaxConcurrent
		}
		s.sem = make(chan struct{}, n)
	}
	if f, ok := s.flights[key]; ok {
		s.mu.Unlock()
		select {
		case <-f.done:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if f.err != nil {
			return nil, f.err
		}
		if pin {
			_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.ArchiveTouch(ctx, r.ID, tree, format, ph, true, s.Now()) })
		}
		return f.row, nil
	}
	f := &flight{done: make(chan struct{})}
	s.flights[key] = f
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.flights, key)
		s.mu.Unlock()
		close(f.done)
	}()
	f.row, f.err = s.build(ctx, r, rd, t, tree, format, ph, pin)
	return f.row, f.err
}

func (s *Service) build(ctx context.Context, r *domain.Repo, rd *gitengine.Reader, t Target, tree, format, ph string, pin bool) (*store.ArchiveRow, error) {
	wait := s.Wait
	if wait == 0 {
		wait = WaitTimeout
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-time.After(wait):
		return nil, domain.Err(domain.ErrUnavailable, "archive.busy", "too many archives are being built; retry shortly")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	bctx, cancel := context.WithTimeout(ctx, BuildTimeout)
	defer cancel()
	key := blobKey(r.ID, tree, ph, format)
	pr, pw := io.Pipe()
	h := sha256.New()
	cw := &countWriter{w: pw, h: h, max: s.MaxSize}
	go func() {
		err := rd.Archive(t.SHA, t.Prefix, format, cw)
		_ = pw.CloseWithError(err)
	}()
	size, err := s.Blobs.PutStream(bctx, key, pr, -1)
	_ = pr.CloseWithError(err)
	if err != nil {
		_ = s.Blobs.Delete(context.Background(), key)
		if errors.Is(err, errTooLarge) || cw.n >= s.MaxSize && s.MaxSize > 0 {
			return nil, domain.Err(domain.ErrTooLarge, "archive.too_large", "the archive exceeds the size limit")
		}
		return nil, err
	}
	row := &store.ArchiveRow{RepoID: r.ID, TreeSHA: tree, Format: format, PrefixHash: ph, BlobKey: key, Size: size,
		SHA256: hex.EncodeToString(h.Sum(nil)), Pinned: pin}
	err = s.Store.Tx(ctx, func(q *store.Q) error { return q.ArchivePut(ctx, row, s.Now()) })
	if store.IsUniqueViolation(err) { // another process won; use its row
		return s.Store.Q().ArchiveGet(ctx, r.ID, tree, format, ph)
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

// Sweep deletes unpinned entries unused for the retention period.
func (s *Service) Sweep(ctx context.Context) (int, error) {
	cutoff := s.Now().Add(-s.Retention)
	rows, err := s.Store.Q().ArchivesUnusedSince(ctx, cutoff, 200)
	if err != nil {
		return 0, err
	}
	for _, a := range rows {
		_ = s.Blobs.Delete(ctx, a.BlobKey)
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.ArchiveDelete(ctx, a.RepoID, a.TreeSHA, a.Format, a.PrefixHash) }); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}
