// Package client is the REST client and credential store used by the CLI client
// commands (SPEC §3.2): hosts.toml handling and typed calls to /api/v1.
package client

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/pelletier/go-toml/v2"
)

// HostEntry is one server's saved credentials.
type HostEntry struct {
	Token string `toml:"token"`
	User  string `toml:"user,omitempty"`
	// AllowHTTP lets `clawhammer mcp` send the token over plain http to a non-loopback host.
	AllowHTTP   bool   `toml:"allow_http,omitempty"`
	GitProtocol string `toml:"git_protocol,omitempty"` // "https" (default) or "ssh"
	// SSHKey is the private key used for SSH clones; when empty ~/.ssh/id_ed25519, id_ecdsa
	// and id_rsa are tried in that order.
	SSHKey string `toml:"ssh_key,omitempty"`
	// SSHHostKeys maps an SSH host:port to the SHA256 fingerprint trusted on first use.
	SSHHostKeys map[string]string `toml:"ssh_host_keys,omitempty"`
}

// Hosts is the content of $XDG_CONFIG_HOME/clawhammer/hosts.toml (default ~/.config/clawhammer/hosts.toml).
type Hosts struct {
	Default string               `toml:"default,omitempty"`
	Hosts   map[string]HostEntry `toml:"hosts"`
}

// HostsPath is where credentials are stored. CLAWHAMMER_HOSTS overrides it (tests).
func HostsPath() (string, error) {
	if p := os.Getenv("CLAWHAMMER_HOSTS"); p != "" {
		return p, nil
	}
	dir := config.ConfigDir()
	if dir == "" {
		return "", errors.New("cannot determine the home directory for hosts.toml")
	}
	return filepath.Join(dir, "hosts.toml"), nil
}

// LoadHosts reads the file; a missing file is an empty store.
func LoadHosts(path string) (*Hosts, error) {
	h := &Hosts{Hosts: map[string]HostEntry{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return nil, err
	}
	if err := toml.Unmarshal(b, h); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if h.Hosts == nil {
		h.Hosts = map[string]HostEntry{}
	}
	return h, nil
}

// Save writes the file with mode 0600 (it holds tokens).
func (h *Hosts) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := toml.Marshal(h)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// NormalizeHost turns "forge.example.com" or "localhost:7420" into a base URL. Loopback hosts
// default to http, everything else to https.
func NormalizeHost(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("no host given: pass --host or run `clawhammer auth login --host <url>`")
	}
	if !strings.Contains(s, "://") {
		scheme := "https"
		host := strings.Split(s, ":")[0]
		if host == "localhost" || host == "127.0.0.1" || host == "[::1]" || strings.HasSuffix(host, ".localhost") {
			scheme = "http"
		}
		s = scheme + "://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid host %q", s)
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host, "/"), nil
}

// Resolve picks the host: the flag, else CLAWHAMMER_HOST, else the default in the file.
func (h *Hosts) Resolve(flag string) (base string, entry HostEntry, err error) {
	raw := flag
	if raw == "" {
		raw = os.Getenv("CLAWHAMMER_HOST")
	}
	if raw == "" {
		raw = h.Default
	}
	base, err = NormalizeHost(raw)
	if err != nil {
		return "", HostEntry{}, err
	}
	return base, h.Hosts[base], nil
}
