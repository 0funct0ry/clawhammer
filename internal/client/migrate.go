package client

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// MigrateInput is the content of `repo migrate`.
type MigrateInput struct {
	Provider, URL, Token, Username string
	Owner, Name, Description       string
	Private                        bool
	Items                          []string
	Authors                        map[string]string
	Mirror                         bool
	Interval                       time.Duration
}

// MigrationInfo mirrors a migration of the REST API (the credential is never returned).
type MigrationInfo struct {
	ID         string `json:"id"`
	Provider   string `json:"provider"`
	SourceURL  string `json:"source_url"`
	Status     string `json:"status"`
	Phase      string `json:"phase"`
	Error      string `json:"error"`
	Warnings   int    `json:"warning_count"`
	AsMirror   bool   `json:"as_mirror"`
	TokenLogin string `json:"token_login"`
	Repo       struct {
		Owner string `json:"owner"`
		Name  string `json:"name"`
	} `json:"repo"`
}

func (m MigrationInfo) done() bool {
	return m.Status == "completed" || m.Status == "failed" || m.Status == "cancelled"
}

func (m MigrationInfo) line() string {
	s := fmt.Sprintf("%s  %s", m.ID, m.Status)
	if m.Phase != "" && !m.done() {
		s += " (" + m.Phase + ")"
	}
	if m.Error != "" {
		s += ": " + m.Error
	}
	return s
}

// MigratePreview prints what a migration would import, without side effects.
func MigratePreview(ctx context.Context, hostFlag string, in MigrateInput, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var p struct {
		Name          string   `json:"name"`
		DefaultBranch string   `json:"default_branch"`
		Private       bool     `json:"private"`
		SizeKB        int64    `json:"size_kb"`
		TokenLogin    string   `json:"token_login"`
		Warnings      []string `json:"warnings"`
		Counts        struct {
			Labels, Milestones, Issues, PullRequests, Releases int
		} `json:"counts"`
	}
	body := map[string]any{"provider": in.Provider, "url": in.URL, "token": in.Token, "username": in.Username}
	if err := s.Client.Do(ctx, "POST", "/migrations/preview", body, &p); err != nil {
		return err
	}
	return output.Print(w, o, p, func(w io.Writer) {
		fmt.Fprintf(w, "Source:        %s (default branch %s, private: %t)\n", p.Name, p.DefaultBranch, p.Private)
		c := p.Counts
		fmt.Fprintf(w, "Would import:  %d labels, %d milestones, %d issues, %d pull requests, %d releases (-1 = unknown)\n", c.Labels, c.Milestones, c.Issues, c.PullRequests, c.Releases)
		for _, x := range p.Warnings {
			fmt.Fprintf(w, "Warning:       %s\n", x)
		}
	})
}

// Migrate starts a migration; with wait it follows it to the end and fails when it failed.
func Migrate(ctx context.Context, hostFlag string, in MigrateInput, wait bool, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	vis := "public"
	if in.Private {
		vis = "private"
	}
	body := map[string]any{"provider": in.Provider, "url": in.URL, "token": in.Token, "username": in.Username, "owner": in.Owner, "name": in.Name,
		"description": in.Description, "visibility": vis, "items": in.Items, "authors": in.Authors, "as_mirror": in.Mirror, "interval": int(in.Interval.Seconds())}
	var m MigrationInfo
	if err := s.Client.Do(ctx, "POST", "/migrations", body, &m); err != nil {
		return err
	}
	if !wait {
		return output.Print(w, o, m, func(w io.Writer) {
			fmt.Fprintf(w, "Migration %s started into %s/%s\n", m.ID, m.Repo.Owner, m.Repo.Name)
		})
	}
	last := ""
	for {
		if err := s.Client.Do(ctx, "GET", "/migrations/"+esc(m.ID), nil, &m); err != nil {
			return err
		}
		if l := m.line(); l != last && !o.JSON && o.JQ == "" {
			fmt.Fprintln(w, l)
			last = l
		}
		if m.done() {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	if o.JSON || o.JQ != "" {
		_ = output.Print(w, o, m, func(io.Writer) {})
	}
	if m.Status != "completed" {
		return fmt.Errorf("migration %s %s: %s", m.ID, m.Status, m.Error)
	}
	return nil
}

// MigrateStatus prints one migration (by id) or the migration of a Repository (owner/name).
func MigrateStatus(ctx context.Context, hostFlag, ref string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	path := "/migrations/" + esc(ref)
	if strings.Contains(ref, "/") {
		ow, n, err := SplitRepo(ref)
		if err != nil {
			return err
		}
		path = "/repos/" + esc(ow) + "/" + esc(n) + "/migration"
	}
	var m MigrationInfo
	if err := s.Client.Do(ctx, "GET", path, nil, &m); err != nil {
		return err
	}
	return output.Print(w, o, m, func(w io.Writer) {
		fmt.Fprintln(w, m.line())
		if m.Warnings > 0 {
			fmt.Fprintf(w, "%d warnings\n", m.Warnings)
		}
	})
}

// MigrateCancel cancels a migration; with deleteRepo the half-imported Repository is removed too.
func MigrateCancel(ctx context.Context, hostFlag, id string, deleteRepo bool, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "POST", "/migrations/"+esc(id)+"/cancel", map[string]any{"delete_repo": deleteRepo}, nil); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Migration %s cancelled\n", id)
	return err
}
