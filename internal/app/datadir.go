package app

import (
	"crypto/rand"
	"fmt"
	"net"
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
