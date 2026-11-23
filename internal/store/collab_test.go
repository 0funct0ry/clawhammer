package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestCollab(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		now := time.Now()
		uid, vid := domain.NewID(), domain.NewID()
		if err := q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
			t.Fatal(err)
		}
		if err := q.CreateUser(ctx, vid, "vera", "Vera", "v@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		mkRepo := func(name string) *domain.Repo {
			r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: name, Visibility: "public", DefaultBranch: "main"}
			if err := q.CreateRepo(ctx, r, now); err != nil {
				t.Fatal(err)
			}
			return r
		}
		a, b := mkRepo("a"), mkRepo("b")
		mkIssue := func(r *domain.Repo, title string) *domain.Issue {
			i := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Title: title, Author: domain.Person{ID: uid}}
			if err := q.CreateIssue(ctx, i, now); err != nil {
				t.Fatal(err)
			}
			return i
		}
		var issues []*domain.Issue
		for _, n := range []string{"one", "two", "three", "four"} {
			issues = append(issues, mkIssue(a, n))
		}

		// pin: counts, idempotent, limit is the caller's check
		for k := 0; k < 4; k++ {
			n, err := q.SetIssuePinned(ctx, a.ID, issues[k].ID, true, now)
			if err != nil || n != k+1 {
				t.Fatal(n, err)
			}
		}
		if n, _ := q.SetIssuePinned(ctx, a.ID, issues[0].ID, false, now); n != 3 {
			t.Fatal(n)
		}
		if i, _ := q.IssueByID(ctx, issues[1].ID); !i.Pinned {
			t.Fatal("pinned flag not loaded")
		}

		// lock reason round-trips
		i0, _ := q.IssueByID(ctx, issues[0].ID)
		i0.Locked, i0.LockReason = true, "resolved"
		if err := q.UpdateIssue(ctx, i0, now); err != nil {
			t.Fatal(err)
		}
		if i, _ := q.IssueByID(ctx, i0.ID); !i.Locked || i.LockReason != "resolved" {
			t.Fatal(i.Locked, i.LockReason)
		}

		// subscriptions: default follows the author, explicit mute wins, participants dedupe
		if ok, _ := q.IssueSubscribed(ctx, issues[0].ID, uid); !ok {
			t.Fatal("author should follow by default")
		}
		if ok, _ := q.IssueSubscribed(ctx, issues[0].ID, vid); ok {
			t.Fatal("stranger should not follow")
		}
		_ = q.SetIssueSubscription(ctx, issues[0].ID, vid, true, now)
		_ = q.SetIssueSubscription(ctx, issues[0].ID, vid, true, now)
		_ = q.SetIssueSubscription(ctx, issues[0].ID, uid, false, now)
		if ok, _ := q.IssueSubscribed(ctx, issues[0].ID, vid); !ok {
			t.Fatal("explicit subscribe")
		}
		if ok, _ := q.IssueSubscribed(ctx, issues[0].ID, uid); ok {
			t.Fatal("explicit mute must beat the default")
		}
		_ = q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: issues[0].ID, Author: domain.Person{ID: vid}, Body: "hi", Kind: "comment"}, now)
		_ = q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: issues[0].ID, Author: domain.Person{ID: vid}, Body: "again", Kind: "comment"}, now)
		if ps, _ := q.IssueParticipants(ctx, issues[0].ID); len(ps) != 2 || ps[0].ID != uid {
			t.Fatal(ps)
		}

		// transfer: next number in the target, labels carried by name, milestone dropped
		la := &domain.Label{ID: domain.NewID(), Name: "bug", Color: "ff0000"}
		lb := &domain.Label{ID: domain.NewID(), Name: "bug", Color: "ff0000"}
		lc := &domain.Label{ID: domain.NewID(), Name: "only-a", Color: "00ff00"}
		_ = q.CreateLabel(ctx, a.ID, la)
		_ = q.CreateLabel(ctx, b.ID, lb)
		_ = q.CreateLabel(ctx, a.ID, lc)
		_ = q.SetIssueLabels(ctx, issues[2].ID, []string{la.ID, lc.ID})
		pre := mkIssue(b, "already in b")
		n, err := q.TransferIssue(ctx, issues[2].ID, a.ID, b.ID, now)
		if err != nil || n != pre.Number+1 {
			t.Fatal(n, err, pre.Number)
		}
		moved, _ := q.IssueByNumber(ctx, b.ID, n)
		if moved.ID != issues[2].ID || len(moved.Labels) != 1 || moved.Labels[0].ID != lb.ID {
			t.Fatalf("%+v", moved.Labels)
		}
		if _, err := q.IssueByNumber(ctx, a.ID, issues[2].Number); err == nil {
			t.Fatal("the old number must be gone")
		}

		// delete removes the issue and its comments
		if err := q.DeleteIssue(ctx, issues[0].ID); err != nil {
			t.Fatal(err)
		}
		if _, err := q.IssueByID(ctx, issues[0].ID); err == nil {
			t.Fatal("still there")
		}
		var c int
		_ = q.row(ctx, `SELECT COUNT(*) FROM comments WHERE issue_id = ?`, issues[0].ID).Scan(&c)
		if c != 0 {
			t.Fatal("comments left", c)
		}

		// viewed files are per head
		pr := mkIssue(a, "pr")
		_ = q.SetPullViewed(ctx, pr.ID, uid, "x.go", "sha1", true)
		_ = q.SetPullViewed(ctx, pr.ID, uid, "y.go", "sha1", true)
		_ = q.SetPullViewed(ctx, pr.ID, uid, "y.go", "sha1", false)
		if v, _ := q.PullViewed(ctx, pr.ID, uid, "sha1"); len(v) != 1 || v[0] != "x.go" {
			t.Fatal(v)
		}
		if v, _ := q.PullViewed(ctx, pr.ID, uid, "sha2"); len(v) != 0 {
			t.Fatal("stale marks must be hidden", v)
		}
	})
}
