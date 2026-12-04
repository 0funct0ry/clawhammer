package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Scope kinds for Secrets and Variables.
const (
	ScopeRepo  = "repo"
	ScopeOwner = "owner"
)

// SecretRow is a stored (encrypted) Secret.
type SecretRow struct {
	ID, ScopeKind, ScopeID, Name string
	Ciphertext, Nonce            string
	KeyVersion                   int
	Purpose                      string
	CreatedBy, UpdatedBy         string
	CreatedAt, UpdatedAt         time.Time
}

// VariableRow is a stored Variable.
type VariableRow struct {
	ID, ScopeKind, ScopeID, Name, Value string
	CreatedBy, UpdatedBy                string
	CreatedAt, UpdatedAt                time.Time
}

const secretCols = `id, scope_kind, scope_id, name, ciphertext, nonce, key_version, purpose, created_by, created_at, updated_by, updated_at`

func scanSecret(r scanner) (*SecretRow, error) {
	var x SecretRow
	var c, u Time
	if err := r.Scan(&x.ID, &x.ScopeKind, &x.ScopeID, &x.Name, &x.Ciphertext, &x.Nonce, &x.KeyVersion, &x.Purpose, &x.CreatedBy, &c, &x.UpdatedBy, &u); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "secret.not_found", "secret not found")
		}
		return nil, err
	}
	x.CreatedAt, x.UpdatedAt = c.T, u.T
	return &x, nil
}

// PutSecret creates or overwrites a Secret (unique per scope and name); created_* are kept on overwrite.
func (q *Q) PutSecret(ctx context.Context, x *SecretRow, now time.Time) error {
	if x.Purpose == "" {
		x.Purpose = "pipeline"
	}
	res, err := q.exec(ctx, `UPDATE secrets SET ciphertext=?, nonce=?, key_version=?, updated_by=?, updated_at=? WHERE scope_kind=? AND scope_id=? AND name=?`,
		x.Ciphertext, x.Nonce, x.KeyVersion, x.UpdatedBy, q.ts(now), x.ScopeKind, x.ScopeID, x.Name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	x.ID = domain.NewID()
	_, err = q.exec(ctx, `INSERT INTO secrets (`+secretCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		x.ID, x.ScopeKind, x.ScopeID, x.Name, x.Ciphertext, x.Nonce, x.KeyVersion, x.Purpose, x.UpdatedBy, q.ts(now), x.UpdatedBy, q.ts(now))
	return err
}

// GetSecret loads one Secret.
func (q *Q) GetSecret(ctx context.Context, kind, scopeID, name string) (*SecretRow, error) {
	return scanSecret(q.row(ctx, `SELECT `+secretCols+` FROM secrets WHERE scope_kind=? AND scope_id=? AND name=?`, kind, scopeID, name))
}

// ListSecrets lists a scope's pipeline Secrets (mirror credentials are never listed).
func (q *Q) ListSecrets(ctx context.Context, kind, scopeID string) ([]*SecretRow, error) {
	rows, err := q.rows(ctx, `SELECT `+secretCols+` FROM secrets WHERE scope_kind=? AND scope_id=? AND purpose='pipeline' ORDER BY name`, kind, scopeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*SecretRow
	for rows.Next() {
		x, err := scanSecret(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// DeleteSecret removes a pipeline Secret and reports whether it existed.
func (q *Q) DeleteSecret(ctx context.Context, kind, scopeID, name string) (bool, error) {
	res, err := q.exec(ctx, `DELETE FROM secrets WHERE scope_kind=? AND scope_id=? AND name=? AND purpose='pipeline'`, kind, scopeID, name)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// DeleteSecretPurpose removes a Secret of the given purpose ("mirror" for migration and Mirror
// credentials, which the Secrets UI and API never touch) and reports whether it existed.
func (q *Q) DeleteSecretPurpose(ctx context.Context, kind, scopeID, name, purpose string) (bool, error) {
	res, err := q.exec(ctx, `DELETE FROM secrets WHERE scope_kind=? AND scope_id=? AND name=? AND purpose=?`, kind, scopeID, name, purpose)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// CountSecrets counts a scope's pipeline Secrets.
func (q *Q) CountSecrets(ctx context.Context, kind, scopeID string) (n int, err error) {
	err = q.row(ctx, `SELECT COUNT(*) FROM secrets WHERE scope_kind=? AND scope_id=? AND purpose='pipeline'`, kind, scopeID).Scan(&n)
	return
}

const varCols = `id, scope_kind, scope_id, name, value, created_by, created_at, updated_by, updated_at`

func scanVar(r scanner) (*VariableRow, error) {
	var x VariableRow
	var c, u Time
	if err := r.Scan(&x.ID, &x.ScopeKind, &x.ScopeID, &x.Name, &x.Value, &x.CreatedBy, &c, &x.UpdatedBy, &u); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "variable.not_found", "variable not found")
		}
		return nil, err
	}
	x.CreatedAt, x.UpdatedAt = c.T, u.T
	return &x, nil
}

// PutVariable creates or overwrites a Variable.
func (q *Q) PutVariable(ctx context.Context, x *VariableRow, now time.Time) error {
	res, err := q.exec(ctx, `UPDATE variables SET value=?, updated_by=?, updated_at=? WHERE scope_kind=? AND scope_id=? AND name=?`,
		x.Value, x.UpdatedBy, q.ts(now), x.ScopeKind, x.ScopeID, x.Name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	x.ID = domain.NewID()
	_, err = q.exec(ctx, `INSERT INTO variables (`+varCols+`) VALUES (?,?,?,?,?,?,?,?,?)`,
		x.ID, x.ScopeKind, x.ScopeID, x.Name, x.Value, x.UpdatedBy, q.ts(now), x.UpdatedBy, q.ts(now))
	return err
}

// GetVariable loads one Variable.
func (q *Q) GetVariable(ctx context.Context, kind, scopeID, name string) (*VariableRow, error) {
	return scanVar(q.row(ctx, `SELECT `+varCols+` FROM variables WHERE scope_kind=? AND scope_id=? AND name=?`, kind, scopeID, name))
}

// ListVariables lists a scope's Variables.
func (q *Q) ListVariables(ctx context.Context, kind, scopeID string) ([]*VariableRow, error) {
	rows, err := q.rows(ctx, `SELECT `+varCols+` FROM variables WHERE scope_kind=? AND scope_id=? ORDER BY name`, kind, scopeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*VariableRow
	for rows.Next() {
		x, err := scanVar(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// DeleteVariable removes a Variable and reports whether it existed.
func (q *Q) DeleteVariable(ctx context.Context, kind, scopeID, name string) (bool, error) {
	res, err := q.exec(ctx, `DELETE FROM variables WHERE scope_kind=? AND scope_id=? AND name=?`, kind, scopeID, name)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// CountVariables counts a scope's Variables.
func (q *Q) CountVariables(ctx context.Context, kind, scopeID string) (n int, err error) {
	err = q.row(ctx, `SELECT COUNT(*) FROM variables WHERE scope_kind=? AND scope_id=?`, kind, scopeID).Scan(&n)
	return
}
