// Package secret encrypts Secrets at rest (AES-256-GCM, HKDF-derived per-scope keys,
// rotation-ready through key_version) and masks their values in logs.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// CurrentKeyVersion is the key_version written by Seal.
const CurrentKeyVersion = 1

// Limits (ELABORATION §3.1).
const (
	MaxValueBytes  = 64 << 10
	MaxPerScope    = 200
	MinMaskedBytes = 4
)

var nameRE = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

// ValidName reports whether name is a legal Secret or Variable name.
func ValidName(name string) error {
	if !nameRE.MatchString(name) {
		return errors.New("name must match ^[A-Z][A-Z0-9_]{0,63}$")
	}
	if strings.HasPrefix(name, "CLAWHAMMER_") {
		return errors.New("names starting with CLAWHAMMER_ are reserved")
	}
	return nil
}

// Box seals and opens Secret values with keys derived from master.key.
type Box struct{ master []byte }

// NewBox requires a 32-byte master key.
func NewBox(master []byte) (*Box, error) {
	if len(master) != 32 {
		return nil, fmt.Errorf("master.key must be 32 bytes, got %d", len(master))
	}
	return &Box{master: append([]byte(nil), master...)}, nil
}

func (b *Box) aead(version int, scopeKind, scopeID string) (cipher.AEAD, error) {
	if version != 1 {
		return nil, fmt.Errorf("unknown secret key version %d", version)
	}
	key, err := hkdf.Key(sha256.New, b.master, nil, "clawhammer/secret/v1/"+scopeKind+"/"+scopeID, 32)
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(blk)
}

func aad(scopeKind, scopeID, name string) []byte {
	return []byte(scopeKind + "/" + scopeID + "/" + name)
}

// Seal encrypts value for the given row; ciphertext and nonce are base64.
func (b *Box) Seal(scopeKind, scopeID, name, value string) (ct, nonce string, version int, err error) {
	g, err := b.aead(CurrentKeyVersion, scopeKind, scopeID)
	if err != nil {
		return "", "", 0, err
	}
	n := make([]byte, g.NonceSize())
	if _, err := rand.Read(n); err != nil {
		return "", "", 0, err
	}
	out := g.Seal(nil, n, []byte(value), aad(scopeKind, scopeID, name))
	return base64.StdEncoding.EncodeToString(out), base64.StdEncoding.EncodeToString(n), CurrentKeyVersion, nil
}

// Open decrypts a row; it fails when the ciphertext was moved to another scope or name.
func (b *Box) Open(scopeKind, scopeID, name, ct, nonce string, version int) (string, error) {
	g, err := b.aead(version, scopeKind, scopeID)
	if err != nil {
		return "", err
	}
	c, err := base64.StdEncoding.DecodeString(ct)
	if err != nil {
		return "", errors.New("secret: bad ciphertext")
	}
	n, err := base64.StdEncoding.DecodeString(nonce)
	if err != nil || len(n) != g.NonceSize() {
		return "", errors.New("secret: bad nonce")
	}
	pt, err := g.Open(nil, n, c, aad(scopeKind, scopeID, name))
	if err != nil {
		return "", errors.New("secret: cannot decrypt")
	}
	return string(pt), nil
}
