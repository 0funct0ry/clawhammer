package client_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/object"

	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
)

// TestHermetic runs the real server binary with an EMPTY PATH (no git, no sh, nothing to exec) and
// does create, clone, push and fetch against it using only the built-in client (SPEC §7.5).
// Later milestones extend it. In CI the same binary runs in a distroless image (make hermetic).
func TestHermetic(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the server binary")
	}
	dir := t.TempDir()
	bin := os.Getenv("CLAWHAMMER_BIN") // set by the distroless image (Dockerfile.hermetic)
	if bin == "" {
		bin = filepath.Join(dir, "clawhammer")
		build := exec.Command("go", "build", "-o", bin, "github.com/0funct0ry/clawhammer")
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	_ = ln.Close()
	base := "http://" + addr
	data := filepath.Join(dir, "data")
	env := []string{"PATH=", "HOME=" + dir, "CLAWHAMMER_SERVER__URL=" + base}

	boot := exec.Command(bin, "admin", "bootstrap", "--username", "boss", "--email", "b@x.io", "--password-stdin", "-d", data)
	boot.Env, boot.Stdin = env, strings.NewReader("long enough pw\n")
	if out, err := boot.CombinedOutput(); err != nil {
		t.Fatalf("bootstrap: %v\n%s", err, out)
	}
	srv := exec.Command(bin, "server", "-l", addr, "-d", data, "-u", base)
	srv.Env = env
	var logs bytes.Buffer
	srv.Stderr = &logs
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Process.Kill(); _, _ = srv.Process.Wait() })
	for i := 0; ; i++ {
		if r, err := http.Get(base + "/healthz"); err == nil {
			_ = r.Body.Close()
			break
		}
		if i > 100 {
			t.Fatalf("server did not start:\n%s", logs.String())
		}
		time.Sleep(50 * time.Millisecond)
	}

	call := func(method, path string, body any, cookie *http.Cookie, csrf string) (map[string]any, *http.Response) {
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
		return m, res
	}
	m, res := call("POST", "/auth/sign-in", map[string]string{"login": "boss", "password": "long enough pw"}, nil, "")
	if res.StatusCode != 200 {
		t.Fatalf("sign-in %d %v\n%s", res.StatusCode, m, logs.String())
	}
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == "cwh_session" {
			cookie = c
		}
	}
	csrf := m["csrf"].(string)
	m, _ = call("POST", "/user/tokens", map[string]any{"name": "t", "scopes": []string{"repo:read", "repo:write"}}, cookie, csrf)
	tok := m["secret"].(string)
	m, res = call("POST", "/repos", map[string]any{"name": "atlas-api", "readme": true}, cookie, csrf)
	if res.StatusCode != 201 {
		t.Fatalf("create repo %d %v", res.StatusCode, m)
	}
	url := m["clone"].(map[string]any)["http"].(string)
	if !strings.HasPrefix(url, base) {
		t.Fatalf("clone url %q", url)
	}

	ctx := context.Background()
	c1 := filepath.Join(dir, "c1")
	if err := gclient.Clone(ctx, gclient.CloneOptions{URL: url, Dir: c1, Token: tok}); err != nil {
		t.Fatalf("clone: %v\n%s", err, logs.String())
	}
	if b, _ := os.ReadFile(filepath.Join(c1, "README.md")); !strings.Contains(string(b), "atlas-api") {
		t.Fatalf("README missing: %q", b)
	}
	// Commit and push with the built-in engine.
	r, _ := git.PlainOpen(c1)
	wt, _ := r.Worktree()
	_ = os.WriteFile(filepath.Join(c1, "main.go"), []byte("package main\n"), 0o644)
	_, _ = wt.Add("main.go")
	sig := &object.Signature{Name: "t", Email: "t@x.io", When: time.Now()}
	if _, err := wt.Commit("add main.go", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
	if err := gclient.Push(ctx, c1, url, tok, "refs/heads/main:refs/heads/main"); err != nil {
		t.Fatalf("push: %v\n%s", err, logs.String())
	}
	// A second clone sees the push; fetch from the first picks up a later one.
	c2 := filepath.Join(dir, "c2")
	if err := gclient.Clone(ctx, gclient.CloneOptions{URL: url, Dir: c2, Token: tok}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(c2, "main.go")); err != nil {
		t.Fatal("pushed file missing in a fresh clone")
	}
	r2, _ := git.PlainOpen(c2)
	wt2, _ := r2.Worktree()
	_ = os.WriteFile(filepath.Join(c2, "more.go"), []byte("package main\n"), 0o644)
	_, _ = wt2.Add("more.go")
	if _, err := wt2.Commit("add more.go", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
	if err := gclient.Push(ctx, c2, url, tok, "refs/heads/main:refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if err := gclient.Fetch(ctx, c1, url, tok, 0); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	ref, err := r.Reference("refs/remotes/origin/main", true)
	if err != nil {
		t.Fatal(err)
	}
	head2, _ := r2.Head()
	if ref.Hash() != head2.Hash() {
		t.Fatal("fetch did not bring the second push")
	}
	_ = fmt.Sprint
}
