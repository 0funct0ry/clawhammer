package blob_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/blob/s3"
	"github.com/0funct0ry/clawhammer/internal/blob/s3/s3test"
)

// stores returns every blob.Store implementation; the same suite runs against each.
func stores(t *testing.T) map[string]blob.Store {
	f := s3test.New()
	t.Cleanup(f.Close)
	s, err := s3.New(s3.Config{Endpoint: f.URL, Bucket: f.Bucket, Region: f.Region, AccessKey: f.AccessKey, SecretKey: f.SecretKey, PathStyle: true, Backoff: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	return map[string]blob.Store{"fs": blob.NewLocal(t.TempDir()), "s3": s}
}

func TestStoreParity(t *testing.T) {
	for name, st := range stores(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			if err := st.Put(ctx, "a/one", []byte("hello world")); err != nil {
				t.Fatal(err)
			}
			if b, err := st.Get(ctx, "a/one", 6, 5); err != nil || string(b) != "world" {
				t.Fatalf("%q %v", b, err)
			}
			if b, _ := st.Get(ctx, "a/one", 0, -1); string(b) != "hello world" {
				t.Fatalf("%q", b)
			}
			if b, _ := st.Get(ctx, "a/one", 3, 0); len(b) != 0 {
				t.Fatalf("zero-length read returned %q", b)
			}
			rc, err := st.Open(ctx, "a/one", 6, -1)
			if err != nil {
				t.Fatal(err)
			}
			if b, _ := io.ReadAll(rc); string(b) != "world" {
				t.Fatalf("%q", b)
			}
			rc.Close()
			if _, err := st.Open(ctx, "missing", 0, -1); !errors.Is(err, blob.ErrNotFound) {
				t.Fatal(err)
			}
			if n, err := st.Stat(ctx, "a/one"); err != nil || n != 11 {
				t.Fatal(n, err)
			}

			data := bytes.Repeat([]byte("0123456789"), 1<<20) // 10 MiB: multipart on S3
			if n, err := st.PutStream(ctx, "a/two", bytes.NewReader(data), int64(len(data))); err != nil || n != int64(len(data)) {
				t.Fatal(n, err)
			}
			rc, _ = st.Open(ctx, "a/two", 5<<20+5, 10)
			if b, _ := io.ReadAll(rc); string(b) != "5678901234" {
				t.Fatalf("%q", b)
			}
			rc.Close()
			if _, err := st.PutStream(ctx, "a/bad", bytes.NewReader(data), 5); err == nil {
				t.Fatal("size mismatch must fail")
			}
			if _, err := st.Stat(ctx, "a/bad"); !errors.Is(err, blob.ErrNotFound) {
				t.Fatal("a failed PutStream must leave nothing:", err)
			}

			_ = st.Put(ctx, "b/three", []byte("x"))
			items, err := st.List(ctx, "a/")
			if err != nil || len(items) != 2 || items[0].Key != "a/one" || items[1].Key != "a/two" || items[1].Size != int64(len(data)) {
				t.Fatalf("%v %v", items, err)
			}
			if err := st.Delete(ctx, "a/one"); err != nil {
				t.Fatal(err)
			}
			if err := st.Delete(ctx, "a/one"); err != nil {
				t.Fatal(err)
			}
			if _, err := st.Stat(ctx, "a/one"); !errors.Is(err, blob.ErrNotFound) {
				t.Fatal(err)
			}
			_, perr := st.Presign(ctx, "GET", "a/two", time.Minute)
			if name == "fs" && !errors.Is(perr, blob.ErrUnsupported) {
				t.Fatal("fs must not presign:", perr)
			}
			if name == "s3" && perr != nil {
				t.Fatal(perr)
			}
		})
	}
}
