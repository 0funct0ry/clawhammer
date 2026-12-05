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

func TestDefaultDataDirXDG(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)
	c, err := Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(xdg, "clawhammer")
	if c.Server.DataDir != want {
		t.Fatalf("data dir %q, want %q", c.Server.DataDir, want)
	}
	if c.Database.URL != "sqlite://"+filepath.Join(want, "clawhammer.db") {
		t.Fatalf("db url %q", c.Database.URL)
	}

	// Relative XDG_DATA_HOME is ignored per the XDG spec.
	t.Setenv("XDG_DATA_HOME", "relative/dir")
	c, _ = Load("", nil)
	if !strings.HasSuffix(c.Server.DataDir, filepath.Join(".local", "share", "clawhammer")) {
		t.Fatalf("relative XDG not ignored: %q", c.Server.DataDir)
	}

	// An explicit data_dir still wins.
	t.Setenv("CLAWHAMMER_SERVER__DATA_DIR", filepath.Join(xdg, "explicit"))
	c, _ = Load("", nil)
	if c.Server.DataDir != filepath.Join(xdg, "explicit") {
		t.Fatalf("explicit data dir lost: %q", c.Server.DataDir)
	}
}

func TestConfigFileSearch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	wd := t.TempDir()
	t.Chdir(wd)

	// Nothing anywhere: defaults.
	if f := FindConfigFile(); f != "" && !strings.HasPrefix(f, SystemConfigDir) {
		t.Fatalf("unexpected file %q", f)
	}

	// ~/.config fallback.
	def := filepath.Join(home, ".config", "clawhammer")
	_ = os.MkdirAll(def, 0o755)
	_ = os.WriteFile(filepath.Join(def, "clawhammer.toml"), []byte("[server]\nurl = \"http://home\"\n"), 0o644)
	c, err := Load("", nil)
	if err != nil || c.Server.URL != "http://home" {
		t.Fatalf("home config: %v %+v", err, c)
	}

	// Absolute XDG_CONFIG_HOME beats ~/.config; relative is ignored.
	xdg := t.TempDir()
	_ = os.MkdirAll(filepath.Join(xdg, "clawhammer"), 0o755)
	_ = os.WriteFile(filepath.Join(xdg, "clawhammer", "clawhammer.toml"), []byte("[server]\nurl = \"http://xdg\"\n"), 0o644)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if c, _ = Load("", nil); c.Server.URL != "http://xdg" {
		t.Fatalf("xdg config: %+v", c.Server)
	}
	t.Setenv("XDG_CONFIG_HOME", "rel")
	if c, _ = Load("", nil); c.Server.URL != "http://home" {
		t.Fatalf("relative XDG_CONFIG_HOME not ignored: %+v", c.Server)
	}

	// ./clawhammer.toml beats the config dir.
	_ = os.WriteFile(filepath.Join(wd, "clawhammer.toml"), []byte("[server]\nurl = \"http://cwd\"\n"), 0o644)
	if c, _ = Load("", nil); c.Server.URL != "http://cwd" {
		t.Fatalf("cwd config: %+v", c.Server)
	}
}

// data_dir set in the config file takes effect (no circular lookup), and a
// clawhammer.toml inside the data dir is not read.
func TestDataDirFromFileNoCircularity(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Chdir(t.TempDir())
	custom := filepath.Join(t.TempDir(), "d")
	_ = os.MkdirAll(custom, 0o755)
	_ = os.WriteFile(filepath.Join(custom, "clawhammer.toml"), []byte("[server]\nurl = \"http://indata\"\n"), 0o644)

	f := filepath.Join(t.TempDir(), "c.toml")
	_ = os.WriteFile(f, []byte("[server]\ndata_dir = \""+custom+"\"\n"), 0o644)
	c, err := Load(f, nil)
	if err != nil || c.Server.DataDir != custom {
		t.Fatalf("data_dir from file: %v %q", err, c.Server.DataDir)
	}
	t.Setenv("CLAWHAMMER_SERVER__DATA_DIR", custom)
	if c, _ = Load("", nil); c.Server.URL == "http://indata" {
		t.Fatal("config read from inside the data dir")
	}
}

func TestS3StorageValidationAndEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CLAWHAMMER_SERVER__DATA_DIR", t.TempDir())
	t.Setenv("CLAWHAMMER_STORAGE__KIND", "s3")
	if _, err := Load("", nil); err == nil || !strings.Contains(err.Error(), "storage.s3.endpoint") {
		t.Fatalf("s3 without settings must fail: %v", err)
	}
	t.Setenv("CLAWHAMMER_STORAGE__S3__ENDPOINT", "http://minio:9000")
	t.Setenv("CLAWHAMMER_STORAGE__S3__BUCKET", "b")
	t.Setenv("CLAWHAMMER_STORAGE__S3__ACCESS_KEY", "ak")
	t.Setenv("CLAWHAMMER_STORAGE__S3__SECRET_KEY", "sk")
	t.Setenv("CLAWHAMMER_STORAGE__S3__REDIRECT_DOWNLOADS", "true")
	c, err := Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Storage.S3.SecretKey != "sk" || !c.Storage.S3.RedirectDownloads || !c.Storage.S3.PathStyle {
		t.Fatalf("%+v", c.Storage.S3)
	}
}

func TestBannerConfig(t *testing.T) {
	c, err := Load("", nil)
	if err != nil || c.Server.Banner != "compact" {
		t.Fatalf("default: %v %q", err, c.Server.Banner)
	}
	t.Setenv("CLAWHAMMER_SERVER__BANNER", "full")
	if c, _ = Load("", nil); c.Server.Banner != "full" {
		t.Fatalf("env: %q", c.Server.Banner)
	}
	fs := pflag.NewFlagSet("x", pflag.ContinueOnError)
	fs.String("banner-style", "", "")
	fs.Bool("no-banner", false, "")
	_ = fs.Parse([]string{"--banner-style", "compact"})
	if c, _ = Load("", fs); c.Server.Banner != "compact" {
		t.Fatalf("style flag: %q", c.Server.Banner)
	}
	_ = fs.Parse([]string{"--no-banner"})
	if c, _ = Load("", fs); c.Server.Banner != "off" {
		t.Fatalf("no-banner must win: %q", c.Server.Banner)
	}
	t.Setenv("CLAWHAMMER_SERVER__BANNER", "loud")
	if _, err = Load("", nil); err == nil {
		t.Fatal("invalid banner value accepted")
	}
}
