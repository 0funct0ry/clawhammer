package app

import (
	"bytes"
	"context"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sshEnv starts the built-in SSH server on a random port next to the HTTP handler.
type sshEnv struct {
	*env
	port    string
	hostFP  string
	srvHTTP *httptest.Server
}

func newSSHEnv(t *testing.T) *sshEnv {
	t.Helper()
	for _, tool := range []string{"git", "ssh", "ssh-keygen"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	e := newEnv(t, "invite")
	e.cfg.SSH.Listen = "127.0.0.1:0"
	srv, err := NewSSH(e.cfg, e.dep, nil)
	if err != nil || srv == nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve() }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})
	_, port, _ := net.SplitHostPort(srv.Addr().String())
	return &sshEnv{env: e, port: port, hostFP: srv.HostKeyFingerprint(), srvHTTP: httptest.NewServer(e.h)}
}

// keygen creates an ed25519 key pair and returns the private key path and the public key line.
func keygen(t *testing.T, name string) (priv, pub string) {
	t.Helper()
	priv = filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", name, "-f", priv).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v\n%s", err, out)
	}
	b, _ := os.ReadFile(priv + ".pub")
	return priv, strings.TrimSpace(string(b))
}

func (s *sshEnv) sshCmd(key string) string {
	return "ssh -i " + key + " -o IdentitiesOnly=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR -o BatchMode=yes -p " + s.port
}

