package transport

import (
	"context"
	"io"

	gt "github.com/go-git/go-git/v6/plumbing/transport"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

// ArchiveService is the wire name of the archive service.
const ArchiveService = "git-upload-archive"

// UploadArchive serves `git archive --remote` over a duplex stream (SSH): it reads the
// `argument` pkt-lines, answers ACK and streams the archive on sideband 1. Only
// reachable objects are served.
func UploadArchive(ctx context.Context, repo *storage.Repo, r io.Reader, w io.Writer) error {
	st := repo.Storer()
	defer st.Close()
	return gt.UploadArchive(ctx, st, io.NopCloser(r), nopCloser{w}, &gt.UploadArchiveRequest{})
}
