package client

import (
	"path/filepath"
	"testing"
)

func TestConnectTokenFromEnv(t *testing.T) {
	t.Setenv("CLAWHAMMER_HOSTS", filepath.Join(t.TempDir(), "hosts.toml"))
	t.Setenv("CLAWHAMMER_HOST", "http://localhost:3000")
	t.Setenv("CLAWHAMMER_TOKEN", "")
	if _, err := Connect("", true); err == nil {
		t.Fatal("no token anywhere must fail")
	}
	t.Setenv("CLAWHAMMER_TOKEN", " tok123 ")
	s, err := Connect("", true)
	if err != nil || s.Entry.Token != "tok123" {
		t.Fatal(err, s)
	}
}
