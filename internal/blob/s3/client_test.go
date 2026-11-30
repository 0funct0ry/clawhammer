package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/blob/s3/s3test"
)

func newStore(t *testing.T, f *s3test.Fake, mod func(*Config)) *Store {
	t.Helper()
	cfg := Config{Endpoint: f.URL, Bucket: f.Bucket, Region: f.Region, AccessKey: f.AccessKey, SecretKey: f.SecretKey, PathStyle: true, Backoff: time.Millisecond}
	if mod != nil {
		mod(&cfg)
	}
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.Close)
	return s
}

func TestPutGetStatDeleteRange(t *testing.T) {
	f := s3test.New()
	s := newStore(t, f, func(c *Config) { c.Prefix = "pfx" })
	ctx := context.Background()
	if err := s.Put(ctx, "logs/a b/ü.txt", []byte("hello world")); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Snapshot("pfx/logs/a b/ü.txt"); !ok {
		t.Fatal("prefix not applied")
	}
	if b, _ := s.Get(ctx, "logs/a b/ü.txt", 6, 5); string(b) != "world" {
		t.Fatalf("%q", b)
	}
	if b, _ := s.Get(ctx, "logs/a b/ü.txt", 0, -1); string(b) != "hello world" {
		t.Fatalf("%q", b)
	}
	if b, _ := s.Get(ctx, "logs/a b/ü.txt", 100, 5); len(b) != 0 {
		t.Fatalf("past-end read: %q", b)
	}
	if n, err := s.Stat(ctx, "logs/a b/ü.txt"); err != nil || n != 11 {
		t.Fatal(n, err)
	}
	if err := s.Delete(ctx, "logs/a b/ü.txt"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, "logs/a b/ü.txt"); err != nil {
		t.Fatal("deleting a missing key is fine:", err)
	}
	if _, err := s.Stat(ctx, "logs/a b/ü.txt"); !errors.Is(err, blob.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, "nope", 0, -1); !errors.Is(err, blob.ErrNotFound) {
		t.Fatal(err)
	}
	if err := s.Put(ctx, "../x", nil); err == nil {
		t.Fatal("traversal")
	}
	if f.BadSigs != 0 {
		t.Fatalf("%d bad signatures", f.BadSigs)
	}
}

func TestMultipartAndAbort(t *testing.T) {
	f := s3test.New()
	s := newStore(t, f, nil)
	ctx := context.Background()
	data := make([]byte, 2*PartSize+12345)
	rand.New(rand.NewSource(1)).Read(data)
	n, err := s.PutStream(ctx, "big", bytes.NewReader(data), int64(len(data)))
	if err != nil || n != int64(len(data)) {
		t.Fatal(n, err)
	}
	if got, _ := f.Snapshot("big"); !bytes.Equal(got, data) || f.Parts != 3 {
		t.Fatalf("content mismatch or parts=%d", f.Parts)
	}
	// unknown size
	if n, err := s.PutStream(ctx, "unk", bytes.NewReader(data), -1); err != nil || n != int64(len(data)) {
		t.Fatal(n, err)
	}
	// small objects use a single PUT
	before := f.Parts
	if _, err := s.PutStream(ctx, "small", bytes.NewReader([]byte("x")), 1); err != nil || f.Parts != before {
		t.Fatal(err, f.Parts)
	}
	// reader fails mid-stream: upload aborted, no object left
	bad := io.MultiReader(bytes.NewReader(data[:PartSize+10]), failReader{})
	if _, err := s.PutStream(ctx, "broken", bad, -1); err == nil {
		t.Fatal("want error")
	}
	if f.Aborted != 1 {
		t.Fatalf("aborted=%d", f.Aborted)
	}
	if _, ok := f.Snapshot("broken"); ok {
		t.Fatal("partial object left behind")
	}
	// declared size mismatch aborts too
	if _, err := s.PutStream(ctx, "short", bytes.NewReader(data), int64(len(data))+1); err == nil || f.Aborted != 2 {
		t.Fatal(err, f.Aborted)
	}
}

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestRetriesOn5xx(t *testing.T) {
	f := s3test.New()
	s := newStore(t, f, nil)
	f.FailNext = 3
	if err := s.Put(context.Background(), "k", []byte("v")); err != nil {
		t.Fatal("3 transient failures must be survived:", err)
	}
	f.FailNext = 4
	if err := s.Put(context.Background(), "k2", []byte("v")); err == nil {
		t.Fatal("4 failures exceed the retry budget")
	}
}

