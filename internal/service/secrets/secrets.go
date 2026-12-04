// Package secrets manages Secrets and Variables (M14 §3): validation, encryption and audit.
// Authorisation is the caller's job; values of Secrets never leave this package after Put.
package secrets

import (
	"context"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Scope identifies where an entry lives.
type Scope struct {
	Kind  string // store.ScopeRepo | store.ScopeOwner
	ID    string
	Label string // for audit rows, e.g. "acme/api" or "acme"
	OrgID string
}

// Info is a listing row (never a value for Secrets).
type Info struct {
	Name      string    `json:"name"`
	Scope     string    `json:"scope"` // repo|owner
	Inherited bool      `json:"inherited,omitempty"`
	Overrides bool      `json:"overrides,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty"`
	Value     *string   `json:"value,omitempty"` // Variables only
}

// Service stores Secrets and Variables.
type Service struct {
	Store *store.Store
	Box   *secret.Box
	Now   func() time.Time
}

// New returns a Service.
func New(st *store.Store, box *secret.Box) *Service {
	return &Service{Store: st, Box: box, Now: time.Now}
}

func invalid(code, msg string) error { return domain.Err(domain.ErrInvalid, code, msg) }

// PutSecret creates or overwrites a Secret; warnings carry "too_short_to_mask".
func (s *Service) PutSecret(ctx context.Context, actorID string, sc Scope, name, value string) ([]string, error) {
	return s.PutSecretPurpose(ctx, actorID, sc, name, value, "pipeline")
}

// PutSecretPurpose is PutSecret with an explicit purpose: "mirror" Secrets (M18 migration and
// Mirror credentials) are hidden from Pipelines and never listed.
func (s *Service) PutSecretPurpose(ctx context.Context, actorID string, sc Scope, name, value, purpose string) ([]string, error) {
	if s.Box == nil {
		return nil, domain.Err(domain.ErrConflict, "secret.unavailable", "secrets are unavailable: master.key could not be loaded")
	}
	if err := secret.ValidName(name); err != nil {
		return nil, invalid("secret.name", err.Error())
	}
	if len(value) > secret.MaxValueBytes {
		return nil, invalid("secret.too_large", "a Secret value is limited to 64 KiB")
	}
	var warn []string
	if len(value) < secret.MinMaskedBytes {
		warn = append(warn, "too_short_to_mask")
	}
	now := s.Now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if _, err := q.GetSecret(ctx, sc.Kind, sc.ID, name); err != nil {
			n, err := q.CountSecrets(ctx, sc.Kind, sc.ID)
			if err != nil {
				return err
			}
			if n >= secret.MaxPerScope {
				return invalid("secret.limit", "at most 200 Secrets per scope")
			}
		}
		ct, nonce, ver, err := s.Box.Seal(sc.Kind, sc.ID, name, value)
		if err != nil {
			return err
		}
		if err := q.PutSecret(ctx, &store.SecretRow{ScopeKind: sc.Kind, ScopeID: sc.ID, Name: name, Ciphertext: ct, Nonce: nonce, KeyVersion: ver, Purpose: purpose, UpdatedBy: actorID}, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "secret.set", Subject: sc.Label + ":" + name, OrgID: sc.OrgID}, now)
	})
	return warn, err
}

// DeleteSecret removes a Secret.
func (s *Service) DeleteSecret(ctx context.Context, actorID string, sc Scope, name string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		ok, err := q.DeleteSecret(ctx, sc.Kind, sc.ID, name)
		if err != nil {
			return err
		}
		if !ok {
			return domain.Err(domain.ErrNotFound, "secret.not_found", "secret not found")
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "secret.delete", Subject: sc.Label + ":" + name, OrgID: sc.OrgID}, s.Now())
	})
}

// ListSecrets lists names only. When inherit is set the Owner's entries are included (Repository scope).
func (s *Service) ListSecrets(ctx context.Context, sc Scope, ownerID string) ([]Info, error) {
	q := s.Store.Q()
	own, err := q.ListSecrets(ctx, sc.Kind, sc.ID)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	out := []Info{}
	for _, r := range own {
		have[r.Name] = true
		out = append(out, Info{Name: r.Name, Scope: sc.Kind, UpdatedAt: r.UpdatedAt, UpdatedBy: r.UpdatedBy})
	}
	if ownerID != "" {
		inh, err := q.ListSecrets(ctx, store.ScopeOwner, ownerID)
		if err != nil {
			return nil, err
		}
		for _, r := range inh {
			if have[r.Name] {
				for i := range out {
					if out[i].Name == r.Name {
						out[i].Overrides = true
					}
				}
				continue
			}
			out = append(out, Info{Name: r.Name, Scope: store.ScopeOwner, Inherited: true, UpdatedAt: r.UpdatedAt, UpdatedBy: r.UpdatedBy})
		}
	}
	sortInfo(out)
	return out, nil
}

