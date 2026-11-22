package gitengine

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Real git is used here strictly as a client and conformance oracle (SPEC §7.5).
func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@x", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@x", "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func gitFail(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@x", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@x")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("git %v unexpectedly succeeded\n%s", args, out)
	}
	return string(out)
}

type fixture struct {
	e     *Engine
	srv   *httptest.Server
	url   string
	root  string
	hooks Hooks
	after chan []Command
}

func newFixture(t *testing.T, lim Limits) *fixture {
	t.Helper()
	needGit(t)
	f := &fixture{root: t.TempDir(), after: make(chan []Command, 8)}
	f.e = New(filepath.Join(f.root, "repos"), lim)
	if err := f.e.Init("own", "rep", "main"); err != nil {
		t.Fatal(err)
	}
	f.hooks.After = func(_ context.Context, c []Command) { f.after <- c }
	mux := http.NewServeMux()
	mux.HandleFunc("/r.git/info/refs", func(w http.ResponseWriter, r *http.Request) {
		svc := r.URL.Query().Get("service")
		w.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", svc))
		if err := f.e.Advertise(r.Context(), "own", "rep", svc, r.Header.Get("Git-Protocol"), w); err != nil {
			t.Logf("advertise: %v", err)
		}
	})
	mux.HandleFunc("/r.git/git-upload-pack", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
		_ = f.e.UploadPack(r.Context(), "own", "rep", r.Header.Get("Git-Protocol"), body(r), w)
	})
	mux.HandleFunc("/r.git/git-receive-pack", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
		_ = f.e.ReceivePack(r.Context(), "own", "rep", body(r), w, f.hooks)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	f.url = f.srv.URL + "/r.git"
	return f
}

func body(r *http.Request) io.Reader {
	if strings.EqualFold(r.Header.Get("Content-Encoding"), "gzip") {
		if z, err := gzip.NewReader(r.Body); err == nil {
			return z
		}
	}
	return r.Body
}

func commitFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", name)
	git(t, dir, "commit", "-q", "-m", "add "+name)
}

func TestPushCloneFetchFsck(t *testing.T) {
	f := newFixture(t, Limits{})
	work := t.TempDir()
	git(t, work, "init", "-q", "-b", "main")
	commitFile(t, work, "a.txt", "one")
	git(t, work, "push", "-q", f.url, "main")
	cmds := <-f.after
	if len(cmds) != 1 || cmds[0].Ref != "refs/heads/main" {
		t.Fatalf("after hook: %+v", cmds)
	}
	clone := filepath.Join(t.TempDir(), "c")
	git(t, filepath.Dir(clone), "clone", "-q", f.url, clone)
	commitFile(t, work, "b.txt", "two")
	git(t, work, "push", "-q", f.url, "main")
	git(t, clone, "pull", "-q")
	if b, _ := os.ReadFile(filepath.Join(clone, "b.txt")); string(b) != "two" {
		t.Fatalf("fetch did not deliver b.txt: %q", b)
	}
	git(t, filepath.Join(f.root, "repos", "own", "rep.git"), "fsck", "--strict")
	if _, err := os.Stat(filepath.Join(f.root, "repos", "own", "rep.git", "objects", "quarantine")); err == nil {
		entries, _ := os.ReadDir(filepath.Join(f.root, "repos", "own", "rep.git", "objects", "quarantine"))
		if len(entries) != 0 {
			t.Fatalf("quarantine not cleaned: %v", entries)
		}
	}
	// Shallow clone works.
	sh := filepath.Join(t.TempDir(), "s")
	git(t, filepath.Dir(sh), "clone", "-q", "--depth", "1", f.url, sh)
	if got := strings.TrimSpace(git(t, sh, "rev-list", "--count", "HEAD")); got != "1" {
		t.Fatalf("shallow count %s", got)
	}
}

