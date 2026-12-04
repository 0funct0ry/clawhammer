package mirror

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/store"
	"github.com/0funct0ry/clawhammer/internal/testsupport/gitsrv"
)

type env struct {
	s     *Service
	st    *store.Store
	owner *store.UserRow
	other *store.UserRow
	r     *domain.Repo
	eng   *gitengine.Engine
}

func newEnv(t *testing.T) *env {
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
	var users []*store.UserRow
	for _, n := range []string{"owner", "other"} {
		id := domain.NewID()
		if err := q.CreateUser(ctx, id, n, n, n+"@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		u, _ := q.UserByID(ctx, id)
		users = append(users, u)
	}
	eng := gitengine.New(filepath.Join(t.TempDir(), "repos"), gitengine.Limits{})
	rs := repo.New(st, eng, nil)
	r, err := rs.Create(ctx, users[0], repo.CreateParams{Name: "mir", Visibility: "public"})
	if err != nil {
		t.Fatal(err)
	}
	box, _ := secret.NewBox(make([]byte, 32))
	svc := New(st, access.New(st), eng, secrets.New(st, box), rs, Config{MaxConcurrent: 2, MaxFetchSize: 1 << 30, MinInterval: 10 * time.Minute, AllowPrivate: true, SelfURL: "https://clawhammer.example"}, nil)
	return &env{svc, st, users[0], users[1], r, eng}
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.st.DB.QueryRow(e.st.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *env) refs(t *testing.T) map[string]string {
	t.Helper()
	g, err := git.PlainOpen(e.eng.Reader(e.r.OwnerID, e.r.ID).Path)
	if err != nil {
		t.Fatal(err)
	}
	it, _ := g.References()
	out := map[string]string{}
	_ = it.ForEach(func(r *plumbing.Reference) error {
		if r.Type() == plumbing.HashReference {
			out[string(r.Name())] = r.Hash().String()
		}
		return nil
	})
	return out
}

func TestPullMirrorLifecycle(t *testing.T) {
	ctx := context.Background()
	src := gitsrv.New(t)
	e := newEnv(t)
	// an empty Repository is required: seed-free Create made one; create a fresh empty one for the Mirror
	empty := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: e.owner.ID, Name: "empty", Visibility: "public", DefaultBranch: "main"}
	if err := e.st.Q().CreateRepo(ctx, empty, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Engine.Init(empty.OwnerID, empty.ID, "main"); err != nil {
		t.Fatal(err)
	}
	e.r, _ = e.st.Q().RepoByID(ctx, empty.ID)
	e.r.Owner = "owner"

	if _, err := e.s.Create(ctx, e.other, e.r, CreateParams{Direction: "pull", URL: src.URL}); err == nil {
		t.Fatal("a non-admin must not add Mirrors")
	}
	m, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "pull", URL: src.URL, Token: "tok-123456789"})
	if err != nil {
		t.Fatal(err)
	}
	e.r, _ = e.st.Q().RepoByID(ctx, e.r.ID)
	e.r.Owner = "owner"
	if !e.r.IsMirror {
		t.Fatal("the Repository must be marked as a Mirror")
	}
	if err := e.r.ReadOnlyErr(); err == nil {
		t.Fatal("a Mirror is read-only")
	}
	if d := e.s.Access.Effective(ctx, access.Subject{User: e.owner}, e.r, access.Write); d.Allow || d.Rule != "repo.mirror_readonly" {
		t.Fatalf("write on a Mirror: %+v", d)
	}
	if _, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "pull", URL: src.URL}); err == nil {
		t.Fatal("one pull Mirror per Repository")
	}

	// first sync: refs arrive, the remote HEAD becomes the default branch, push events by the system actor
	if err := e.s.SyncOne(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := e.st.Q().MirrorByID(ctx, m.ID)
	if got.Status != store.MirrorIdle || got.LastSyncAt == nil || got.NextSyncAt == nil || got.ConsecutiveFailures != 0 {
		t.Fatalf("%+v", got)
	}
	if !got.NextSyncAt.After(time.Now().Add(7 * time.Hour)) {
		t.Fatalf("next sync in %v, want ~8h", time.Until(*got.NextSyncAt))
	}
	refs := e.refs(t)
	for _, r := range []string{"refs/heads/trunk", "refs/heads/dev", "refs/tags/v1"} {
		if refs[r] == "" {
			t.Errorf("%s missing", r)
		}
	}
	if r2, _ := e.st.Q().RepoByID(ctx, e.r.ID); r2.DefaultBranch != "trunk" {
		t.Fatalf("default branch %q", r2.DefaultBranch)
	}
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type='push' AND repo_id=? AND actor_id=''`, e.r.ID) != 3 ||
		e.count(t, `SELECT COUNT(*) FROM events WHERE type='mirror.synced' AND repo_id=?`, e.r.ID) != 1 {
		t.Fatal("expected 3 system pushes and one mirror.synced")
	}
	// nothing changed: no new mirror.synced
	_ = e.s.SyncOne(ctx, m.ID)
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type='mirror.synced' AND repo_id=?`, e.r.ID) != 1 {
		t.Fatal("an unchanged sync must not emit mirror.synced")
	}

	// forced update, deleted tag, new branch; refs/pull/* on the source is never fetched
	h := src.Commit("two")
	first := plumbing.NewHash(refs["refs/heads/trunk"])
	src.Raw("refs/pull/1/head", h)
	src.Delete("refs/tags/v1")
	src.Reset("dev", first)
	src.Branch("feature")
	_ = e.s.SyncOne(ctx, m.ID)
	refs = e.refs(t)
	if refs["refs/heads/trunk"] != h.String() || refs["refs/tags/v1"] != "" || refs["refs/heads/feature"] == "" {
		t.Fatalf("%v", refs)
	}
	for r := range refs {
		if len(r) > 10 && r[:10] == "refs/pull/" {
			t.Fatalf("%s must never be mirrored", r)
		}
	}
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type='tag.deleted' AND repo_id=?`, e.r.ID) != 1 {
		t.Fatal("the deleted tag must be reported")
	}

	// convert: writable again, the Mirror and its credential are gone, data is kept
	if err := e.s.Convert(ctx, e.owner, e.r, m.ID); err != nil {
		t.Fatal(err)
	}
	r3, _ := e.st.Q().RepoByID(ctx, e.r.ID)
	if r3.IsMirror || r3.ReadOnlyErr() != nil || e.count(t, `SELECT COUNT(*) FROM mirrors`) != 0 || e.count(t, `SELECT COUNT(*) FROM secrets WHERE scope_id=?`, e.r.ID) != 0 {
		t.Fatalf("%+v", r3)
	}
	if e.refs(t)["refs/heads/trunk"] == "" {
		t.Fatal("convert keeps all data")
	}
}

func TestFailureBackoffNotificationAndRecovery(t *testing.T) {
	ctx := context.Background()
	src := gitsrv.New(t)
	e := newEnv(t)
	repo2 := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: e.owner.ID, Name: "m2", Visibility: "public", DefaultBranch: "main"}
	_ = e.st.Q().CreateRepo(ctx, repo2, time.Now())
	_ = e.eng.Init(repo2.OwnerID, repo2.ID, "main")
	r, _ := e.st.Q().RepoByID(ctx, repo2.ID)
	r.Owner = "owner"
	iv := 3600
	m, err := e.s.Create(ctx, e.owner, r, CreateParams{Direction: "pull", URL: src.URL, Interval: &iv})
	if err != nil {
		t.Fatal(err)
	}
	var notified int
	e.s.OnFailed = func(context.Context, *store.MirrorRow, *domain.Repo) { notified++ }
	src.Close()
	for i, wantDelay := range []time.Duration{10 * time.Minute, 20 * time.Minute, 40 * time.Minute} {
		before := time.Now()
		_ = e.s.SyncOne(ctx, m.ID)
		got, _ := e.st.Q().MirrorByID(ctx, m.ID)
		if got.Status != store.MirrorFailed || got.ConsecutiveFailures != i+1 || got.LastError == "" || len(got.LastError) > 2048 {
			t.Fatalf("%d: %+v", i, got)
		}
		d := got.NextSyncAt.Sub(before)
		if d < wantDelay-5*time.Second || d > wantDelay+5*time.Second {
			t.Fatalf("failure %d backs off %v, want %v", i+1, d, wantDelay)
		}
	}
	if notified != 1 {
		t.Fatalf("mirror_failed must fire once on the 3rd failure, fired %d", notified)
	}
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type='mirror.failed' AND repo_id=?`, r.ID) != 1 {
		t.Fatal("mirror.failed is emitted on the transition only")
	}
	if backoff(10, 3600) != time.Hour || backoff(10, 0) != 24*time.Hour {
		t.Fatal("backoff is capped by the interval, or 24h when manual")
	}
}

