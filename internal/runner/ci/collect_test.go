package ci

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"path"
	"sort"
	"strings"
	"testing"
)

// fakeFS builds docker-style archive responses from a map of absolute path -> content ("" dir, "->x" symlink).
type fakeFS map[string]string

func (f fakeFS) fetch(_ context.Context, p string) (io.ReadCloser, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	found := false
	var names []string
	for n := range f {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if n != p && !strings.HasPrefix(n, p+"/") {
			continue
		}
		found = true
		rel := path.Join(path.Base(p), strings.TrimPrefix(strings.TrimPrefix(n, p), "/"))
		c := f[n]
		switch {
		case c == "" && strings.HasSuffix(n, "/"):
		case strings.HasPrefix(c, "->"):
			_ = tw.WriteHeader(&tar.Header{Name: rel, Typeflag: tar.TypeSymlink, Linkname: c[2:], Mode: 0o777})
		default:
			_ = tw.WriteHeader(&tar.Header{Name: rel, Typeflag: tar.TypeReg, Size: int64(len(c)), Mode: 0o644})
			_, _ = tw.Write([]byte(c))
		}
	}
	if !found {
		return nil, ErrNoPath
	}
	_ = tw.Close()
	return io.NopCloser(&buf), nil
}

func entries(t *testing.T, b []byte) map[string]string {
	t.Helper()
	rc, err := Decompress(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	tr := tar.NewReader(rc)
	out := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeSymlink {
			out[h.Name] = "->" + h.Linkname
			continue
		}
		c, _ := io.ReadAll(tr)
		out[h.Name] = string(c)
	}
}

var tree = fakeFS{
	"/workspace/dist/app.js":      "A",
	"/workspace/dist/sub/map.js":  "M",
	"/workspace/dist/link":        "->app.js",
	"/workspace/src/main.go":      "G",
	"/workspace/src/main_test.go": "T",
	"/workspace/README.md":        "R",
	"/go/pkg/mod/x/y.go":          "Y",
}

func TestLiteralPrefix(t *testing.T) {
	for in, want := range map[string]string{
		"/workspace/dist/**": "/workspace/dist", "/workspace/**/*.go": "/workspace", "/workspace/a/b.txt": "/workspace/a/b.txt",
		"/go/pkg/mod": "/go/pkg/mod", "/workspace/{a,b}/x": "/workspace",
	} {
		if got := LiteralPrefix(in); got != want {
			t.Errorf("LiteralPrefix(%q)=%q want %q", in, got, want)
		}
	}
	if Absolutize("dist/**") != "/workspace/dist/**" || Absolutize("/go/pkg") != "/go/pkg" {
		t.Fatal("absolutize")
	}
}

func TestCollectGlobsNamesAndSymlinks(t *testing.T) {
	var buf bytes.Buffer
	r, err := Collect(context.Background(), tree.fetch, []string{"dist/**", "**/*.go", "README.md"}, RelWorkspace, 0, &buf)
	if err != nil {
		t.Fatal(err)
	}
	got := entries(t, buf.Bytes())
	for name, want := range map[string]string{"dist/app.js": "A", "dist/sub/map.js": "M", "dist/link": "->app.js", "src/main.go": "G", "src/main_test.go": "T", "README.md": "R"} {
		if got[name] != want {
			t.Errorf("%s = %q want %q (all: %v)", name, got[name], want, got)
		}
	}
	if r.Files != 6 || r.Bytes != int64(buf.Len()) {
		t.Fatalf("%+v", r)
	}
}

func TestCollectNoDuplicatesAndNoMatch(t *testing.T) {
	var buf bytes.Buffer
	r, _ := Collect(context.Background(), tree.fetch, []string{"src/**", "src/main.go", "src"}, RelWorkspace, 0, &buf)
	if r.Files != 2 {
		t.Fatalf("overlapping patterns must not duplicate: %+v", r)
	}
	buf.Reset()
	r, err := Collect(context.Background(), tree.fetch, []string{"nothing/**"}, RelWorkspace, 0, &buf)
	if err != nil || r.Files != 0 {
		t.Fatal(r, err)
	}
	if len(entries(t, buf.Bytes())) != 0 {
		t.Fatal("empty archive expected")
	}
}

func TestCollectAbsoluteNamesAndDirectoryPattern(t *testing.T) {
	var buf bytes.Buffer
	r, err := Collect(context.Background(), tree.fetch, []string{"/go/pkg/mod", "dist"}, Absolute, 0, &buf)
	if err != nil || r.Files != 4 {
		t.Fatal(r, err)
	}
	got := entries(t, buf.Bytes())
	if got["go/pkg/mod/x/y.go"] != "Y" || got["workspace/dist/app.js"] != "A" {
		t.Fatalf("%v", got)
	}
}

func TestCollectLimitAborts(t *testing.T) {
	big := fakeFS{"/workspace/big.bin": string(bytes.Repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 9, 11}, 1<<16))}
	rnd := make([]byte, 1<<20)
	for i := range rnd {
		rnd[i] = byte(i*i + i>>3)
	}
	big["/workspace/big.bin"] = string(rnd)
	var buf bytes.Buffer
	if _, err := Collect(context.Background(), big.fetch, []string{"big.bin"}, RelWorkspace, 100, &buf); err != ErrLimit {
		t.Fatalf("want ErrLimit, got %v", err)
	}
}

type memStore struct {
	objs    map[string][]byte
	deleted []string
}

func (m *memStore) PutStream(_ context.Context, k string, r io.Reader, _ int64) (int64, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	m.objs[k] = b
	return int64(len(b)), nil
}
func (m *memStore) Open(_ context.Context, k string, _, _ int64) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(m.objs[k])), nil
}
func (m *memStore) Delete(_ context.Context, k string) error {
	delete(m.objs, k)
	m.deleted = append(m.deleted, k)
	return nil
}

func TestUploadHashesAndCleansUp(t *testing.T) {
	ctx := context.Background()
	st := &memStore{objs: map[string][]byte{}}
	u, ok, err := Upload(ctx, st, "a/k", func(w io.Writer) (Result, error) {
		return Collect(ctx, tree.fetch, []string{"dist/**"}, RelWorkspace, 0, w)
	})
	if err != nil || !ok || u.Files != 3 || u.Size != int64(len(st.objs["a/k"])) || len(u.SHA256) != 64 {
		t.Fatalf("%+v %v %v", u, ok, err)
	}
	// no match: object deleted, ok=false, no error
	_, ok, err = Upload(ctx, st, "a/none", func(w io.Writer) (Result, error) {
		return Collect(ctx, tree.fetch, []string{"zzz/**"}, RelWorkspace, 0, w)
	})
	if ok || err != nil || len(st.deleted) != 1 {
		t.Fatalf("no-match: %v %v %v", ok, err, st.deleted)
	}
	// limit: object deleted, ErrLimit surfaced
	rnd := make([]byte, 1<<16)
	for i := range rnd {
		rnd[i] = byte(i*7 + i>>5)
	}
	big := fakeFS{"/workspace/b": string(rnd)}
	_, ok, err = Upload(ctx, st, "a/big", func(w io.Writer) (Result, error) {
		return Collect(ctx, big.fetch, []string{"b"}, RelWorkspace, 50, w)
	})
	if ok || err != ErrLimit {
		t.Fatalf("limit: %v %v", ok, err)
	}
	if _, has := st.objs["a/big"]; has {
		t.Fatal("partial object must be removed")
	}
}
