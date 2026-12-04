package mirror

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// genKey makes the Ed25519 key pair of an SSH push Mirror: the private key in OpenSSH PEM form
// (kept as the Mirror's Secret, never shown) and the public key in authorized_keys form (shown
// once so the user can add it to the remote as a deploy key).
func genKey(comment string) (privPEM, pub string, err error) {
	pk, sk, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	blk, err := gossh.MarshalPrivateKey(sk, comment)
	if err != nil {
		return "", "", err
	}
	sp, err := gossh.NewPublicKey(pk)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(blk)), strings.TrimSpace(string(gossh.MarshalAuthorizedKey(sp))) + " " + comment, nil
}
