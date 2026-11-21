package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func TestPrecedence(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "c.toml")
	if err := os.WriteFile(f, []byte("[server]\nlisten = \"1.1.1.1:1\"\nurl = \"http://file\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c, err := Load(f, nil)
	if err != nil || c.Server.Listen != "1.1.1.1:1" {
		t.Fatalf("file: %v %+v", err, c)
	}
	t.Setenv("CLAWHAMMER_SERVER__LISTEN", "2.2.2.2:2")
	c, _ = Load(f, nil)
	if c.Server.Listen != "2.2.2.2:2" || c.Server.URL != "http://file" {
		t.Fatalf("env: %+v", c)
	}
	fs := pflag.NewFlagSet("x", pflag.ContinueOnError)
	fs.String("listen", "", "")
	_ = fs.Parse([]string{"--listen", "3.3.3.3:3"})
	c, _ = Load(f, fs)
	if c.Server.Listen != "3.3.3.3:3" {
		t.Fatalf("flag: %+v", c)
	}
}

func TestDefaultsAndValidation(t *testing.T) {
	t.Chdir(t.TempDir())
	c, err := Load("", nil)
	if err != nil || c.Server.Listen != "127.0.0.1:7420" || c.Log.Format != "text" {
		t.Fatalf("%v %+v", err, c)
	}
	t.Setenv("CLAWHAMMER_LOG__LEVEL", "loud")
	if _, err := Load("", nil); err == nil {
		t.Fatal("expected invalid level error")
	}
}
