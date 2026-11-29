package app

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
)

// Spike (M13 §7.3, Q-M13-9): does the go-git v6 server accept a `want` for a reachable
// non-tip commit, shallow, over protocol v2?
func TestCheckoutBySHANonTip(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	c1 := putFile(t, e, base, "a.txt", "one", "", "", ck, csrf)
	putFile(t, e, base, "b.txt", "two", "", "", ck, csrf)
	putFile(t, e, base, "c.txt", "three", "", "", ck, csrf)
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	pat := e.newPAT(ck, csrf, "ci", "repo:read")
	for _, depth := range []int{1, 0} {
		dir := filepath.Join(t.TempDir(), "w")
		err := client.Checkout(context.Background(), client.CheckoutOptions{URL: srv.URL + "/sarah/site.git", Token: pat, Dir: dir, SHA: c1, Depth: depth})
		if err != nil {
			t.Fatalf("depth %d: %v", depth, err)
		}
		if b, err := os.ReadFile(filepath.Join(dir, "a.txt")); err != nil || string(b) != "one" {
			t.Fatalf("a.txt %q %v", b, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "c.txt")); err == nil {
			t.Fatal("tip content must not be present at the older sha")
		}
		cfg, _ := os.ReadFile(filepath.Join(dir, ".git", "config"))
		if string(cfg) == "" || strings.Contains(string(cfg), pat) {
			t.Fatal("token must not be stored in .git/config")
		}
	}
}

func TestJobTokenScopeExpiryAndRevocation(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	c1 := putFile(t, e, base, "a.txt", "one", "", "", ck, csrf)
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "other", "visibility": "private", "readme": true}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	ctx := context.Background()
	site, _ := e.dep.Repos.Resolve(ctx, "sarah", "site")
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	try := func(secret, repo string) error {
		return client.Checkout(ctx, client.CheckoutOptions{URL: srv.URL + "/sarah/" + repo + ".git", Token: secret, Dir: filepath.Join(t.TempDir(), "w"), SHA: c1, Depth: 1})
	}
	tok, _ := e.dep.Runs.MintJobToken("J1", site.ID)
	if err := try(tok, "site"); err != nil {
		t.Fatalf("its own repository: %v", err)
	}
	if err := try(tok, "other"); err == nil {
		t.Fatal("a job token must not read another repository")
	}
	e.dep.Runs.RevokeJobTokens("J1")
	if err := try(tok, "site"); err == nil {
		t.Fatal("revoked token must fail")
	}
	tok2, _ := e.dep.Runs.MintJobToken("J2", site.ID)
	now := e.dep.Runs.Now()
	e.dep.Runs.Now = func() time.Time { return now.Add(2 * time.Hour) }
	if err := try(tok2, "site"); err == nil {
		t.Fatal("expired token must fail")
	}
	e.dep.Runs.Now = time.Now
}
