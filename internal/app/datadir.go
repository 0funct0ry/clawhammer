package app

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/config"
)

// MasterKeyFile is the name of the secret-encryption key inside the data dir.
const MasterKeyFile = "master.key"

// EnsureDataDir creates the data directory layout (SPEC §4.3) and generates
// master.key (32 random bytes, 0600) if absent. An existing key is never
// overwritten.
func EnsureDataDir(dir string) error {
	for _, sub := range []string{"", "repos", "blobs", "ssh", "tmp"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			return fmt.Errorf("create data dir: %w", err)
		}
	}
	path := filepath.Join(dir, MasterKeyFile)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	_, err = f.Write(key)
	return err
}

// LoadMasterKey reads master.key and refuses a missing or wrong-length file (the server must not
// start with a key that cannot decrypt Secrets).
func LoadMasterKey(dir string) ([]byte, error) {
	key, err := os.ReadFile(filepath.Join(dir, MasterKeyFile))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", MasterKeyFile, err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("%s must be exactly 32 bytes, found %d", MasterKeyFile, len(key))
	}
	return key, nil
}

// Warnings returns the startup warnings from SPEC §4.4.
func Warnings(cfg *config.Config) []string {
	var w []string
	if !isLoopback(cfg.Server.Listen) {
		if cfg.Auth.Registration == "open" {
			w = append(w, "listening on a non-loopback address with auth.registration = \"open\": anyone who can reach this server can register")
		}
		if !strings.HasPrefix(cfg.Server.URL, "https://") {
			w = append(w, "listening on a non-loopback address without an https server.url: session cookies will not be marked Secure")
		}
	}
	if cfg.Webhooks.AllowPrivate {
		w = append(w, "webhooks.allow_private = true: Webhooks may target loopback, private and link-local addresses (SSRF guard off)")
	}
	return w
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// logStartupConfig tells the operator which config file, data directory and
// database the server is actually using (SPEC §4.1).
func logStartupConfig(log *slog.Logger, cfg *config.Config) {
	file := cfg.File
	if file == "" {
		file = "none (defaults, environment and flags only)"
	}
	log.Info("configuration", "config_file", ShortenHome(file))
	log.Info("data directory", "path", ShortenHome(cfg.Server.DataDir))
	log.Info("database", "url", ShortenHome(RedactURL(cfg.Database.URL)))
}

// sensitiveQuery lists URL query keys whose values are secrets or point at
// secret material.
var sensitiveQuery = map[string]bool{
	"password": true, "sslpassword": true, "passfile": true, "pass": true,
	"pwd": true, "secret": true, "token": true, "sslkey": true,
}

// RedactURL masks secrets in a database URL for logging: the userinfo
// password and sensitive query parameters. It fails closed: a URL that does
// not parse is never echoed back.
func RedactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "<unparseable database URL>"
	}
	if u.User != nil {
		if _, ok := u.User.Password(); ok {
			u.User = url.UserPassword(u.User.Username(), "xxxxx")
		}
	}
	if u.RawQuery != "" {
		q := u.Query()
		for k := range q {
			if sensitiveQuery[strings.ToLower(k)] {
				q.Set(k, "xxxxx")
			}
		}
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// ShortenHome replaces the current user's home directory with "~" so that
// banners and logs do not reveal the account name. It replaces only at a
// path boundary and does nothing when the home directory is unknown or "/".
func ShortenHome(s string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return s
	}
	home = strings.TrimRight(home, "/")
	if home == "" {
		return s
	}
	var b strings.Builder
	for {
		i := strings.Index(s, home)
		if i < 0 {
			break
		}
		end := i + len(home)
		if (i > 0 && !strings.ContainsRune(":/= \t", rune(s[i-1]))) || (end < len(s) && s[end] != '/') {
			b.WriteString(s[:end])
			s = s[end:]
			continue
		}
		b.WriteString(s[:i])
		b.WriteString("~")
		s = s[end:]
	}
	b.WriteString(s)
	return b.String()
}
