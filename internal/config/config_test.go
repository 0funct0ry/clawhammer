package config

import (
	"os"
	"path/filepath"
	"strings"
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
	t.Setenv("HOME", t.TempDir())
	c, err := Load("", nil)
	if err != nil || c.Server.Listen != "127.0.0.1:7420" || c.Log.Format != "text" {
		t.Fatalf("%v %+v", err, c)
	}
	if c.Auth.Registration != "invite" || c.Auth.PasswordMin != 10 || c.Auth.SessionDuration().Hours() != 720 {
		t.Fatalf("auth defaults: %+v", c.Auth)
	}
	if !strings.HasPrefix(c.Database.URL, "sqlite://") || !strings.HasSuffix(c.Database.URL, "clawhammer.db") {
		t.Fatal(c.Database.URL)
	}
	t.Setenv("CLAWHAMMER_LOG__LEVEL", "loud")
	if _, err := Load("", nil); err == nil {
		t.Fatal("expected invalid level error")
	}
}

func TestUnknownKeyIsError(t *testing.T) {
	f := filepath.Join(t.TempDir(), "c.toml")
	_ = os.WriteFile(f, []byte("[server]\nlistn = \"x\"\n"), 0o644)
	if _, err := Load(f, nil); err == nil || !strings.Contains(err.Error(), "unknown config key") {
		t.Fatal(err)
	}
}

func TestEnvDatabaseURLAndDataDirFlag(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CLAWHAMMER_DATABASE__URL", "postgres://u:p@h/db")
	fs := pflag.NewFlagSet("x", pflag.ContinueOnError)
	fs.String("data-dir", "", "")
	_ = fs.Parse([]string{"--data-dir", "/tmp/cwh"})
	c, err := Load("", fs)
	if err != nil || c.Database.URL != "postgres://u:p@h/db" || c.Server.DataDir != "/tmp/cwh" {
		t.Fatalf("%v %+v", err, c)
	}
}

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"1GiB": 1 << 30, "512MiB": 512 << 20, "64KB": 64000, "10": 10} {
		if got, err := ParseSize(in); err != nil || got != want {
			t.Errorf("%s: %d %v", in, got, err)
		}
	}
	if _, err := ParseSize("lots"); err == nil {
		t.Fatal("want error")
	}
}
