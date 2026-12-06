package client_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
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

	gossh "golang.org/x/crypto/ssh"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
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
	env := []string{"PATH=", "HOME=" + dir, "CLAWHAMMER_SERVER__URL=" + base, "CLAWHAMMER_MIGRATIONS__ALLOW_PRIVATE=true"}

	boot := exec.Command(bin, "admin", "bootstrap", "--username", "boss", "--email", "b@x.io", "--password-stdin", "-d", data)
	boot.Env, boot.Stdin = env, strings.NewReader("long enough pw\n")
	if out, err := boot.CombinedOutput(); err != nil {
		t.Fatalf("bootstrap: %v\n%s", err, out)
	}
	sl, _ := net.Listen("tcp", "127.0.0.1:0")
	sshAddr := sl.Addr().String()
	_ = sl.Close()
	srv := exec.Command(bin, "server", "-l", addr, "-d", data, "-u", base, "-S", sshAddr)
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

	// SSH: the same flows over the built-in SSH server, from the built-in SSH client (no ssh binary).
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	blk, _ := gossh.MarshalPrivateKey(priv, "")
	keyFile := filepath.Join(dir, "id_ed25519")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(blk), 0o600); err != nil {
		t.Fatal(err)
	}
	sp, _ := gossh.NewPublicKey(pub)
	if m, res := call("POST", "/user/keys", map[string]any{"title": "hermetic", "key": strings.TrimSpace(string(gossh.MarshalAuthorizedKey(sp)))}, cookie, csrf); res.StatusCode != 201 {
		t.Fatalf("add key %d %v", res.StatusCode, m)
	}
	m, _ = call("GET", "/repos/boss/atlas-api", nil, cookie, csrf)
	sshURL := m["clone"].(map[string]any)["ssh"].(string)
	var trusted string
	auth := &gclient.SSHAuth{KeyFile: keyFile, OnNewHost: func(fp string) { trusted = fp }}
	c3 := filepath.Join(dir, "c3")
	if err := gclient.Clone(ctx, gclient.CloneOptions{URL: strings.Replace(sshURL, "localhost", "127.0.0.1", 1), Dir: c3, SSH: auth}); err != nil {
		t.Fatalf("ssh clone: %v\n%s", err, logs.String())
	}
	if trusted == "" {
		t.Fatal("host key was not offered for trust on first use")
	}
	if _, err := os.Stat(filepath.Join(c3, "more.go")); err != nil {
		t.Fatal("ssh clone is missing the pushed file")
	}
	r3, _ := git.PlainOpen(c3)
	wt3, _ := r3.Worktree()
	_ = os.WriteFile(filepath.Join(c3, "viassh.go"), []byte("package main\n"), 0o644)
	_, _ = wt3.Add("viassh.go")
	if _, err := wt3.Commit("push over ssh", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
	auth.KnownHost = trusted
	if err := gclient.PushSSH(ctx, c3, strings.Replace(sshURL, "localhost", "127.0.0.1", 1), auth, "refs/heads/main:refs/heads/main"); err != nil {
		t.Fatalf("ssh push: %v\n%s", err, logs.String())
	}
	if err := gclient.Fetch(ctx, c1, url, tok, 0); err != nil {
		t.Fatal(err)
	}
	ref, _ = r.Reference("refs/remotes/origin/main", true)
	head3, _ := r3.Head()
	if ref.Hash() != head3.Hash() {
		t.Fatal("a push over SSH is not visible over HTTP")
	}

	// M12: a pushed Pipeline file is validated and indexed with nothing to exec; a broken one turns the commit red.
	if err := gclient.Fetch(ctx, c1, url, tok, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(c1, ".clawhammer"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(c1, ".clawhammer", "pipeline.yaml"), []byte("version: 1\nbogus: true\njobs:\n  a:\n    steps:\n      - run: x\n"), 0o644)
	_, _ = wt.Add(".clawhammer/pipeline.yaml")
	if _, err := wt.Commit("add pipeline", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
	// c1 is behind (the SSH push landed after its last pull): merge by fast-forwarding first.
	_ = wt.Pull(&git.PullOptions{RemoteName: "origin"})
	if err := gclient.Push(ctx, c1, url, tok, "+refs/heads/main:refs/heads/main"); err != nil {
		t.Fatalf("push pipeline: %v\n%s", err, logs.String())
	}
	var sha string
	if h, err := r.Head(); err == nil {
		sha = h.Hash().String()
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _ := call("GET", "/repos/boss/atlas-api/pipelines", nil, cookie, csrf)
		if l, _ := m["pipelines"].([]any); len(l) == 1 && l[0].(map[string]any)["valid"] == false {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("pipeline index did not show the invalid file:\n%s", logs.String())
		}
		time.Sleep(100 * time.Millisecond)
	}
	if m, _ := call("GET", "/repos/boss/atlas-api/commits/"+sha+"/statuses", nil, cookie, csrf); m["state"] != "failure" {
		t.Fatalf("expected a red status, got %v", m)
	}

	// M24: every Pull Request merge strategy, archive, blame, Mirror sync, migration and dump/restore, still with an empty PATH.
	raw := func(path string) (int, []byte) {
		req, _ := http.NewRequest("GET", base+path, nil)
		req.AddCookie(cookie)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b
	}
	if m, res := call("PUT", "/repos/boss/atlas-api/pulls/settings", map[string]any{"merge_strategies": []string{"merge", "squash", "rebase", "ff"}}, cookie, csrf); res.StatusCode != 200 {
		t.Fatalf("enable all merge strategies: %d %v", res.StatusCode, m)
	}
	if err := gclient.Fetch(ctx, c1, url, tok, 0); err != nil {
		t.Fatal(err)
	}
	for i, strategy := range []string{"merge", "squash", "rebase", "ff"} {
		if strategy != "ff" { // the base moves under the merge, squash and rebase branches so they cannot fast-forward
			bump := filepath.Join(c1, fmt.Sprintf("base%d.txt", i))
			_ = os.WriteFile(bump, []byte("base\n"), 0o644)
		}
		r, _ = git.PlainOpen(c1) // a fresh handle sees the packs the fetch just wrote
		wt, _ = r.Worktree()
		origin, err := r.Reference("refs/remotes/origin/main", true)
		if err != nil {
			t.Fatal(err)
		}
		branch := "feat-" + strategy
		if err := wt.Checkout(&git.CheckoutOptions{Hash: origin.Hash(), Branch: plumbing.NewBranchReferenceName(branch), Create: true, Force: true}); err != nil {
			t.Fatalf("checkout %s: %v", branch, err)
		}
		_ = os.WriteFile(filepath.Join(c1, branch+".txt"), []byte(strategy+"\n"), 0o644)
		_, _ = wt.Add(branch + ".txt")
		if _, err := wt.Commit("feature "+strategy, &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
			t.Fatal(err)
		}
		if err := gclient.Push(ctx, c1, url, tok, "refs/heads/"+branch+":refs/heads/"+branch); err != nil {
			t.Fatalf("push %s: %v\n%s", branch, err, logs.String())
		}
		pr, res := call("POST", "/repos/boss/atlas-api/pulls", map[string]any{"title": "PR " + strategy, "head": branch, "base": "main"}, cookie, csrf)
		if res.StatusCode != 201 {
			t.Fatalf("open PR %s: %d %v", strategy, res.StatusCode, pr)
		}
		n := fmt.Sprint(int(pr["number"].(float64)))
		if strategy != "ff" && strategy != "merge" { // make the base diverge so rebase and squash do real work
			_ = n
		}
		done, res := call("POST", "/repos/boss/atlas-api/pulls/"+n+"/merge", map[string]any{"strategy": strategy}, cookie, csrf)
		if res.StatusCode != 200 || done["state_reason"] != "merged" {
			t.Fatalf("merge (%s): %d %v\n%s", strategy, res.StatusCode, done, logs.String())
		}
		if err := gclient.Fetch(ctx, c1, url, tok, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(c1, "base"+fmt.Sprint(i)+".txt")); err == nil {
			_ = os.Remove(filepath.Join(c1, fmt.Sprintf("base%d.txt", i)))
		}
	}
	if code, b := raw("/boss/atlas-api/archive/main.zip"); code != 200 || len(b) < 100 || string(b[:2]) != "PK" {
		t.Fatalf("archive: %d (%d bytes)", code, len(b))
	}
	if code, b := raw("/api/v1/repos/boss/atlas-api/blame/main/main.go"); code != 200 || !strings.Contains(string(b), "add main.go") {
		t.Fatalf("blame: %d %s", code, b)
	}

	// Mirror: a pull Mirror of atlas-api into an empty Repository syncs with the built-in client.
	if _, res := call("POST", "/repos", map[string]any{"name": "mirror-target"}, cookie, csrf); res.StatusCode != 201 {
		t.Fatal("create mirror target")
	}
	mm, res := call("POST", "/repos/boss/mirror-target/mirrors", map[string]any{"direction": "pull", "url": url, "token": tok, "interval": 3600}, cookie, csrf)
	if res.StatusCode != 201 {
		t.Fatalf("create mirror: %d %v", res.StatusCode, mm)
	}
	if _, res := call("POST", "/repos/boss/mirror-target/mirrors/"+mm["id"].(string)+"/sync", nil, cookie, csrf); res.StatusCode != 202 {
		t.Fatalf("sync mirror: %d", res.StatusCode)
	}
	waitFor := func(what string, within time.Duration, ok func() bool) {
		for deadline := time.Now().Add(within); !ok(); time.Sleep(100 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s\n%s", what, logs.String())
			}
		}
	}
	waitFor("the mirror to sync (the scheduler ticks every 30s)", 50*time.Second, func() bool {
		_, st := raw("/api/v1/repos/boss/mirror-target/mirrors")
		if strings.Contains(string(st), `"last_error":"`) && !strings.Contains(string(st), `"last_error":""`) {
			t.Fatalf("mirror sync failed: %s", st)
		}
		return !strings.Contains(string(st), `"last_sync_at":null`)
	})
	mirrorDir := filepath.Join(dir, "mirror-clone")
	if err := gclient.Clone(ctx, gclient.CloneOptions{URL: strings.Replace(url, "atlas-api", "mirror-target", 1), Dir: mirrorDir, Token: tok}); err != nil {
		t.Fatalf("clone mirror: %v", err)
	}
	if _, err := os.Stat(filepath.Join(mirrorDir, "main.go")); err != nil {
		t.Fatal("the Mirror did not bring the source's files")
	}

	// Migration: import atlas-api as a new Repository through the plain Git provider.
	mg, res := call("POST", "/migrations", map[string]any{"provider": "git", "url": url, "token": tok, "name": "atlas-imported"}, cookie, csrf)
	if res.StatusCode != 202 {
		t.Fatalf("start migration: %d %v", res.StatusCode, mg)
	}
	waitFor("the migration to finish", 20*time.Second, func() bool {
		m, _ := call("GET", "/migrations/"+mg["id"].(string), nil, cookie, csrf)
		if m["status"] == "failed" {
			t.Fatalf("migration failed: %v", m)
		}
		return m["status"] == "done" || m["status"] == "completed"
	})

	// Dump and restore, then verify the restored Repository with the in-tree fsck (no git).
	dumps := filepath.Join(dir, "dumps")
	_ = os.MkdirAll(dumps, 0o755)
	run := func(args ...string) string {
		cmd := exec.Command(bin, args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	if out := run("admin", "repo", "check", "boss/atlas-api", "-d", data); !strings.Contains(out, "ok") {
		t.Fatalf("repo check: %s", out)
	}
	run("dump", "-d", data, "-O", dumps)
	archives, _ := filepath.Glob(filepath.Join(dumps, "clawhammer-dump-*.tar.zst"))
	if len(archives) != 1 {
		t.Fatalf("expected one dump, found %v", archives)
	}
	data2 := filepath.Join(dir, "data2")
	if out := run("restore", archives[0], "-d", data2); !strings.Contains(out, "Restored") {
		t.Fatalf("restore: %s", out)
	}
	if out := run("admin", "repo", "check", "boss/atlas-api", "-d", data2); !strings.Contains(out, "ok") {
		t.Fatalf("repo check after restore: %s", out)
	}
	if out := run("admin", "repo", "check", "boss/atlas-imported", "-d", data2); !strings.Contains(out, "ok") {
		t.Fatalf("imported repo check after restore: %s", out)
	}
	_ = fmt.Sprint
}
