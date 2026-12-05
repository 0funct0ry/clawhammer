// Package sshkey manages SSH public keys: Users' keys and per-Repository deploy keys
// (SPEC §6.4). Only public keys are stored; the SHA256 fingerprint is the lookup key.
package sshkey

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Limits.
const (
	// MinRSABits is the smallest accepted RSA modulus (SPEC §6.4).
	MinRSABits = 3072
	// MaxKeysPerUser bounds how many keys one User may register.
	MaxKeysPerUser = 50
	maxTitle       = 80
	maxLine        = 16 << 10
)

// Service manages SSH keys.
type Service struct {
	Store *store.Store
	Now   func() time.Time
	// Agents is the site switch; with it off, keys owned by Agents never authenticate.
	Agents bool
}

// New returns an SSH key Service.
func New(st *store.Store) *Service { return &Service{Store: st, Now: time.Now} }

// Parsed is a validated public key.
type Parsed struct {
	Key         ssh.PublicKey
	Comment     string
	Fingerprint string
	// Line is the normalized authorized_keys line without options or comment.
	Line string
}

// Parse validates one authorized_keys-format public key and enforces the accepted
// types: ed25519, ecdsa and rsa of at least 3072 bits. Options, multiple lines and
// private keys are refused.
func Parse(line string) (*Parsed, error) {
	line = strings.TrimSpace(line)
	if line == "" || len(line) > maxLine {
		return nil, invalid("paste a public key such as the content of id_ed25519.pub")
	}
	if strings.ContainsAny(line, "\r\n") {
		return nil, invalid("paste exactly one public key")
	}
	if strings.Contains(line, "PRIVATE KEY") {
		return nil, invalid("that looks like a private key; paste the public key (.pub) instead")
	}
	pub, comment, opts, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil || len(opts) > 0 {
		return nil, invalid("not a valid OpenSSH public key (ssh-ed25519, ecdsa-sha2-* or ssh-rsa, without options)")
	}
	if err := CheckKey(pub); err != nil {
		return nil, err
	}
	norm := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))
	return &Parsed{Key: pub, Comment: comment, Fingerprint: ssh.FingerprintSHA256(pub), Line: norm}, nil
}

// CheckKey enforces the accepted key types and sizes.
func CheckKey(pub ssh.PublicKey) error {
	cp, ok := pub.(ssh.CryptoPublicKey)
	if !ok {
		return invalid("unsupported key type " + pub.Type())
	}
	switch k := cp.CryptoPublicKey().(type) {
	case ed25519.PublicKey:
		return nil
	case *ecdsa.PublicKey:
		return nil
	case *rsa.PublicKey:
		if k.N.BitLen() < MinRSABits {
			return invalid(fmt.Sprintf("RSA keys must be at least %d bits (this one is %d); use ed25519 or a larger RSA key", MinRSABits, k.N.BitLen()))
		}
		return nil
	default:
		return invalid("unsupported key type " + pub.Type() + "; use ed25519, ecdsa or rsa")
	}
}

func invalid(msg string) error { return domain.Err(domain.ErrInvalid, "ssh_key.invalid", msg) }

func title(raw string, p *Parsed) (string, error) {
	t := strings.TrimSpace(raw)
	if t == "" {
		t = strings.TrimSpace(p.Comment)
	}
	if t == "" {
		t = p.Key.Type()
	}
	if len(t) > maxTitle {
		return "", domain.Err(domain.ErrInvalid, "ssh_key.title", "give the key a title of up to 80 characters")
	}
	return t, nil
}

// Add registers a key for a User.
func (s *Service) Add(ctx context.Context, principalID, rawTitle, line string) (*domain.SSHKey, error) {
	p, err := Parse(line)
	if err != nil {
		return nil, err
	}
	t, err := title(rawTitle, p)
	if err != nil {
		return nil, err
	}
	q := s.Store.Q()
	if n, err := q.CountSSHKeys(ctx, principalID); err != nil {
		return nil, err
	} else if n >= MaxKeysPerUser {
		return nil, domain.Err(domain.ErrInvalid, "ssh_key.limit", fmt.Sprintf("you can register at most %d SSH keys", MaxKeysPerUser))
	}
	return s.create(ctx, &domain.SSHKey{PrincipalID: principalID, CreatedBy: principalID, Title: t, ReadOnly: false}, p)
}

