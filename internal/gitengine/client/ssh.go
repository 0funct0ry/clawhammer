package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"

	gossh "golang.org/x/crypto/ssh"

	"github.com/go-git/go-git/v6/plumbing/transport"
)

// SSHAuth authenticates Git over SSH with an in-process private key (no ssh binary, no
// agent, no ~/.ssh/known_hosts). Host keys are trusted on first use: the first fingerprint
// seen for a host is reported through OnNewHost (the caller persists it) and every later
// connection must present the same key.
type SSHAuth struct {
	// KeyFile is the private key; Passphrase decrypts it when it is encrypted.
	KeyFile, Passphrase string
	// Key is the private key PEM itself (used instead of KeyFile when set; Mirrors keep it as a Secret).
	Key []byte
	// User is the SSH user (default "git").
	User string
	// KnownHost is the SHA256 fingerprint trusted for this host ("" on first use).
	KnownHost string
	// OnNewHost is called with the fingerprint accepted on first use.
	OnNewHost func(fingerprint string)
	// Log receives a notice when a host key is accepted on first use.
	Log io.Writer
}

// ErrHostKeyChanged is returned when the server presents a different host key than the one trusted.
var ErrHostKeyChanged = errors.New("the SSH host key changed: refusing to connect (possible man-in-the-middle attack)")

// ClientConfig implements go-git's SSH auth.
func (a *SSHAuth) ClientConfig(_ context.Context, _ *transport.Request) (*gossh.ClientConfig, error) {
	pem := a.Key
	if pem == nil {
		var err error
		if pem, err = os.ReadFile(a.KeyFile); err != nil {
			return nil, fmt.Errorf("read SSH key: %w", err)
		}
	}
	signer, err := gossh.ParsePrivateKey(pem)
	var pm *gossh.PassphraseMissingError
	if errors.As(err, &pm) {
		if a.Passphrase == "" {
			return nil, fmt.Errorf("the SSH key %s is passphrase-protected: use an unencrypted key for the CLI or set CLAWHAMMER_SSH_PASSPHRASE", a.KeyFile)
		}
		signer, err = gossh.ParsePrivateKeyWithPassphrase(pem, []byte(a.Passphrase))
	}
	if err != nil {
		return nil, fmt.Errorf("parse SSH key %s: %w", a.KeyFile, err)
	}
	user := a.User
	if user == "" {
		user = "git"
	}
	return &gossh.ClientConfig{
		User: user,
		Auth: []gossh.AuthMethod{gossh.PublicKeys(signer)},
		// Fixed list: go-git would otherwise consult ~/.ssh/known_hosts to choose algorithms.
		HostKeyAlgorithms: []string{gossh.KeyAlgoED25519, gossh.KeyAlgoECDSA256, gossh.KeyAlgoECDSA384, gossh.KeyAlgoECDSA521, gossh.KeyAlgoRSASHA512, gossh.KeyAlgoRSASHA256},
		HostKeyCallback: func(host string, _ net.Addr, key gossh.PublicKey) error {
			fp := gossh.FingerprintSHA256(key)
			switch {
			case a.KnownHost == "":
				if a.Log != nil {
					_, _ = fmt.Fprintf(a.Log, "Trusting the SSH host key of %s on first use: %s\n", host, fp)
				}
				if a.OnNewHost != nil {
					a.OnNewHost(fp)
				}
				return nil
			case a.KnownHost == fp:
				return nil
			}
			return fmt.Errorf("%w: trusted %s, got %s", ErrHostKeyChanged, a.KnownHost, fp)
		},
	}, nil
}
