package app

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	if err := client.RepoView(ctx, "", "boss/atlas-api", &out, output.Options{JSON: true}); err != nil || !strings.Contains(out.String(), `"default_branch": "main"`) {
		t.Fatal(err, out.String())
	}

	dir := filepath.Join(t.TempDir(), "clone")
	if err := client.RepoClone(ctx, "", "boss/atlas-api", dir, "", 0, false, &out); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "README.md")); !strings.Contains(string(b), "atlas-api") {
		t.Fatalf("clone missing README: %q", b)
	}
	if err := client.RepoClone(ctx, "", "boss/atlas-api", dir, "", 0, true, &out); err == nil {
		t.Fatal("--ssh is not available yet")
	}

	if err := client.Logout("", &out); err != nil {
		t.Fatal(err)
	}
	if err := client.Status(ctx, "", &out); err == nil {
		t.Fatal("status after logout must fail")
	}
}
