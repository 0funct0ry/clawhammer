package ci

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
)

// Storage is the object store a Runner streams Artifacts and caches to and from. blob.Store
// satisfies it in-process; the standalone Runner uses HTTP/presigned implementations.
type Storage interface {
	PutStream(ctx context.Context, key string, r io.Reader, size int64) (int64, error)
	Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// Uploaded describes a stored object.
type Uploaded struct {
	Size   int64
	SHA256 string
	Files  int
}

// Upload runs produce (usually Collect) into a pipe feeding st.PutStream(key), hashing the bytes.
// On any error, a limit abort, or an empty selection (Files == 0) the object is deleted and
// Upload reports it: ErrLimit for limits, ok=false for no match.
func Upload(ctx context.Context, st Storage, key string, produce func(w io.Writer) (Result, error)) (u Uploaded, ok bool, err error) {
	pr, pw := io.Pipe()
	h := sha256.New()
	type out struct {
		res Result
		err error
	}
	ch := make(chan out, 1)
	go func() {
		r, perr := produce(io.MultiWriter(pw, h))
		pw.CloseWithError(perr)
		ch <- out{r, perr}
	}()
	n, putErr := st.PutStream(ctx, key, pr, -1)
	_ = pr.CloseWithError(putErr) // unblock the producer if the store failed first
	o := <-ch
	cleanup := func() { _ = st.Delete(context.Background(), key) }
	switch {
	case o.err != nil:
		cleanup()
		return Uploaded{}, false, o.err
	case putErr != nil:
		cleanup()
		return Uploaded{}, false, putErr
	case o.res.Files == 0:
		cleanup()
		return Uploaded{}, false, nil
	}
	return Uploaded{Size: n, SHA256: hex.EncodeToString(h.Sum(nil)), Files: o.res.Files}, true, nil
}

// StorageProvider is implemented by a Job's sink when the Runner reaches storage per Job (the
// standalone Runner's HTTP storage is scoped to the Job it serves).
type StorageProvider interface{ Storage() Storage }

// StorageFor returns the sink's per-Job storage, else the executor's configured one (may be nil).
func StorageFor(sink any, fallback Storage) Storage {
	if sp, ok := sink.(StorageProvider); ok {
		if s := sp.Storage(); s != nil {
			return s
		}
	}
	return fallback
}
