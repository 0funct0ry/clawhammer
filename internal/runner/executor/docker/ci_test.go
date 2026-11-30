package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// ciSink adds the CISink methods to the recording sink.
type ciSink struct {
	sink
	mu2      sync.Mutex
	arts     []proto.ArtifactReport
	commits  []proto.CacheCommit
	results  []proto.CacheResult
	artErr   error
	commitEr error
}

func (s *ciSink) Artifact(a proto.ArtifactReport) error { s.arts = append(s.arts, a); return s.artErr }
func (s *ciSink) CacheCommit(c proto.CacheCommit) error {
	s.commits = append(s.commits, c)
	return s.commitEr
}
func (s *ciSink) CacheResults(rs []proto.CacheResult) { s.results = rs }

func tarZstd(t *testing.T, files map[string]string) []byte {
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for n, c := range files {
		_ = tw.WriteHeader(&tar.Header{Name: n, Typeflag: tar.TypeReg, Size: int64(len(c)), Mode: 0o644})
		_, _ = tw.Write([]byte(c))
	}
	_ = tw.Close()
	_ = zw.Close()
	return buf.Bytes()
}

func untar(t *testing.T, b []byte) map[string]string {
	zr, err := zstd.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	out := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		c, _ := io.ReadAll(tr)
		out[h.Name] = string(c)
	}
}

func ciExec(t *testing.T) (*fakeDaemon, *Executor, blob.Store) {
	f, e := newExec(t)
	st := blob.NewLocal(t.TempDir())
	e.Cfg.Storage = st
	f.tree = map[string]string{"/workspace/dist/app.js": "APP", "/workspace/dist/m.js": "MAP", "/workspace/other.txt": "O", "/go/pkg/mod/x.go": "X"}
	return f, e, st
}

func TestArtifactsWhenMatrix(t *testing.T) {
	for _, c := range []struct {
		when, outcome string
		exit          int
		uploaded      bool
	}{
		{"success", "success", 0, true}, {"success", "failure", 1, false},
		{"failure", "failure", 1, true}, {"failure", "success", 0, false},
		{"always", "success", 0, true}, {"always", "failure", 1, true},
	} {
		f, e, st := ciExec(t)
		f.execPlan = map[int]execBehaviour{1: {exit: c.exit}}
		p := payload(proto.StepSpec{Name: "s", Run: "x"})
		p.Artifacts = []proto.ArtifactSpec{{Name: "dist", Paths: []string{"dist/**"}, When: c.when, BlobKey: "artifacts/R1/J1/dist.tar.zst"}}
		sk := &ciSink{}
		res := e.Run(context.Background(), p, sk)
		if res.Conclusion != c.outcome {
			t.Fatalf("%v: conclusion %s", c, res.Conclusion)
		}
		_, err := st.Stat(context.Background(), "artifacts/R1/J1/dist.tar.zst")
		if (err == nil) != c.uploaded || (len(sk.arts) == 1) != c.uploaded {
			t.Fatalf("%+v: uploaded=%v err=%v arts=%d", c, c.uploaded, err, len(sk.arts))
		}
		if c.uploaded {
			b, _ := st.Get(context.Background(), "artifacts/R1/J1/dist.tar.zst", 0, -1)
			got := untar(t, b)
			if got["dist/app.js"] != "APP" || got["dist/m.js"] != "MAP" || len(got) != 2 || sk.arts[0].FileCount != 2 || sk.arts[0].Size != int64(len(b)) || len(sk.arts[0].SHA256) != 64 {
				t.Fatalf("%v %+v", got, sk.arts[0])
			}
		}
	}
}

func TestArtifactNoMatchQuotaAndRejection(t *testing.T) {
	f, e, st := ciExec(t)
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.Artifacts = []proto.ArtifactSpec{
		{Name: "none", Paths: []string{"missing/**"}, BlobKey: "artifacts/R1/J1/none.tar.zst"},
		{Name: "tiny", Paths: []string{"dist/**"}, BlobKey: "artifacts/R1/J1/tiny.tar.zst", MaxBytes: 20},
		{Name: "full", Paths: []string{"dist/**"}, BlobKey: "artifacts/R1/J1/full.tar.zst", MaxBytes: -1},
		{Name: "refused", Paths: []string{"dist/**"}, BlobKey: "artifacts/R1/J1/refused.tar.zst"},
	}
	_ = f
	sk := &ciSink{artErr: io.ErrClosedPipe}
	res := e.Run(context.Background(), p, sk)
	if res.Conclusion != "success" {
		t.Fatal("artifact problems must never change the Job outcome:", res)
	}
	for _, want := range []string{`artifact "none": no files matched`, `artifact "tiny": quota exceeded`, `artifact "full": quota exceeded`, `artifact "refused": not accepted`} {
		if !sk.has(want) {
			t.Errorf("missing log %q in %v", want, sk.lines)
		}
	}
	for _, k := range []string{"none", "tiny", "full", "refused"} {
		if _, err := st.Stat(context.Background(), "artifacts/R1/J1/"+k+".tar.zst"); err == nil {
			t.Errorf("object %s must not remain", k)
		}
	}
}

