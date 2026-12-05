package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"path/filepath"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/http/api"
	"github.com/0funct0ry/clawhammer/internal/sshd"
)

// NewSSH builds and binds the built-in SSH server and publishes its details (host key
// fingerprint, clone host) to deps so the UI and clone URLs can show them. It returns nil
// when ssh.enabled is false, in which case clone URLs carry no SSH form.
func NewSSH(cfg *config.Config, deps *api.Deps, log *slog.Logger) (*sshd.Server, error) {
	if !cfg.SSH.Enabled {
		return nil, nil
	}
	keyPath := cfg.SSH.HostKey
	if keyPath == "" {
		keyPath = filepath.Join(cfg.Server.DataDir, "ssh", "host_ed25519")
	}
	srv, err := sshd.New(sshd.Options{Listen: cfg.SSH.Listen, HostKeyPath: keyPath}, sshd.Deps{
		Keys: deps.SSHKeys, Repos: deps.Repos, Protect: deps.Protect, Policy: deps.Policy, Log: log,
		Ready: func(ctx context.Context) bool { ok, _ := deps.Principal.SetupComplete(ctx); return ok },
	})
	if err != nil {
		return nil, fmt.Errorf("ssh server: %w", err)
	}
	if err := srv.Listen(); err != nil {
		return nil, fmt.Errorf("ssh listen on %s: %w", cfg.SSH.Listen, err)
	}
	_, port, _ := net.SplitHostPort(srv.Addr().String())
	deps.SSH = &api.SSHInfo{CloneHost: cfg.SSH.CloneHost, Port: port, HostKeyFingerprint: srv.HostKeyFingerprint(), HostKeyType: srv.HostKeyType()}
	return srv, nil
}
