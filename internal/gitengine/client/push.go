package client

import (
	"context"
	"errors"
	"io"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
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
