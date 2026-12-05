package app

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"unicode"

	"github.com/0funct0ry/clawhammer/internal/config"
)

const (
	bannerCompact = "compact"
	bannerFull    = "full"
)

// ColorEnabled reports whether w is a terminal and NO_COLOR is unset, i.e.
// whether the banner may use ANSI colour.
func ColorEnabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// bannerClean makes a value safe to print on a terminal: every control or
// non-printable rune (ESC, CR, LF, BEL, bidi overrides) becomes '?', so
// config- or environment-supplied text can neither inject escape sequences
// nor fake extra lines.
func bannerClean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || unicode.IsPrint(r) {
			return r
		}
		return '?'
	}, s)
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// PrintBanner writes the startup banner to w. It prints nothing when the
// style is "off" or the log format is JSON (stderr must stay parseable).
// Only an explicit allowlist of fields is shown; secrets are never printed
// and the database URL is redacted. Write errors are ignored on purpose.
func PrintBanner(w io.Writer, cfg *config.Config, info BuildInfo, color bool) {
	style := cfg.Server.Banner
	if (style != bannerCompact && style != bannerFull) || cfg.Log.Format == "json" {
		return
	}
	paint := func(code, s string) string {
		if !color {
			return s
		}
		return "\x1b[" + code + "m" + s + "\x1b[0m"
	}
	var b strings.Builder
	row := func(k, v string) {
		fmt.Fprintf(&b, "  %s %s\n", paint("2", fmt.Sprintf("%-10s", k)), bannerClean(ShortenHome(v)))
	}

	b.WriteString("\n")
	fmt.Fprintf(&b, "  %s %s\n", paint("1;36", "clawhammer"), bannerClean(info.Version))
	b.WriteString("  " + paint("2", "self-hosted Git hosting and CI/CD for humans and AI agents") + "\n\n")
	row("HTTP", cfg.Server.Listen)
	row("URL", cfg.Server.URL)
	row("Data dir", cfg.Server.DataDir)

	if style == bannerFull {
		row("Commit", info.Commit)
		row("Built", info.BuildTime)
		row("Go", fmt.Sprintf("%s %s/%s", runtime.Version(), runtime.GOOS, runtime.GOARCH))
		row("PID", fmt.Sprint(os.Getpid()))
		file := cfg.File
		if file == "" {
			file = "none (defaults, environment and flags only)"
		}
		row("Config", file)
		scheme, _, _ := strings.Cut(cfg.Database.URL, ":")
		row("Database", fmt.Sprintf("%s  %s", scheme, RedactURL(cfg.Database.URL)))
		if cfg.SSH.Enabled {
			row("SSH", cfg.SSH.Listen)
		} else {
			row("SSH", "disabled")
		}
		row("TLS", map[bool]string{true: "https url", false: "none (plain http)"}[strings.HasPrefix(cfg.Server.URL, "https://")])
		row("Proxies", fmt.Sprintf("%d trusted", len(cfg.Server.TrustedProxies)))
		row("Register", cfg.Auth.Registration)
		mcp := onOff(cfg.MCP.Enabled)
		if cfg.MCP.Enabled && cfg.MCP.ReadOnly {
			mcp += " (read-only)"
		}
		row("MCP", mcp)
		runner := "off"
		if cfg.Runner.Embedded.Enabled {
			runner = "on (" + cfg.Runner.Embedded.Executor + ")"
		}
		row("Runner", runner)
		row("Agents", onOff(cfg.Agents.Enabled))
		row("Metrics", onOff(cfg.Metrics.Enabled))
		row("Migrate", map[bool]string{true: "skipped (--no-migrate)", false: "automatic"}[cfg.NoMigrate])
	}

	if !isLoopback(cfg.Server.Listen) && !strings.HasPrefix(cfg.Server.URL, "https://") {
		b.WriteString("\n  " + paint("1;33", "WARNING:") + " non-loopback listen address without an https server.url\n")
	}
	b.WriteString("\n")
	_, _ = io.WriteString(w, b.String())
}
