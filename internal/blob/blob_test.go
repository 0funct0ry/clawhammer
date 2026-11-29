package blob

import (
	"context"
	"errors"
	"testing"
)

func TestLocal(t *testing.T) {
	ctx := context.Background()
	s := NewLocal(t.TempDir())
	if err := s.Put(ctx, "logs/a/1", []byte("hello world")); err != nil {
		t.Fatal(err)
	}
	b, _ := s.Get(ctx, "logs/a/1", 6, 5)
	if string(b) != "world" {
		t.Fatalf("got %q", b)
	}
	b, _ = s.Get(ctx, "logs/a/1", 0, -1)
	if string(b) != "hello world" {
		t.Fatalf("got %q", b)
	}
	if n, _ := s.Stat(ctx, "logs/a/1"); n != 11 {
		t.Fatal(n)
	}
	if err := s.Delete(ctx, "logs/a/1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Stat(ctx, "logs/a/1"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := s.Put(ctx, "../x", nil); err == nil {
		t.Fatal("want error for traversal")
	}
}