func TestDenialLeavesNoObjects(t *testing.T) {
	f := newFixture(t, Limits{})
	f.hooks.Evaluate = func(_ context.Context, c []Command) error {
		return &Denial{Rule: "policy.test", Path: "x", Detail: "nope", Help: "https://h/docs"}
	}
	work := t.TempDir()
	git(t, work, "init", "-q", "-b", "main")
	commitFile(t, work, "a.txt", "one")
	out := gitFail(t, work, "push", f.url, "main")
	for _, want := range []string{"push refused by clawhammer", "rule:    policy.test", "detail:  nope"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	repo := filepath.Join(f.root, "repos", "own", "rep.git")
	if refs := git(t, repo, "for-each-ref"); strings.TrimSpace(refs) != "" {
		t.Fatalf("ref moved: %s", refs)
	}
	if n := strings.TrimSpace(git(t, repo, "count-objects")); !strings.HasPrefix(n, "0 objects") {
		t.Fatalf("objects leaked: %s", n)
	}
	entries, _ := os.ReadDir(filepath.Join(repo, "objects", "quarantine"))
	if len(entries) != 0 {
		t.Fatalf("quarantine left behind: %v", entries)
	}
	select {
	case c := <-f.after:
		t.Fatalf("After ran for a denied push: %+v", c)
	default:
	}
}

func TestPushSizeLimit(t *testing.T) {
	f := newFixture(t, Limits{MaxPushSize: 200 << 10})
	work := t.TempDir()
	git(t, work, "init", "-q", "-b", "main")
	big := make([]byte, 1<<20)
	_, _ = rand.New(rand.NewSource(1)).Read(big) // incompressible
	_ = os.WriteFile(filepath.Join(work, "big.bin"), big, 0o644)
	git(t, work, "add", ".")
	git(t, work, "commit", "-q", "-m", "big")
	gitFail(t, work, "push", f.url, "main")
	repo := filepath.Join(f.root, "repos", "own", "rep.git")
	if n := strings.TrimSpace(git(t, repo, "count-objects")); !strings.HasPrefix(n, "0 objects") {
		t.Fatalf("objects leaked: %s", n)
	}
}

func TestSeedAndClone(t *testing.T) {
	f := newFixture(t, Limits{})
	sha, err := f.e.Seed("own", "rep", "main", map[string]string{"README.md": "# hi\n", ".gitignore": "*.o\n"}, "Daniel", "d@x.io", "Initial commit", time.Now())
	if err != nil || len(sha) != 40 {
		t.Fatal(sha, err)
	}
	clone := filepath.Join(t.TempDir(), "c")
	git(t, filepath.Dir(clone), "clone", "-q", f.url, clone)
	if b, _ := os.ReadFile(filepath.Join(clone, "README.md")); string(b) != "# hi\n" {
		t.Fatalf("%q", b)
	}
	git(t, filepath.Join(f.root, "repos", "own", "rep.git"), "fsck", "--strict")
	cs, err := f.e.NewCommits("own", "rep", []string{sha}, func(string) (int, bool) { return 0, false })
	if err != nil || len(cs) != 1 || cs[0].Generation != 1 {
		t.Fatalf("%+v %v", cs, err)
	}
}

func TestConcurrentPushesFsck(t *testing.T) {
	f := newFixture(t, Limits{})
	seed := t.TempDir()
	git(t, seed, "init", "-q", "-b", "main")
	commitFile(t, seed, "a", "1")
	git(t, seed, "push", "-q", f.url, "main")
	errs := make(chan error, 6)
	for i := 0; i < 6; i++ {
		go func(i int) {
			d := filepath.Join(t.TempDir(), "c")
			cmd := exec.Command("git", "clone", "-q", f.url, d)
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("clone: %v %s", err, out)
				return
			}
			_ = os.WriteFile(filepath.Join(d, "x"), []byte{byte(i)}, 0o644)
			for _, a := range [][]string{{"add", "x"}, {"-c", "user.name=a", "-c", "user.email=a@x", "commit", "-q", "-m", "x"}, {"push", "-q", "origin", fmt.Sprintf("HEAD:refs/heads/b%d", i)}} {
				c := exec.Command("git", a...)
				c.Dir = d
				if out, err := c.CombinedOutput(); err != nil {
					errs <- fmt.Errorf("%v: %v %s", a, err, out)
					return
				}
			}
			errs <- nil
		}(i)
	}
	for i := 0; i < 6; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	git(t, filepath.Join(f.root, "repos", "own", "rep.git"), "fsck", "--strict")
	if n := strings.Count(git(t, filepath.Join(f.root, "repos", "own", "rep.git"), "for-each-ref"), "refs/heads/b"); n != 6 {
		t.Fatalf("want 6 branches, got %d", n)
	}
}

