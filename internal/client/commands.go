package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/mcp/bridge"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// RepoInfo is the Repository shape the CLI prints.
type RepoInfo struct {
	ID            string  `json:"id"`
	Owner         string  `json:"owner"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Visibility    string  `json:"visibility"`
	DefaultBranch string  `json:"default_branch"`
	Empty         bool    `json:"empty"`
	PushedAt      *string `json:"pushed_at"`
}

// RepoResponse is GET/POST /repos/... .
type RepoResponse struct {
	Repo  RepoInfo `json:"repo"`
	Clone struct {
		HTTP string `json:"http"`
		SSH  string `json:"ssh"`
	} `json:"clone"`
}

// Session is a resolved host plus an authenticated Client.
type Session struct {
	Base   string
	Entry  HostEntry
	Client *Client
	hosts  *Hosts
	path   string
}

// Connect loads hosts.toml and resolves the host. requireToken refuses to continue without
// saved credentials.
func Connect(hostFlag string, requireToken bool) (*Session, error) {
	path, err := HostsPath()
	if err != nil {
		return nil, err
	}
	h, err := LoadHosts(path)
	if err != nil {
		return nil, err
	}
	base, entry, err := h.Resolve(hostFlag)
	if err != nil {
		return nil, err
	}
	if env := strings.TrimSpace(os.Getenv("CLAWHAMMER_TOKEN")); env != "" {
		entry.Token = env // overrides the stored token for this process; never written back
	}
	if requireToken && entry.Token == "" {
		return nil, fmt.Errorf("not logged in to %s: run `clawhammer auth login --host %s`", base, base)
	}
	return &Session{Base: base, Entry: entry, Client: New(base, entry.Token), hosts: h, path: path}, nil
}

type whoami struct {
	User struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	} `json:"user"`
}

// Login verifies a token against the server and stores it in hosts.toml.
func Login(ctx context.Context, hostFlag, tok string, out io.Writer) error {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return errors.New("no token given: pass --token or pipe it on stdin")
	}
	path, err := HostsPath()
	if err != nil {
		return err
	}
	h, err := LoadHosts(path)
	if err != nil {
		return err
	}
	base, _, err := h.Resolve(hostFlag)
	if err != nil {
		return err
	}
	var me whoami
	if err := New(base, tok).Do(ctx, "GET", "/user", nil, &me); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}
	h.Hosts[base] = HostEntry{Token: tok, User: me.User.Username, GitProtocol: h.Hosts[base].GitProtocol}
	if h.Default == "" {
		h.Default = base
	}
	if err := h.Save(path); err != nil {
		return err
	}
	fmt.Fprintf(out, "Logged in to %s as %s\n", base, me.User.Username)
	return nil
}

// Status reports whether the saved token still works.
func Status(ctx context.Context, hostFlag string, out io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var me whoami
	if err := s.Client.Do(ctx, "GET", "/user", nil, &me); err != nil {
		return fmt.Errorf("the saved token for %s no longer works: %w", s.Base, err)
	}
	fmt.Fprintf(out, "Logged in to %s as %s\n", s.Base, me.User.Username)
	return nil
}

// Logout removes the saved token for the host.
func Logout(hostFlag string, out io.Writer) error {
	s, err := Connect(hostFlag, false)
	if err != nil {
		return err
	}
	delete(s.hosts.Hosts, s.Base)
	if s.hosts.Default == s.Base {
		s.hosts.Default = ""
	}
	if err := s.hosts.Save(s.path); err != nil {
		return err
	}
	fmt.Fprintf(out, "Logged out of %s\n", s.Base)
	return nil
}

// RepoCreateParams are the inputs of `repo create`.
type RepoCreateParams struct {
	Owner, Name, Description, Visibility, Gitignore, License string
	Readme                                                   bool
}

// RepoCreate creates a Repository and prints its clone URL.
func RepoCreate(ctx context.Context, hostFlag string, p RepoCreateParams, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var r RepoResponse
	body := map[string]any{"owner": p.Owner, "name": p.Name, "description": p.Description, "visibility": p.Visibility,
		"readme": p.Readme, "gitignore": p.Gitignore, "license": p.License}
	if err := s.Client.Do(ctx, "POST", "/repos", body, &r); err != nil {
		return err
	}
	return output.Print(w, o, r, func(w io.Writer) {
		fmt.Fprintf(w, "Created %s/%s (%s)\nclone: %s\n", r.Repo.Owner, r.Repo.Name, r.Repo.Visibility, r.Clone.HTTP)
	})
}

// RepoList lists an Owner's visible Repositories (default: yours).
func RepoList(ctx context.Context, hostFlag, owner string, limit int, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	path := "/repos"
	if owner != "" {
		path += "?owner=" + url.QueryEscape(owner)
	}
	var r struct {
		Repos []RepoInfo `json:"repos"`
	}
	if err := s.Client.Do(ctx, "GET", path, nil, &r); err != nil {
		return err
	}
	if limit > 0 && len(r.Repos) > limit {
		r.Repos = r.Repos[:limit]
	}
	return output.Print(w, o, r, func(w io.Writer) {
		rows := make([][]string, 0, len(r.Repos))
		for _, x := range r.Repos {
			pushed := "empty"
			if x.PushedAt != nil {
				pushed = *x.PushedAt
			}
			rows = append(rows, []string{x.Owner + "/" + x.Name, x.Visibility, pushed, x.Description})
		}
		output.Table(w, []string{"REPOSITORY", "VISIBILITY", "LAST PUSH", "DESCRIPTION"}, rows)
	})
}

// SplitRepo parses "owner/name".
func SplitRepo(s string) (owner, name string, err error) {
	a, b, ok := strings.Cut(strings.TrimSuffix(s, ".git"), "/")
	if !ok || a == "" || b == "" || strings.Contains(b, "/") {
		return "", "", fmt.Errorf("repository must be written owner/name, got %q", s)
	}
	return a, b, nil
}

func fetchRepo(ctx context.Context, s *Session, slug string) (*RepoResponse, error) {
	owner, name, err := SplitRepo(slug)
	if err != nil {
		return nil, err
	}
	var r RepoResponse
	if err := s.Client.Do(ctx, "GET", "/repos/"+url.PathEscape(owner)+"/"+url.PathEscape(name), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// RepoView prints a Repository's description, default branch and last push. With web it
// prints the browser URL instead: opening a browser would need to run a program, which the
// binary never does.
func RepoView(ctx context.Context, hostFlag, slug string, web bool, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, false)
	if err != nil {
		return err
	}
	r, err := fetchRepo(ctx, s, slug)
	if err != nil {
		return err
	}
	if web {
		_, err := fmt.Fprintln(w, strings.TrimSuffix(r.Clone.HTTP, ".git"))
		return err
	}
	return output.Print(w, o, r, func(w io.Writer) {
		pushed := "never"
		if r.Repo.PushedAt != nil {
			pushed = *r.Repo.PushedAt
		}
		fmt.Fprintf(w, "%s/%s  (%s)\n%s\ndefault branch: %s\nlast push:      %s\nclone:          %s\n",
			r.Repo.Owner, r.Repo.Name, r.Repo.Visibility, r.Repo.Description, r.Repo.DefaultBranch, pushed, r.Clone.HTTP)
	})
}

// RepoClone clones with the built-in engine (no git or ssh binary). It uses SSH when ssh is
// true or the host's git_protocol in hosts.toml is "ssh", and HTTP otherwise.
func RepoClone(ctx context.Context, hostFlag, slug, dir, branch string, depth int, ssh bool, w io.Writer) error {
	s, err := Connect(hostFlag, false)
	if err != nil {
		return err
	}
	r, err := fetchRepo(ctx, s, slug)
	if err != nil {
		return err
	}
	if dir == "" {
		dir = r.Repo.Name
	}
	opts := gclient.CloneOptions{Dir: dir, Branch: branch, Depth: depth, Out: io.Discard}
	if ssh || s.Entry.GitProtocol == "ssh" {
		if r.Clone.SSH == "" {
			return errors.New("this server does not offer SSH (ssh.enabled is false); clone over HTTP instead")
		}
		auth, err := s.sshAuth(r.Clone.SSH, w)
		if err != nil {
			return err
		}
		opts.URL, opts.SSH = r.Clone.SSH, auth
	} else {
		// Use the host the user connected to, not the server's configured public URL (they can differ behind proxies).
		opts.URL, opts.Token = s.Base+"/"+r.Repo.Owner+"/"+r.Repo.Name+".git", s.Entry.Token
	}
	fmt.Fprintf(w, "Cloning into '%s'...\n", dir)
	return gclient.Clone(ctx, opts)
}

// RunMCPBridge connects to the saved host and relays MCP between stdio and the server.
func RunMCPBridge(ctx context.Context, hostFlag string, toolsets []string, readOnly bool, in io.Reader, out, errOut io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	return bridge.Run(ctx, bridge.Config{Base: s.Base, Token: s.Entry.Token, Toolsets: toolsets, ReadOnly: readOnly,
		AllowInsecure: s.Entry.AllowHTTP, In: in, Out: out, Err: errOut})
}