// AddDeploy registers a deploy key on a Repository. Only a User with admin rights on it may.
// Deploy keys are read-only unless readOnly is false.
func (s *Service) AddDeploy(ctx context.Context, actor *store.UserRow, r *domain.Repo, rawTitle, line string, readOnly bool) (*domain.SSHKey, error) {
	if !s.can(ctx, actor, r) {
		return nil, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	p, err := Parse(line)
	if err != nil {
		return nil, err
	}
	t, err := title(rawTitle, p)
	if err != nil {
		return nil, err
	}
	return s.create(ctx, &domain.SSHKey{RepoID: r.ID, CreatedBy: actor.ID, Title: t, ReadOnly: readOnly}, p)
}

func (s *Service) create(ctx context.Context, k *domain.SSHKey, p *Parsed) (*domain.SSHKey, error) {
	k.ID, k.Fingerprint, k.PublicKey = domain.NewID(), p.Fingerprint, p.Line
	k.KeyType = p.Key.Type()
	now := s.Now()
	if err := s.Store.Q().CreateSSHKey(ctx, k, now); err != nil {
		return nil, err
	}
	k.CreatedAt = now
	return k, nil
}

// List returns a User's keys.
func (s *Service) List(ctx context.Context, principalID string) ([]*domain.SSHKey, error) {
	ks, err := s.Store.Q().ListSSHKeys(ctx, principalID)
	if ks == nil {
		ks = []*domain.SSHKey{}
	}
	return ks, err
}

// ListDeploy returns a Repository's deploy keys to a User with admin rights on it.
func (s *Service) ListDeploy(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]*domain.SSHKey, error) {
	if !s.can(ctx, actor, r) {
		return nil, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	ks, err := s.Store.Q().ListDeployKeys(ctx, r.ID)
	if ks == nil {
		ks = []*domain.SSHKey{}
	}
	return ks, err
}

// Remove deletes one of the User's keys.
func (s *Service) Remove(ctx context.Context, principalID, id string) error {
	ok, err := s.Store.Q().DeleteSSHKey(ctx, principalID, id)
	if err != nil {
		return err
	}
	if !ok {
		return domain.Err(domain.ErrNotFound, "ssh_key.not_found", "SSH key not found")
	}
	return nil
}

// RemoveDeploy deletes a deploy key from a Repository.
func (s *Service) RemoveDeploy(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) error {
	if !s.can(ctx, actor, r) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	ok, err := s.Store.Q().DeleteDeployKey(ctx, r.ID, id)
	if err != nil {
		return err
	}
	if !ok {
		return domain.Err(domain.ErrNotFound, "ssh_key.not_found", "deploy key not found")
	}
	return nil
}

// Identity is who a presented key stands for. Owner is set for a User key; for a deploy
// key Owner is nil and Key.RepoID names the only Repository it can reach.
type Identity struct {
	Key   *domain.SSHKey
	Owner *store.UserRow
}

var errUnknown = domain.Err(domain.ErrDenied, "auth.unknown_key", "unknown SSH key")

// Authenticate resolves a presented public key to its Identity and records last_used_at
// (at most once a minute per key). Keys of disabled Users are refused.
func (s *Service) Authenticate(ctx context.Context, pub ssh.PublicKey) (*Identity, error) {
	q := s.Store.Q()
	k, err := q.SSHKeyByFingerprint(ctx, ssh.FingerprintSHA256(pub))
	if err != nil {
		return nil, errUnknown
	}
	// The stored key must equal the presented one, not merely share a fingerprint.
	if k.PublicKey != strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))) {
		return nil, errUnknown
	}
	id := &Identity{Key: k}
	if !k.IsDeploy() {
		u, err := q.UserByID(ctx, k.PrincipalID)
		if err != nil && s.Agents {
			u, _, err = q.AgentUser(ctx, k.PrincipalID, s.Now())
		}
		if err != nil || u.DisabledAt != nil {
			return nil, errUnknown
		}
		id.Owner = u
	}
	now := s.Now()
	if k.LastUsedAt == nil || now.Sub(*k.LastUsedAt) > time.Minute {
		_ = q.TouchSSHKey(ctx, k.ID, now)
	}
	return id, nil
}

func (s *Service) can(ctx context.Context, actor *store.UserRow, r *domain.Repo) bool {
	return access.New(s.Store).Can(ctx, actor, r, access.Admin)
}
