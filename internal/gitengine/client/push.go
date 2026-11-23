package client

import (
	"context"
	"errors"
	"io"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	githttp "github.com/go-git/go-git/v6/plumbing/transport/http"
)

func auth(token string) []client.Option {
	if token == "" {
		return nil
	}
	return []client.Option{client.WithHTTPAuth(&githttp.BasicAuth{Username: "clawhammer", Password: token})}
}

// Push pushes refspecs (for example "refs/heads/main:refs/heads/main") from the repository in
// dir to url. An up-to-date push is not an error.
func Push(ctx context.Context, dir, url, token string, refspecs ...string) error {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return err
	}
	specs := make([]config.RefSpec, len(refspecs))
	for i, s := range refspecs {
		specs[i] = config.RefSpec(s)
	}
	err = r.PushContext(ctx, &git.PushOptions{RemoteURL: url, RefSpecs: specs, ClientOptions: auth(token), Progress: io.Discard})
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	return err
}

// Fetch updates the remote-tracking refs of the repository in dir from url.
func Fetch(ctx context.Context, dir, url, token string, depth int) error {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return err
	}
	err = r.FetchContext(ctx, &git.FetchOptions{RemoteURL: url, Depth: depth, ClientOptions: auth(token),
		RefSpecs: []config.RefSpec{"+refs/heads/*:refs/remotes/origin/*"}})
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	return err
}

// PushSSH is Push over an ssh:// URL with an in-process key.
func PushSSH(ctx context.Context, dir, url string, ssh *SSHAuth, refspecs ...string) error {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return err
	}
	specs := make([]config.RefSpec, len(refspecs))
	for i, s := range refspecs {
		specs[i] = config.RefSpec(s)
	}
	err = r.PushContext(ctx, &git.PushOptions{RemoteURL: url, RefSpecs: specs, ClientOptions: []client.Option{client.WithSSHAuth(ssh)}, Progress: io.Discard})
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	return err
}

// CurrentBranch returns the branch checked out in the repository containing dir ("" when
// HEAD is detached).
func CurrentBranch(dir string) (string, error) {
	r, err := git.PlainOpenWithOptions(dir, &git.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return "", err
	}
	h, err := r.Reference(plumbing.HEAD, false)
	if err != nil {
		return "", err
	}
	if h.Type() != plumbing.SymbolicReference || !h.Name().IsBranch() && !h.Target().IsBranch() {
		return "", nil
	}
	return h.Target().Short(), nil
}

// CheckoutBranch fetches remoteBranch from url into the repository in dir and checks it
// out as localBranch (created or fast-forwarded to the fetched tip).
func CheckoutBranch(ctx context.Context, dir, url, token, remoteBranch, localBranch string) error {
	r, err := git.PlainOpenWithOptions(dir, &git.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return err
	}
	spec := config.RefSpec("+refs/heads/" + remoteBranch + ":refs/remotes/origin/" + remoteBranch)
	err = r.FetchContext(ctx, &git.FetchOptions{RemoteURL: url, ClientOptions: auth(token), RefSpecs: []config.RefSpec{spec}})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return err
	}
	rem, err := r.Reference(plumbing.NewRemoteReferenceName("origin", remoteBranch), true)
	if err != nil {
		return err
	}
	local := plumbing.NewBranchReferenceName(localBranch)
	if err := r.Storer.SetReference(plumbing.NewHashReference(local, rem.Hash())); err != nil {
		return err
	}
	w, err := r.Worktree()
	if err != nil {
		return err
	}
	return w.Checkout(&git.CheckoutOptions{Branch: local})
}
