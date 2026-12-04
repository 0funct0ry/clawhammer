package release

import (
	"context"
	"github.com/0funct0ry/clawhammer/internal/blob"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type env struct {
	t      *testing.T
	s      *Service
	st     *store.Store
	repo   *domain.Repo
	owner  *store.UserRow
	reader *store.UserRow
	sha    string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(dir, "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	q := st.Q()
	uid, rid := domain.NewID(), domain.NewID()
	if err := q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now); err != nil {
		t.Fatal(err)
	}
	if err := q.CreateUser(ctx, rid, "reader", "Reader", "r@x.io", "h", false, now); err != nil {
		t.Fatal(err)
	}
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Owner: "daniel", Name: "demo", Visibility: "public", DefaultBranch: "main"}
	if err := q.CreateRepo(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	eng := gitengine.New(filepath.Join(dir, "repos"), gitengine.Limits{})
	if err := eng.Init(r.OwnerID, r.ID, "main"); err != nil {
		t.Fatal(err)
	}
	sha, err := eng.Seed(r.OwnerID, r.ID, "main", map[string]string{"README.md": "hi"}, "D", "d@x.io", "init", now)
	if err != nil {
		t.Fatal(err)
	}
	rs := repo.New(st, eng, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s := New(rs, nil, blob.NewLocal(filepath.Join(dir, "blobs")))
	owner, _ := q.UserByID(ctx, uid)
	reader, _ := q.UserByID(ctx, rid)
	return &env{t: t, s: s, st: st, repo: r, owner: owner, reader: reader, sha: sha}
}

func TestDraftCreatesNoTagPublishDoes(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	v, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v0.1.0", Draft: true})
	if err != nil || !v.Draft || v.Title != "v0.1.0" {
		t.Fatalf("%+v %v", v, err)
	}
	if _, ok := e.s.tagSHA(e.repo, "v0.1.0"); ok {
		t.Fatal("a draft must not create its tag")
	}
	if _, err := e.s.Get(ctx, e.reader, e.repo, "v0.1.0"); !isNotFound(err) {
		t.Fatalf("draft must be 404 for read-only: %v", err)
	}
	if _, err := e.s.Get(ctx, nil, e.repo, "v0.1.0"); !isNotFound(err) {
		t.Fatalf("draft must be 404 anonymously: %v", err)
	}
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v0.1.0"}); !hasRule(err, "release.tag_taken") {
		t.Fatalf("one Release per tag: %v", err)
	}
	f := false
	pub, err := e.s.Update(ctx, e.owner, e.repo, "v0.1.0", UpdateInput{Draft: &f})
	if err != nil || pub.Draft || pub.TargetSHA != e.sha || !pub.TagCreatedByRelease || !pub.Latest {
		t.Fatalf("%+v %v", pub, err)
	}
	if sha, ok := e.s.tagSHA(e.repo, "v0.1.0"); !ok || sha != e.sha {
		t.Fatal("publish must create the tag at the target")
	}
	if _, err := e.s.Get(ctx, nil, e.repo, "v0.1.0"); err != nil {
		t.Fatalf("published is public: %v", err)
	}
	other := "v9"
	if _, err := e.s.Update(ctx, e.owner, e.repo, "v0.1.0", UpdateInput{Tag: &other}); !hasRule(err, "release.tag_immutable") {
		t.Fatalf("tag immutable after publish: %v", err)
	}
	evs, _ := e.st.Q().EventsSinceSeq(ctx, 0, 50)
	found := false
	for _, ev := range evs {
		if ev.Type == "release.published" {
			found = true
		}
	}
	if !found {
		t.Fatal("release.published event")
	}
}

func TestLatestPinAndPrerelease(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	mk := func(tag string) *View {
		v, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: tag})
		if err != nil {
			t.Fatal(tag, err)
		}
		return v
	}
	mk("v1.0.0")
	rc := mk("v2.0.0-rc.1")
	if !rc.Prerelease || rc.Latest {
		t.Fatal("semver pre-release tag is a pre-release and never latest")
	}
	mk("v1.1.0")
	if l, _ := e.s.Latest(ctx, e.repo); l.Tag != "v1.1.0" {
		t.Fatal(l.Tag)
	}
	pin := LatestPin
	if _, err := e.s.Update(ctx, e.owner, e.repo, "v1.0.0", UpdateInput{MakeLatest: &pin}); err != nil {
		t.Fatal(err)
	}
	mk("v1.2.0")
	if l, _ := e.s.Latest(ctx, e.repo); l.Tag != "v1.0.0" {
		t.Fatal("a pin is not displaced by a newer release:", l.Tag)
	}
	if _, err := e.s.Update(ctx, e.owner, e.repo, "v1.1.0", UpdateInput{MakeLatest: &pin}); err != nil {
		t.Fatal(err)
	}
	if l, _ := e.s.Latest(ctx, e.repo); l.Tag != "v1.1.0" {
		t.Fatal("pinning another replaces the pin:", l.Tag)
	}
	if _, err := e.s.Update(ctx, e.owner, e.repo, "v2.0.0-rc.1", UpdateInput{MakeLatest: &pin}); !hasRule(err, "release.latest_invalid") {
		t.Fatalf("cannot pin a pre-release: %v", err)
	}
	if err := e.s.Delete(ctx, e.owner, e.repo, "v1.1.0", false); err != nil {
		t.Fatal(err)
	}
	if l, _ := e.s.Latest(ctx, e.repo); l.Tag != "v1.2.0" {
		t.Fatal("deleting the pinned release clears the pin:", l.Tag)
	}
	if _, ok := e.s.tagSHA(e.repo, "v1.1.0"); !ok {
		t.Fatal("delete without delete_tag keeps the tag")
	}
}

func TestDeleteWithTagAndMissingNotice(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0"}); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Delete(ctx, e.owner, e.repo, "v1.0.0", true); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.s.tagSHA(e.repo, "v1.0.0"); ok {
		t.Fatal("delete_tag removes the tag")
	}
	// existing tag is used as is, never moved
	if err := e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/tags/pre", "", e.sha); err != nil {
		t.Fatal(err)
	}
	v, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "pre", Target: "nonexistent"})
	if err != nil || v.TagCreatedByRelease || v.TargetSHA != e.sha {
		t.Fatalf("%+v %v", v, err)
	}
	if err := e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/tags/pre", e.sha, ""); err != nil {
		t.Fatal(err)
	}
	g, _ := e.s.Get(ctx, nil, e.repo, "pre")
	if !g.TagMissing {
		t.Fatal("tag_missing notice")
	}
}

func TestBadInputs(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for _, tag := range []string{"", "a b", "bad..tag", "-x"} {
		if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: tag}); !hasRule(err, "release.tag_invalid") {
			t.Errorf("tag %q: %v", tag, err)
		}
	}
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1", Target: "nope"}); !hasRule(err, "release.target_invalid") {
		t.Fatalf("%v", err)
	}
	if _, err := e.s.Create(ctx, e.reader, e.repo, CreateInput{Tag: "v1"}); err == nil {
		t.Fatal("read-only cannot create")
	}
	e.repo.IsArchived = true
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1"}); !hasRule(err, "repo.archived") {
		t.Fatalf("%v", err)
	}
}

func hasRule(err error, rule string) bool {
	d, ok := err.(*domain.Error)
	return ok && d.Rule == rule
}

func isNotFound(err error) bool { return hasRule(err, "release.not_found") }
