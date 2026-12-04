package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/transport"
	githttp "github.com/go-git/go-git/v6/plumbing/transport/http"
	"github.com/go-git/go-git/v6/storage/memory"
)

// Net carries the transport settings of a Mirror or migration (M18): a netguard-backed HTTP
// client and dialer (SPEC §21), HTTP credentials or an SSH key. The zero value is plain.
type Net struct {
	HTTP     *http.Client              // from netguard.Guard.Client
	Dial     transport.DialContextFunc // from netguard.Guard.DialContext
	Username string                    // HTTP Basic user (default "clawhammer")
	Token    string
	SSH      *SSHAuth
}

func (n Net) options() []client.Option {
	var o []client.Option
	if n.HTTP != nil {
		o = append(o, client.WithHTTPClient(n.HTTP))
	}
	if n.Dial != nil {
		o = append(o, client.WithDialer(n.Dial))
	}
	if n.SSH != nil {
		o = append(o, client.WithSSHAuth(n.SSH))
	}
	if n.Token != "" {
		u := n.Username
		if u == "" {
			u = "clawhammer"
		}
		o = append(o, client.WithHTTPAuth(&githttp.BasicAuth{Username: u, Password: n.Token}))
	}
	return o
}

// anon is an unnamed-config remote: Mirrors never write a remote into the Repository's config.
func anon(r *git.Repository, url string) *git.Remote {
	return git.NewRemote(r.Storer, &config.RemoteConfig{Name: "origin", URLs: []string{url}})
}

// RefChange is one ref moved by a sync.
type RefChange struct {
	Ref      string
	Old, New string // "" when the ref did not exist before / no longer exists
}

// RefResult summarises a sync: what was added, updated (forced or not) and deleted.
type RefResult struct{ Added, Updated, Deleted []RefChange }

// Changed reports whether any ref moved.
func (r RefResult) Changed() bool { return len(r.Added)+len(r.Updated)+len(r.Deleted) > 0 }

func snapshot(r *git.Repository, prefixes ...string) (map[string]string, error) {
	it, err := r.References()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	err = it.ForEach(func(ref *plumbing.Reference) error {
		if ref.Type() != plumbing.HashReference {
			return nil
		}
		for _, p := range prefixes {
			if strings.HasPrefix(string(ref.Name()), p) {
				out[string(ref.Name())] = ref.Hash().String()
			}
		}
		return nil
	})
	return out, err
}

func diffRefs(before, after map[string]string) RefResult {
	var res RefResult
	for ref, n := range after {
		switch o, ok := before[ref]; {
		case !ok:
			res.Added = append(res.Added, RefChange{ref, "", n})
		case o != n:
			res.Updated = append(res.Updated, RefChange{ref, o, n})
		}
	}
	for ref, o := range before {
		if _, ok := after[ref]; !ok {
			res.Deleted = append(res.Deleted, RefChange{ref, o, ""})
		}
	}
	for _, s := range []*[]RefChange{&res.Added, &res.Updated, &res.Deleted} {
		sort.Slice(*s, func(i, j int) bool { return (*s)[i].Ref < (*s)[j].Ref })
	}
	return res
}

// MirrorFetch force-fetches specs (for example "+refs/heads/*:refs/heads/*") into the repository
// in dir (bare or not) and, when prune is on, deletes local refs that match a spec's destination
// but are gone on the remote. It reports the ref changes under the given destination prefixes.
func MirrorFetch(ctx context.Context, dir, url string, n Net, specs []string, prune bool, prefixes ...string) (RefResult, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return RefResult{}, err
	}
	rs := make([]config.RefSpec, len(specs))
	for i, s := range specs {
		rs[i] = config.RefSpec(s)
	}
	before, err := snapshot(r, prefixes...)
	if err != nil {
		return RefResult{}, err
	}
	err = anon(r, url).FetchContext(ctx, &git.FetchOptions{RefSpecs: rs, Force: true, Prune: prune, Tags: git.NoTags, ClientOptions: n.options(), Progress: io.Discard})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) && !errors.Is(err, transport.ErrEmptyRemoteRepository) {
		return RefResult{}, err // an empty remote is a no-op: it never prunes everything
	}
	after, err := snapshot(r, prefixes...)
	if err != nil {
		return RefResult{}, err
	}
	return diffRefs(before, after), nil
}

