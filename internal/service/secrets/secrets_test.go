package secrets

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestSecretsLifecycle(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	box, _ := secret.NewBox(make([]byte, 32))
	s := New(st, box)
	repo := Scope{Kind: store.ScopeRepo, ID: "r1", Label: "acme/api"}
	owner := Scope{Kind: store.ScopeOwner, ID: "o1", Label: "acme"}

	const val = "super-secret-plaintext-9f3a"
	if _, err := s.PutSecret(ctx, "", repo, "lower", val); err == nil {
		t.Fatal("bad name accepted")
	}
	if _, err := s.PutSecret(ctx, "", repo, "CLAWHAMMER_X", val); err == nil {
		t.Fatal("reserved name accepted")
	}
	if _, err := s.PutSecret(ctx, "", repo, "TOKEN", strings.Repeat("x", secret.MaxValueBytes+1)); err == nil {
		t.Fatal("oversize accepted")
	}
	if w, err := s.PutSecret(ctx, "", repo, "TOKEN", val); err != nil || len(w) != 0 {
		t.Fatal(w, err)
	}
	if w, _ := s.PutSecret(ctx, "", repo, "SHORT", "ab"); len(w) != 1 || w[0] != "too_short_to_mask" {
		t.Fatalf("warnings %v", w)
	}
	_, _ = s.PutSecret(ctx, "", owner, "TOKEN", "owner-secret-value")
	_, _ = s.PutSecret(ctx, "", owner, "ORGONLY", "owner-secret-value-2")

	list, _ := s.ListSecrets(ctx, repo, "o1")
	got := map[string]Info{}
	for _, i := range list {
		got[i.Name] = i
	}
	if len(list) != 3 || !got["TOKEN"].Overrides || got["TOKEN"].Inherited || !got["ORGONLY"].Inherited {
		t.Fatalf("%+v", list)
	}

	// Plaintext must not be in the database or the audit log.
	for _, tbl := range []string{"secrets", "audit_log"} {
		rows, err := st.DB.QueryContext(ctx, "SELECT * FROM "+tbl)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			_ = rows.Scan(ptrs...)
			for _, v := range vals {
				if strings.Contains(strings.ToLower(toString(v)), "secret-plaintext") {
					t.Fatalf("plaintext in %s", tbl)
				}
			}
		}
		rows.Close()
	}

	if err := s.DeleteSecret(ctx, "", repo, "TOKEN"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSecret(ctx, "", repo, "TOKEN"); err == nil {
		t.Fatal("second delete must 404")
	}

	if err := s.PutVariable(ctx, "", owner, "REGION", "eu"); err != nil {
		t.Fatal(err)
	}
	_ = s.PutVariable(ctx, "", repo, "REGION", "us")
	vs, _ := s.ListVariables(ctx, repo, "o1")
	if len(vs) != 1 || *vs[0].Value != "us" || !vs[0].Overrides {
		t.Fatalf("%+v", vs)
	}

	nilBox := New(st, nil)
	if _, err := nilBox.PutSecret(ctx, "", repo, "A", "valuevalue"); err == nil {
		t.Fatal("must refuse without a key")
	}
}

func toString(v any) string {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case string:
		return x
	}
	return ""
}
