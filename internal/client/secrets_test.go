package client

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSecretValue(t *testing.T) {
	if v, err := ReadSecretValue("", strings.NewReader("multi\nline\n")); err != nil || v != "multi\nline" {
		t.Fatalf("%q %v", v, err)
	}
	if _, err := ReadSecretValue("", strings.NewReader("\n")); err == nil {
		t.Fatal("empty value must be refused")
	}
	p := filepath.Join(t.TempDir(), "v")
	_ = os.WriteFile(p, []byte("from-file\n"), 0o600)
	if v, err := ReadSecretValue(p, nil); err != nil || v != "from-file" {
		t.Fatalf("%q %v", v, err)
	}
	if _, err := ReadSecretValue(filepath.Join(t.TempDir(), "missing"), nil); err == nil {
		t.Fatal("missing file")
	}
}
