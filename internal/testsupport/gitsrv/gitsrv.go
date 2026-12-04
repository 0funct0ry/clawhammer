// Package gitsrv is a hermetic Git remote for tests: a bare repository served over smart HTTP with
// go-git only (no git binary), plus a working clone to move its refs. It stands in for GitHub,
// Gitea or any plain Git remote in migration and Mirror tests.
package gitsrv

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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
)

// Server is the remote. URL is its clone URL.
type Server struct {
	URL  string
	Work *git.Repository
	t    *testing.T
	http *httptest.Server
	bare string
	n    int
}

type nopCloser struct{ http.ResponseWriter }

func (nopCloser) Close() error { return nil }

// New starts a remote with branches trunk (HEAD) and dev and a tag v1 on one commit.
func New(t *testing.T) *Server {
	t.Helper()
	s := &Server{t: t, bare: t.TempDir()}
	if _, err := git.PlainInit(s.bare, true); err != nil {
		t.Fatal(err)
	}
	var err error
	if s.Work, err = git.PlainInit(t.TempDir(), false); err != nil {
		t.Fatal(err)
	}
	must(t, s.Work.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName("trunk"))))
	open := func() *filesystem.Storage {
		return filesystem.NewStorage(osfs.New(s.bare), cache.NewObjectLRUDefault())
	}
	mu := &sync.Mutex{}
	mux := http.NewServeMux()
	mux.HandleFunc("/r.git/info/refs", func(w http.ResponseWriter, r *http.Request) {
		svc := r.URL.Query().Get("service")
		w.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", svc))
		w.Header().Set("Cache-Control", "no-cache")
		if svc == transport.UploadPackService {
			_ = transport.UploadPack(r.Context(), open(), nil, nopCloser{w}, &transport.UploadPackRequest{GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
			return
		}
		_ = transport.ReceivePack(r.Context(), open(), nil, nopCloser{w}, &transport.ReceivePackRequest{GitProtocol: r.Header.Get("Git-Protocol"), AdvertiseRefs: true, StatelessRPC: true})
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
	s.http = httptest.NewServer(mux)
	t.Cleanup(s.http.Close)
	s.URL = s.http.URL + "/r.git"
	h := s.Commit("one")
	s.Branch("dev")
	s.Tag("v1", h)
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Commit adds an empty commit on the current branch, pushes everything and returns its hash.
func (s *Server) Commit(msg string) plumbing.Hash {
	s.t.Helper()
	wt, err := s.Work.Worktree()
	must(s.t, err)
	s.n++
	h, err := wt.Commit(msg, &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{Name: "t", Email: "t@x.io", When: time.Now().Add(time.Duration(s.n) * time.Second)}})
	must(s.t, err)
	s.Push()
	return h
}

// Branch creates a branch at HEAD and pushes it.
func (s *Server) Branch(name string) {
	s.t.Helper()
	h, err := s.Work.Head()
	must(s.t, err)
	must(s.t, s.Work.Storer.SetReference(plumbing.NewHashReference(plumbing.NewBranchReferenceName(name), h.Hash())))
	s.Push()
}

// Tag creates a tag at h and pushes it.
func (s *Server) Tag(name string, h plumbing.Hash) {
	s.t.Helper()
	must(s.t, s.Work.Storer.SetReference(plumbing.NewHashReference(plumbing.NewTagReferenceName(name), h)))
	s.Push()
}

// Delete removes a ref locally and on the remote.
func (s *Server) Delete(ref string) {
	s.t.Helper()
	must(s.t, s.Work.Storer.RemoveReference(plumbing.ReferenceName(ref)))
	s.Push()
}

// Raw sets an arbitrary ref (for example refs/pull/1/head) to h on the remote only.
func (s *Server) Raw(ref string, h plumbing.Hash) {
	s.t.Helper()
	must(s.t, s.Work.Storer.SetReference(plumbing.NewHashReference(plumbing.ReferenceName(ref), h)))
	s.push("+" + ref + ":" + ref)
}

// Reset force-moves a branch to h (rewriting history for the remote).
func (s *Server) Reset(branch string, h plumbing.Hash) {
	s.t.Helper()
	must(s.t, s.Work.Storer.SetReference(plumbing.NewHashReference(plumbing.NewBranchReferenceName(branch), h)))
	s.Push()
}

// Push force-pushes all heads and tags and prunes deleted ones.
func (s *Server) Push() { s.push("+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*") }

func (s *Server) push(specs ...string) {
	s.t.Helper()
	rs := make([]config.RefSpec, len(specs))
	for i, x := range specs {
		rs[i] = config.RefSpec(x)
	}
	rem := git.NewRemote(s.Work.Storer, &config.RemoteConfig{Name: "origin", URLs: []string{s.URL}})
	err := rem.Push(&git.PushOptions{RefSpecs: rs, Force: true, Prune: true})
	if err != nil && err != git.NoErrAlreadyUpToDate {
		s.t.Fatal(err)
	}
	// keep the bare HEAD on trunk so the remote advertises it
	_ = filesystem.NewStorage(osfs.New(s.bare), cache.NewObjectLRUDefault()).SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, "refs/heads/trunk"))
}

// Close stops the server (the next sync fails).
func (s *Server) Close() { s.http.Close() }
