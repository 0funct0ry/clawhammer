package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const protectionSelect = `SELECT id, repo_id, kind, pattern, rules, priority, created_at FROM protection_rules`

func scanProtection(r interface{ Scan(...any) error }) (*domain.ProtectionRule, error) {
	var p domain.ProtectionRule
	var raw string
	var created Time
	if err := r.Scan(&p.ID, &p.RepoID, &p.Kind, &p.Pattern, &raw, &p.Priority, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "protection.not_found", "protection rule not found")
		}
		return nil, err
	}
	if err := json.Unmarshal([]byte(raw), &p.Rules); err != nil {
		return nil, err
	}
	p.CreatedAt = created.T
	return &p, nil
}

// CreateProtectionRule stores a rule; a duplicate (kind, pattern) is a conflict.
func (q *Q) CreateProtectionRule(ctx context.Context, p *domain.ProtectionRule, now time.Time) error {
	raw, _ := json.Marshal(p.Rules)
	p.CreatedAt = now
	_, err := q.exec(ctx, `INSERT INTO protection_rules (id, repo_id, kind, pattern, rules, priority, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.RepoID, p.Kind, p.Pattern, string(raw), p.Priority, q.ts(now))
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "protection.duplicate", "a rule for that pattern already exists")
	}
	return err
}

// UpdateProtectionRule replaces the pattern, rules and priority of a rule.
func (q *Q) UpdateProtectionRule(ctx context.Context, p *domain.ProtectionRule) error {
	raw, _ := json.Marshal(p.Rules)
	res, err := q.exec(ctx, `UPDATE protection_rules SET pattern = ?, rules = ?, priority = ? WHERE id = ? AND repo_id = ?`,
		p.Pattern, string(raw), p.Priority, p.ID, p.RepoID)
	if err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "protection.duplicate", "a rule for that pattern already exists")
		}
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Err(domain.ErrNotFound, "protection.not_found", "protection rule not found")
	}
	return nil
}

// ProtectionRuleByID loads one rule of a Repository.
func (q *Q) ProtectionRuleByID(ctx context.Context, repoID, id string) (*domain.ProtectionRule, error) {
	return scanProtection(q.row(ctx, protectionSelect+` WHERE id = ? AND repo_id = ?`, id, repoID))
}

// ListProtectionRules returns a Repository's rules ordered by priority then pattern.
func (q *Q) ListProtectionRules(ctx context.Context, repoID string) ([]*domain.ProtectionRule, error) {
	rows, err := q.rows(ctx, protectionSelect+` WHERE repo_id = ? ORDER BY priority DESC, kind, pattern`, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.ProtectionRule{}
	for rows.Next() {
		p, err := scanProtection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// DeleteProtectionRule removes a rule.
func (q *Q) DeleteProtectionRule(ctx context.Context, repoID, id string) error {
	res, err := q.exec(ctx, `DELETE FROM protection_rules WHERE id = ? AND repo_id = ?`, id, repoID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Err(domain.ErrNotFound, "protection.not_found", "protection rule not found")
	}
	return nil
}

// ---- GPG keys ----

// CreateGPGKey stores a key; a duplicate key id is a conflict.
func (q *Q) CreateGPGKey(ctx context.Context, k *domain.GPGKey, now time.Time) error {
	em, _ := json.Marshal(k.Emails)
	k.CreatedAt = now
	_, err := q.exec(ctx, `INSERT INTO gpg_keys (id, user_id, key_id, armored, emails, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		k.ID, k.UserID, k.KeyID, k.Armored, string(em), q.ts(now))
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "gpg_key.duplicate", "that GPG key is already registered")
	}
	return err
}

// ListGPGKeys returns a User's keys; userID "" returns every key.
func (q *Q) ListGPGKeys(ctx context.Context, userID string) ([]*domain.GPGKey, error) {
	query, args := `SELECT id, user_id, key_id, armored, emails, created_at FROM gpg_keys ORDER BY created_at`, []any{}
	if userID != "" {
		query, args = `SELECT id, user_id, key_id, armored, emails, created_at FROM gpg_keys WHERE user_id = ? ORDER BY created_at`, []any{userID}
	}
	rows, err := q.rows(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*domain.GPGKey{}
	for rows.Next() {
		var k domain.GPGKey
		var em string
		var created Time
		if err := rows.Scan(&k.ID, &k.UserID, &k.KeyID, &k.Armored, &em, &created); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(em), &k.Emails)
		k.CreatedAt = created.T
		out = append(out, &k)
	}
	return out, rows.Err()
}

// DeleteGPGKey removes a User's key.
func (q *Q) DeleteGPGKey(ctx context.Context, userID, id string) error {
	res, err := q.exec(ctx, `DELETE FROM gpg_keys WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Err(domain.ErrNotFound, "gpg_key.not_found", "GPG key not found")
	}
	return nil
}

// ---- SSH signing keys ----

// SetSSHKeySigning flags a User's SSH key as a commit-signing key.
func (q *Q) SetSSHKeySigning(ctx context.Context, userID, id string, on bool) error {
	res, err := q.exec(ctx, `UPDATE ssh_keys SET signing = ? WHERE id = ? AND principal_id = ?`, Bool(on), id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Err(domain.ErrNotFound, "ssh_key.not_found", "SSH key not found")
	}
	return nil
}

// SigningKey is an SSH public key flagged for signing and its owner.
type SigningKey struct{ UserID, PublicKey string }

// SigningSSHKeys returns every SSH key flagged for signing.
func (q *Q) SigningSSHKeys(ctx context.Context) ([]SigningKey, error) {
	rows, err := q.rows(ctx, `SELECT principal_id, public_key FROM ssh_keys WHERE signing = 1 AND principal_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SigningKey
	for rows.Next() {
		var k SigningKey
		if err := rows.Scan(&k.UserID, &k.PublicKey); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// PrincipalByID resolves a Principal by id.
func (q *Q) PrincipalByID(ctx context.Context, id string) (domain.Person, error) {
	var p domain.Person
	err := q.row(ctx, `SELECT id, slug, kind FROM principals WHERE id = ?`, id).Scan(&p.ID, &p.Slug, &p.Kind)
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.Err(domain.ErrNotFound, "principal.not_found", "no such principal")
	}
	return p, err
}
