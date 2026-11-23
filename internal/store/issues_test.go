package store

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func newIssueRepo(t *testing.T, s *Store) (*domain.Repo, string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	uid := domain.NewID()
	if err := s.Q().CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
		t.Fatal(err)
	}
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "atlas-api", Visibility: "private", DefaultBranch: "main"}
	if err := s.Q().CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	return r, uid
}

func addIssue(t *testing.T, s *Store, r *domain.Repo, uid, title, body string) *domain.Issue {
	t.Helper()
	ctx := context.Background()
	i := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Title: title, Body: body, Author: domain.Person{ID: uid}}
	err := s.Tx(ctx, func(q *Q) error {
		if err := q.CreateIssue(ctx, i, time.Now()); err != nil {
			return err
		}
		return q.ReindexIssue(ctx, i.ID)
	})
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func TestIssueNumberingConcurrent(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		r, uid := newIssueRepo(t, s)
		var wg sync.WaitGroup
		var mu sync.Mutex
		seen := map[int]bool{}
		for n := 0; n < 12; n++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				i := addIssue(t, s, r, uid, "t", "b")
				mu.Lock()
				seen[i.Number] = true
				mu.Unlock()
			}()
		}
		wg.Wait()
		for n := 1; n <= 12; n++ {
			if !seen[n] {
				t.Fatalf("number %d missing: %v", n, seen)
			}
		}
	})
}

func TestIssueSearchParity(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		r, uid := newIssueRepo(t, s)
		a := addIssue(t, s, r, uid, "Retry logic is flaky", "timeouts when the upstream is slow")
		b := addIssue(t, s, r, uid, "Docs typo", "fix the readme")
		bug := &domain.Label{ID: domain.NewID(), Name: "bug", Color: "d73a4a"}
		c := &domain.Comment{ID: domain.NewID(), IssueID: b.ID, Author: domain.Person{ID: uid}, Body: "also a retry mention", Kind: "comment"}
		if err := s.Tx(ctx, func(q *Q) error {
			if err := q.CreateLabel(ctx, r.ID, bug); err != nil {
				return err
			}
			if err := q.SetIssueLabels(ctx, a.ID, []string{bug.ID}); err != nil {
				return err
			}
			if err := q.AddComment(ctx, c, time.Now()); err != nil {
				return err
			}
			return q.ReindexIssue(ctx, b.ID)
		}); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		got := func(f IssueFilter) int {
			f.RepoID = r.ID
			l, err := q.ListIssues(ctx, f)
			if err != nil {
				t.Fatal(err)
			}
			return len(l)
		}
		if n := got(IssueFilter{Terms: []string{"retry"}}); n != 2 {
			t.Fatalf("retry: %d", n)
		}
		if n := got(IssueFilter{Terms: []string{"retry"}, Labels: []string{"BUG"}}); n != 1 {
			t.Fatalf("retry+bug: %d", n)
		}
		if n := got(IssueFilter{Phrases: []string{"upstream is slow"}}); n != 1 {
			t.Fatalf("phrase: %d", n)
		}
		if n := got(IssueFilter{Terms: []string{"nothing"}}); n != 0 {
			t.Fatalf("none: %d", n)
		}
		if n := got(IssueFilter{Empty: true}); n != 0 {
			t.Fatalf("empty: %d", n)
		}
		if n := got(IssueFilter{State: "closed"}); n != 0 {
			t.Fatalf("closed: %d", n)
		}
		open, closed, err := q.IssueCounts(ctx, IssueFilter{RepoID: r.ID})
		if err != nil || open != 2 || closed != 0 {
			t.Fatal(open, closed, err)
		}
		got2, _ := q.IssueByNumber(ctx, r.ID, a.Number)
		if len(got2.Labels) != 1 || got2.Labels[0].Name != "bug" {
			t.Fatalf("%+v", got2.Labels)
		}
		on, err := q.ToggleReaction(ctx, "issue", a.ID, uid, "👍")
		if err != nil || !on {
			t.Fatal(on, err)
		}
		rx, _ := q.ReactionsFor(ctx, "issue", []string{a.ID}, uid)
		if len(rx[a.ID]) != 1 || !rx[a.ID][0].Mine {
			t.Fatalf("%+v", rx)
		}
	})
}

// TestRepoHeaderCounts covers the open Issue/PR totals used by the Repository
// header and the author filter used by Home and /search/pulls (M10.1).
func TestRepoHeaderCounts(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		r, uid := newIssueRepo(t, s)
		addIssue(t, s, r, uid, "one", "")
		addIssue(t, s, r, uid, "two", "")
		pr := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Kind: "pr", Title: "feature", Author: domain.Person{ID: uid}}
		if err := s.Tx(ctx, func(q *Q) error { return q.CreateIssue(ctx, pr, time.Now()) }); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		if o, _, err := q.IssueCounts(ctx, IssueFilter{RepoID: r.ID, Kind: "issue"}); err != nil || o != 2 {
			t.Fatalf("issues: %d %v", o, err)
		}
		if o, _, err := q.IssueCounts(ctx, IssueFilter{RepoID: r.ID, Kind: "pr"}); err != nil || o != 1 {
			t.Fatalf("pulls: %d %v", o, err)
		}
		// The author filter is case-insensitive on the slug.
		l, err := q.ListIssues(ctx, IssueFilter{Kind: "issue", State: "open", Author: "Daniel", Limit: 10})
		if err != nil || len(l) != 2 {
			t.Fatalf("author issues: %v %v", l, err)
		}
	})
}
