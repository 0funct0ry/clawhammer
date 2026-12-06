package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Webhook secrets are sealed with this scope (mirrors service/webhook).
const (
	webhookScopeKind = "webhook"
	webhookSecret    = "secret"
)

// RotateMasterKey replaces master.key with a fresh key and re-encrypts every sealed value (Secrets and
// Webhook signing secrets) in one transaction (SPEC §21.3). Stop the server first. The old key is kept as
// master.key.bak. The new key is written to master.key.new before the transaction and renamed into place
// right after the commit, so a failure at any point leaves either the old state or a documented
// "mv master.key.new master.key" recovery.
func RotateMasterKey(ctx context.Context, cfg *config.Config, st *store.Store, out io.Writer) error {
	dir := cfg.Server.DataDir
	keyPath := filepath.Join(dir, MasterKeyFile)
	newPath, bakPath := keyPath+".new", keyPath+".bak"
	if _, err := os.Stat(newPath); err == nil {
		return fmt.Errorf("%s exists: a previous rotation did not finish. If the database was already re-encrypted, run `mv %s %s`; otherwise delete it and retry", newPath, newPath, keyPath)
	}
	oldKey, err := LoadMasterKey(dir)
	if err != nil {
		return err
	}
	oldBox, err := secret.NewBox(oldKey)
	if err != nil {
		return err
	}
	newKey := make([]byte, 32)
	if _, err := rand.Read(newKey); err != nil {
		return err
	}
	newBox, err := secret.NewBox(newKey)
	if err != nil {
		return err
	}
	if err := writeFileSync(newPath, newKey); err != nil {
		return err
	}
	if err := writeFileSync(bakPath, oldKey); err != nil {
		_ = os.Remove(newPath)
		return err
	}
	tx, err := st.DB.BeginTx(ctx, nil)
	if err != nil {
		_ = os.Remove(newPath)
		return err
	}
	defer func() { _ = tx.Rollback() }()
	n, err := reseal(ctx, tx, st, oldBox, newBox)
	if err != nil {
		_ = os.Remove(newPath)
		return fmt.Errorf("re-encrypt: %w (nothing was changed)", err)
	}
	if err := tx.Commit(); err != nil {
		_ = os.Remove(newPath)
		return err
	}
	if err := os.Rename(newPath, keyPath); err != nil {
		return fmt.Errorf("the database is re-encrypted but replacing master.key failed: run `mv %s %s`: %w", newPath, keyPath, err)
	}
	fmt.Fprintf(out, "Rotated master.key and re-encrypted %d values. The previous key is saved as %s: keep it until you have verified the instance, then delete it.\n", n, bakPath)
	return nil
}

func writeFileSync(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func reseal(ctx context.Context, tx *sql.Tx, st *store.Store, oldBox, newBox *secret.Box) (int, error) {
	type srow struct {
		id, kind, scope, name, ct, nonce string
		ver                              int
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, scope_kind, scope_id, name, ciphertext, nonce, key_version FROM secrets`)
	if err != nil {
		return 0, err
	}
	var all []srow
	for rows.Next() {
		var r srow
		if err := rows.Scan(&r.id, &r.kind, &r.scope, &r.name, &r.ct, &r.nonce, &r.ver); err != nil {
			rows.Close()
			return 0, err
		}
		all = append(all, r)
	}
	rows.Close()
	n := 0
	for _, r := range all {
		v, err := oldBox.Open(r.kind, r.scope, r.name, r.ct, r.nonce, r.ver)
		if err != nil {
			return n, fmt.Errorf("secret %s/%s/%s: %w", r.kind, r.scope, r.name, err)
		}
		ct, nonce, ver, err := newBox.Seal(r.kind, r.scope, r.name, v)
		if err != nil {
			return n, err
		}
		if _, err := tx.ExecContext(ctx, st.Rebind(`UPDATE secrets SET ciphertext=?, nonce=?, key_version=? WHERE id=?`), ct, nonce, ver, r.id); err != nil {
			return n, err
		}
		n++
	}

	hrows, err := tx.QueryContext(ctx, `SELECT id, secret_enc FROM webhooks WHERE secret_enc <> ''`)
	if err != nil {
		return n, err
	}
	type hrow struct{ id, enc string }
	var hooks []hrow
	for hrows.Next() {
		var h hrow
		if err := hrows.Scan(&h.id, &h.enc); err != nil {
			hrows.Close()
			return n, err
		}
		hooks = append(hooks, h)
	}
	hrows.Close()
	for _, h := range hooks {
		p := strings.SplitN(h.enc, ":", 3)
		if len(p) != 3 {
			return n, fmt.Errorf("webhook %s: malformed secret", h.id)
		}
		ver, err := strconv.Atoi(p[0])
		if err != nil {
			return n, fmt.Errorf("webhook %s: malformed secret", h.id)
		}
		v, err := oldBox.Open(webhookScopeKind, h.id, webhookSecret, p[2], p[1], ver)
		if err != nil {
			return n, fmt.Errorf("webhook %s: %w", h.id, err)
		}
		ct, nonce, nver, err := newBox.Seal(webhookScopeKind, h.id, webhookSecret, v)
		if err != nil {
			return n, err
		}
		if _, err := tx.ExecContext(ctx, st.Rebind(`UPDATE webhooks SET secret_enc=? WHERE id=?`), strconv.Itoa(nver)+":"+nonce+":"+ct, h.id); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
