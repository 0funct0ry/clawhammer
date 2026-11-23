// Package signature verifies commit signatures (SPEC §10.2): OpenPGP via ProtonMail/go-crypto
// and SSH signatures (sshsig) over x/crypto/ssh. A signature is Verified only when the signing
// key belongs to the committer's User and the committer email is that User's email.
package signature

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// States of a commit signature.
const (
	Verified   = "verified"
	Unverified = "unverified"
	None       = "none"
)

// Result is the verdict for one commit.
type Result struct {
	State  string
	Signer string // User id when verified
}

// Service verifies signatures against the keys stored for Users.
type Service struct{ Store *store.Store }

// New returns a signature Service.
func New(st *store.Store) *Service { return &Service{Store: st} }

// ParseGPGKey validates an armored public key and returns its key id and emails.
func ParseGPGKey(armored string) (keyID string, emails []string, err error) {
	if strings.Contains(armored, "PRIVATE KEY") {
		return "", nil, domain.Err(domain.ErrInvalid, "gpg_key.private", "paste the public key, never a private key")
	}
	ring, err := openpgp.ReadArmoredKeyRing(strings.NewReader(armored))
	if err != nil || len(ring) == 0 {
		return "", nil, domain.Err(domain.ErrInvalid, "gpg_key.invalid", "that is not a valid armored OpenPGP public key")
	}
	e := ring[0]
	keyID = fmt.Sprintf("%016X", e.PrimaryKey.KeyId)
	for _, id := range e.Identities {
		if id.UserId != nil && id.UserId.Email != "" {
			emails = append(emails, strings.ToLower(id.UserId.Email))
		}
	}
	return keyID, emails, nil
}

// Verify checks sig over payload for a commit whose committer email is email.
func (s *Service) Verify(ctx context.Context, sig string, payload []byte, email string) Result {
	if sig == "" {
		return Result{State: None}
	}
	q := s.Store.Q()
	email = strings.ToLower(strings.TrimSpace(email))
	if strings.HasPrefix(sig, "-----BEGIN SSH SIGNATURE-----") {
		pub, err := sshsigVerify(sig, payload)
		if err != nil {
			return Result{State: Unverified}
		}
		keys, err := q.SigningSSHKeys(ctx)
		if err != nil {
			return Result{State: Unverified}
		}
		for _, k := range keys {
			kp, _, _, _, err := ssh.ParseAuthorizedKey([]byte(k.PublicKey))
			if err != nil || !bytes.Equal(kp.Marshal(), pub.Marshal()) {
				continue
			}
			if userEmailMatches(ctx, q, k.UserID, email) {
				return Result{State: Verified, Signer: k.UserID}
			}
		}
		return Result{State: Unverified}
	}
	keys, err := q.ListGPGKeys(ctx, "")
	if err != nil {
		return Result{State: Unverified}
	}
	for _, k := range keys {
		ring, err := openpgp.ReadArmoredKeyRing(strings.NewReader(k.Armored))
		if err != nil {
			continue
		}
		if _, err := openpgp.CheckArmoredDetachedSignature(ring, bytes.NewReader(payload), strings.NewReader(sig), nil); err != nil {
			continue
		}
		if userEmailMatches(ctx, q, k.UserID, email) {
			return Result{State: Verified, Signer: k.UserID}
		}
		return Result{State: Unverified}
	}
	return Result{State: Unverified}
}

func userEmailMatches(ctx context.Context, q *store.Q, userID, email string) bool {
	u, err := q.UserByID(ctx, userID)
	return err == nil && email != "" && strings.EqualFold(u.Email, email)
}

// sshsigVerify checks an SSH signature (namespace "git") and returns the signing public key.
func sshsigVerify(armored string, msg []byte) (ssh.PublicKey, error) {
	body := strings.TrimSpace(armored)
	body = strings.TrimPrefix(body, "-----BEGIN SSH SIGNATURE-----")
	body = strings.TrimSuffix(body, "-----END SSH SIGNATURE-----")
	raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(body), ""))
	if err != nil {
		return nil, err
	}
	if len(raw) < 10 || string(raw[:6]) != "SSHSIG" {
		return nil, errors.New("not an SSHSIG blob")
	}
	rd := raw[10:] // magic + uint32 version
	var fields [5][]byte
	for i := range fields {
		if len(rd) < 4 {
			return nil, errors.New("truncated signature")
		}
		n := binary.BigEndian.Uint32(rd)
		if uint32(len(rd)-4) < n {
			return nil, errors.New("truncated signature")
		}
		fields[i], rd = rd[4:4+n], rd[4+n:]
	}
	pubBlob, ns, hashAlg, sigBlob := fields[0], fields[1], fields[3], fields[4]
	if string(ns) != "git" {
		return nil, errors.New("wrong namespace")
	}
	var digest []byte
	switch string(hashAlg) {
	case "sha256":
		h := sha256.Sum256(msg)
		digest = h[:]
	case "sha512":
		h := sha512.Sum512(msg)
		digest = h[:]
	default:
		return nil, errors.New("unsupported hash")
	}
	pub, err := ssh.ParsePublicKey(pubBlob)
	if err != nil {
		return nil, err
	}
	var sig ssh.Signature
	if err := ssh.Unmarshal(sigBlob, &sig); err != nil {
		return nil, err
	}
	var signed bytes.Buffer
	signed.WriteString("SSHSIG")
	for _, f := range [][]byte{ns, nil, hashAlg, digest} {
		var l [4]byte
		binary.BigEndian.PutUint32(l[:], uint32(len(f)))
		signed.Write(l[:])
		signed.Write(f)
	}
	if err := pub.Verify(signed.Bytes(), &sig); err != nil {
		return nil, err
	}
	return pub, nil
}

// AddGPGKey registers an armored public key for a User. At least one of the key's emails
// must be the User's own email, otherwise it could never verify anything.
func (s *Service) AddGPGKey(ctx context.Context, userID, armored string) (*domain.GPGKey, error) {
	keyID, emails, err := ParseGPGKey(armored)
	if err != nil {
		return nil, err
	}
	q := s.Store.Q()
	u, err := q.UserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	ok := false
	for _, e := range emails {
		ok = ok || strings.EqualFold(e, u.Email)
	}
	if !ok {
		return nil, domain.Err(domain.ErrInvalid, "gpg_key.email_mismatch", "the key must include your account email address ("+u.Email+")")
	}
	k := &domain.GPGKey{ID: domain.NewID(), UserID: userID, KeyID: keyID, Armored: strings.TrimSpace(armored), Emails: emails}
	if err := q.CreateGPGKey(ctx, k, time.Now()); err != nil {
		return nil, err
	}
	return k, nil
}

// ListGPGKeys returns a User's keys without the armored text.
func (s *Service) ListGPGKeys(ctx context.Context, userID string) ([]*domain.GPGKey, error) {
	ks, err := s.Store.Q().ListGPGKeys(ctx, userID)
	for _, k := range ks {
		k.Armored = ""
	}
	return ks, err
}

// RemoveGPGKey deletes a User's key.
func (s *Service) RemoveGPGKey(ctx context.Context, userID, id string) error {
	return s.Store.Q().DeleteGPGKey(ctx, userID, id)
}

// SetSSHSigning flags or unflags a User's SSH key for commit signing.
func (s *Service) SetSSHSigning(ctx context.Context, userID, id string, on bool) error {
	return s.Store.Q().SetSSHKeySigning(ctx, userID, id, on)
}
