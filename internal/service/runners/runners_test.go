package runners

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func newSvc(t *testing.T) (*Service, *store.Store, *time.Time) {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s := New(st)
	s.Now = func() time.Time { return now }
	return s, st, &now
}

func in() RegisterInput {
	return RegisterInput{Name: "box", Executor: "docker", Labels: []string{"linux", " linux ", "", "gpu"}, MaxConcurrency: 2, Protocol: 1, Version: "1.0", OS: "linux", Arch: "amd64"}
}

func TestRegistrationTokenLifecycle(t *testing.T) {
	ctx := context.Background()
	s, st, now := newSvc(t)
	plain, row, err := s.CreateToken(ctx, "u1", ScopeRepo, "repo1")
	if err != nil || !strings.HasPrefix(plain, "cwrt_") || row.Scope != "repo" || row.ScopeID != "repo1" {
		t.Fatal(plain, row, err)
	}
	if strings.Contains(row.TokenHash, plain) || len(row.TokenHash) != 64 {
		t.Fatal("only the SHA-256 is stored")
	}
	r, rtok, err := s.Register(ctx, plain, in())
	if err != nil || !strings.HasPrefix(rtok, "cwr_") || r.Scope != "repo" || r.ScopeID != "repo1" || r.Kind != "standalone" || r.Name != "box" {
		t.Fatalf("%+v %v", r, err)
	}
	if len(r.Labels) != 2 || r.Labels[0] != "linux" || r.Labels[1] != "gpu" {
		t.Fatalf("labels are trimmed and de-duplicated: %v", r.Labels)
	}
	if got, err := s.Authenticate(ctx, rtok); err != nil || got.ID != r.ID {
		t.Fatal(got, err)
	}
	if stored, _ := st.Q().RunnerByID(ctx, r.ID); strings.Contains(stored.TokenHash, rtok) || stored.TokenHash != HashToken(rtok) {
		t.Fatal("the Runner token is stored hashed")
	}
	// single use
	if _, _, err := s.Register(ctx, plain, in()); err == nil {
		t.Fatal("a registration token is single use")
	}
	// expiry
	p2, _, _ := s.CreateToken(ctx, "u1", ScopeSite, "ignored")
	*now = now.Add(25 * time.Hour)
	if _, _, err := s.Register(ctx, p2, in()); err == nil {
		t.Fatal("expired token")
	}
	*now = now.Add(-25 * time.Hour)
	// unknown, wrong prefix, wrong protocol
	if _, _, err := s.Register(ctx, "cwrt_nope", in()); err == nil {
		t.Fatal("unknown token")
	}
	if _, _, err := s.Register(ctx, rtok, in()); err == nil {
		t.Fatal("a Runner token is not a registration token")
	}
	bad := in()
	bad.Protocol = 2
	p3, _, _ := s.CreateToken(ctx, "u1", ScopeOwner, "o1")
	if _, _, err := s.Register(ctx, p3, bad); err == nil || !strings.Contains(err.Error(), "protocol") {
		t.Fatalf("protocol mismatch: %v", err)
	}
	// the failed attempt did not burn the token; the name clashes get a suffix within the scope
	a, _, err := s.Register(ctx, p3, in())
	if err != nil || a.Scope != "owner" || a.ScopeID != "o1" {
		t.Fatal(a, err)
	}
	p4, _, _ := s.CreateToken(ctx, "u1", ScopeOwner, "o1")
	b, _, _ := s.Register(ctx, p4, in())
	if b.Name != "box-2" {
		t.Fatalf("name clash: %q", b.Name)
	}
	if _, _, err := s.CreateToken(ctx, "u1", "galaxy", "x"); err == nil {
		t.Fatal("scope")
	}
}

func TestRemoveRequeuesDisablesAndProtectsTheEmbeddedRunner(t *testing.T) {
	ctx := context.Background()
	s, st, _ := newSvc(t)
	var released []string
	s.Release = func(_ context.Context, id, why string) error { released = append(released, id+":"+why); return nil }
	plain, _, _ := s.CreateToken(ctx, "u", ScopeSite, "")
	r, rtok, _ := s.Register(ctx, plain, in())
	if err := s.SetDisabled(ctx, r.ID, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Authenticate(ctx, rtok); got == nil || !got.Disabled {
		t.Fatal("a disabled Runner keeps its token")
	}
	if err := s.Remove(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	if len(released) != 1 || released[0] != r.ID+":Runner removed" {
		t.Fatalf("%v", released)
	}
	if _, err := s.Authenticate(ctx, rtok); err == nil {
		t.Fatal("a removed Runner's token must stop working immediately")
	}
	emb := &store.RunnerRow{Name: "embedded", Executor: "docker", MaxConcurrency: 1, Status: store.RunnerOnline}
	_ = st.Q().UpsertEmbeddedRunner(ctx, emb, time.Now())
	if err := s.Remove(ctx, emb.ID); err == nil {
		t.Fatal("the embedded Runner cannot be removed")
	}
	if err := s.SetDisabled(ctx, emb.ID, true); err != nil {
		t.Fatal("but it can be disabled:", err)
	}
	if _, err := s.Authenticate(ctx, "cwr_unknown"); err == nil {
		t.Fatal("unknown token")
	}
	if _, err := s.Authenticate(ctx, ""); err == nil {
		t.Fatal("empty token must never authenticate (the embedded Runner has an empty hash)")
	}
}
