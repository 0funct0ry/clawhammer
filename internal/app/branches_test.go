package app

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/client"
)

func TestBranchLifecycle(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "demo", "visibility": "public", "readme": true}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/demo"
	names := func() map[string]bool {
		r := e.do("GET", base+"/refs/branches", nil, boss, bcsrf)
		if r.Code != 200 {
			t.Fatal(r.Code, r.Body.String())
		}
		out := map[string]bool{}
		for _, x := range r.json()["items"].([]any) {
			out[x.(map[string]any)["name"].(string)] = true
		}
		return out
	}

	// Read-only users cannot create branches.
	if r := e.do("POST", base+"/branches", map[string]any{"name": "x"}, sarah, scsrf); r.Code != 403 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/branches", map[string]any{"name": "feature/a"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/branches", map[string]any{"name": "feature/a"}, boss, bcsrf); r.Code != 409 {
		t.Fatal(r.Code)
	}
	if r := e.do("POST", base+"/branches", map[string]any{"name": "bad..name"}, boss, bcsrf); r.Code != 422 && r.Code != 400 {
		t.Fatal(r.Code)
	}
	if r := e.do("PATCH", base+"/branches/feature/a", map[string]any{"name": "feature/b"}, boss, bcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if n := names(); n["feature/a"] || !n["feature/b"] {
		t.Fatal(n)
	}
	// The default branch is neither renamed nor deleted.
	if r := e.do("DELETE", base+"/branches/main", nil, boss, bcsrf); r.Code != 409 {
		t.Fatal(r.Code)
	}
	if r := e.do("PATCH", base+"/branches/main", map[string]any{"name": "trunk"}, boss, bcsrf); r.Code != 409 {
		t.Fatal(r.Code)
	}

	// Delete then restore.
	if r := e.do("DELETE", base+"/branches/feature/b", nil, boss, bcsrf); r.Code != 204 {
		t.Fatal(r.Code, r.Body.String())
	}
	if names()["feature/b"] {
		t.Fatal("still there")
	}
	if r := e.do("GET", base+"/branches/trash", nil, boss, bcsrf); r.Code != 200 || len(r.json()["branches"].([]any)) != 1 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/branches/restore", map[string]any{"name": "feature/b"}, boss, bcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if !names()["feature/b"] {
		t.Fatal("not restored")
	}
	if r := e.do("POST", base+"/branches/restore", map[string]any{"name": "feature/b"}, boss, bcsrf); r.Code != 404 {
		t.Fatal(r.Code)
	}

	// A protected branch refuses deletion.
	if r := e.do("POST", base+"/protection", map[string]any{"pattern": "release/*", "rules": map[string]any{"block_deletion": true}}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/branches", map[string]any{"name": "release/1"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	r := e.do("DELETE", base+"/branches/release/1", nil, boss, bcsrf)
	if r.Code != 403 && r.Code != 422 && r.Code != 409 {
		t.Fatal(r.Code, r.Body.String())
	}
	rr := e.do("GET", base+"/refs/branches", nil, boss, bcsrf)
	prot := map[string]bool{}
	for _, x := range rr.json()["items"].([]any) {
		m := x.(map[string]any)
		prot[m["name"].(string)], _ = m["protected"].(bool)
	}
	if !prot["release/1"] || prot["feature/b"] {
		t.Fatal(prot)
	}
	if !names()["release/1"] {
		t.Fatal("protected branch was deleted")
	}
}

