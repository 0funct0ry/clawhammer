package client

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
)

// CheckoutOptions configure Checkout (the Runner's source checkout, M13 §7.3).
type CheckoutOptions struct {
	URL   string // remote URL, stored in .git/config WITHOUT credentials
	Token string // sent as the HTTP Basic password, never persisted
	Dir   string // created if missing
	SHA   string // commit to check out; fetched by hash so a moved branch does not matter
	// Ref is an optional ref to fetch instead of the bare sha (a Pull Request's refs/pull/N/head);
	// the sha must be reachable from it.
	Ref   string
	Depth int // 0 = full history
}

// Checkout fetches SHA (shallow at Depth) from URL and materialises the tree in Dir with a .git
// directory, detached at SHA. No submodules, no LFS.
func Checkout(ctx context.Context, o CheckoutOptions) error {
	if !strings.HasPrefix(o.URL, "http://") && !strings.HasPrefix(o.URL, "https://") {
		return fmt.Errorf("unsupported checkout URL %q", o.URL)
	}
	if err := os.MkdirAll(o.Dir, 0o755); err != nil {
		return err
	}
	r, err := git.PlainInit(o.Dir, false)
	if err != nil {
		return err
	}
	if _, err := r.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{o.URL}}); err != nil {
		return err
	}
	spec := o.SHA + ":refs/clawhammer/checkout"
	if o.Ref != "" {
		spec = "+" + o.Ref + ":refs/clawhammer/checkout"
	}
	err = r.FetchContext(ctx, &git.FetchOptions{RemoteName: "origin", Depth: o.Depth, ClientOptions: auth(o.Token), RefSpecs: []config.RefSpec{config.RefSpec(spec)}})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("fetching %s: %w", short(o.SHA), err)
	}
	wt, err := r.Worktree()
	if err != nil {
		return err
	}
	if err := wt.Checkout(&git.CheckoutOptions{Hash: plumbing.NewHash(o.SHA), Force: true}); err != nil {
		return fmt.Errorf("checking out %s: %w", short(o.SHA), err)
	}
	return nil
}

func short(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}
