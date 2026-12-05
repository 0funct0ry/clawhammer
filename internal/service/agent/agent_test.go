package agent

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/sshkey"
	"github.com/0funct0ry/clawhammer/internal/service/token"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func setup(t *testing.T, enabled bool) (*Service, *store.UserRow, *store.UserRow, Owner) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "a.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q := st.Q()
	now := time.Now()
	mk := func(n string) *store.UserRow {
		id := domain.NewID()
		if err := q.CreateUser(ctx, id, n, n, n+"@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		u, _ := q.UserByID(ctx, id)
		return u
	}
	owner, member := mk("ann"), mk("bob")
	org := &domain.Org{ID: domain.NewID(), Slug: "acme", MemberCreate: true, AgentsEnabled: true}
	if err := q.CreateOrg(ctx, org, owner.ID, now); err != nil {
		t.Fatal(err)
	}
	_ = q.SetOrgMember(ctx, org.ID, member.ID, domain.OrgMember, now)
	tk := token.New(st)
	tk.Agents = enabled
	ks := sshkey.New(st)
	ks.Agents = enabled
	return New(st, tk, ks, enabled), owner, member, Owner{Kind: domain.OwnerOrg, ID: org.ID, Slug: "acme"}
}

func TestCreateTokenAndPause(t *testing.T) {
	ctx := context.Background()
	s, owner, member, o := setup(t, true)
	client := "claude-code"
	if _, err := s.Create(ctx, member, o, Input{Slug: "scout", Sponsor: "bob"}); err == nil {
		t.Fatal("a plain member must not create Agents")
	}
	if _, err := s.Create(ctx, owner, o, Input{Slug: "scout"}); err == nil {
		t.Fatal("the Sponsor is mandatory")
	}
	if _, err := s.Create(ctx, owner, o, Input{Slug: "scout", Sponsor: "nobody"}); err == nil {
		t.Fatal("unknown sponsor")
	}
	a, err := s.Create(ctx, owner, o, Input{Slug: "scout", Sponsor: "bob", Client: &client})
	if err != nil || a.Sponsor != "bob" || a.Client != client || a.Has(domain.CapMerge) {
		t.Fatalf("create %+v %v", a, err)
	}
	if _, err := s.Create(ctx, owner, o, Input{Slug: "bob", Sponsor: "bob"}); err == nil {
		t.Fatal("slug shares the namespace with users")
	}
	tok, secret, err := s.CreateToken(ctx, member, "scout", "ci", nil, nil, nil)
	if err != nil || len(secret) != len("cwh_agt_")+32 {
		t.Fatalf("token %v %q", err, secret)
	}
	if _, _, err := s.Tokens.Authenticate(ctx, secret); err != nil {
		t.Fatalf("agent token must authenticate: %v", err)
	}
	if _, _, err := s.CreateToken(ctx, member, "scout", "x", []string{domain.ScopeAdmin}, nil, nil); err == nil {
		t.Fatal("admin scope refused for agents")
	}
	if _, err := s.Pause(ctx, member, "scout", ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Tokens.Authenticate(ctx, secret); err == nil {
		t.Fatal("paused agent must not authenticate")
	}
	if _, err := s.Resume(ctx, member, "scout"); err != nil {
		t.Fatal(err)
	}
	// Disabling the Sponsor blocks it without a pause.
	_ = s.Store.Q().SetDisabled(ctx, member.ID, ptr(time.Now()))
	if _, _, err := s.Tokens.Authenticate(ctx, secret); err == nil {
		t.Fatal("agent of a disabled sponsor must not authenticate")
	}
	_ = s.Store.Q().SetDisabled(ctx, member.ID, nil)
	// Owner switch.
	if err := s.SetOwnerEnabled(ctx, owner, o, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Tokens.Authenticate(ctx, secret); err == nil {
		t.Fatal("org switch off must stop agents")
	}
	_ = s.SetOwnerEnabled(ctx, owner, o, true)
	if err := s.RevokeToken(ctx, owner, "scout", tok.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Tokens.Authenticate(ctx, secret); err == nil {
		t.Fatal("revoked")
	}
	if err := s.Delete(ctx, owner, "scout"); err != nil {
		t.Fatal(err)
	}
}

func TestOffMeansAbsent(t *testing.T) {
	ctx := context.Background()
	s, owner, _, o := setup(t, false)
	if _, err := s.Create(ctx, owner, o, Input{Slug: "scout", Sponsor: "bob"}); err != ErrDisabled {
		t.Fatalf("got %v", err)
	}
	if _, err := s.List(ctx, owner, o); err != ErrDisabled {
		t.Fatalf("got %v", err)
	}
}

func ptr[T any](v T) *T { return &v }