// Fuzz targets: arbitrary bytes on the wire must never panic the drivers or leave a quarantine behind.
func fuzzEngine(t testing.TB) *Engine {
	root := t.TempDir()
	e := New(filepath.Join(root, "repos"), Limits{MaxPushSize: 1 << 20, MaxObjects: 1000})
	if err := e.Init("o", "r", "main"); err != nil {
		t.Fatal(err)
	}
	return e
}

func FuzzReceivePack(f *testing.F) {
	zero := strings.Repeat("0", 40)
	f.Add([]byte("0000"))
	f.Add([]byte("0067" + zero + " " + strings.Repeat("a", 40) + " refs/heads/main\x00 report-status side-band-64k\n0000PACK"))
	f.Add([]byte("zzzz"))
	e := fuzzEngine(f)
	f.Fuzz(func(t *testing.T, in []byte) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			_ = e.ReceivePack(context.Background(), "o", "r", bytes.NewReader(in), io.Discard, Hooks{})
		}()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatalf("ReceivePack hung on input %q", in)
		}
		if ents, _ := os.ReadDir(filepath.Join(e.root, "o", "r.git", "objects", "quarantine")); len(ents) != 0 {
			t.Fatalf("quarantine left behind: %v", ents)
		}
	})
}

func FuzzUploadPack(f *testing.F) {
	f.Add([]byte("0000"))
	f.Add([]byte("0032want " + strings.Repeat("a", 40) + "\n00000009done\n"))
	f.Add([]byte("zz"))
	e := fuzzEngine(f)
	f.Fuzz(func(t *testing.T, in []byte) {
		_ = e.UploadPack(context.Background(), "o", "r", "", bytes.NewReader(in), io.Discard)
	})
}

// A pack header that declares billions of objects must be refused before go-git sizes its
// tables from it (it would ask for ~64 bytes per declared object).
func TestHugeDeclaredObjectCountRefused(t *testing.T) {
	root := t.TempDir()
	e := New(filepath.Join(root, "repos"), Limits{MaxObjects: 1000})
	if err := e.Init("o", "r", "main"); err != nil {
		t.Fatal(err)
	}
	line := strings.Repeat("0", 40) + " " + strings.Repeat("a", 40) + " refs/heads/main\x00 report-status\n"
	in := []byte(fmt.Sprintf("%04x", len(line)+4) + line + "0000")
	in = append(in, []byte("PACK\x00\x00\x00\x02\xff\xff\xff\xff")...)
	var ms0, ms1 runtime.MemStats
	runtime.ReadMemStats(&ms0)
	err := e.ReceivePack(context.Background(), "o", "r", bytes.NewReader(in), io.Discard, Hooks{})
	runtime.ReadMemStats(&ms1)
	if err == nil || !strings.Contains(err.Error(), "max_objects") {
		t.Fatalf("want max_objects refusal, got %v", err)
	}
	if grown := (ms1.TotalAlloc - ms0.TotalAlloc) >> 20; grown > 64 {
		t.Fatalf("allocated %d MB for a refused push", grown)
	}
}