func TestCreateValidation(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t) // e.r already has a commit (Create seeds nothing, but pushed state is false)...
	src := gitsrv.New(t)
	ten := 600
	short := 60
	zero := 0
	cases := []struct {
		name string
		p    CreateParams
		rule string
	}{
		{"push needs confirm", CreateParams{Direction: "push", URL: src.URL}, "mirror.confirm_required"},
		{"short interval", CreateParams{Direction: "pull", URL: src.URL, Interval: &short}, "mirror.interval_too_short"},
		{"userinfo", CreateParams{Direction: "pull", URL: "https://u:p@example.com/a.git"}, "remote.url.userinfo"},
		{"self", CreateParams{Direction: "pull", URL: "https://clawhammer.example/owner/mir.git"}, "mirror.self_target"},
		{"ssh", CreateParams{Direction: "pull", URL: "git@example.com:o/r.git"}, "mirror.ssh_unavailable"},
		{"metadata of plain git", CreateParams{Direction: "pull", URL: src.URL, SyncMetadata: true}, "mirror.metadata_unavailable"},
	}
	for _, c := range cases {
		_, err := e.s.Create(ctx, e.owner, e.r, c.p)
		de, ok := err.(*domain.Error)
		if !ok || de.Rule != c.rule {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	// private addresses are refused unless allowed
	e.s.Cfg.AllowPrivate = false
	if _, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "pull", URL: src.URL, Interval: &ten}); err == nil || err.(*domain.Error).Rule != "remote.url.private" {
		t.Fatalf("%v", err)
	}
	e.s.Cfg.AllowPrivate = true
	// non-empty Repository
	e.r.Empty = false
	if _, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "pull", URL: src.URL, Interval: &zero}); err == nil || err.(*domain.Error).Rule != "mirror.repo_not_empty" {
		t.Fatalf("%v", err)
	}
}
