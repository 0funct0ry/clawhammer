package engine

import (
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type fake struct {
	labels   []provider.Label
	miles    []provider.Milestone
	issues   []provider.Issue
	comments []provider.Comment
	revs     map[int][]provider.Review
	rcs      []provider.ReviewComment
}

func (f *fake) Kind() string                                                    { return provider.GitHub }
func (f *fake) Preview(context.Context) (*provider.Preview, error)              { return nil, nil }
func (f *fake) Info(context.Context) (*provider.Info, error)                    { return nil, nil }
func (f *fake) Labels(_ context.Context, fn func([]provider.Label) error) error { return fn(f.labels) }
func (f *fake) Milestones(_ context.Context, fn func([]provider.Milestone) error) error {
	return fn(f.miles)
}
func (f *fake) Issues(_ context.Context, o provider.ListOpts, fn func([]provider.Issue) error) error {
	var out []provider.Issue
	for _, i := range f.issues {
		if (i.Pull != nil && o.Pull) || (i.Pull == nil && o.Issues) {
			out = append(out, i)
		}
	}
	return fn(out)
}
func (f *fake) Comments(_ context.Context, _ time.Time, fn func([]provider.Comment) error) error {
	return fn(f.comments)
}
func (f *fake) ReviewComments(_ context.Context, _ time.Time, fn func([]provider.ReviewComment) error) error {
	return fn(f.rcs)
}
func (f *fake) Reviews(_ context.Context, pr int) ([]provider.Review, error) { return f.revs[pr], nil }
func (f *fake) Releases(context.Context, func([]provider.Release) error) error {
	return provider.ErrUnsupported
}
func (f *fake) Download(context.Context, provider.Asset) (io.ReadCloser, error) {
	return nil, provider.ErrUnsupported
}

func setup(t *testing.T) (*store.Store, string, string, time.Time) {
	t.Helper()
	ctx := context.Background()
	s, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if _, err := s.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	q, uid := s.Q(), domain.NewID()
	if err := q.CreateUser(ctx, uid, "me", "Me", "me@x.io", "h", true, now); err != nil {
		t.Fatal(err)
	}
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "private", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	m := &store.MigrationRow{ID: domain.NewID(), RequestedBy: uid, OwnerKind: "user", OwnerID: uid, RepoID: r.ID, Provider: "github", SourceURL: "https://github.com/o/b", Visibility: "private", CreatedAt: now}
	if err := q.InsertMigration(ctx, m); err != nil {
		t.Fatal(err)
	}
	return s, r.ID, m.ID, now
}

func count(t *testing.T, s *store.Store, table string) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func fixture(now time.Time) *fake {
	t0 := now.Add(-48 * time.Hour)
	closed := now.Add(-24 * time.Hour)
	merged := now.Add(-23 * time.Hour)
	future := now.Add(100 * time.Hour)
	return &fake{
		labels: []provider.Label{{Name: "bug", Color: "#d73a4a"}},
		miles:  []provider.Milestone{{ID: 77, Title: "v1", State: "open"}},
		issues: []provider.Issue{
			{Number: 12, Title: "an issue", Body: "see #14", State: "closed", StateReason: "completed", Author: provider.User{Login: "octocat", ID: "1", URL: "https://github.com/octocat"},
				Labels: []string{"bug", "Brand-New"}, MilestoneID: 77, Assignees: []string{"octocat", "me"}, Created: t0, Updated: closed, Closed: &closed, URL: "https://github.com/o/b/issues/12"},
			{Number: 14, Title: "merged PR", State: "closed", Author: provider.User{Login: "me"}, Created: future, Updated: merged,
				Pull: &provider.Pull{HeadRef: "f", HeadSHA: "aaa", BaseRef: "main", BaseSHA: "bbb", Merged: true, MergedAt: &merged, MergedBy: "me", MergeSHA: "ccc"}},
			{Number: 20, Title: "fork PR", State: "open", Author: provider.User{Login: "octocat"}, Created: t0, Updated: t0,
				Pull: &provider.Pull{HeadRef: "f2", HeadSHA: "ddd", BaseRef: "main", BaseSHA: "bbb", Fork: true}},
		},
		comments: []provider.Comment{{ID: 1, Number: 12, Author: provider.User{Login: "octocat"}, Body: "hi", Created: t0}, {ID: 2, Number: 999, Body: "orphan", Created: t0}},
		revs:     map[int][]provider.Review{14: {{ID: 5, Number: 14, Author: provider.User{Login: "octocat"}, State: "approved", CommitSHA: "aaa", SubmittedAt: t0}}},
		rcs: []provider.ReviewComment{
			{ID: 100, ReviewID: 5, Number: 14, Author: provider.User{Login: "octocat"}, Path: "a.go", Side: "RIGHT", Line: 3, CommitSHA: "aaa", Body: "inline ok", Created: t0},
			{ID: 101, ReviewID: 5, Number: 14, Author: provider.User{Login: "octocat"}, Path: "b.go", Side: "RIGHT", Line: 9, CommitSHA: "gone", DiffHunk: "@@ -1 +1 @@", Body: "downgraded", Created: t0},
			{ID: 102, ReviewID: 5, Number: 14, InReplyTo: 100, Author: provider.User{Login: "octocat"}, Path: "a.go", Side: "RIGHT", Line: 3, CommitSHA: "old", Body: "reply outdated", Created: t0},
		},
	}
}

func run(t *testing.T, s *store.Store, repo, mig string, now time.Time, f *fake, authors map[string]string) {
	t.Helper()
	items := map[string]bool{ItemLabels: true, ItemMilestones: true, ItemIssues: true, ItemPulls: true, ItemComments: true, ItemReviews: true}
	r := New(s, Run{MigrationID: mig, RepoID: repo, Source: f, Items: items, Authors: authors, Now: func() time.Time { return now },
		CommitExists: func(sha string) bool { return sha != "gone" }})
	if err := r.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestImportPreservesNumbersAttributesAndIsSilent(t *testing.T) {
	s, repo, mig, now := setup(t)
	ctx := context.Background()
	var uid string
	_ = s.DB.QueryRow(`SELECT id FROM principals WHERE slug='me'`).Scan(&uid)
	events0, notif0 := count(t, s, "events"), count(t, s, "notifications")
	run(t, s, repo, mig, now, fixture(now), map[string]string{"me": uid})

	q := s.Q()
	is, err := q.IssueByNumber(ctx, repo, 12)
	if err != nil || is.Title != "an issue" || is.State != "closed" || is.StateReason != "completed" || is.Milestone == nil || len(is.Labels) != 2 {
		t.Fatalf("%+v %v", is, err)
	}
	if len(is.Assignees) != 1 || is.Assignees[0].ID != uid { // only the mapped assignee
		t.Fatalf("assignees %+v", is.Assignees)
	}
	ghost, _ := q.EnsureGhost(ctx, now)
	if is.Author.ID != ghost {
		t.Fatal("unmapped author must be the ghost (no auto-match)")
	}
	var oa, op string
	var imp int
	_ = s.DB.QueryRow(s.Rebind(`SELECT original_author, original_provider, imported FROM issues WHERE id=?`), is.ID).Scan(&oa, &op, &imp)
	if oa != "octocat" || op != "github" || imp != 1 {
		t.Fatal(oa, op, imp)
	}
	if _, err := q.IssueByNumber(ctx, repo, 13); err == nil { // the gap stays empty
		t.Fatal("#13 must not exist")
	}
	pr, err := q.IssueByNumber(ctx, repo, 14)
	if err != nil || pr.Kind != "pr" || pr.State != "closed" || pr.Pull.MergedAt == nil || pr.Pull.MergedBy == nil || pr.Pull.MergedBy.ID != uid || pr.Pull.HeadSHA != "aaa" {
		t.Fatalf("%+v %v", pr, err)
	}
	if pr.Author.ID != uid || pr.CreatedAt.After(now) { // mapped explicitly; future timestamp clamped
		t.Fatalf("author %v created %v", pr.Author, pr.CreatedAt)
	}
	fork, _ := q.IssueByNumber(ctx, repo, 20)
	if fork.State != "open" || fork.Pull.MergeReason == "" {
		t.Fatalf("fork PR must be open and not mergeable: %+v", fork.Pull)
	}
	if n, _ := q.NextNumber(ctx, repo); n != 21 {
		t.Fatalf("counter after import = %d", n)
	}
	// comments: orphan skipped; the "imported" event row exists; reviews and inline handling
	if got := count(t, s, "comments"); got != 3+2 { // 3 imported-from events + comment 1 + downgraded inline 101
		t.Fatalf("comments %d", got)
	}
	if count(t, s, "reviews") != 1 || count(t, s, "review_comments") != 2 { // 100 + outdated reply 102
		t.Fatalf("reviews %d rc %d", count(t, s, "reviews"), count(t, s, "review_comments"))
	}
	var outdated, importedRev int
	_ = s.DB.QueryRow(`SELECT outdated FROM review_comments WHERE commit_sha='old'`).Scan(&outdated)
	_ = s.DB.QueryRow(`SELECT imported FROM reviews`).Scan(&importedRev)
	if outdated != 1 || importedRev != 1 {
		t.Fatal(outdated, importedRev)
	}
	// silent import: no events, no notifications
	if count(t, s, "events") != events0 || count(t, s, "notifications") != notif0 {
		t.Fatal("import must be silent")
	}
}

func TestResumeIsIdempotent(t *testing.T) {
	s, repo, mig, now := setup(t)
	f := fixture(now)
	run(t, s, repo, mig, now, f, nil)
	tables := []string{"issues", "pull_requests", "comments", "labels", "milestones", "reviews", "review_comments", "migration_items"}
	before := map[string]int{}
	for _, tb := range tables {
		before[tb] = count(t, s, tb)
	}
	run(t, s, repo, mig, now, f, nil) // a retry after a crash re-lists everything
	for _, tb := range tables {
		if count(t, s, tb) != before[tb] {
			t.Errorf("%s duplicated: %d → %d", tb, before[tb], count(t, s, tb))
		}
	}
}

func TestLabelReuseAndItemSelection(t *testing.T) {
	s, repo, mig, now := setup(t)
	ctx := context.Background()
	_, _ = s.Q().UpsertImportedLabel(ctx, repo, "BUG", "000000", "existing")
	f := fixture(now)
	items := map[string]bool{ItemLabels: true, ItemIssues: true} // no PRs, no comments
	if err := New(s, Run{MigrationID: mig, RepoID: repo, Source: f, Items: items, Now: func() time.Time { return now }}).Execute(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM labels WHERE lower(name)='bug'`).Scan(&n)
	if n != 1 { // reused case-insensitively
		t.Fatalf("labels named bug: %d", n)
	}
	if count(t, s, "issues") != 1 || count(t, s, "pull_requests") != 0 {
		t.Fatal("only Issues were selected")
	}
}