func TestListPagination(t *testing.T) {
	f := s3test.New()
	f.PageSize = 2
	s := newStore(t, f, func(c *Config) { c.Prefix = "p" })
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		_ = s.Put(ctx, fmt.Sprintf("a/%d", i), []byte("x"))
	}
	_ = s.Put(ctx, "b/0", []byte("x"))
	items, err := s.List(ctx, "a/")
	if err != nil || len(items) != 5 || items[0].Key != "a/0" || items[4].Key != "a/4" || items[0].Size != 1 {
		t.Fatalf("%v %v", items, err)
	}
}

func TestPresign(t *testing.T) {
	f := s3test.New()
	s := newStore(t, f, nil)
	ctx := context.Background()
	put, err := s.Presign(ctx, "PUT", "art/x.tar.zst", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("PUT", put, bytes.NewReader([]byte("payload")))
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != 200 {
		t.Fatal(err, res)
	}
	get, _ := s.Presign(ctx, "GET", "art/x.tar.zst", time.Minute)
	res, err := http.Get(get)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(res.Body); string(b) != "payload" {
		t.Fatalf("%q", b)
	}
	if _, err := s.Presign(ctx, "DELETE", "k", time.Minute); err == nil {
		t.Fatal("only GET and PUT")
	}
	if _, err := s.Presign(ctx, "GET", "k", 8*24*time.Hour); err == nil {
		t.Fatal("max 7 days")
	}
	// tampering with the key invalidates the signature
	if res, _ := http.Get(get[:len(get)-len("zst")-0] + "zzz"); res != nil && res.StatusCode == 200 {
		t.Fatal("tampered presigned URL accepted")
	}
	// expired
	old := newStore(t, s3test.New(), nil)
	_ = old
	s.c.Now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _ := s.Presign(ctx, "GET", "art/x.tar.zst", time.Minute)
	if res, _ := http.Get(expired); res == nil || res.StatusCode == 200 {
		t.Fatal("expired URL accepted")
	}
}

func TestVirtualHostedAddressingBuildsHostURL(t *testing.T) {
	s, _ := New(Config{Endpoint: "https://s3.example.com", Bucket: "bkt", AccessKey: "a", SecretKey: "b"})
	h, p := s.target("a/b c")
	if h != "bkt.s3.example.com" || p != "/a/b%20c" {
		t.Fatal(h, p)
	}
}

func TestBadSignatureRejected(t *testing.T) {
	f := s3test.New()
	s := newStore(t, f, func(c *Config) { c.SecretKey = "wrong" })
	if err := s.Put(context.Background(), "k", []byte("v")); err == nil || f.BadSigs == 0 {
		t.Fatal("wrong secret must be refused", err)
	}
}

func TestStreamingMemoryBound(t *testing.T) {
	f := s3test.New()
	f.Discard = true
	s := newStore(t, f, nil)
	var peak atomic.Uint64
	stop := make(chan struct{})
	go func() {
		var m runtime.MemStats
		for {
			select {
			case <-stop:
				return
			default:
				runtime.GC() // measure live memory, not uncollected garbage
				runtime.ReadMemStats(&m)
				if m.HeapAlloc > peak.Load() {
					peak.Store(m.HeapAlloc)
				}
				time.Sleep(2 * time.Millisecond)
			}
		}
	}()
	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	const total = 160 << 20
	n, err := s.PutStream(context.Background(), "huge", io.LimitReader(zeroReader{}, total), -1)
	close(stop)
	if err != nil || n != total {
		t.Fatal(n, err)
	}
	if grew := int64(peak.Load()) - int64(base.HeapAlloc); grew > 64<<20 {
		t.Fatalf("heap grew by %d MiB streaming %d MiB", grew>>20, total>>20)
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { clear(p); return len(p), nil }
