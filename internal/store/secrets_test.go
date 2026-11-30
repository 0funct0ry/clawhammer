package store

import (
	"context"
	"testing"
	"time"
)

func TestSecretsAndVariablesStore(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q, now := s.Q(), time.Now()
		x := &SecretRow{ScopeKind: ScopeRepo, ScopeID: "r1", Name: "TOKEN", Ciphertext: "c1", Nonce: "n1", KeyVersion: 1, UpdatedBy: "u1"}
		if err := q.PutSecret(ctx, x, now); err != nil {
			t.Fatal(err)
		}
		x2 := &SecretRow{ScopeKind: ScopeRepo, ScopeID: "r1", Name: "TOKEN", Ciphertext: "c2", Nonce: "n2", KeyVersion: 1, UpdatedBy: "u2"}
		if err := q.PutSecret(ctx, x2, now.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		got, err := q.GetSecret(ctx, ScopeRepo, "r1", "TOKEN")
		if err != nil || got.Ciphertext != "c2" || got.CreatedBy != "u1" || got.UpdatedBy != "u2" {
			t.Fatalf("%+v %v", got, err)
		}
		if n, _ := q.CountSecrets(ctx, ScopeRepo, "r1"); n != 1 {
			t.Fatal("overwrite must not duplicate", n)
		}
		_ = q.PutSecret(ctx, &SecretRow{ScopeKind: ScopeRepo, ScopeID: "r1", Name: "MIRROR", Ciphertext: "c", Nonce: "n", KeyVersion: 1, Purpose: "mirror"}, now)
		if l, _ := q.ListSecrets(ctx, ScopeRepo, "r1"); len(l) != 1 {
			t.Fatal("mirror secrets must be hidden", len(l))
		}
		if ok, _ := q.DeleteSecret(ctx, ScopeRepo, "r1", "TOKEN"); !ok {
			t.Fatal("delete")
		}
		if _, err := q.GetSecret(ctx, ScopeRepo, "r1", "TOKEN"); err == nil {
			t.Fatal("deleted")
		}

		v := &VariableRow{ScopeKind: ScopeOwner, ScopeID: "o1", Name: "REGION", Value: "eu", UpdatedBy: "u1"}
		if err := q.PutVariable(ctx, v, now); err != nil {
			t.Fatal(err)
		}
		_ = q.PutVariable(ctx, &VariableRow{ScopeKind: ScopeOwner, ScopeID: "o1", Name: "REGION", Value: "us"}, now)
		gv, err := q.GetVariable(ctx, ScopeOwner, "o1", "REGION")
		if err != nil || gv.Value != "us" {
			t.Fatal(gv, err)
		}
		if l, _ := q.ListVariables(ctx, ScopeOwner, "o1"); len(l) != 1 {
			t.Fatal("list")
		}
	})
}
