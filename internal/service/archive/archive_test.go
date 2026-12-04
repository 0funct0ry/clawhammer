package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type env struct {
	s    *Service
	repo *domain.Repo
	sha  string
	bl   blob.Store
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(dir, "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	uid := domain.NewID()
	_ = st.Q().CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now)
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Owner: "daniel", Name: "demo", Visibility: "public", DefaultBranch: "main"}
	_ = st.Q().CreateRepo(ctx, r, now)
	eng := gitengine.New(filepath.Join(dir, "repos"), gitengine.Limits{})
	_ = eng.Init(r.OwnerID, r.ID, "main")
	sha, err := eng.Seed(r.OwnerID, r.ID, "main", map[string]string{"README.md": "hi", "b/z.txt": "z", "a.txt": "a", "b/a.txt": "ba"}, "D", "d@x.io", "init", now)
	if err != nil {
		t.Fatal(err)
	}
	_ = eng.UpdateRef(r.OwnerID, r.ID, "refs/tags/v1.2.3", "", sha)
	_ = eng.UpdateRef(r.OwnerID, r.ID, "refs/tags/rel/x", "", sha)
	bl := blob.NewLocal(filepath.Join(dir, "blobs"))
	return &env{s: New(eng, st, bl), repo: r, sha: sha, bl: bl}
}

func (e *env) bytes(t *testing.T, row *store.ArchiveRow) []byte {
	rc, err := e.bl.Open(context.Background(), row.BlobKey, 0, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	b, _ := io.ReadAll(rc)
	return b
}

func TestResolveRules(t *testing.T) {
	e := newEnv(t)
	cases := map[string]struct{ name, kind string }{
		"v1.2.3":           {"1.2.3", "tag"},
		"refs/tags/v1.2.3": {"1.2.3", "tag"},
		"rel/x":            {"rel/x", "tag"},
		"main":             {"main", "branch"},
		e.sha:              {e.sha[:12], "commit"},
	}
	for ref, want := range cases {
		got, err := e.s.Resolve(e.repo, ref)
		if err != nil || got.Name != want.name || got.Kind != want.kind || got.Prefix != "demo-"+want.name {
			t.Errorf("%s: %+v %v", ref, got, err)
		}
	}
	if _, err := e.s.Resolve(e.repo, "nope"); err == nil {
		t.Fatal("unknown ref is 404")
	}
}

func TestDeterministicLayout(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tg, _ := e.s.Resolve(e.repo, "v1.2.3")
	for _, f := range []string{Zip, TarGz} {
		row, err := e.s.Ensure(ctx, e.repo, tg, f, false)
		if err != nil {
			t.Fatal(f, err)
		}
		first := e.bytes(t, row)
		// drop the cache entry and rebuild: same bytes
		_ = e.bl.Delete(ctx, row.BlobKey)
		row2, err := e.s.Ensure(ctx, e.repo, tg, f, false)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, e.bytes(t, row2)) || row.SHA256 != row2.SHA256 {
			t.Fatalf("%s must be byte-deterministic", f)
		}
		var names []string
		if f == Zip {
			zr, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
			if err != nil {
				t.Fatal(err)
			}
			for _, zf := range zr.File {
				names = append(names, zf.Name)
			}
		} else {
			gz, err := gzip.NewReader(bytes.NewReader(first))
			if err != nil {
				t.Fatal(err)
			}
			if gz.Name != "" || !gz.ModTime.IsZero() && gz.ModTime.Unix() != 0 {
				t.Fatalf("gzip header must carry no name or mtime: %q %v", gz.Name, gz.ModTime)
			}
			tr := tar.NewReader(gz)
			for {
				h, err := tr.Next()
				if err != nil {
					break
				}
				if h.Uid != 0 || h.Gid != 0 || h.Uname != "" {
					t.Fatal("no uid/gid/names")
				}
				names = append(names, h.Name)
			}
		}
		want := []string{"demo-1.2.3/README.md", "demo-1.2.3/a.txt", "demo-1.2.3/b/a.txt", "demo-1.2.3/b/z.txt"}
		// README.md sorts before a.txt (uppercase first)
		if len(names) != 4 || names[0] != want[0] || names[3] != want[3] {
			t.Fatalf("%s layout/order: %v", f, names)
		}
	}
	// a branch and the tag share the tree but not the prefix: separate entries
	br, _ := e.s.Resolve(e.repo, "main")
	r1, _ := e.s.Ensure(ctx, e.repo, br, Zip, false)
	r2, _ := e.s.Ensure(ctx, e.repo, tg, Zip, false)
	if r1.PrefixHash == r2.PrefixHash {
		t.Fatal("prefix is part of the key")
	}
}

func TestSingleFlightSizeCapAndSweep(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tg, _ := e.s.Resolve(e.repo, "v1.2.3")
	var wg sync.WaitGroup
	rows := make([]*store.ArchiveRow, 50)
	for i := range rows {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r, err := e.s.Ensure(ctx, e.repo, tg, TarGz, true)
			if err != nil {
				t.Error(err)
				return
			}
			rows[i] = r
		}(i)
	}
	wg.Wait()
	for _, r := range rows {
		if r == nil || r.SHA256 != rows[0].SHA256 {
			t.Fatal("all concurrent callers get one build")
		}
	}
	// pinned entries survive the sweeper
	e.s.Now = func() time.Time { return time.Now().Add(100 * 24 * time.Hour) }
	if n, _ := e.s.Sweep(ctx); n != 0 {
		t.Fatal("pinned entry swept")
	}
	row, _ := e.s.Ensure(ctx, e.repo, tg, Zip, false)
	e.s.Now = func() time.Time { return time.Now().Add(200 * 24 * time.Hour) }
	if n, _ := e.s.Sweep(ctx); n != 1 {
		t.Fatalf("unused unpinned entry must be swept: %d", n)
	}
	if _, err := e.bl.Stat(ctx, row.BlobKey); err == nil {
		t.Fatal("blob removed with the entry")
	}

	e.s.Now = time.Now
	e.s.MaxSize = 10
	br, _ := e.s.Resolve(e.repo, "main")
	if _, err := e.s.Ensure(ctx, e.repo, br, Zip, false); err == nil {
		t.Fatal("size cap")
	} else if d, ok := err.(*domain.Error); !ok || d.Rule != "archive.too_large" {
		t.Fatalf("%v", err)
	}
	if items, _ := e.bl.List(ctx, "archives/"); len(items) != 1 { // only the pinned tar.gz remains
		t.Fatalf("partial object must be deleted: %v", items)
	}
}
