package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/config"
)

func bannerCfg(t *testing.T, style string) *config.Config {
	t.Helper()
	cfg, err := config.Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Server.Banner = style
	return cfg
}

func render(cfg *config.Config, color bool) string {
	var b bytes.Buffer
	PrintBanner(&b, cfg, BuildInfo{Version: "1.2.3", Commit: "abc123", BuildTime: "now"}, color)
	return b.String()
}

func TestBannerCompactAndFull(t *testing.T) {
	cfg := bannerCfg(t, "compact")
	out := render(cfg, false)
	for _, w := range []string{"clawhammer", "1.2.3", cfg.Server.Listen, cfg.Server.URL, ShortenHome(cfg.Server.DataDir)} {
		if !strings.Contains(out, w) {
			t.Errorf("compact missing %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "PID") {
		t.Errorf("compact must not contain full-only fields:\n%s", out)
	}
	cfg.Server.Banner = "full"
	out = render(cfg, false)
	for _, w := range []string{"abc123", "PID", "Go", "Database", "SSH", "MCP", "Runner", "Agents"} {
		if !strings.Contains(out, w) {
			t.Errorf("full missing %q:\n%s", w, out)
		}
	}
}

func TestBannerSuppressed(t *testing.T) {
	if out := render(bannerCfg(t, "off"), false); out != "" {
		t.Errorf("off printed %q", out)
	}
	cfg := bannerCfg(t, "full")
	cfg.Log.Format = "json"
	if out := render(cfg, false); out != "" {
		t.Errorf("json log format printed %q", out)
	}
}

func TestBannerNoANSIWithoutColor(t *testing.T) {
	if out := render(bannerCfg(t, "full"), false); strings.Contains(out, "\x1b") {
		t.Errorf("ANSI without color: %q", out)
	}
	if out := render(bannerCfg(t, "full"), true); !strings.Contains(out, "\x1b[") {
		t.Errorf("no ANSI with color")
	}
}

func TestBannerSecretsAndInjection(t *testing.T) {
	cfg := bannerCfg(t, "full")
	cfg.Database.URL = "postgres://u:hunter2@db/x?password=s3cret"
	cfg.Metrics.Token = "metric-token-xyz"
	cfg.Storage.S3.SecretKey = "s3-secret-key"
	cfg.File = "/etc/c.toml\x1b]0;pwn\x07\nFAKE: line\r"
	cfg.Server.URL = "http://h\x1b[2J"
	out := render(cfg, false)
	for _, s := range []string{"hunter2", "s3cret", "metric-token-xyz", "s3-secret-key"} {
		if strings.Contains(out, s) {
			t.Errorf("secret %q leaked:\n%s", s, out)
		}
	}
	if strings.ContainsAny(out, "\x1b\x07\r") {
		t.Errorf("control characters leaked: %q", out)
	}
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "FAKE:") {
			t.Errorf("newline injection created a line: %q", l)
		}
	}
}

func TestBannerPlainHTTPWarning(t *testing.T) {
	cfg := bannerCfg(t, "compact")
	cfg.Server.Listen = "0.0.0.0:7420"
	cfg.Server.URL = "http://example.com"
	if out := render(cfg, false); !strings.Contains(out, "WARNING") {
		t.Errorf("expected warning:\n%s", out)
	}
	cfg.Server.Listen = "127.0.0.1:7420"
	if out := render(cfg, false); strings.Contains(out, "WARNING") {
		t.Errorf("unexpected warning:\n%s", out)
	}
}

func TestShortenHome(t *testing.T) {
	t.Setenv("HOME", "/Users/alice")
	for in, want := range map[string]string{
		"/Users/alice/.local/share/x": "~/.local/share/x",
		"sqlite:///Users/alice/x.db":  "sqlite://~/x.db",
		"/Users/alice":                "~",
		"/Users/alicia/x":             "/Users/alicia/x",
		"/Users/alice2/x":             "/Users/alice2/x",
		"/srv/data":                   "/srv/data",
	} {
		if got := ShortenHome(in); got != want {
			t.Errorf("ShortenHome(%q) = %q, want %q", in, got, want)
		}
	}
	cfg := bannerCfg(t, "full")
	cfg.Server.DataDir = "/Users/alice/data"
	cfg.File = "/Users/alice/c.toml"
	if out := render(cfg, false); strings.Contains(out, "alice") {
		t.Errorf("username leaked:\n%s", out)
	}
}