func (s *sshEnv) gitSSH(t *testing.T, key, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_SSH_COMMAND="+s.sshCmd(key), "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@x", "GIT_COMMITTER_NAME=a",
		"GIT_COMMITTER_EMAIL=a@x", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (s *sshEnv) ssh(t *testing.T, key string, remote ...string) (string, error) {
	t.Helper()
	args := strings.Fields(s.sshCmd(key))[1:]
	args = append(args, "git@127.0.0.1")
	args = append(args, remote...)
	var out bytes.Buffer
	cmd := exec.Command("ssh", args...)
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func TestGitOverSSH(t *testing.T) {
	s := newSSHEnv(t)
	cookie, csrf := s.setup()
	for _, n := range []string{"atlas-api", "other"} {
		if w := s.do("POST", "/api/v1/repos", map[string]any{"name": n}, cookie, csrf); w.Code != 201 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	// Meta and clone URLs advertise SSH.
	meta := s.do("GET", "/api/v1/meta", nil, "", "").json()["ssh"].(map[string]any)
	if meta["host_key_fingerprint"] != s.hostFP || !strings.HasSuffix(meta["host"].(string), ":"+s.port) {
		t.Fatalf("%v", meta)
	}
	r := s.do("GET", "/api/v1/repos/boss/atlas-api", nil, cookie, "")
	if got := r.json()["clone"].(map[string]any)["ssh"]; got != "ssh://git@localhost:"+s.port+"/boss/atlas-api.git" {
		t.Fatal(got)
	}

	priv, pub := keygen(t, "laptop")
	remote := "ssh://git@127.0.0.1:" + s.port + "/boss/atlas-api.git"

	// Unknown key: refused.
	work := t.TempDir()
	mustGit(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	if out, err := s.gitSSH(t, priv, work, "push", remote, "main"); err == nil {
		t.Fatalf("unknown key must be refused\n%s", out)
	}

	// Register the key through the API; invalid keys are refused.
	for _, bad := range []string{"", "ssh-ed25519 nope", "-----BEGIN OPENSSH PRIVATE KEY-----"} {
		if w := s.do("POST", "/api/v1/user/keys", map[string]any{"title": "x", "key": bad}, cookie, csrf); w.Code != 422 {
			t.Fatalf("%q: %d", bad, w.Code)
		}
	}
	w := s.do("POST", "/api/v1/user/keys", map[string]any{"title": "laptop", "key": pub}, cookie, csrf)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := s.do("POST", "/api/v1/user/keys", map[string]any{"title": "again", "key": pub}, cookie, csrf); w.Code != 409 {
		t.Fatal("duplicate must conflict", w.Code)
	}

	// Push, clone, fetch.
	if out, err := s.gitSSH(t, priv, work, "push", "-q", remote, "main"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	clone := filepath.Join(t.TempDir(), "c")
	if out, err := s.gitSSH(t, priv, filepath.Dir(clone), "clone", "-q", remote, clone); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(clone, "main.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "two")
	if out, err := s.gitSSH(t, priv, work, "push", "-q", remote, "main"); err != nil {
		t.Fatalf("second push: %v\n%s", err, out)
	}
	if out, err := s.gitSSH(t, priv, clone, "pull", "-q"); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(clone, "b.txt")); err != nil {
		t.Fatal(err)
	}
	// Shallow clone works (protocol v2 via GIT_PROTOCOL).
	if out, err := s.gitSSH(t, priv, filepath.Dir(clone), "clone", "-q", "--depth", "1", remote, filepath.Join(t.TempDir(), "shallow")); err != nil {
		t.Fatalf("shallow clone: %v\n%s", err, out)
	}
	// push bookkeeping: pushed_at, commit_index, event actor = key owner.
	repo := s.do("GET", "/api/v1/repos/boss/atlas-api", nil, cookie, "").json()["repo"].(map[string]any)
	if repo["empty"] != false || repo["pushed_at"] == nil {
		t.Fatalf("pushed_at not set: %v", repo)
	}
	// last_used_at is recorded.
	ks := s.do("GET", "/api/v1/user/keys", nil, cookie, "").json()["keys"].([]any)
	if len(ks) != 1 || ks[0].(map[string]any)["last_used_at"] == nil {
		t.Fatalf("%v", ks)
	}

	// whoami and refusals; no shell.
	if out, err := s.ssh(t, priv, "clawhammer", "whoami"); err != nil || !strings.Contains(out, "Hi boss!") || !strings.Contains(out, `"laptop"`) {
		t.Fatalf("whoami: %v %q", err, out)
	}
	if out, err := s.ssh(t, priv, "ls", "-la"); err == nil || !strings.Contains(out, "no shell") {
		t.Fatalf("other commands must get help and a failing status: %v %q", err, out)
	}
	if out, err := s.ssh(t, priv); err == nil || !strings.Contains(out, "no shell") {
		t.Fatalf("interactive shell must be refused: %v %q", err, out)
	}
	if out, err := s.ssh(t, priv, "git-upload-pack '/boss/missing.git'"); err == nil || !strings.Contains(out, "Repository not found") {
		t.Fatalf("%v %q", err, out)
	}
	// git archive over SSH.
	archive := filepath.Join(t.TempDir(), "a.tar")
	if out, err := s.gitSSH(t, priv, work, "archive", "--remote="+remote, "-o", archive, "main"); err != nil {
		t.Fatalf("archive: %v\n%s", err, out)
	}
	if fi, err := os.Stat(archive); err != nil || fi.Size() == 0 {
		t.Fatal("empty archive")
	}

	// A removed key stops working.
	id := ks[0].(map[string]any)["id"].(string)
	if w := s.do("DELETE", "/api/v1/user/keys/"+id, nil, cookie, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if out, err := s.gitSSH(t, priv, work, "push", remote, "main"); err == nil {
		t.Fatalf("a removed key must stop working\n%s", out)
	}
}

func TestDeployKeysOverSSH(t *testing.T) {
	s := newSSHEnv(t)
	cookie, csrf := s.setup()
	if w := s.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api"}, cookie, csrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := s.do("POST", "/api/v1/repos", map[string]any{"name": "other"}, cookie, csrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	ro, roPub := keygen(t, "ci-ro")
	rw, rwPub := keygen(t, "ci-rw")
	base := "/api/v1/repos/boss/atlas-api/deploy_keys"
	w := s.do("POST", base, map[string]any{"title": "ci-ro", "key": roPub}, cookie, csrf)
	if w.Code != 201 || w.json()["key"].(map[string]any)["read_only"] != true {
		t.Fatalf("deploy keys default to read-only: %d %s", w.Code, w.Body.String())
	}
	if w := s.do("POST", base, map[string]any{"title": "ci-rw", "key": rwPub, "read_only": false}, cookie, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := s.do("POST", base, map[string]any{"title": "dup", "key": roPub}, cookie, csrf); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w := s.do("GET", base, nil, cookie, ""); len(w.json()["keys"].([]any)) != 2 {
		t.Fatal(w.Body.String())
	}
	if w := s.do("GET", base, nil, "", ""); w.Code != 401 {
		t.Fatalf("anonymous: %d", w.Code)
	}

	work := t.TempDir()
	mustGit(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "f"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	remote := "ssh://git@127.0.0.1:" + s.port + "/boss/atlas-api.git"
	other := "ssh://git@127.0.0.1:" + s.port + "/boss/other.git"

	// Read-only key: cannot push, can clone after the rw key seeds the repository.
	if out, err := s.gitSSH(t, ro, work, "push", remote, "main"); err == nil || !strings.Contains(out, "read-only") {
		t.Fatalf("read-only deploy key must not push: %v\n%s", err, out)
	}
	if out, err := s.gitSSH(t, rw, work, "push", "-q", remote, "main"); err != nil {
		t.Fatalf("write deploy key must push: %v\n%s", err, out)
	}
	if out, err := s.gitSSH(t, ro, t.TempDir(), "clone", "-q", remote, filepath.Join(t.TempDir(), "c")); err != nil {
		t.Fatalf("read-only deploy key must clone: %v\n%s", err, out)
	}
	// A deploy key reaches only its own repository, and a private one looks missing.
	if out, err := s.gitSSH(t, rw, work, "push", other, "main"); err == nil || !strings.Contains(out, "not found") {
		t.Fatalf("deploy key must not reach other repositories: %v\n%s", err, out)
	}
	if out, err := s.ssh(t, ro, "clawhammer", "whoami"); err != nil || !strings.Contains(out, "read-only deploy key") || !strings.Contains(out, "boss/atlas-api") {
		t.Fatalf("whoami: %v %q", err, out)
	}
	// Removing a deploy key revokes access.
	keys := s.do("GET", base, nil, cookie, "").json()["keys"].([]any)
	for _, k := range keys {
		m := k.(map[string]any)
		if m["title"] == "ci-rw" {
			if w := s.do("DELETE", base+"/"+m["id"].(string), nil, cookie, csrf); w.Code != 204 {
				t.Fatal(w.Code)
			}
		}
	}
	if out, err := s.gitSSH(t, rw, work, "push", remote, "main"); err == nil {
		t.Fatalf("removed deploy key must stop working\n%s", out)
	}
}
