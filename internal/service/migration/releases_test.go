package migration

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type relSrc struct{ fakeSrc }

func (relSrc) Releases(_ context.Context, fn func([]provider.Release) error) error {
	t := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	return fn([]provider.Release{
		{ID: 1, Tag: "v1", Title: "One", Created: t, Published: t, Author: provider.User{Login: "octocat", ID: "9"},
			Assets: []provider.Asset{{ID: 11, Name: "a.tgz", Size: 3, ContentType: "application/gzip"}, {ID: 12, Name: "bad", Size: 1}}},
		{ID: 2, Tag: "v2", Title: "Two", Created: t, Draft: true},
	})
}

func (relSrc) Download(_ context.Context, a provider.Asset) (io.ReadCloser, error) {
	if a.Name == "bad" {
		return nil, errors.New("404")
	}
	return io.NopCloser(strings.NewReader("abc")), nil
}

type stubReleases struct {
	mu     sync.Mutex
	rels   []store.ImportedRelease
	assets []string
}

func (s *stubReleases) Import(_ context.Context, _ *domain.Repo, in store.ImportedRelease) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rels = append(s.rels, in)
	return "rel-" + in.Tag, true, nil
}

func (s *stubReleases) ImportAsset(_ context.Context, _ *domain.Repo, tag, name, _ string, _ int64, body io.Reader, _ string) error {
	b, _ := io.ReadAll(body)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assets = append(s.assets, tag+"/"+name+"="+string(b))
	return nil
}

func TestReleasesPhaseImportsWithAttributionAndWarnsOnBadAssets(t *testing.T) {
	e, url := newEnv(t, true), source(t)
	stub := &stubReleases{}
	e.s.Releases = stub
	e.s.NewProvider = func(c provider.Config) (provider.Provider, error) { return relSrc{fakeSrc{clone: url}}, nil }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.s.Run(ctx)
	m, _, err := e.s.Start(ctx, e.user, StartParams{PreviewParams: PreviewParams{Provider: provider.GitHub, URL: "https://github.com/o/b", Token: "tok-abcdefgh"},
		Items: []string{"releases"}, Authors: map[string]string{"octocat": "alice"}})
	if err != nil {
		t.Fatal(err)
	}
	done := e.wait(t, m.ID, store.MigCompleted, store.MigFailed)
	if done.Status != store.MigCompleted {
		t.Fatalf("%+v", done)
	}
	if len(stub.rels) != 2 || stub.rels[0].Tag != "v1" || !stub.rels[1].Draft {
		t.Fatalf("%+v", stub.rels)
	}
	// "octocat" is mapped explicitly; provenance keeps the remote login
	if stub.rels[0].AuthorID != e.user.ID || stub.rels[0].Author != "octocat" || stub.rels[0].Provider != provider.GitHub {
		t.Fatalf("%+v", stub.rels[0])
	}
	if len(stub.assets) != 1 || stub.assets[0] != "v1/a.tgz=abc" {
		t.Fatalf("%v", stub.assets)
	}
	if done.WarningCount != 1 || !strings.Contains(done.Warnings, "Asset bad") {
		t.Fatalf("a failed asset is a warning: %d %s", done.WarningCount, done.Warnings)
	}
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type LIKE 'release.%'`) != 0 {
		t.Fatal("imported Releases are silent")
	}
}
