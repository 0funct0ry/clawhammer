package mirror

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/testsupport/gitsrv"
)

type metaSrc struct {
	provider.Provider
	title  *string
	sinces *[]time.Time
}

func (metaSrc) Kind() string { return provider.GitHub }
func (metaSrc) Labels(context.Context, func([]provider.Label) error) error {
	return nil
}
func (metaSrc) Milestones(context.Context, func([]provider.Milestone) error) error { return nil }
func (m metaSrc) Issues(_ context.Context, o provider.ListOpts, fn func([]provider.Issue) error) error {
	*m.sinces = append(*m.sinces, o.Since)
	t := time.Now().Add(-time.Hour)
	return fn([]provider.Issue{{Number: 3, Title: *m.title, State: "open", Author: provider.User{Login: "octocat"}, Created: t, Updated: t}})
}
func (metaSrc) Comments(context.Context, time.Time, func([]provider.Comment) error) error {
	return nil
}
func (metaSrc) Reviews(context.Context, int) ([]provider.Review, error) { return nil, nil }
func (metaSrc) ReviewComments(context.Context, time.Time, func([]provider.ReviewComment) error) error {
	return provider.ErrUnsupported
}

func TestMetadataSyncImportsThenRefreshesIncrementally(t *testing.T) {
	ctx := context.Background()
	src := gitsrv.New(t)
	e := newEnv(t)
	empty := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: e.owner.ID, Name: "meta", Visibility: "public", DefaultBranch: "main"}
	if err := e.st.Q().CreateRepo(ctx, empty, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Engine.Init(empty.OwnerID, empty.ID, "main"); err != nil {
		t.Fatal(err)
	}
	e.r, _ = e.st.Q().RepoByID(ctx, empty.ID)
	e.r.Owner = "owner"
	title, sinces := "first", []time.Time{}
	e.s.NewProvider = func(provider.Config) (provider.Provider, error) { return metaSrc{title: &title, sinces: &sinces}, nil }
	m, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "pull", Provider: provider.Git, URL: src.URL})
	if err != nil {
		t.Fatal(err)
	}
	// the test remote has no /owner/name path, so switch the provider after validation
	if _, err := e.st.DB.Exec(e.st.Rebind(`UPDATE mirrors SET provider=?, sync_metadata=1 WHERE id=?`), provider.GitHub, m.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.s.SyncOne(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM issues WHERE repo_id=? AND imported=1`, e.r.ID); n != 1 {
		t.Fatalf("imported issues: %d", n)
	}
	got, _ := e.st.Q().MirrorByID(ctx, m.ID)
	if got.Status == "failed" || got.MetadataCursor == "" {
		t.Fatalf("status %s err %q cursor %q", got.Status, got.LastError, got.MetadataCursor)
	}
	title = "second"
	if err := e.s.SyncOne(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM issues WHERE repo_id=? AND title='second'`, e.r.ID); n != 1 {
		t.Fatalf("title not refreshed")
	}
	if n := e.count(t, `SELECT COUNT(*) FROM issues WHERE repo_id=?`, e.r.ID); n != 1 {
		t.Fatalf("issues duplicated: %d", n)
	}
	if len(sinces) != 2 || !sinces[0].IsZero() || sinces[1].IsZero() {
		t.Fatalf("since values: %v", sinces)
	}
}
