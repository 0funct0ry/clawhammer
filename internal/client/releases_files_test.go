package client

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{"a.tgz": "a.tgz", "../../etc/passwd": "passwd", `..\x.exe`: "x.exe"} {
		if got, err := safeName(in); err != nil || got != want {
			t.Errorf("safeName(%q)=%q,%v want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "..", "."} {
		if _, err := safeName(in); err == nil {
			t.Errorf("safeName(%q) should fail", in)
		}
	}
}

func TestFetchToVerifiesAndNeverOverwrites(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("payload")) }))
	defer srv.Close()
	sum := sha256.Sum256([]byte("payload"))
	dir := t.TempDir()
	get := func() *http.Response { r, _ := http.Get(srv.URL); return r }
	if _, err := fetchTo(get(), dir, "a", "deadbeef", false); err == nil {
		t.Fatal("checksum mismatch must fail")
	}
	if _, err := os.Stat(filepath.Join(dir, "a")); err == nil {
		t.Fatal("no file may be left after a mismatch")
	}
	if _, err := fetchTo(get(), dir, "a", hex.EncodeToString(sum[:]), false); err != nil {
		t.Fatal(err)
	}
	if _, err := fetchTo(get(), dir, "a", "", false); err == nil {
		t.Fatal("must not overwrite without replace")
	}
	if _, err := fetchTo(get(), dir, "a", "", true); err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Fatalf("temp files left behind: %v", ents)
	}
}
