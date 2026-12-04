package provider

import (
	"context"
	"errors"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

var scpLike = regexp.MustCompile(`^([A-Za-z0-9._-]+)@([A-Za-z0-9.-]+):(.+)$`)

// NormalizeGitURL validates a plain Git remote and returns the clone URL without userinfo plus
// the SSH username when the URL carried one ("git@host:o/r.git" → ssh://host/o/r.git, "git").
// Credentials never live in URLs (D2/D3): userinfo on http(s) is refused.
func NormalizeGitURL(raw string) (clone, user string, err error) {
	raw = strings.TrimSpace(raw)
	if m := scpLike.FindStringSubmatch(raw); m != nil && !strings.Contains(raw, "://") {
		return "ssh://" + m[2] + "/" + strings.TrimPrefix(m[3], "/"), m[1], nil
	}
	u, perr := url.Parse(raw)
	if perr != nil || u.Host == "" {
		return "", "", errors.New("remote.url.invalid: not a valid Git URL")
	}
	switch u.Scheme {
	case "http", "https":
		if u.User != nil {
			return "", "", errors.New("remote.url.userinfo: the URL must not contain credentials")
		}
	case "ssh":
		if _, has := u.User.Password(); has {
			return "", "", errors.New("remote.url.userinfo: the URL must not contain credentials")
		}
		if u.User != nil {
			user = u.User.Username()
			u.User = nil
		}
	default:
		return "", "", errors.New("remote.url.invalid: only https, http, ssh and scp-like URLs are supported")
	}
	return u.String(), user, nil
}

// plain is code-only: no metadata, no counts (D1).
type plain struct {
	cfg   Config
	clone string
}

func newPlain(cfg Config) (Provider, error) {
	c, _, err := NormalizeGitURL(cfg.WebURL)
	if err != nil {
		return nil, err
	}
	return &plain{cfg: cfg, clone: c}, nil
}

func (p *plain) Kind() string { return Git }

func (p *plain) Info(context.Context) (*Info, error) {
	name := strings.TrimSuffix(path.Base(strings.TrimSuffix(p.clone, "/")), ".git")
	return &Info{Name: name, CloneURL: p.clone}, nil
}

func (p *plain) Preview(ctx context.Context) (*Preview, error) {
	i, _ := p.Info(ctx)
	w := []string{"plain Git: only code is migrated (no Issues, Pull Requests, labels or Releases)"}
	if strings.HasPrefix(p.clone, "http://") {
		w = append(w, "the URL uses http: the transfer is not encrypted")
	}
	return &Preview{Info: *i, Counts: Counts{-1, -1, -1, -1, -1}, RateRemaining: -1, Warnings: w}, nil
}

func (p *plain) Labels(context.Context, func([]Label) error) error           { return ErrUnsupported }
func (p *plain) Milestones(context.Context, func([]Milestone) error) error   { return ErrUnsupported }
func (p *plain) Issues(context.Context, ListOpts, func([]Issue) error) error { return ErrUnsupported }
func (p *plain) Comments(context.Context, time.Time, func([]Comment) error) error {
	return ErrUnsupported
}
func (p *plain) ReviewComments(context.Context, time.Time, func([]ReviewComment) error) error {
	return ErrUnsupported
}
func (p *plain) Reviews(context.Context, int) ([]Review, error)         { return nil, ErrUnsupported }
func (p *plain) Releases(context.Context, func([]Release) error) error  { return ErrUnsupported }
func (p *plain) Download(context.Context, Asset) (io.ReadCloser, error) { return nil, ErrUnsupported }