func TestArchiveAndLanguages(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "demo", "visibility": "public", "readme": true, "license": "MIT"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/demo"

	z := e.do("GET", base+"/archive/main.zip", nil, boss, bcsrf)
	if z.Code != 200 || z.Header().Get("Content-Type") != "application/zip" {
		t.Fatal(z.Code, z.Header())
	}
	zr, err := zip.NewReader(bytes.NewReader(z.Body.Bytes()), int64(z.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range zr.File {
		if f.Name == "demo-main/README.md" {
			found = true
		}
	}
	if !found {
		t.Fatalf("README missing from zip: %d files", len(zr.File))
	}

	g := e.do("GET", base+"/archive/main.tar.gz", nil, boss, bcsrf)
	gz, err := gzip.NewReader(bytes.NewReader(g.Body.Bytes()))
	if g.Code != 200 || err != nil {
		t.Fatal(g.Code, err)
	}
	tr := tar.NewReader(gz)
	n := 0
	for {
		h, err := tr.Next()
		if err != nil {
			break
		}
		if h.Name == "demo-main/README.md" {
			n++
		}
	}
	if n != 1 {
		t.Fatal("README missing from tar.gz")
	}
	if r := e.do("GET", base+"/archive/nope.zip", nil, boss, bcsrf); r.Code != 404 {
		t.Fatal(r.Code)
	}
	if r := e.do("GET", base+"/archive/main.rar", nil, boss, bcsrf); r.Code != 422 && r.Code != 400 {
		t.Fatal(r.Code)
	}
	if r := e.do("GET", base+"/languages", nil, boss, bcsrf); r.Code != 200 || r.json()["languages"] == nil {
		t.Fatal(r.Code, r.Body.String())
	}
}

func TestActivityReport(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "demo", "visibility": "public", "readme": true}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	e.do("POST", "/api/v1/repos/boss/demo/issues", map[string]any{"title": "one"}, boss, bcsrf)
	base := "/api/v1/repos/boss/demo/activity"
	for period, days := range map[string]int{"day": 1, "week": 7, "month": 30} {
		r := e.do("GET", base+"?period="+period, nil, boss, bcsrf)
		doc := r.json()
		if r.Code != 200 || len(doc["daily"].([]any)) != days || doc["commits"].(float64) != 1 || doc["authors"].(float64) != 1 || doc["issues_opened"].(float64) != 1 {
			t.Fatal(period, r.Code, r.Body.String())
		}
	}
	if r := e.do("GET", base, nil, "", ""); r.Code != 200 || r.json()["period"] != "week" {
		t.Fatal(r.Code)
	}
	if r := e.do("GET", base+"?period=decade", nil, boss, bcsrf); r.Code != 422 && r.Code != 400 {
		t.Fatal(r.Code)
	}
}

func TestBranchStarCLI(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	pat := e.newPAT(cookie, csrf, "cli", "repo:read", "repo:write")
	t.Setenv("CLAWHAMMER_HOSTS", filepath.Join(t.TempDir(), "hosts.toml"))
	ctx := t.Context()
	var out bytes.Buffer
	if err := client.Login(ctx, srv.URL, pat, &out); err != nil {
		t.Fatal(err)
	}
	e.do("POST", "/api/v1/repos", map[string]any{"name": "demo", "readme": true, "visibility": "public"}, cookie, csrf)
	steps := []struct {
		name string
		fn   func() error
		want string
	}{
		{"star", func() error { return client.RepoStar(ctx, "", "boss/demo", true, &out) }, "starred boss/demo"},
		{"unstar", func() error { return client.RepoStar(ctx, "", "boss/demo", false, &out) }, "unstarred boss/demo"},
		{"watch", func() error { return client.RepoWatch(ctx, "", "boss/demo", "all", &out) }, "watching boss/demo (all)"},
		{"unwatch", func() error { return client.RepoWatch(ctx, "", "boss/demo", "none", &out) }, "stopped watching"},
		{"create", func() error { return client.BranchCreate(ctx, "", "boss/demo", "feature/x", "", &out) }, "created branch feature/x"},
		{"rename", func() error { return client.BranchRename(ctx, "", "boss/demo", "feature/x", "feature/y", &out) }, "renamed feature/x to feature/y"},
		{"delete", func() error { return client.BranchDelete(ctx, "", "boss/demo", "feature/y", &out) }, "deleted branch feature/y"},
		{"restore", func() error { return client.BranchRestore(ctx, "", "boss/demo", "feature/y", &out) }, "restored branch feature/y"},
	}
	for _, s := range steps {
		out.Reset()
		if err := s.fn(); err != nil || !strings.Contains(out.String(), s.want) {
			t.Fatalf("%s: %v %q", s.name, err, out.String())
		}
	}
	if err := client.BranchDelete(ctx, "", "boss/demo", "main", &out); err == nil {
		t.Fatal("default branch deleted")
	}
}
