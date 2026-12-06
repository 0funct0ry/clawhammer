package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/secret"
)

func TestRotateMasterKey(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	if w := e.do("PUT", base+"/secrets/TOKEN", map[string]any{"value": "hunter2-plaintext"}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	ctx := context.Background()
	keyPath := filepath.Join(e.cfg.Server.DataDir, "master.key")
	oldKey, _ := os.ReadFile(keyPath)
	var out strings.Builder
	if err := RotateMasterKey(ctx, e.cfg, e.dep.Store, &out); err != nil {
		t.Fatal(err)
	}
	newKey, _ := os.ReadFile(keyPath)
	bak, _ := os.ReadFile(keyPath + ".bak")
	if bytes.Equal(oldKey, newKey) || !bytes.Equal(oldKey, bak) || len(newKey) != 32 {
		t.Fatal("key must change and the old one be kept as .bak")
	}
	if _, err := os.Stat(keyPath + ".new"); !os.IsNotExist(err) {
		t.Fatal("master.key.new must be gone")
	}
	nb, _ := secret.NewBox(newKey)
	var kind, scope, name, ct, nonce string
	var ver int
	if err := e.dep.Store.DB.QueryRow(`SELECT scope_kind, scope_id, name, ciphertext, nonce, key_version FROM secrets WHERE name='TOKEN'`).Scan(&kind, &scope, &name, &ct, &nonce, &ver); err != nil {
		t.Fatal(err)
	}
	if v, err := nb.Open(kind, scope, name, ct, nonce, ver); err != nil || v != "hunter2-plaintext" {
		t.Fatalf("secret must open with the new key: %q %v", v, err)
	}
}

func TestRotateMasterKeyRollsBackOnFailure(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	for _, n := range []string{"TOKEN", "OTHER_TOKEN"} {
		if w := e.do("PUT", base+"/secrets/"+n, map[string]any{"value": "hunter2-plaintext"}, ck, csrf); w.Code != 204 {
			t.Fatal(w.Code)
		}
	}
	if _, err := e.dep.Store.DB.Exec(`UPDATE secrets SET ciphertext = 'AAAA' WHERE name = 'OTHER_TOKEN'`); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(e.cfg.Server.DataDir, "master.key")
	before, _ := os.ReadFile(keyPath)
	var ct1 string
	_ = e.dep.Store.DB.QueryRow(`SELECT ciphertext FROM secrets WHERE name='TOKEN'`).Scan(&ct1)
	var out strings.Builder
	if err := RotateMasterKey(context.Background(), e.cfg, e.dep.Store, &out); err == nil {
		t.Fatal("rotation must fail on an undecryptable row")
	}
	after, _ := os.ReadFile(keyPath)
	var ct2 string
	_ = e.dep.Store.DB.QueryRow(`SELECT ciphertext FROM secrets WHERE name='TOKEN'`).Scan(&ct2)
	if !bytes.Equal(before, after) || ct1 != ct2 {
		t.Fatal("a failed rotation must change nothing")
	}
	if _, err := os.Stat(keyPath + ".new"); !os.IsNotExist(err) {
		t.Fatal("no .new file may be left behind")
	}
}
