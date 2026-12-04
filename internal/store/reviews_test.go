package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestReviewsLifecycle(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		r, uid := newIssueRepo(t, s)
		pr := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Title: "feat", Author: domain.Person{ID: uid},
			Pull: &domain.PullRequest{HeadRepoID: r.ID, HeadRef: "feat", HeadSHA: "h1", BaseRef: "main", BaseSHA: "b1"}}
		now := time.Now()
		if err := s.Tx(ctx, func(q *Q) error { return q.CreatePull(ctx, pr, now) }); err != nil {
			t.Fatal(err)
		}
		q := s.Q()
		v := &domain.Review{ID: domain.NewID(), IssueID: pr.ID, Author: domain.Person{ID: uid}, State: domain.ReviewPending, CommitSHA: "h1"}
		if err := q.CreateReview(ctx, v, now); err != nil {
			t.Fatal(err)
		}
		if p, _ := q.PendingReview(ctx, pr.ID, uid); p == nil || p.ID != v.ID {
			t.Fatal("pending review not found")
		}
		root := &domain.ReviewComment{ID: domain.NewID(), IssueID: pr.ID, ReviewID: v.ID, Author: domain.Person{ID: uid}, Path: "a.go", Side: "right", Line: 3, CommitSHA: "h1", Body: "hm"}
		if err := q.AddReviewComment(ctx, root, now); err != nil {
			t.Fatal(err)
		}
		reply := &domain.ReviewComment{ID: domain.NewID(), IssueID: pr.ID, ReviewID: v.ID, Author: domain.Person{ID: uid}, ParentID: root.ID, Path: "a.go", Side: "right", Line: 3, CommitSHA: "h1", Body: "re"}
		if err := q.AddReviewComment(ctx, reply, now.Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		if cs, _ := q.ListReviewComments(ctx, pr.ID, "someone-else"); len(cs) != 0 {
			t.Fatal("pending comments must be private to their author")
		}
		cs, _ := q.ListReviewComments(ctx, pr.ID, uid)
		if len(cs) != 2 || !cs[0].Pending || cs[1].ParentID != root.ID {
			t.Fatalf("%+v", cs)
		}
		if err := q.SubmitReview(ctx, v.ID, domain.ReviewApproved, "lgtm", "h1", now); err != nil {
			t.Fatal(err)
		}
		cs, _ = q.ListReviewComments(ctx, pr.ID, "someone-else")
		if len(cs) != 2 || cs[0].Pending {
			t.Fatalf("submitted comments are public: %+v", cs)
		}
		if err := q.SetThreadResolved(ctx, root.ID, uid, true); err != nil {
			t.Fatal(err)
		}
		if err := q.MoveReviewComment(ctx, root.ID, "a.go", 5, 0, "h2", true); err != nil {
			t.Fatal(err)
		}
		got, _ := q.ReviewCommentByID(ctx, root.ID)
		if !got.Resolved || !got.Outdated || got.Line != 5 {
			t.Fatalf("%+v", got)
		}
		st, _ := q.ReviewStates(ctx, pr.ID)
		if len(st) != 1 || st[0].State != domain.ReviewApproved {
			t.Fatalf("%+v", st)
		}
		if err := q.DismissReview(ctx, v.ID, uid, "stale", now); err != nil {
			t.Fatal(err)
		}
		if st, _ = q.ReviewStates(ctx, pr.ID); len(st) != 0 {
			t.Fatalf("dismissed review must not count: %+v", st)
		}
		// an imported approval is listed but flagged, so protection never counts it
		if err := q.ImportReview(ctx, domain.NewID(), pr.ID, uid, domain.ReviewApproved, "", "h0", now, Provenance{Author: "octocat", Provider: "github"}); err != nil {
			t.Fatal(err)
		}
		if st, _ = q.ReviewStates(ctx, pr.ID); len(st) != 1 || !st[0].Imported || st[0].State != domain.ReviewApproved {
			t.Fatalf("%+v", st)
		}
		if ok, err := q.RequestReview(ctx, pr.ID, uid, "codeowners", "", now); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if ok, _ := q.RequestReview(ctx, pr.ID, uid, "manual", uid, now); ok {
			t.Fatal("duplicate request must be a no-op")
		}
		if rr, _ := q.ListReviewRequests(ctx, pr.ID); len(rr) != 1 || rr[0].Source != "codeowners" {
			t.Fatalf("%+v", rr)
		}
	})
}

func TestProtectionRulesCRUD(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		r, _ := newIssueRepo(t, s)
		q := s.Q()
		p := &domain.ProtectionRule{ID: domain.NewID(), RepoID: r.ID, Kind: "branch", Pattern: "main",
			Rules: domain.ProtectionRules{RequirePR: true, RequiredApprovals: 1, RequiredChecks: []string{"ci/test"}}}
		if err := q.CreateProtectionRule(ctx, p, time.Now()); err != nil {
			t.Fatal(err)
		}
		dup := *p
		dup.ID = domain.NewID()
		if err := q.CreateProtectionRule(ctx, &dup, time.Now()); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("want conflict, got %v", err)
		}
		p.Rules.RequiredApprovals = 2
		if err := q.UpdateProtectionRule(ctx, p); err != nil {
			t.Fatal(err)
		}
		got, err := q.ListProtectionRules(ctx, r.ID)
		if err != nil || len(got) != 1 || got[0].Rules.RequiredApprovals != 2 || got[0].Rules.RequiredChecks[0] != "ci/test" {
			t.Fatalf("%+v %v", got, err)
		}
		if err := q.DeleteProtectionRule(ctx, r.ID, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := q.DeleteProtectionRule(ctx, r.ID, p.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
	})
}
