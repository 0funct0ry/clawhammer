package client

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"

	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
)

// defaultSSHKeys are tried in order when hosts.toml has no ssh_key.
var defaultSSHKeys = []string{"id_ed25519", "id_ecdsa", "id_rsa"}

// sshKeyFile picks the private key: CLAWHAMMER_SSH_KEY, else the host's ssh_key, else the
// first default key under ~/.ssh that exists.
func (s *Session) sshKeyFile() (string, error) {
	if p := os.Getenv("CLAWHAMMER_SSH_KEY"); p != "" {
		return p, nil
	}
	if s.Entry.SSHKey != "" {
		return s.Entry.SSHKey, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	for _, n := range defaultSSHKeys {
		p := filepath.Join(home, ".ssh", n)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no SSH key found: add `ssh_key = \"/path/to/key\"` for this host in hosts.toml or set CLAWHAMMER_SSH_KEY")
}

// sshAuth builds the in-process SSH auth for cloneURL, trusting the host key on first use and
// remembering its fingerprint in hosts.toml.
func (s *Session) sshAuth(cloneURL string, w io.Writer) (*gclient.SSHAuth, error) {
	key, err := s.sshKeyFile()
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(cloneURL)
	if err != nil {
		return nil, err
	}
	hostport := u.Host
	if u.Port() == "" {
		hostport += ":22"
	}
	return &gclient.SSHAuth{
		KeyFile: key, Passphrase: os.Getenv("CLAWHAMMER_SSH_PASSPHRASE"),
		KnownHost: s.Entry.SSHHostKeys[hostport], Log: w,
		OnNewHost: func(fp string) {
			e := s.hosts.Hosts[s.Base]
			if e.SSHHostKeys == nil {
				e.SSHHostKeys = map[string]string{}
			}
			e.SSHHostKeys[hostport] = fp
			s.hosts.Hosts[s.Base] = e
			if err := s.hosts.Save(s.path); err != nil {
				_, _ = fmt.Fprintf(w, "warning: could not remember the SSH host key: %v\n", err)
			}
		},
	}, nil
}
