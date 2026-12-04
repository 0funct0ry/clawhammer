package migration

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/go-git/go-billy/v6/osfs"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/cache"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/transport"
	"github.com/go-git/go-git/v6/storage/filesystem"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type nopCloser struct{ http.ResponseWriter }

func (nopCloser) Close() error { return nil }

// source serves a bare repository with branches main+dev and a tag over smart HTTP (go-git only).
func source(t *testing.T) string {
	t.Helper()
	bare, work := t.TempDir(), t.TempDir()
	if _, err := git.PlainInit(bare, true); err != nil {
		t.Fatal(err)
	}
	w, _ := git.PlainInit(work, false)
	_ = w.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName("trunk")))
	wt, _ := w.Worktree()
	h, err := wt.Commit("one", &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{Name: "t", Email: "t@x.io", When: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.CreateTag("v1", h, nil)
	_ = w.Storer.SetReference(plumbing.NewHashReference("refs/heads/dev", h))
	open := func() *filesystem.Storage { return filesystem.NewStorage(osfs.New(bare), cache.NewObjectLRUDefault()) }
	mu := &sync.Mutex{}
	mux := http.NewServeMux()
	mux.HandleFunc("/r.git/info/refs", func(rw http.ResponseWriter, r *http.Request) {
		svc := r.URL.Query().Get("service")
		rw.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", svc))
		if svc == transport.UploadPackService {
			_ = transport.UploadPack(r.Context(), open(), nil, nopCloser{rw}, &transport.UploadPackRequest{GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
			return
		}
		_ = transport.ReceivePack(r.Context(), open(), nil, nopCloser{rw}, &transport.ReceivePackRequest{GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
	})
	mux.HandleFunc("/r.git/git-upload-pack", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/x-git-upload-pack-result")
		_ = transport.UploadPack(r.Context(), open(), r.Body, nopCloser{rw}, &transport.UploadPackRequest{GitProtocol: r.Header.Get("Git-Protocol"), StatelessRPC: true})
	})
	mux.HandleFunc("/r.git/git-receive-pack", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/x-git-receive-pack-result")
		mu.Lock()
		defer mu.Unlock()
		_ = transport.ReceivePack(r.Context(), open(), r.Body, nopCloser{rw}, &transport.ReceivePackRequest{GitProtocol: r.Header.Get("Git-Protocol"), StatelessRPC: true})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	// seed the bare repository by pushing the working clone's refs
	rem := git.NewRemote(w.Storer, (&gitConfig{url: srv.URL + "/r.git"}).cfg())
	if err := rem.Push(&git.PushOptions{RefSpecs: specs("+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*")}); err != nil {
		t.Fatal(err)
	}
	// point the bare HEAD at trunk so the remote advertises it
	_ = filesystem.NewStorage(osfs.New(bare), cache.NewObjectLRUDefault()).SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, "refs/heads/trunk"))
	return srv.URL + "/r.git"
}

type env struct {
	s     *Service
	st    *store.Store
	user  *store.UserRow
	admin *store.UserRow
}

func newEnv(t *testing.T, allowPrivate bool) *env {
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
	now := time.Now().UTC()
	q := st.Q()
	for _, u := range []struct {
		name  string
		admin bool
	}{{"admin", true}, {"alice", false}} {
		if err := q.CreateUser(ctx, domain.NewID(), u.name, u.name, u.name+"@x.io", "h", u.admin, now); err != nil {
			t.Fatal(err)
		}
	}
	alice, _ := q.UserByUsername(ctx, "alice")
	admin, _ := q.UserByUsername(ctx, "admin")
	eng := gitengine.New(filepath.Join(t.TempDir(), "repos"), gitengine.Limits{})
	box, _ := secret.NewBox(make([]byte, 32))
	rs := repo.New(st, eng, nil)
	svc := New(st, access.New(st), eng, secrets.New(st, box), rs, Config{Enabled: true, MaxConcurrent: 1, MaxPerUser: 2, MaxDuration: time.Minute, MaxFetchSize: 1 << 30, AllowPrivate: allowPrivate}, nil)
	return &env{svc, st, alice, admin}
}

func (e *env) wait(t *testing.T, id string, want ...string) *store.MigrationRow {
	t.Helper()
	for i := 0; i < 200; i++ {
		m, _ := e.st.Q().MigrationByID(context.Background(), id)
		for _, w := range want {
			if m != nil && m.Status == w {
				return m
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	m, _ := e.st.Q().MigrationByID(context.Background(), id)
	t.Fatalf("migration did not reach %v: %+v", want, m)
	return nil
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.st.DB.QueryRow(e.st.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestGitMigrationEndToEnd(t *testing.T) {
	e, url := newEnv(t, true), source(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.s.Run(ctx)
	m, r, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: url, Token: "s3cret-token"}, Name: "imported"})
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := e.st.Q().RepoMigrationState(ctx, r.ID); st != "migrating" {
		t.Fatalf("state %s", st)
	}
	if e.count(t, `SELECT COUNT(*) FROM secrets WHERE scope_id=? AND purpose='mirror'`, r.ID) != 1 {
		t.Fatal("credential must be stored as a mirror Secret")
	}
	done := e.wait(t, m.ID, store.MigCompleted, store.MigFailed)
	if done.Status != store.MigCompleted {
		t.Fatalf("%+v", done)
	}
	got, _ := e.st.Q().RepoByID(ctx, r.ID)
	if got.DefaultBranch != "trunk" { // the remote HEAD, not the "main" guess
		t.Fatalf("default branch %q", got.DefaultBranch)
	}
	g, err := git.PlainOpen(e.s.Engine.Reader(r.OwnerID, r.ID).Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range []string{"refs/heads/trunk", "refs/heads/dev", "refs/tags/v1"} {
		if _, err := g.Reference(plumbing.ReferenceName(ref), true); err != nil {
			t.Errorf("%s missing: %v", ref, err)
		}
	}
	if st, _ := e.st.Q().RepoMigrationState(ctx, r.ID); st != "none" {
		t.Fatalf("state %s", st)
	}
	if e.count(t, `SELECT COUNT(*) FROM secrets WHERE scope_id=?`, r.ID) != 0 {
		t.Fatal("credential must be deleted on completion")
	}
	// silent: one repo.created, migration.*, no push/tag events
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type='repo.created' AND repo_id=?`, r.ID) != 1 ||
		e.count(t, `SELECT COUNT(*) FROM events WHERE type IN ('push','tag.created') AND repo_id=?`, r.ID) != 0 ||
		e.count(t, `SELECT COUNT(*) FROM events WHERE type='migration.completed' AND repo_id=?`, r.ID) != 1 {
		t.Fatal("event set is not the documented one")
	}
	if e.count(t, `SELECT COUNT(*) FROM commit_index WHERE repo_id=?`, r.ID) != 1 {
		t.Fatal("commits must be indexed")
	}
}

func TestFailureKeepsCredentialRetryAndDelete(t *testing.T) {
	e := newEnv(t, true)
	dead := httptest.NewServer(http.NotFoundHandler())
	url := dead.URL + "/r.git"
	dead.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.s.Run(ctx)
	m, r, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: url, Token: "tok-12345678"}, Name: "broken"})
	if err != nil {
		t.Fatal(err)
	}
	f := e.wait(t, m.ID, store.MigFailed)
	if f.Error == "" || contains(f.Error, "tok-12345678") {
		t.Fatalf("error must be set and masked: %q", f.Error)
	}
	if st, _ := e.st.Q().RepoMigrationState(ctx, r.ID); st != "failed" {
		t.Fatal(st)
	}
	if e.count(t, `SELECT COUNT(*) FROM secrets WHERE scope_id=?`, r.ID) != 1 {
		t.Fatal("credential is kept for Retry")
	}
	if _, err := e.s.Get(ctx, e.admin, m.ID); err != nil { // admin sees it
		t.Fatal(err)
	}
	if _, err := e.s.Get(ctx, mustUser(t, e, "admin2"), m.ID); err == nil {
		t.Fatal("other users must not see it")
	}
	if _, err := e.s.Retry(ctx, e.user, m.ID); err != nil {
		t.Fatal(err)
	}
	e.wait(t, m.ID, store.MigFailed)
	// the 7-day sweeper keeps a fresh failure and drops an old one
	if e.s.SweepCredentials(ctx) != 0 {
		t.Fatal("fresh failure must keep its credential")
	}
	e.s.Now = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	if e.s.SweepCredentials(ctx) != 1 || e.count(t, `SELECT COUNT(*) FROM secrets WHERE scope_id=?`, r.ID) != 0 {
		t.Fatal("old failure must lose its credential")
	}
	e.s.Now = time.Now
	if err := e.s.Cancel(ctx, e.user, m.ID, true); err == nil {
		t.Fatal("a failed migration is not cancellable; delete the Repository instead")
	}
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func mustUser(t *testing.T, e *env, name string) *store.UserRow {
	t.Helper()
	ctx := context.Background()
	id := domain.NewID()
	if err := e.st.Q().CreateUser(ctx, id, name, name, name+"@x.io", "h", false, time.Now()); err != nil {
		t.Fatal(err)
	}
	u, _ := e.st.Q().UserByID(ctx, id)
	return u
}

func TestStartRefusalsAndLimits(t *testing.T) {
	e := newEnv(t, false) // private addresses refused
	ctx := context.Background()
	for _, p := range []PreviewParams{
		{Provider: provider.Git, URL: "http://127.0.0.1:9/r.git"},
		{Provider: provider.GitHub, URL: "https://tok@github.com/o/b"},
		{Provider: provider.Git, URL: "https://u:p@example.com/r.git"},
	} {
		if _, _, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: p}); err == nil {
			t.Errorf("%+v accepted", p)
		}
	}
	_, _, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: "http://127.0.0.1:9/r.git"}})
	if ce, ok := err.(interface{ Rule() string }); ok && ce.Rule() != "remote.url.private" {
		t.Fatal(ce.Rule())
	}
	// mapping rules (no automatic match, self only for non-admins)
	e2 := newEnv(t, true)
	u := mustUser(t, e2, "bob")
	if _, err := e2.s.resolveAuthors(ctx, e2.user, nil, map[string]string{"octocat": u.Username}); err == nil {
		t.Fatal("a non-admin must not map to someone else")
	}
	if m, err := e2.s.resolveAuthors(ctx, e2.user, nil, map[string]string{"Octocat": "alice"}); err != nil || m["octocat"] != e2.user.ID {
		t.Fatalf("%v %v", m, err)
	}
	if m, err := e2.s.resolveAuthors(ctx, e2.admin, nil, map[string]string{"octocat": "bob"}); err != nil || m["octocat"] != u.ID {
		t.Fatalf("admin may map anywhere: %v %v", m, err)
	}
	// per-user limit of 2 queued/running
	url := source(t)
	for i := 0; i < 2; i++ {
		if _, _, err := e2.s.Start(ctx, e2.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: url}, Name: fmt.Sprintf("r%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := e2.s.Start(ctx, e2.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: url}, Name: "r3"}); err == nil {
		t.Fatal("the third queued migration must be refused")
	}
}

func TestCancelQueuedKeepsOrDeletesRepo(t *testing.T) {
	e := newEnv(t, true)
	ctx := context.Background()
	url := source(t)
	m, r, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: url, Token: "abcdef123456"}, Name: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.Cancel(ctx, e.user, m.ID, false); err != nil { // worker is not running: still queued
		t.Fatal(err)
	}
	if st, _ := e.st.Q().RepoMigrationState(ctx, r.ID); st != "none" || e.count(t, `SELECT COUNT(*) FROM secrets WHERE scope_id=?`, r.ID) != 0 {
		t.Fatal("keep: repo becomes normal and the credential is deleted")
	}
	m2, r2, _ := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.Git, URL: url}, Name: "c2"})
	if err := e.s.Cancel(ctx, e.user, m2.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Q().RepoByID(ctx, r2.ID); err == nil {
		t.Fatal("cancel-and-delete must remove the Repository")
	}
}

type gitConfig struct{ url string }

func (g *gitConfig) cfg() *config.RemoteConfig {
	return &config.RemoteConfig{Name: "origin", URLs: []string{g.url}}
}

func specs(s ...string) []config.RefSpec {
	out := make([]config.RefSpec, len(s))
	for i, x := range s {
		out[i] = config.RefSpec(x)
	}
	return out
}

// fakeSrc serves metadata for the wiring test; the code comes from the local smart-HTTP source.
type fakeSrc struct {
	provider.Provider
	clone string
}

func (f fakeSrc) Kind() string { return provider.GitHub }
func (f fakeSrc) Info(context.Context) (*provider.Info, error) {
	return &provider.Info{Name: "b", DefaultBranch: "trunk", CloneURL: f.clone}, nil
}
func (f fakeSrc) Preview(ctx context.Context) (*provider.Preview, error) {
	i, _ := f.Info(ctx)
	return &provider.Preview{Info: *i, TokenLogin: "octocat", RateRemaining: -1}, nil
}
func (f fakeSrc) Issues(_ context.Context, o provider.ListOpts, fn func([]provider.Issue) error) error {
	now := time.Now().Add(-time.Hour)
	return fn([]provider.Issue{
		{Number: 3, Title: "i", State: "open", Author: provider.User{Login: "octocat"}, Created: now, Updated: now},
		{Number: 5, Title: "p", State: "open", Author: provider.User{Login: "octocat"}, Created: now, Updated: now,
			Pull: &provider.Pull{HeadRef: "dev", HeadSHA: "abc", BaseRef: "trunk", BaseSHA: "def"}},
	})
}
func (f fakeSrc) Comments(context.Context, time.Time, func([]provider.Comment) error) error {
	return nil
}
func (f fakeSrc) Reviews(context.Context, int) ([]provider.Review, error) { return nil, nil }
func (f fakeSrc) ReviewComments(context.Context, time.Time, func([]provider.ReviewComment) error) error {
	return provider.ErrUnsupported
}

func TestMetadataWiringTokenOwnerPrefillAndPullHeadWarning(t *testing.T) {
	e, url := newEnv(t, true), source(t)
	e.s.NewProvider = func(c provider.Config) (provider.Provider, error) { return fakeSrc{clone: url}, nil }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.s.Run(ctx)
	m, r, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.GitHub, URL: "https://github.com/o/b", Token: "tok-abcdefgh"},
		Items: []string{"issues", "pulls"}})
	if err != nil {
		t.Fatal(err)
	}
	done := e.wait(t, m.ID, store.MigCompleted, store.MigFailed)
	if done.Status != store.MigCompleted {
		t.Fatalf("%+v", done)
	}
	q := e.st.Q()
	if is, err := q.IssueByNumber(ctx, r.ID, 5); err != nil || is.Kind != "pr" || is.Author.ID != e.user.ID { // token owner "octocat" pre-mapped to the requester
		t.Fatalf("%+v %v", is, err)
	}
	if n, _ := q.NextNumber(ctx, r.ID); n != 6 {
		t.Fatalf("counter %d", n)
	}
	if done.WarningCount != 1 {
		t.Fatalf("expected the missing refs/pull warning, got %d: %s", done.WarningCount, done.Warnings)
	}
	if e.count(t, `SELECT COUNT(*) FROM events WHERE repo_id=? AND type LIKE 'issue.%'`, r.ID) != 0 {
		t.Fatal("no issue events for historical content")
	}
}