// RemoteRefs lists the refs a remote advertises (ls-remote) without a local repository.
func RemoteRefs(ctx context.Context, url string, n Net) (map[string]string, string, error) {
	rem := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{Name: "origin", URLs: []string{url}})
	refs, err := rem.ListContext(ctx, &git.ListOptions{ClientOptions: n.options()})
	if err != nil {
		return nil, "", err
	}
	out, head := map[string]string{}, ""
	for _, ref := range refs {
		if ref.Type() == plumbing.SymbolicReference {
			if ref.Name() == plumbing.HEAD {
				head = ref.Target().Short()
			}
			continue
		}
		out[string(ref.Name())] = ref.Hash().String()
	}
	return out, head, nil
}

// MirrorPush force-pushes specs from the repository in dir. When prune is on it first lists the
// remote and adds explicit delete refspecs (":refs/heads/x") for remote heads and tags that no
// longer exist locally, so the result does not depend on the remote's prune support. The remote
// per-ref rejections surface as the returned error (first rejection); other refs still land.
func MirrorPush(ctx context.Context, dir, url string, n Net, specs []string, prune bool) (RefResult, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return RefResult{}, err
	}
	all := append([]string(nil), specs...)
	var deletes []string
	local, err := snapshot(r, "refs/heads/", "refs/tags/")
	if err != nil {
		return RefResult{}, err
	}
	if len(local) == 0 {
		return RefResult{}, nil // nothing to push; never prune a remote down to nothing
	}
	if prune {
		remote, _, err := RemoteRefs(ctx, url, n)
		if err != nil {
			return RefResult{}, err
		}
		for ref := range remote {
			if _, ok := local[ref]; !ok && (strings.HasPrefix(ref, "refs/heads/") || strings.HasPrefix(ref, "refs/tags/")) {
				deletes = append(deletes, ref)
			}
		}
		sort.Strings(deletes)
		for _, d := range deletes {
			all = append(all, ":"+d)
		}
	}
	before, _, _ := RemoteRefs(ctx, url, n)
	rs := make([]config.RefSpec, len(all))
	for i, s := range all {
		rs[i] = config.RefSpec(s)
	}
	perr := anon(r, url).PushContext(ctx, &git.PushOptions{RefSpecs: rs, Force: true, ClientOptions: n.options(), Progress: io.Discard})
	if errors.Is(perr, git.NoErrAlreadyUpToDate) {
		perr = nil
	}
	after, _, aerr := RemoteRefs(ctx, url, n)
	if aerr != nil {
		return RefResult{}, perr
	}
	pick := func(m map[string]string) map[string]string {
		o := map[string]string{}
		for k, v := range m {
			if strings.HasPrefix(k, "refs/heads/") || strings.HasPrefix(k, "refs/tags/") {
				o[k] = v
			}
		}
		return o
	}
	// The diff is returned with a push error so a partial push still reports the refs that landed.
	return diffRefs(pick(before), pick(after)), perr
}

// PickDefaultBranch chooses a Repository's default branch from a remote's advertised refs: the
// remote HEAD when present, else main, master or the first branch by name ("" when no branch).
func PickDefaultBranch(head string, refs map[string]string) string {
	has := func(b string) bool { _, ok := refs["refs/heads/"+b]; return ok }
	for _, c := range []string{head, "main", "master"} {
		if c != "" && has(c) {
			return c
		}
	}
	var names []string
	for ref := range refs {
		if strings.HasPrefix(ref, "refs/heads/") {
			names = append(names, strings.TrimPrefix(ref, "refs/heads/"))
		}
	}
	sort.Strings(names)
	if len(names) > 0 {
		return names[0]
	}
	return ""
}
