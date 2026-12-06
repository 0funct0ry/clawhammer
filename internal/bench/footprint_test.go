// Package bench holds the footprint benchmarks of SPEC §20.4. They run the real server binary, load it the way
// the budget table describes and fail when a measure goes over its threshold. They are skipped unless
// CLAWHAMMER_BENCH=1, so `make test` stays fast; the nightly workflow runs them (`make bench`).
//
// Thresholds default to the SPEC budget and can be tightened or loosened with BENCH_MAX_* variables, e.g. for
// a slower runner; BENCH_PUSH_MB sets the size of the push that measures RSS growth (SPEC: 1024).
package bench

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/object"

	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
)

func envFloat(name string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(name), 64); err == nil && v > 0 {
		return v
	}
	return def
}

// rssMB returns the resident set size of pid in MB (Linux /proc, otherwise ps).
func rssMB(t *testing.T, pid int) float64 {
	t.Helper()
	if runtime.GOOS == "linux" {
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "VmRSS:") {
				kb, _ := strconv.ParseFloat(strings.Fields(l)[1], 64)
				return kb / 1024
			}
		}
	}
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		t.Fatal(err)
	}
	kb, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return kb / 1024
}

func settle() { time.Sleep(2 * time.Second) }

func TestFootprint(t *testing.T) {
	if os.Getenv("CLAWHAMMER_BENCH") != "1" {
		t.Skip("set CLAWHAMMER_BENCH=1 to run the footprint benchmarks")
	}
	dir := t.TempDir()
	bin := os.Getenv("CLAWHAMMER_BIN")
	if bin == "" {
		bin = filepath.Join(dir, "clawhammer")
		args := []string{"build", "-trimpath", "-ldflags", "-s -w", "-o", bin}
		if _, err := os.Stat("../../web/dist/index.html"); err == nil {
			args = append(args, "-tags", "embedui")
		}
		cmd := exec.Command("go", append(args, "github.com/0funct0ry/clawhammer")...)
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
	}
	report := map[string]float64{}
	check := func(name string, got, max float64, unit string) {
		t.Helper()
		report[name] = got
		t.Logf("%-28s %10.1f %s (budget %.0f)", name, got, unit, max)
		if got > max {
			t.Errorf("%s: %.1f %s is over the budget of %.0f %s", name, got, unit, max, unit)
		}
	}

	fi, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	check("binary_size_mb", float64(fi.Size())/1048576, envFloat("BENCH_MAX_BINARY_MB", 60), "MB")

	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	_ = ln.Close()
	base := "http://" + addr
	data := filepath.Join(dir, "data")
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "CLAWHAMMER_SERVER__URL=" + base, "CLAWHAMMER_MIGRATIONS__ENABLED=false"}
	boot := exec.Command(bin, "admin", "bootstrap", "--username", "boss", "--email", "b@x.io", "--password-stdin", "-d", data)
	boot.Env, boot.Stdin = env, strings.NewReader("long enough pw\n")
	if out, err := boot.CombinedOutput(); err != nil {
		t.Fatalf("bootstrap: %v\n%s", err, out)
	}

	srv := exec.Command(bin, "server", "-l", addr, "-d", data, "-u", base)
	srv.Env = env
	var logs bytes.Buffer
	srv.Stderr = &logs
	start := time.Now()
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Process.Kill(); _, _ = srv.Process.Wait() })
	for i := 0; ; i++ {
		if r, err := http.Get(base + "/readyz"); err == nil {
			code := r.StatusCode
			_ = r.Body.Close()
			if code == 200 {
				break
			}
		}
		if i > 2000 {
			t.Fatalf("server did not become ready:\n%s", logs.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
	check("cold_start_ms", float64(time.Since(start).Milliseconds()), envFloat("BENCH_MAX_START_MS", 1000), "ms")
	settle()
	idle := rssMB(t, srv.Process.Pid)
	check("idle_rss_mb", idle, envFloat("BENCH_MAX_IDLE_RSS_MB", 60), "MB")

	// Load: 25 Users, 200 Repositories, 40 SSE clients.
	var cookie *http.Cookie
	var csrf string
	call := func(method, path string, body any) (map[string]any, int) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, base+"/api/v1"+path, rd)
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
			req.Header.Set("X-Clawhammer-CSRF", csrf)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(res.Body).Decode(&m)
		for _, c := range res.Cookies() {
			if c.Name == "cwh_session" {
				cookie = c
			}
		}
		return m, res.StatusCode
	}
	m, code := call("POST", "/auth/sign-in", map[string]string{"login": "boss", "password": "long enough pw"})
	if code != 200 {
		t.Fatalf("sign-in: %d", code)
	}
	csrf = m["csrf"].(string)
	for i := 0; i < 25; i++ {
		n := fmt.Sprintf("user%02d", i)
		if _, code := call("POST", "/admin/users", map[string]any{"username": n, "email": n + "@x.io", "password": "long enough pw"}); code != 201 {
			t.Fatalf("create user: %d", code)
		}
	}
	for i := 0; i < 200; i++ {
		if _, code := call("POST", "/repos", map[string]any{"name": fmt.Sprintf("seed-%03d", i), "visibility": "public", "readme": true}); code != 201 {
			t.Fatalf("create repository %d: %d", i, code)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for i := 0; i < int(envFloat("BENCH_SSE", 40)); i++ {
		req, _ := http.NewRequestWithContext(ctx, "GET", base+"/api/v1/events", nil)
		req.AddCookie(cookie)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		go func() { _, _ = io.Copy(io.Discard, res.Body) }()
	}
	settle()
	check("loaded_rss_mb", rssMB(t, srv.Process.Pid), envFloat("BENCH_MAX_LOADED_RSS_MB", 350), "MB")

	// Repository home page: server time p95 over repeated reads of the metadata and the root tree.
	var lat []float64
	for i := 0; i < 300; i++ {
		repo := fmt.Sprintf("/repos/boss/seed-%03d", i%200)
		t0 := time.Now()
		call("GET", repo, nil)
		call("GET", repo+"/tree/main/", nil)
		lat = append(lat, float64(time.Since(t0).Microseconds())/1000/2)
	}
	sort.Float64s(lat)
	check("home_p95_ms", lat[len(lat)*95/100], envFloat("BENCH_MAX_HOME_P95_MS", 80), "ms")

	// Push growth: RSS above idle while the server receives a large push (packs stream to disk).
	pushMB := int(envFloat("BENCH_PUSH_MB", 256))
	m, _ = call("POST", "/user/tokens", map[string]any{"name": "bench", "scopes": []string{"repo:read", "repo:write"}})
	tok := m["secret"].(string)
	url := base + "/boss/seed-000.git"
	work := filepath.Join(dir, "work")
	if err := gclient.Clone(context.Background(), gclient.CloneOptions{URL: url, Dir: work, Token: tok}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(work, "big.bin"))
	if err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 1<<20)
	for i := 0; i < pushMB; i++ {
		_, _ = rand.Read(chunk)
		if _, err := f.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	_ = f.Close()
	r, _ := git.PlainOpen(work)
	wt, _ := r.Worktree()
	if _, err := wt.Add("big.bin"); err != nil {
		t.Fatal(err)
	}
	sig := &object.Signature{Name: "b", Email: "b@x.io", When: time.Now()}
	if _, err := wt.Commit("big", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
	peak := 0.0
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(100 * time.Millisecond):
				if v := rssMB(t, srv.Process.Pid); v > peak {
					peak = v
				}
			}
		}
	}()
	err = gclient.Push(context.Background(), work, url, tok, "refs/heads/main:refs/heads/main")
	close(done)
	if err != nil {
		t.Fatalf("push of %d MB: %v\n%s", pushMB, err, logs.String())
	}
	check("push_rss_growth_mb", peak-idle, envFloat("BENCH_MAX_PUSH_GROWTH_MB", 200), "MB")

	if out := os.Getenv("BENCH_REPORT"); out != "" {
		b, _ := json.MarshalIndent(report, "", "  ")
		_ = os.WriteFile(out, b, 0o644)
	}
}
