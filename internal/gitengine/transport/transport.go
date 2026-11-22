// Package transport implements the upload-pack and receive-pack drivers shared
// by smart HTTP and SSH (SPEC §7.3, §7.4). There are no hooks and no
// subprocesses: a push is one in-process pipeline over go-git's protocol code.
package transport

import (
	"context"
	"errors"
	"fmt"
	"io"

	gt "github.com/go-git/go-git/v6/plumbing/transport"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

// Service names on the wire.
const (
	UploadPackService  = "git-upload-pack"
	ReceivePackService = "git-receive-pack"
)

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// Advertise writes the smart-HTTP reference advertisement for a service.
// gitProtocol is the client's Git-Protocol header. go-git's v0/v1 upload-pack
// does not implement deepen, so fetch honours protocol v2 (a deviation from
// SPEC §7.2, recorded as Q-M3-4); receive-pack always falls back to v0.
func Advertise(ctx context.Context, repo *storage.Repo, service, gitProtocol string, w io.Writer) error {
	st := repo.Storer()
	defer st.Close() // every Storer holds file handles; never leak them per request
	switch service {
	case UploadPackService:
		return gt.UploadPack(ctx, st, nil, nopCloser{w}, &gt.UploadPackRequest{GitProtocol: gitProtocol, AdvertiseRefs: true, StatelessRPC: true})
	case ReceivePackService:
		return gt.ReceivePack(ctx, st, nil, nopCloser{w}, &gt.ReceivePackRequest{AdvertiseRefs: true, StatelessRPC: true})
	}
	return fmt.Errorf("unsupported service %q", service)
}

// UploadPack serves one stateless fetch/clone request. Delta search is skipped:
// packs already hold deltas from the push, and recomputing them took 65 s for a
// 200 MB clone versus 3.5 s (ADR 0003).
func UploadPack(ctx context.Context, repo *storage.Repo, gitProtocol string, r io.Reader, w io.Writer) error {
	return uploadPack(ctx, repo, gitProtocol, r, w, true)
}

// ServeUploadPack serves a whole fetch/clone conversation over one duplex stream (SSH):
// it advertises the references itself and then continues on the same stream.
// gitProtocol is the client's GIT_PROTOCOL environment value (for example "version=2").
func ServeUploadPack(ctx context.Context, repo *storage.Repo, gitProtocol string, r io.Reader, w io.Writer) error {
	return uploadPack(ctx, repo, gitProtocol, r, w, false)
}

func uploadPack(ctx context.Context, repo *storage.Repo, gitProtocol string, r io.Reader, w io.Writer, stateless bool) error {
	st := repo.Storer()
	defer st.Close()
	return gt.UploadPack(ctx, st, io.NopCloser(r), nopCloser{w}, &gt.UploadPackRequest{GitProtocol: gitProtocol, StatelessRPC: stateless, SkipDeltaCompression: true})
}

// ErrPushTooLarge is returned while streaming when a push exceeds Limits.MaxPushSize.
var ErrPushTooLarge = errors.New("push exceeds git.max_push_size")

type limitReader struct {
	r io.Reader
	n int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	if l.n <= 0 {
		return 0, ErrPushTooLarge
	}
	if int64(len(p)) > l.n+1 {
		p = p[:l.n+1] // read at most one byte past the limit so overflow is detected
	}
	n, err := l.r.Read(p)
	l.n -= int64(n)
	if l.n < 0 {
		return n, ErrPushTooLarge
	}
	return n, err
}