func TestCacheRestoreSaveAndResults(t *testing.T) {
	f, e, st := ciExec(t)
	ctx := context.Background()
	_, _ = st.PutStream(ctx, "caches/r/old.tar.zst", bytes.NewReader(tarZstd(t, map[string]string{"go/pkg/mod/cached.go": "C"})), -1)
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.Caches = []proto.CachePlan{
		{Key: "hit-key", Version: "v", Paths: []string{"/go/pkg/mod"}, Result: "hit", MatchedKey: "hit-key", RestoreKey: "caches/r/old.tar.zst"},
		{Key: "part-key", Version: "v", Paths: []string{"/go/pkg/mod"}, Result: "partial", MatchedKey: "part-", RestoreKey: "caches/r/old.tar.zst", SaveKey: "caches/r/new.tar.zst", MaxBytes: 1 << 20},
		{Key: "miss-key", Version: "v", Paths: []string{"dist"}, Result: "miss", SaveKey: "caches/r/miss.tar.zst", MaxBytes: 1 << 20},
		{Key: "gone", Version: "v", Paths: []string{"x"}, Result: "hit", MatchedKey: "gone", RestoreKey: "caches/r/doesnotexist"},
	}
	sk := &ciSink{}
	res := e.Run(ctx, p, sk)
	if res.Conclusion != "success" {
		t.Fatal(res)
	}
	// restores extract into "/" before the container starts (after the checkout upload)
	if len(f.puts) < 2 || f.puts[0].path != "/workspace" || f.puts[1].path != "/" {
		t.Fatalf("puts: %v", f.puts)
	}
	got := map[string]string{}
	for _, r := range sk.results {
		got[r.Key] = r.Result
	}
	if got["hit-key"] != "hit" || got["part-key"] != "partial" || got["miss-key"] != "miss" || got["gone"] != "error" {
		t.Fatalf("results: %v", sk.results)
	}
	if !sk.has("Cache restored from key hit-key") || !sk.has("partial match part-") || !sk.has("Cache miss for key miss-key") || !sk.has("Cache restore failed for key gone") {
		t.Fatalf("log: %v", sk.lines)
	}
	// saves: partial and miss are saved on success; hit is not
	if len(sk.commits) != 2 || sk.commits[0].Key != "part-key" || sk.commits[1].Key != "miss-key" {
		t.Fatalf("commits: %+v", sk.commits)
	}
	b, _ := st.Get(ctx, "caches/r/new.tar.zst", 0, -1)
	if m := untar(t, b); m["go/pkg/mod/x.go"] != "X" {
		t.Fatalf("saved with absolute container paths, no leading slash: %v", m)
	}
	if !strings.Contains(strings.Join(sk.lines, "|"), "cache saved for key miss-key") {
		t.Fatal(sk.lines)
	}
}

func TestCacheNotSavedOnFailureAndResultsStillReported(t *testing.T) {
	f, e, st := ciExec(t)
	f.execPlan = map[int]execBehaviour{1: {exit: 1}}
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.Caches = []proto.CachePlan{{Key: "k", Version: "v", Paths: []string{"dist"}, Result: "miss", SaveKey: "caches/r/k.tar.zst", MaxBytes: 1 << 20}}
	sk := &ciSink{}
	if res := e.Run(context.Background(), p, sk); res.Conclusion != "failure" {
		t.Fatal(res)
	}
	if len(sk.commits) != 0 {
		t.Fatal("no cache save on failure")
	}
	if _, err := st.Stat(context.Background(), "caches/r/k.tar.zst"); err == nil {
		t.Fatal("no object on failure")
	}
	if len(sk.results) != 1 || sk.results[0].Result != "miss" {
		t.Fatalf("results must still be reported: %v", sk.results)
	}
}

func TestNoStorageDegradesGracefully(t *testing.T) {
	_, e, _ := ciExec(t)
	e.Cfg.Storage = nil
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.Artifacts = []proto.ArtifactSpec{{Name: "a", Paths: []string{"dist/**"}, When: "success", BlobKey: "k"}}
	sk := &ciSink{}
	if res := e.Run(context.Background(), p, sk); res.Conclusion != "success" || !sk.has("unavailable") {
		t.Fatal(sk.lines)
	}
}
