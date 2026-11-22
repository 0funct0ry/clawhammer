package app

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// The CLI client path end to end: login, create, list, view and clone, with no git binary involved.
func TestCLIClientFlow(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	pat := e.newPAT(cookie, csrf, "cli", "repo:read", "repo:write")
	hosts := filepath.Join(t.TempDir(), "cfg", "hosts.toml")
	t.Setenv("CLAWHAMMER_HOSTS", hosts)
	ctx := t.Context()
	var out bytes.Buffer

	if err := client.Login(ctx, srv.URL, "cwh_pat_"+strings.Repeat("z", 32), &out); err == nil {
		t.Fatal("a bogus token must not log in")
	}
	if err := client.Login(ctx, srv.URL, pat, &out); err != nil || !strings.Contains(out.String(), "as boss") {
		t.Fatal(err, out.String())
	}
	if fi, err := os.Stat(hosts); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("hosts.toml must be 0600: %v %v", fi, err)
	}
	out.Reset()
	if err := client.Status(ctx, "", &out); err != nil || !strings.Contains(out.String(), "boss") {
		t.Fatal(err, out.String())
	}

	out.Reset()
	err := client.RepoCreate(ctx, "", client.RepoCreateParams{Name: "atlas-api", Description: "API", Visibility: "public", Readme: true}, &out, output.Options{})
	if err != nil || !strings.Contains(out.String(), "Created boss/atlas-api") {
		t.Fatal(err, out.String())
	}
	if err := client.RepoCreate(ctx, "", client.RepoCreateParams{Name: "atlas-api"}, &out, output.Options{}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate: %v", err)
	}
	out.Reset()
	if err := client.RepoList(ctx, "", "", 10, &out, output.Options{JQ: ".repos[].name"}); err != nil || strings.TrimSpace(out.String()) != "atlas-api" {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := client.RepoList(ctx, "", "", 10, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "boss/atlas-api") {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := client.RepoView(ctx, "", "boss/atlas-api", false, &out, output.Options{JSON: true}); err != nil || !strings.Contains(out.String(), `"default_branch": "main"`) {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := client.RepoView(ctx, "", "boss/atlas-api", true, &out, output.Options{}); err != nil || strings.TrimSpace(out.String()) != strings.TrimSuffix(strings.TrimSpace(out.String()), ".git") || !strings.HasSuffix(strings.TrimSpace(out.String()), "/boss/atlas-api") {
		t.Fatalf("--web must print the browser URL, got %q (%v)", out.String(), err)
	}

	dir := filepath.Join(t.TempDir(), "clone")
	if err := client.RepoClone(ctx, "", "boss/atlas-api", dir, "", 0, false, &out); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "README.md")); !strings.Contains(string(b), "atlas-api") {
		t.Fatalf("clone missing README: %q", b)
	}
	if err := client.RepoClone(ctx, "", "boss/atlas-api", filepath.Join(t.TempDir(), "s"), "", 0, true, &out); err == nil || !strings.Contains(err.Error(), "does not offer SSH") {
		t.Fatalf("--ssh against a server without SSH must say so: %v", err)
	}

	if err := client.Logout("", &out); err != nil {
		t.Fatal(err)
	}
	if err := client.Status(ctx, "", &out); err == nil {
		t.Fatal("status after logout must fail")
	}
}

// `repo clone --ssh` and git_protocol = "ssh": built-in SSH client, trust on first use, no ssh binary.
func TestCLICloneOverSSH(t *testing.T) {
	e := newEnv(t, "invite")
	e.cfg.SSH.Listen = "127.0.0.1:0"
	srv, err := NewSSH(e.cfg, e.dep, nil)
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve() }()
	t.Cleanup(func() { _ = srv.Shutdown(t.Context()) })
	cookie, csrf := e.setup()
	hs := httptest.NewServer(e.h)
	defer hs.Close()
	pat := e.newPAT(cookie, csrf, "cli", "repo:read", "repo:write")
	hosts := filepath.Join(t.TempDir(), "cfg", "hosts.toml")
	t.Setenv("CLAWHAMMER_HOSTS", hosts)
	ctx := t.Context()
	var out bytes.Buffer
	if err := client.Login(ctx, hs.URL, pat, &out); err != nil {
		t.Fatal(err)
	}
	if err := client.RepoCreate(ctx, "", client.RepoCreateParams{Name: "atlas-api", Readme: true}, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}

	// A fresh ed25519 key, registered through the API and handed to the CLI via hosts.toml.
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	blk, _ := gossh.MarshalPrivateKey(priv, "")
	keyFile := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(blk), 0o600); err != nil {
		t.Fatal(err)
	}
	sp, _ := gossh.NewPublicKey(pub)
	if w := e.do("POST", "/api/v1/user/keys", map[string]any{"title": "cli", "key": strings.TrimSpace(string(gossh.MarshalAuthorizedKey(sp)))}, cookie, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	t.Setenv("CLAWHAMMER_SSH_KEY", keyFile)
	t.Setenv("HOME", t.TempDir()) // no ~/.ssh keys to fall back on

	dir := filepath.Join(t.TempDir(), "clone")
	if err := client.RepoClone(ctx, "", "boss/atlas-api", dir, "", 0, true, &out); err != nil {
		t.Fatalf("ssh clone: %v\n%s", err, out.String())
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "README.md")); !strings.Contains(string(b), "atlas-api") {
		t.Fatalf("clone missing README: %q", b)
	}
	if !strings.Contains(out.String(), "Trusting the SSH host key") {
		t.Fatalf("first use must be announced: %s", out.String())
	}
	saved, _ := os.ReadFile(hosts)
	if !strings.Contains(string(saved), srv.HostKeyFingerprint()) {
		t.Fatalf("host key fingerprint not remembered:\n%s", saved)
	}
	// Second clone verifies against the remembered key silently.
	out.Reset()
	if err := client.RepoClone(ctx, "", "boss/atlas-api", filepath.Join(t.TempDir(), "again"), "", 0, true, &out); err != nil || strings.Contains(out.String(), "Trusting") {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if err := client.RepoClone(ctx, "", "boss/atlas-api", filepath.Join(t.TempDir(), "shallow"), "", 1, true, &out); err != nil {
		t.Fatalf("shallow ssh clone: %v", err)
	}
	// A changed host key is refused.
	bad := strings.ReplaceAll(string(saved), srv.HostKeyFingerprint(), "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	if err := os.WriteFile(hosts, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := client.RepoClone(ctx, "", "boss/atlas-api", filepath.Join(t.TempDir(), "mitm"), "", 0, true, &out); err == nil || !strings.Contains(err.Error(), "host key changed") {
		t.Fatalf("a changed host key must be refused: %v", err)
	}
}