// PutVariable creates or overwrites a Variable.
func (s *Service) PutVariable(ctx context.Context, actorID string, sc Scope, name, value string) error {
	if err := secret.ValidName(name); err != nil {
		return invalid("variable.name", err.Error())
	}
	if len(value) > secret.MaxValueBytes {
		return invalid("variable.too_large", "a Variable value is limited to 64 KiB")
	}
	now := s.Now()
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if _, err := q.GetVariable(ctx, sc.Kind, sc.ID, name); err != nil {
			n, err := q.CountVariables(ctx, sc.Kind, sc.ID)
			if err != nil {
				return err
			}
			if n >= secret.MaxPerScope {
				return invalid("variable.limit", "at most 200 Variables per scope")
			}
		}
		if err := q.PutVariable(ctx, &store.VariableRow{ScopeKind: sc.Kind, ScopeID: sc.ID, Name: name, Value: value, UpdatedBy: actorID}, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "variable.set", Subject: sc.Label + ":" + name, OrgID: sc.OrgID}, now)
	})
}

// DeleteVariable removes a Variable.
func (s *Service) DeleteVariable(ctx context.Context, actorID string, sc Scope, name string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		ok, err := q.DeleteVariable(ctx, sc.Kind, sc.ID, name)
		if err != nil {
			return err
		}
		if !ok {
			return domain.Err(domain.ErrNotFound, "variable.not_found", "variable not found")
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "variable.delete", Subject: sc.Label + ":" + name, OrgID: sc.OrgID}, s.Now())
	})
}

// ListVariables lists Variables with values, optionally including the Owner's.
func (s *Service) ListVariables(ctx context.Context, sc Scope, ownerID string) ([]Info, error) {
	q := s.Store.Q()
	own, err := q.ListVariables(ctx, sc.Kind, sc.ID)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	out := []Info{}
	for _, r := range own {
		v := r.Value
		have[r.Name] = true
		out = append(out, Info{Name: r.Name, Scope: sc.Kind, UpdatedAt: r.UpdatedAt, UpdatedBy: r.UpdatedBy, Value: &v})
	}
	if ownerID != "" {
		inh, err := q.ListVariables(ctx, store.ScopeOwner, ownerID)
		if err != nil {
			return nil, err
		}
		for _, r := range inh {
			if have[r.Name] {
				for i := range out {
					if out[i].Name == r.Name {
						out[i].Overrides = true
					}
				}
				continue
			}
			v := r.Value
			out = append(out, Info{Name: r.Name, Scope: store.ScopeOwner, Inherited: true, UpdatedAt: r.UpdatedAt, UpdatedBy: r.UpdatedBy, Value: &v})
		}
	}
	sortInfo(out)
	return out, nil
}

func sortInfo(l []Info) {
	for i := 1; i < len(l); i++ {
		for j := i; j > 0 && strings.Compare(l[j-1].Name, l[j].Name) > 0; j-- {
			l[j-1], l[j] = l[j], l[j-1]
		}
	}
}

// Reveal decrypts the pipeline Secret called name as a Repository sees it (Repository entry wins
// over the Owner's). It exists for server-side verification only (webhook HMAC); values are never
// returned through any API. ok is false when no such Secret exists or it cannot be decrypted.
func (s *Service) Reveal(ctx context.Context, repoID, ownerID, name string) (value string, ok bool) {
	if s.Box == nil {
		return "", false
	}
	q := s.Store.Q()
	row, err := q.GetSecret(ctx, store.ScopeRepo, repoID, name)
	if err != nil {
		row, err = q.GetSecret(ctx, store.ScopeOwner, ownerID, name)
	}
	if err != nil || row.Purpose != "pipeline" {
		return "", false
	}
	v, err := s.Box.Open(row.ScopeKind, row.ScopeID, row.Name, row.Ciphertext, row.Nonce, row.KeyVersion)
	return v, err == nil
}

// RevealPurpose decrypts one Secret of the given purpose for server-side use (migration and Mirror
// transports). Values never leave the process through any API.
func (s *Service) RevealPurpose(ctx context.Context, sc Scope, name, purpose string) (string, bool) {
	if s.Box == nil {
		return "", false
	}
	row, err := s.Store.Q().GetSecret(ctx, sc.Kind, sc.ID, name)
	if err != nil || row.Purpose != purpose {
		return "", false
	}
	v, err := s.Box.Open(row.ScopeKind, row.ScopeID, row.Name, row.Ciphertext, row.Nonce, row.KeyVersion)
	return v, err == nil
}

// DeleteSecretPurpose removes a Secret of the given purpose; a missing one is domain.ErrNotFound.
func (s *Service) DeleteSecretPurpose(ctx context.Context, actorID string, sc Scope, name, purpose string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		ok, err := q.DeleteSecretPurpose(ctx, sc.Kind, sc.ID, name, purpose)
		if err != nil {
			return err
		}
		if !ok {
			return domain.Err(domain.ErrNotFound, "secret.not_found", "secret not found")
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "secret.delete", Subject: sc.Label + ":" + name, OrgID: sc.OrgID}, s.Now())
	})
}
