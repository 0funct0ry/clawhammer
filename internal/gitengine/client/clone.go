// Package client is the Git client side of the built-in engine (SPEC §7.2): clone and
// fetch over HTTP using go-git's transports. It never runs a git binary; it is used by
// `clawhammer repo clone` and, later, Runner checkout, Mirrors and migration.
package client

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	githttp "github.com/go-git/go-git/v6/plumbing/transport/http"
)

// CloneOptions configure Clone.
type CloneOptions struct {
	URL    string
	Dir    string
	Token  string // Personal Access Token, sent as the HTTP Basic password
	Branch string // optional: clone only this branch
	Depth  int    // optional: shallow clone depth
	Out    io.Writer
}

// Clone clones a Repository into Dir (which must not exist or be empty).
func Clone(ctx context.Context, o CloneOptions) error {
	// Only HTTP(S) is supported here: go-git's file:// and ssh:// transports can spawn
	// local programs, which clawhammer never does (SPEC §7.5).
	if !strings.HasPrefix(o.URL, "http://") && !strings.HasPrefix(o.URL, "https://") {
		return fmt.Errorf("unsupported clone URL %q: only http(s) is available (SSH arrives in a later milestone)", o.URL)
	}
	if fi, err := os.Stat(o.Dir); err == nil && fi.IsDir() {
		if ents, _ := os.ReadDir(o.Dir); len(ents) > 0 {
			return fmt.Errorf("destination path %q already exists and is not empty", o.Dir)
		}
	}
	opts := &git.CloneOptions{URL: o.URL, Depth: o.Depth, Progress: o.Out}
	if o.Token != "" {
		opts.ClientOptions = []client.Option{client.WithHTTPAuth(&githttp.BasicAuth{Username: "clawhammer", Password: o.Token})}
	}
	if o.Branch != "" {
		opts.ReferenceName = plumbing.NewBranchReferenceName(o.Branch)
		opts.SingleBranch = true
	}
	_, err := git.PlainCloneContext(ctx, o.Dir, opts)
	if err != nil && err.Error() == "remote repository is empty" {
		return nil // an empty Repository clones to an empty working copy, like git does
	}
	return err
}
