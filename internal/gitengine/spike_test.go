//go:build spike

// Spike for M3 (SPEC §7.2, Q-05): can go-git v6 serve smart HTTP in-process
// within the §20.4 budgets? Run with: go test -tags spike -run Spike -v ./internal/gitengine
// Real git is used here strictly as a client and fsck oracle.
package gitengine

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-git/go-billy/v6/osfs"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/cache"
	"github.com/go-git/go-git/v6/plumbing/transport"
	"github.com/go-git/go-git/v6/storage/filesystem"
)

func spikeServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	open := func() *filesystem.Storage {
		return filesystem.NewStorage(osfs.New(dir), cache.NewObjectLRUDefault())
	}
	mu := &sync.Mutex{} // per-repository ref lock (§7.4)
	mux := http.NewServeMux()
	mux.HandleFunc("/r.git/info/refs", func(w http.ResponseWriter, r *http.Request) {
		svc := r.URL.Query().Get("service")
		w.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", svc))
		w.Header().Set("Cache-Control", "no-cache")
		opts := func() error {
			switch svc {
			case transport.UploadPackService:
				return transport.UploadPack(r.Context(), open(), nil, nopW{w}, &transport.UploadPackRequest{
					GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
			default:
				return transport.ReceivePack(r.Context(), open(), nil, nopW{w}, &transport.ReceivePackRequest{
					GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
			}
		}
		if err := opts(); err != nil {
			t.Logf("advertise: %v", err)
		}
	})
	mux.HandleFunc("/r.git/git-upload-pack", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
		err := transport.UploadPack(r.Context(), open(), r.Body, nopW{w}, &transport.UploadPackRequest{
			GitProtocol: r.Header.Get("Git-Protocol"), StatelessRPC: true, SkipDeltaCompression: os.Getenv("SPIKE_SKIPDELTA") != ""})
		if err != nil {
			t.Logf("upload-pack: %v", err)
		}
	})
	mux.HandleFunc("/r.git/git-receive-pack", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
		mu.Lock()
		defer mu.Unlock()
		err := transport.ReceivePack(r.Context(), open(), r.Body, nopW{w}, &transport.ReceivePackRequest{
			GitProtocol: r.Header.Get("Git-Protocol"), StatelessRPC: true})
		if err != nil {
			t.Logf("receive-pack: %v", err)
		}
	})
	return httptest.NewServer(mux)
}

type nopW struct{ http.ResponseWriter }

func (nopW) Close() error { return nil }

func g(t *testing.T, dir string, args ...string) string {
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

func heapPeak(stop <-chan struct{}, peak *atomic.Uint64) {
	var m runtime.MemStats
	for {
		select {
		case <-stop:
			return
		case <-time.After(20 * time.Millisecond):
			runtime.ReadMemStats(&m)
			if m.Sys > peak.Load() {
				peak.Store(m.Sys)
			}
		}
	}
}

func TestSpike(t *testing.T) {
	root := t.TempDir()
	bare := filepath.Join(root, "r.git")
	if _, err := git.PlainInit(bare, true); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(bare, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644)
	srv := spikeServer(t, bare)
	defer srv.Close()
	url := srv.URL + "/r.git"

	// (a) ~200 MB of incompressible data pushed in one pack.
	work := filepath.Join(root, "w")
	_ = os.MkdirAll(work, 0o755)
	g(t, work, "init", "-q", "-b", "main")
	buf := make([]byte, 10<<20)
	for i := 0; i < 20; i++ {
		_, _ = rand.Read(buf)
		if err := os.WriteFile(filepath.Join(work, fmt.Sprintf("blob%02d.bin", i)), buf, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g(t, work, "add", ".")
	g(t, work, "commit", "-q", "-m", "big")
	g(t, work, "config", "pack.threads", "1")

	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	var peak atomic.Uint64
	stop := make(chan struct{})
	go heapPeak(stop, &peak)
	start := time.Now()
	g(t, work, "push", "-q", url, "main")
	close(stop)
	t.Logf("(a) 200MB push: %v, process Sys baseline=%dMB peak=%dMB growth=%dMB",
		time.Since(start), base.Sys>>20, peak.Load()>>20, (peak.Load()-base.Sys)>>20)

	// (d) fsck oracle.
	t.Log("(d) fsck:", g(t, bare, "fsck", "--strict"))

	if os.Getenv("SPIKE_CLONE_ONLY") != "" {
		cs := time.Now()
		g(t, root, "clone", "-q", url, filepath.Join(root, "c0"))
		t.Logf("clone 200MB (skipdelta=%q): %v", os.Getenv("SPIKE_SKIPDELTA"), time.Since(cs))
		return
	}
	// (b) full + shallow clone.
	c1 := filepath.Join(root, "c1")
	cs := time.Now()
	g(t, root, "clone", "-q", url, c1)
	t.Logf("(b) full clone of 200MB: %v", time.Since(cs))
	for i := 0; i < 3; i++ { // add history
		_ = os.WriteFile(filepath.Join(work, "f.txt"), []byte(fmt.Sprint(i)), 0o644)
		g(t, work, "add", "f.txt")
		g(t, work, "commit", "-q", "-m", fmt.Sprint("c", i))
	}
	g(t, work, "push", "-q", url, "main")
	c2 := filepath.Join(root, "c2")
	g(t, root, "clone", "-q", "--depth", "1", url, c2)
	t.Log("(b) shallow log lines:", g(t, c2, "rev-list", "--count", "HEAD"))
	g(t, c1, "pull", "-q")
	g(t, c2, "fetch", "-q", "--deepen", "2")

	// (c) concurrent pushes to distinct branches + fetches.
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			d := filepath.Join(root, fmt.Sprintf("p%d", i))
			g(t, root, "clone", "-q", url, d)
			_ = os.WriteFile(filepath.Join(d, "x.txt"), []byte(fmt.Sprint(i)), 0o644)
			g(t, d, "add", "x.txt")
			g(t, d, "commit", "-q", "-m", "x")
			g(t, d, "push", "-q", "origin", fmt.Sprintf("HEAD:refs/heads/b%d", i))
			g(t, d, "fetch", "-q")
		}(i)
	}
	wg.Wait()
	t.Log("(c) fsck after concurrency:", g(t, bare, "fsck", "--strict"))
	_ = context.Background
	_ = io.Discard
}
