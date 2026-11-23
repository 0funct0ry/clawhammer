package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestPullLifecycle(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		r, uid := newIssueRepo(t, s)
		iss := addIssue(t, s, r, uid, "an issue", "")
		pr := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Title: "feat", Author: domain.Person{ID: uid},
			Pull: &domain.PullRequest{HeadRepoID: r.ID, HeadRef: "feat", HeadSHA: "h1", BaseRef: "main", BaseSHA: "b1"}}
		if err := s.Tx(ctx, func(q *Q) error { return q.CreatePull(ctx, pr, time.Now()) }); err != nil {
			t.Fatal(err)
		}
		if pr.Number != iss.Number+1 {
			t.Fatalf("PR shares the sequence: issue #%d, PR #%d", iss.Number, pr.Number)
		}
		got, err := s.Q().IssueByNumber(ctx, r.ID, pr.Number)
		if err != nil || got.Pull == nil || got.Pull.HeadRef != "feat" || got.Pull.Mergeable != domain.MergeUnknown {
			t.Fatalf("got %+v err %v", got, err)
		}
		// Stale mergeability results are ignored.
		ok, _ := s.Q().SetPullMergeability(ctx, pr.ID, "old", "b1", "clean", "", "mb", nil)
		if ok {
			t.Fatal("stale head must not apply")
		}
		ok, err = s.Q().SetPullMergeability(ctx, pr.ID, "h1", "b1", "conflict", "", "mb",
			[]domain.PullConflict{{Path: "a.txt", Kind: "content"}})
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		got, _ = s.Q().IssueByID(ctx, pr.ID)
		if got.Pull.Mergeable != "conflict" || len(got.Pull.Conflicts) != 1 || got.Pull.MergeBase != "mb" {
			t.Fatalf("%+v", got.Pull)
		}
		if err := s.Q().UpdatePullBranches(ctx, pr.ID, "h2", "b1"); err != nil {
			t.Fatal(err)
		}
		if heads, _ := s.Q().OpenPullsByHead(ctx, r.ID, "feat"); len(heads) != 1 || heads[0].Pull.HeadSHA != "h2" || heads[0].Pull.Mergeable != "unknown" {
			t.Fatalf("by head: %+v", heads)
		}
		if n, ok, _ := s.Q().OpenPullFor(ctx, r.ID, r.ID, "feat", "main"); !ok || n != pr.Number {
			t.Fatal("OpenPullFor", n, ok)
		}
		if err := s.Q().MarkPullMerged(ctx, pr.ID, uid, "m1", "squash", time.Now()); err != nil {
			t.Fatal(err)
		}
		got, _ = s.Q().IssueByID(ctx, pr.ID)
		if got.Pull.MergedBy == nil || got.Pull.MergedBy.Slug != "daniel" || got.Pull.MergeStrategy != "squash" {
			t.Fatalf("%+v", got.Pull)
		}
		set, _ := s.Q().PullSettingsFor(ctx, r.ID)
		if len(set.MergeStrategies) != 4 {
			t.Fatal("defaults", set)
		}
		_ = s.Q().SetPullSettings(ctx, r.ID, domain.PullSettings{MergeStrategies: []string{"squash"}, DeleteBranchOnMerge: true})
		set, _ = s.Q().PullSettingsFor(ctx, r.ID)
		if len(set.MergeStrategies) != 1 || !set.DeleteBranchOnMerge {
			t.Fatal(set)
		}
	})
}
