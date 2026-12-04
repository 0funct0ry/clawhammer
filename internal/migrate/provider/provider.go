// Package provider holds the read-only clients M18 migration and metadata sync use to read a
// remote Repository from GitHub, Gitea/Forgejo or a plain Git URL (D1). Only GET requests are
// ever sent. All traffic goes through the *http.Client given in Config, which the server builds
// from internal/netguard (SSRF, D2).
package provider

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Provider kinds.
const (
	GitHub  = "github"
	Gitea   = "gitea"
	Forgejo = "forgejo"
	Git     = "git"
)

// ErrUnsupported is returned for data a provider cannot supply (for example any metadata of a
// plain Git remote).
var ErrUnsupported = errors.New("not available for this provider")

// Config builds a Provider.
type Config struct {
	Kind     string
	WebURL   string // web URL of the Repository (clone URL for plain Git)
	Token    string // optional
	HTTP     *http.Client
	Clock    Clock
	MaxBody  int64 // JSON body cap, default 16 MiB
	PageSize int   // default 100
}

// User is the author of a remote object.
type User struct{ Login, ID, URL string }

// Info describes the source Repository.
type Info struct {
	Name, Description, DefaultBranch, CloneURL, WebURL string
	Private                                            bool
	SizeKB                                             int64
}

// Counts are the preview numbers (-1 = unknown).
type Counts struct{ Labels, Milestones, Issues, PullRequests, Releases int }

// Preview is the no-side-effect answer to "what would be imported".
type Preview struct {
	Info          Info
	Counts        Counts
	TokenLogin    string
	RateRemaining int // -1 unknown
	Warnings      []string
}

// Label, Milestone ... are provider-neutral records.
type Label struct{ Name, Color, Description string }

// Milestone is a remote milestone.
type Milestone struct {
	ID          int64
	Number      int
	Title       string
	Description string
	DueOn       *time.Time
	State       string // open|closed
}

// Pull holds the PR-only data of an Issue record.
type Pull struct {
	HeadRef, HeadSHA, BaseRef, BaseSHA, MergeBase, MergeSHA string
	HeadRepo                                                string // owner/name of the head Repository ("" when deleted)
	Fork                                                    bool   // head Repository differs from the base
	Draft, Merged                                           bool
	MergedAt                                                *time.Time
	MergedBy                                                string
}

// Issue is an Issue or a Pull Request (Pull != nil).
type Issue struct {
	ID                 int64
	Number             int
	Title, Body        string
	State, StateReason string // open|closed; completed|not_planned|""
	Author             User
	Labels             []string
	MilestoneNumber    int // provider milestone number/id key, 0 = none
	MilestoneID        int64
	Assignees          []string
	Locked             bool
	Created, Updated   time.Time
	Closed             *time.Time
	URL                string
	Pull               *Pull
}

// Comment is a conversation comment of an Issue or PR.
type Comment struct {
	ID               int64
	Number           int // Issue/PR number it belongs to
	Author           User
	Body             string
	Created, Updated time.Time
}

// ReviewComment is an inline comment.
type ReviewComment struct {
	ID, ReviewID, InReplyTo int64
	Number                  int
	Author                  User
	Path, Side, DiffHunk    string
	Line, StartLine         int
	CommitSHA, Body         string
	Created, Updated        time.Time
}

// Review is a submitted review (pending ones are skipped by the client).
type Review struct {
	ID          int64
	Number      int
	Author      User
	State       string // approved|changes_requested|commented|dismissed
	Body        string
	CommitSHA   string
	SubmittedAt time.Time
	Comments    []ReviewComment // filled by providers that list them per review (Gitea)
}

// Asset is a Release asset.
type Asset struct {
	ID          int64
	Name        string
	Size        int64
	ContentType string
	Downloads   int
	URL         string // download URL
	API         bool   // URL is an API URL needing Accept: application/octet-stream
}

// Release is a remote Release.
type Release struct {
	ID                 int64
	Tag, Target, Title string
	Notes              string
	Draft, Prerelease  bool
	Author             User
	Created, Published time.Time
	URL                string
	Assets             []Asset
}

// ListOpts selects what Issues lists.
type ListOpts struct {
	Since        time.Time
	Issues, Pull bool
}

// Provider reads one remote Repository.
type Provider interface {
	Kind() string
	Preview(ctx context.Context) (*Preview, error)
	Info(ctx context.Context) (*Info, error)
	Labels(ctx context.Context, fn func([]Label) error) error
	Milestones(ctx context.Context, fn func([]Milestone) error) error
	Issues(ctx context.Context, o ListOpts, fn func([]Issue) error) error
	Comments(ctx context.Context, since time.Time, fn func([]Comment) error) error
	ReviewComments(ctx context.Context, since time.Time, fn func([]ReviewComment) error) error
	Reviews(ctx context.Context, pr int) ([]Review, error)
	Releases(ctx context.Context, fn func([]Release) error) error
	Download(ctx context.Context, a Asset) (io.ReadCloser, error)
}

// New builds the provider for cfg.Kind.
func New(cfg Config) (Provider, error) {
	if cfg.MaxBody == 0 {
		cfg.MaxBody = 16 << 20
	}
	if cfg.PageSize == 0 {
		cfg.PageSize = 100
	}
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	if cfg.Kind == Git {
		return newPlain(cfg)
	}
	u, err := url.Parse(cfg.WebURL)
	if err != nil || u.Host == "" {
		return nil, errors.New("remote.url.invalid: not a valid URL")
	}
	if u.User != nil {
		return nil, errors.New("remote.url.userinfo: the URL must not contain credentials")
	}
	switch cfg.Kind {
	case GitHub:
		return newGitHub(cfg, u)
	case Gitea, Forgejo:
		return newGitea(cfg, u)
	}
	return nil, errors.New("remote.provider.unknown: unknown provider " + cfg.Kind)
}

// splitOwnerName extracts owner and name from /owner/name[.git].
func splitOwnerName(u *url.URL) (string, string, error) {
	p := strings.Trim(strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git"), "/")
	parts := strings.Split(p, "/")
	if len(parts) < 2 {
		return "", "", errors.New("remote.url.invalid: expected https://host/owner/name")
	}
	return parts[len(parts)-2], parts[len(parts)-1], nil
}
