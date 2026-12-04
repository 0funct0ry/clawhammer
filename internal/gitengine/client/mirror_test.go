package client_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/go-git/go-billy/v6/osfs"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/cache"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/plumbing/transport"
	"github.com/go-git/go-git/v6/storage/filesystem"

	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/netguard"
)

type nopCloser struct{ http.ResponseWriter }

func (nopCloser) Close() error { return nil }

// smartHTTP serves the bare repository at dir over smart HTTP using go-git only.
func smartHTTP(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	open := func() *filesystem.Storage { return filesystem.NewStorage(osfs.New(dir), cache.NewObjectLRUDefault()) }
	mu := &sync.Mutex{}
	mux := http.NewServeMux()
	mux.HandleFunc("/r.git/info/refs", func(w http.ResponseWriter, r *http.Request) {
		svc := r.URL.Query().Get("service")
		w.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", svc))
		w.Header().Set("Cache-Control", "no-cache")
		req := func() error {
			if svc == transport.UploadPackService {
				return transport.UploadPack(r.Context(), open(), nil, nopCloser{w}, &transport.UploadPackRequest{GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
			}
			return transport.ReceivePack(r.Context(), open(), nil, nopCloser{w}, &transport.ReceivePackRequest{GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
		}
		if err := req(); err != nil {
			t.Logf("advertise %s: %v", svc, err)
		}
	})
	mux.HandleFunc("/r.git/git-upload-pack", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
		_ = transport.UploadPack(r.Context(), open(), r.Body, nopCloser{w}, &transport.UploadPackRequest{GitProtocol: r.Header.Get("Git-Protocol"), StatelessRPC: true})
	})
	mux.HandleFunc("/r.git/git-receive-pack", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
		mu.Lock()
		defer mu.Unlock()
		_ = transport.ReceivePack(r.Context(), open(), r.Body, nopCloser{w}, &transport.ReceivePackRequest{GitProtocol: r.Header.Get("Git-Protocol"), StatelessRPC: true})
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func commit(t *testing.T, r *git.Repository, msg string) plumbing.Hash {
	t.Helper()
	wt, err := r.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	h, err := wt.Commit(msg, &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{Name: "t", Email: "t@x.io", When: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestMirrorFetchSpike(t *testing.T) {
	ctx := context.Background()
	// the source: a bare repository served over HTTP, fed from a working clone
	srcBare := t.TempDir()
	if _, err := git.PlainInit(srcBare, true); err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	work, err := git.PlainInit(workDir, false)
	if err != nil {
		t.Fatal(err)
	}
	_ = work.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName("main")))
	c1 := commit(t, work, "one")
	_, _ = work.CreateTag("v1", c1, nil)
	srv := smartHTTP(t, srcBare)
	url := srv.URL + "/r.git"
	pushWork := func(specs ...string) {
		t.Helper()
		if _, err := gclient.MirrorPush(ctx, workDir, url, gclient.Net{}, specs, false); err != nil {
			t.Fatal(err)
		}
	}
	pushWork("+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*", "+refs/heads/main:refs/pull/1/head")

	// netguard-backed transport must refuse the loopback test server
	g := &netguard.Guard{}
	if _, _, err := gclient.RemoteRefs(ctx, url, gclient.Net{HTTP: g.Client(5*time.Second, 3), Dial: g.DialContext}); err == nil {
		t.Fatal("netguard must refuse a loopback remote")
	}
	// allowed with AllowPrivate: the same guard path works
	ga := &netguard.Guard{AllowPrivate: true}
	n := gclient.Net{HTTP: ga.Client(5*time.Second, 3), Dial: ga.DialContext}

	refs, head, err := gclient.RemoteRefs(ctx, url, n)
	if err != nil {
		t.Fatal(err)
	}
	if refs["refs/heads/main"] != c1.String() || refs["refs/tags/v1"] == "" || refs["refs/pull/1/head"] == "" {
		t.Fatalf("ls-remote %v head=%q", refs, head)
	}

	dst := t.TempDir()
	if _, err := git.PlainInit(dst, true); err != nil {
		t.Fatal(err)
	}
	specs := []string{"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"}
	res, err := gclient.MirrorFetch(ctx, dst, url, n, specs, true, "refs/heads/", "refs/tags/", "refs/pull/")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Added) != 2 { // main + v1, never refs/pull/*
		t.Fatalf("first sync %+v", res)
	}
	// forced update (rewritten history) and a deleted tag are applied
	_ = work.Storer.RemoveReference(plumbing.NewTagReferenceName("v1"))
	c2 := commit(t, work, "two")
	pushWork("+refs/heads/main:refs/heads/feat")
	if _, err := gclient.MirrorPush(ctx, workDir, url, n, []string{"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"}, true); err != nil {
		t.Fatal(err)
	}
	res, err = gclient.MirrorFetch(ctx, dst, url, n, specs, true, "refs/heads/", "refs/tags/")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Updated) != 1 || res.Updated[0].New != c2.String() {
		t.Fatalf("update %+v", res)
	}
	t.Logf("fetch result: %+v", res)
}
