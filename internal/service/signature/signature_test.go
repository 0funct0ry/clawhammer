package signature

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func newSvc(t *testing.T) (*Service, string) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "s.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	uid := domain.NewID()
	if err := st.Q().CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", false, time.Now()); err != nil {
		t.Fatal(err)
	}
	return New(st), uid
}

func TestGPGVerify(t *testing.T) {
	ctx := context.Background()
	svc, uid := newSvc(t)
	ent, err := openpgp.NewEntity("Daniel", "", "d@x.io", nil)
	if err != nil {
		t.Fatal(err)
	}
	var pub bytes.Buffer
	w, _ := armorEncode(&pub, ent)
	_ = w
	keyID, emails, err := ParseGPGKey(pub.String())
	if err != nil || len(emails) != 1 {
		t.Fatalf("%v %v", err, emails)
	}
	if err := svc.Store.Q().CreateGPGKey(ctx, &domain.GPGKey{ID: domain.NewID(), UserID: uid, KeyID: keyID, Armored: pub.String(), Emails: emails}, time.Now()); err != nil {
		t.Fatal(err)
	}
	payload := []byte("tree abc\n\nmsg\n")
	var sig bytes.Buffer
	if err := openpgp.ArmoredDetachSign(&sig, ent, bytes.NewReader(payload), nil); err != nil {
		t.Fatal(err)
	}
	if r := svc.Verify(ctx, sig.String(), payload, "d@x.io"); r.State != Verified || r.Signer != uid {
		t.Fatalf("%+v", r)
	}
	if r := svc.Verify(ctx, sig.String(), payload, "other@x.io"); r.State != Unverified {
		t.Fatalf("email mismatch must be unverified: %+v", r)
	}
	if r := svc.Verify(ctx, sig.String(), []byte("tampered"), "d@x.io"); r.State != Unverified {
		t.Fatalf("%+v", r)
	}
	if r := svc.Verify(ctx, "", payload, "d@x.io"); r.State != None {
		t.Fatalf("%+v", r)
	}
}

func sshString(b []byte) []byte {
	out := make([]byte, 4, 4+len(b))
	binary.BigEndian.PutUint32(out, uint32(len(b)))
	return append(out, b...)
}

func TestSSHSigVerify(t *testing.T) {
	ctx := context.Background()
	svc, uid := newSvc(t)
	pubK, priv, _ := ed25519.GenerateKey(rand.Reader)
	sp, _ := ssh.NewPublicKey(pubK)
	signer, _ := ssh.NewSignerFromKey(priv)
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sp)))
	q := svc.Store.Q()
	if err := q.CreateSSHKey(ctx, &domain.SSHKey{ID: domain.NewID(), PrincipalID: uid, Title: "k", Fingerprint: ssh.FingerprintSHA256(sp), PublicKey: line, ReadOnly: false}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if st, _ := q.SigningSSHKeys(ctx); len(st) != 0 {
		t.Fatal("not flagged yet")
	}
	keys, _ := q.SigningSSHKeys(ctx)
	_ = keys
	var id string
	if err := svc.Store.DB.QueryRow(`SELECT id FROM ssh_keys`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := q.SetSSHKeySigning(ctx, uid, id, true); err != nil {
		t.Fatal(err)
	}
	msg := []byte("tree abc\n\nsigned\n")
	h := sha256.Sum256(msg)
	var signed bytes.Buffer
	signed.WriteString("SSHSIG")
	for _, f := range [][]byte{[]byte("git"), nil, []byte("sha256"), h[:]} {
		signed.Write(sshString(f))
	}
	sig, err := signer.Sign(rand.Reader, signed.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var blob bytes.Buffer
	blob.WriteString("SSHSIG")
	blob.Write([]byte{0, 0, 0, 1})
	for _, f := range [][]byte{sp.Marshal(), []byte("git"), nil, []byte("sha256"), ssh.Marshal(sig)} {
		blob.Write(sshString(f))
	}
	armored := "-----BEGIN SSH SIGNATURE-----\n" + base64.StdEncoding.EncodeToString(blob.Bytes()) + "\n-----END SSH SIGNATURE-----"
	if r := svc.Verify(ctx, armored, msg, "d@x.io"); r.State != Verified {
		t.Fatalf("%+v", r)
	}
	if r := svc.Verify(ctx, armored, []byte("other"), "d@x.io"); r.State != Unverified {
		t.Fatalf("%+v", r)
	}
	if r := svc.Verify(ctx, armored, msg, "x@x.io"); r.State != Unverified {
		t.Fatalf("%+v", r)
	}
}

func armorEncode(buf *bytes.Buffer, e *openpgp.Entity) (int, error) {
	w, err := armor.Encode(buf, openpgp.PublicKeyType, nil)
	if err != nil {
		return 0, err
	}
	if err := e.Serialize(w); err != nil {
		return 0, err
	}
	return 0, w.Close()
}
