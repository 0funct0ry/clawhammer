package lease

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type env struct {
	s            *Service
	ctx          context.Context
	repo         *domain.Repo
	ann          *store.UserRow
	scout, fixer *store.UserRow
	clock        *time.Time
}

func setup(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	q := st.Q()
	annID := domain.NewID()
	if err := q.CreateUser(ctx, annID, "ann", "", "a@x.io", "h", false, now); err != nil {
		t.Fatal(err)
	}
	repo := &domain.Repo{ID: domain.NewID(), OwnerKind: domain.OwnerUser, OwnerID: annID, Name: "app", Visibility: "private", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, repo, now); err != nil {
		t.Fatal(err)
	}
	repo.Owner = "ann"
	for k := 1; k <= 42; k++ {
		i := &domain.Issue{ID: domain.NewID(), RepoID: repo.ID, Title: "t", Author: domain.Person{ID: annID, Slug: "ann", Kind: "user"}}
		if err := q.CreateIssue(ctx, i, now); err != nil {
			t.Fatal(err)
		}
	}
	mk := func(slug string) *store.UserRow {
		a := &domain.Agent{ID: domain.NewID(), Slug: slug, DisplayName: slug, OwnerKind: domain.OwnerUser, OwnerID: annID, SponsorID: annID,
			Client: "custom", Capabilities: domain.DefaultCapabilities()}
		if err := q.CreateAgent(ctx, a, now); err != nil {
			t.Fatal(err)
		}
		if err := q.SetGrant(ctx, repo.ID, "principal", a.ID, domain.RoleWrite); err != nil {
			t.Fatal(err)
		}
		u, _, err := q.AgentUser(ctx, a.ID, now)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	ann, _ := q.UserByID(ctx, annID)
	e := &env{ctx: ctx, repo: repo, ann: ann, scout: mk("scout"), fixer: mk("fixer"), clock: &now}
	e.s = New(st, access.New(st), Settings{DefaultTTL: 30 * time.Minute, MaxTTL: 4 * time.Hour})
	e.s.Now = func() time.Time { return *e.clock }
	return e
}

func rule(err error) string {
	if de, ok := err.(*domain.Error); ok {
		return de.Rule
	}
	return ""
}

func TestTwoAgentsRaceForIssue(t *testing.T) {
	e := setup(t)
	var wins, conflicts int32
	var wg sync.WaitGroup
	for _, u := range []*store.UserRow{e.scout, e.fixer, e.scout, e.fixer, e.fixer, e.scout} {
		wg.Add(1)
		go func(u *store.UserRow) {
			defer wg.Done()
			_, err := e.s.Claim(e.ctx, u, e.repo, ClaimInput{Kind: domain.LeaseIssue, Target: "#42"})
			switch {
			case err == nil:
				atomic.AddInt32(&wins, 1)
			case rule(err) == RuleConflict:
				atomic.AddInt32(&conflicts, 1)
			default:
				t.Errorf("unexpected: %v", err)
			}
		}(u)
	}
	wg.Wait()
	act, _ := e.s.List(e.ctx, e.repo, false)
	if len(act) != 1 {
		t.Fatalf("want exactly one active lease, got %d (wins=%d conflicts=%d)", len(act), wins, conflicts)
	}
	holder, other := e.scout, e.fixer
	if act[0].HolderID == e.fixer.ID {
		holder, other = e.fixer, e.scout
	}
	_, err := e.s.Claim(e.ctx, other, e.repo, ClaimInput{Kind: domain.LeaseIssue, Target: "42"})
	if rule(err) != RuleConflict || !contains(err.Error(), "@"+holder.Username) || !contains(err.Error(), "until") {
		t.Fatalf("conflict message: %v", err)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool { return indexOf(s, sub) >= 0 })()
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestPathOverlapRenewReleaseBreakExpire(t *testing.T) {
	e := setup(t)
	l, err := e.s.Claim(e.ctx, e.scout, e.repo, ClaimInput{Kind: domain.LeasePath, Target: "internal/retry/**", TTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.Claim(e.ctx, e.fixer, e.repo, ClaimInput{Kind: domain.LeasePath, Target: "internal/retry/x.go"}); rule(err) != RuleConflict {
		t.Fatalf("overlap: %v", err)
	}
	if _, err := e.s.Claim(e.ctx, e.fixer, e.repo, ClaimInput{Kind: domain.LeasePath, Target: "docs/**"}); err != nil {
		t.Fatalf("disjoint: %v", err)
	}
	if _, err := e.s.Claim(e.ctx, e.fixer, e.repo, ClaimInput{Kind: domain.LeaseBranch, Target: "x", TTL: 5 * time.Hour}); rule(err) != RuleTTL {
		t.Fatalf("ttl: %v", err)
	}
	// conflicts for pushes
	cs, _ := e.s.Conflicts(e.ctx, e.repo, e.fixer.ID, []string{"main"}, []string{"internal/retry/a.go"})
	if len(cs) != 1 || cs[0].ID != l.ID {
		t.Fatalf("conflicts: %+v", cs)
	}
	if cs, _ := e.s.Conflicts(e.ctx, e.repo, e.scout.ID, nil, []string{"internal/retry/a.go"}); len(cs) != 0 {
		t.Fatal("holder is not in conflict with itself")
	}
	// only holder renews; renew extends from now
	if _, err := e.s.Renew(e.ctx, e.fixer, e.repo, l.ID, 0); rule(err) != RuleNotHolder {
		t.Fatalf("renew by other: %v", err)
	}
	*e.clock = e.clock.Add(30 * time.Second)
	r, err := e.s.Renew(e.ctx, e.scout, e.repo, l.ID, 10*time.Minute)
	if err != nil || r.RenewCount != 1 || !r.ExpiresAt.Equal(e.clock.Add(10*time.Minute)) {
		t.Fatalf("renew: %+v %v", r, err)
	}
	// break: a plain agent cannot, the admin can
	if _, err := e.s.Break(e.ctx, e.fixer, e.repo, l.ID); rule(err) != RuleBreakDenied {
		t.Fatalf("break by agent: %v", err)
	}
	if _, err := e.s.Break(e.ctx, e.ann, e.repo, l.ID); err != nil {
		t.Fatalf("break: %v", err)
	}
	if _, err := e.s.Claim(e.ctx, e.fixer, e.repo, ClaimInput{Kind: domain.LeasePath, Target: "internal/retry/x.go"}); err != nil {
		t.Fatalf("after break: %v", err)
	}
	// expiry sweep
	*e.clock = e.clock.Add(time.Hour)
	n, err := e.s.SweepExpired(e.ctx)
	if err != nil || n != 2 {
		t.Fatalf("sweep: %d %v", n, err)
	}
	if act, _ := e.s.List(e.ctx, e.repo, false); len(act) != 0 {
		t.Fatalf("active after sweep: %d", len(act))
	}
	evs, _ := e.s.Store.Q().RecentLeases(e.ctx, e.repo.ID, 10)
	reasons := map[string]int{}
	for _, x := range evs {
		reasons[x.ReleasedReason]++
	}
	if reasons["broken"] != 1 || reasons["expired"] != 2 {
		t.Fatalf("reasons: %v", reasons)
	}
}

func TestAutoReleaseOnIssueAndHolderPause(t *testing.T) {
	e := setup(t)
	if _, err := e.s.Claim(e.ctx, e.scout, e.repo, ClaimInput{Kind: domain.LeaseIssue, Target: "42"}); err != nil {
		t.Fatal(err)
	}
	if err := e.s.ReleaseOnIssue(e.ctx, e.repo.ID, 42, ReasonPRMerged); err != nil {
		t.Fatal(err)
	}
	if l, _ := e.s.ActiveOnIssue(e.ctx, e.repo, 42); l != nil {
		t.Fatal("still held after merge")
	}
	// the other agent can now take it
	if _, err := e.s.Claim(e.ctx, e.fixer, e.repo, ClaimInput{Kind: domain.LeaseIssue, Target: "42"}); err != nil {
		t.Fatal(err)
	}
	if err := e.s.ReleaseHolder(e.ctx, e.fixer.ID, ReasonHolderPause); err != nil {
		t.Fatal(err)
	}
	if l, _ := e.s.ActiveOnIssue(e.ctx, e.repo, 42); l != nil {
		t.Fatal("still held after pause")
	}
}

func TestIssueFromBranchAndRequire(t *testing.T) {
	for b, want := range map[string]int{"agent/scout/42-fix": 42, "refs/heads/agent/x/7": 7} {
		if n, ok := IssueFromBranch(b); !ok || n != want {
			t.Errorf("%s: %d %v", b, n, ok)
		}
	}
	if _, ok := IssueFromBranch("feature/42-x"); ok {
		t.Error("only agent branches reference issues")
	}
	e := setup(t)
	e.s.RequireIssueLease = func(context.Context, *domain.Repo, *domain.Agent) bool { return true }
	ag, _ := e.s.Store.Q().AgentByID(e.ctx, e.scout.ID)
	if n, miss, _ := e.s.MissingIssueLease(e.ctx, e.repo, ag, []int{42}); !miss || n != 42 {
		t.Fatal("expected missing lease")
	}
	_, _ = e.s.Claim(e.ctx, e.scout, e.repo, ClaimInput{Kind: domain.LeaseIssue, Target: "42"})
	if _, miss, _ := e.s.MissingIssueLease(e.ctx, e.repo, ag, []int{42}); miss {
		t.Fatal("lease is held")
	}
}
