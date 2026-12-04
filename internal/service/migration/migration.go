// Package migration is the guided import of a remote Repository (M18): validation, the queue and
// the worker that runs the git phase, the metadata engine and the finish step. Historical content
// is imported silently (D8): only migration.* and one repo.created Event are emitted.
package migration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/migrate/engine"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/netguard"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Config holds the migrations.* and mirrors.max_fetch_size settings.
type Config struct {
	Enabled       bool
	MaxConcurrent int
	MaxPerUser    int
	MaxDuration   time.Duration
	MaxFetchSize  int64
	AllowPrivate  bool
}

// RepoOps is what the migration needs from the Repository service.
type RepoOps interface {
	IndexTips(ctx context.Context, r *domain.Repo, tips []string) error
	PipelineReindex(ctx context.Context, r *domain.Repo)
}

// ReleaseImporter stores imported Releases and their assets (the release service).
type ReleaseImporter interface {
	Import(ctx context.Context, r *domain.Repo, in store.ImportedRelease) (id string, created bool, err error)
	ImportAsset(ctx context.Context, r *domain.Repo, tag, name, contentType string, size int64, body io.Reader, uploaderID string) error
}

// Service runs migrations.
type Service struct {
	Store   *store.Store
	Access  *access.Service
	Engine  *gitengine.Engine
	Secrets *secrets.Service
	Repos   RepoOps
	Cfg     Config
	Now     func() time.Time
	Log     *slog.Logger
	// OnFinish is called after a migration completed or failed (notifications).
	OnFinish func(ctx context.Context, m *store.MigrationRow)
	// AfterImport runs once the import succeeded, before the Repository becomes visible (pull Mirror setup).
	AfterImport func(ctx context.Context, m *store.MigrationRow, r *domain.Repo) error
	// Releases imports Releases and assets; nil skips them with a warning.
	Releases ReleaseImporter
	// NewProvider builds the remote client; replaceable in tests.
	NewProvider func(provider.Config) (provider.Provider, error)

	wake    chan struct{}
	mu      sync.Mutex
	cancels map[string]context.CancelFunc
	running int
}

// New returns a Service with defaults.
func New(st *store.Store, a *access.Service, e *gitengine.Engine, sec *secrets.Service, r RepoOps, cfg Config, log *slog.Logger) *Service {
	return &Service{Store: st, Access: a, Engine: e, Secrets: sec, Repos: r, Cfg: cfg, Now: time.Now, Log: log, NewProvider: provider.New,
		wake: make(chan struct{}, 1), cancels: map[string]context.CancelFunc{}}
}

func (s *Service) guard() *netguard.Guard { return &netguard.Guard{AllowPrivate: s.Cfg.AllowPrivate} }

func (s *Service) kick() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func invalid(code, msg string) error { return domain.Err(domain.ErrInvalid, code, msg) }

// PreviewParams are the wizard's source fields.
type PreviewParams struct{ Provider, URL, Token string }

func (s *Service) source(ctx context.Context, p PreviewParams) (provider.Provider, error) {
	if s.guard() == nil || !s.Cfg.Enabled {
		return nil, domain.Err(domain.ErrNotFound, "migration.disabled", "migration is turned off")
	}
	web := p.URL
	if p.Provider == provider.Git {
		c, _, err := provider.NormalizeGitURL(p.URL)
		if err != nil {
			return nil, ruleErr(err)
		}
		web = c
	}
	if err := s.checkRemote(ctx, web, p.Provider == provider.Git); err != nil {
		return nil, err
	}
	g := s.guard()
	pr, err := s.NewProvider(provider.Config{Kind: p.Provider, WebURL: p.URL, Token: p.Token, HTTP: g.Client(30*time.Second, 3)})
	if err != nil {
		return nil, ruleErr(err)
	}
	return pr, nil
}

// ruleErr turns "code: message" errors from the provider package into rule-coded errors.
func ruleErr(err error) error {
	if i := strings.Index(err.Error(), ": "); i > 0 && strings.Contains(err.Error()[:i], ".") {
		return invalid(err.Error()[:i], err.Error()[i+2:])
	}
	return invalid("remote.url.invalid", err.Error())
}

// checkRemote refuses private addresses (D2) at form validation; the transport re-checks every connection.
func (s *Service) checkRemote(ctx context.Context, raw string, git bool) error {
	g := s.guard()
	if strings.HasPrefix(raw, "ssh://") {
		host := strings.TrimPrefix(raw, "ssh://")
		host = strings.SplitN(host, "/", 2)[0]
		host = strings.SplitN(host, ":", 2)[0]
		if _, err := g.Resolve(ctx, host); err != nil {
			return invalid("remote.url.private", err.Error())
		}
		return nil
	}
	if err := g.ValidateURL(ctx, raw); err != nil {
		if strings.Contains(err.Error(), "credentials") {
			return invalid("remote.url.userinfo", err.Error())
		}
		return invalid("remote.url.private", err.Error())
	}
	return nil
}

// Preview reads the source without side effects.
func (s *Service) Preview(ctx context.Context, actor *store.UserRow, p PreviewParams) (*provider.Preview, error) {
	if actor == nil {
		return nil, domain.Err(domain.ErrDenied, "auth.required", "sign in to migrate a Repository")
	}
	src, err := s.source(ctx, p)
	if err != nil {
		return nil, err
	}
	pv, err := src.Preview(ctx)
	if err != nil {
		return nil, sourceErr(err, p.Token)
	}
	return pv, nil
}

func sourceErr(err error, token string) error {
	var se *provider.StatusError
	switch {
	case errors.As(err, &se) && (se.Code == 401 || se.Code == 403):
		return domain.Err(domain.ErrDenied, "remote.auth", "the source refused the credentials (HTTP "+strconv.Itoa(se.Code)+")")
	case errors.As(err, &se) && se.Code == 404:
		return domain.Err(domain.ErrNotFound, "remote.not_found", "the source Repository was not found (or the token cannot see it)")
	}
	return domain.Err(domain.ErrUnavailable, "remote.unreachable", scrub(err.Error(), token))
}

func scrub(s, token string) string {
	if token != "" {
		s = strings.ReplaceAll(s, token, "***")
	}
	if len(s) > 2048 {
		s = s[:2048]
	}
	return s
}

// StartParams is the wizard's content.
type StartParams struct {
	PreviewParams
	Username     string
	Owner, Name  string
	Description  string
	Visibility   string
	Items        []string
	AsMirror     bool
	Interval     int
	SyncMetadata bool
	Authors      map[string]string // remote login → local username
}

var allItems = map[string]bool{engine.ItemLabels: true, engine.ItemMilestones: true, engine.ItemIssues: true, engine.ItemPulls: true,
	engine.ItemComments: true, engine.ItemReviews: true, "releases": true}

// Start validates, creates the (hidden) Repository and queues the migration.
func (s *Service) Start(ctx context.Context, actor *store.UserRow, p StartParams) (*store.MigrationRow, *domain.Repo, error) {
	if actor == nil {
		return nil, nil, domain.Err(domain.ErrDenied, "auth.required", "sign in to migrate a Repository")
	}
	src, err := s.source(ctx, p.PreviewParams)
	if err != nil {
		return nil, nil, err
	}
	q := s.Store.Q()
	if n, err := q.CountActiveMigrations(ctx, actor.ID); err != nil {
		return nil, nil, err
	} else if s.Cfg.MaxPerUser > 0 && n >= s.Cfg.MaxPerUser {
		return nil, nil, domain.Err(domain.ErrConflict, "migration.limit", fmt.Sprintf("at most %d migrations may be queued or running per user", s.Cfg.MaxPerUser))
	}
	items := map[string]bool{}
	for _, it := range p.Items {
		if !allItems[it] {
			return nil, nil, invalid("migration.item", "unknown item "+it)
		}
		items[it] = true
	}
	if p.Provider == provider.Git && len(items) > 0 {
		return nil, nil, invalid("migration.item", "plain Git migrates code only")
	}
	if items[engine.ItemPulls] && !items[engine.ItemIssues] {
		return nil, nil, invalid("migration.item", "Pull Requests need Issues (they share numbers)")
	}
	info, err := src.Info(ctx)
	if err != nil {
		return nil, nil, sourceErr(err, p.Token)
	}
	name := p.Name
	if name == "" {
		name = info.Name
	}
	if err := domain.ValidateRepoName(name); err != nil {
		return nil, nil, err
	}
	ownerKind, ownerID, ownerSlug, org, err := s.owner(ctx, actor, p.Owner)
	if err != nil {
		return nil, nil, err
	}
	vis := p.Visibility
	if vis == "" {
		vis = domain.VisPrivate
	}
	if vis != domain.VisPrivate && vis != domain.VisPublic && vis != domain.VisInternal {
		return nil, nil, invalid("repo.visibility", "visibility must be public, internal or private")
	}
	authors, err := s.resolveAuthors(ctx, actor, org, p.Authors)
	if err != nil {
		return nil, nil, err
	}
	if p.Interval != 0 && p.Interval < int(minInterval.Seconds()) {
		return nil, nil, invalid("mirror.interval_too_short", "the interval must be at least 10 minutes")
	}
	branch := info.DefaultBranch
	if branch == "" {
		branch = "main"
	}
	now := s.Now()
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: ownerKind, OwnerID: ownerID, Name: name, Description: strings.TrimSpace(firstNonEmpty(p.Description, info.Description)),
		Visibility: vis, DefaultBranch: branch}
	m := &store.MigrationRow{ID: domain.NewID(), RequestedBy: actor.ID, OwnerKind: ownerKind, OwnerID: ownerID, RepoID: r.ID, Provider: p.Provider,
		SourceURL: p.URL, AsMirror: p.AsMirror, SyncMetadata: p.SyncMetadata, MirrorInterval: p.Interval, Visibility: vis, CreatedAt: now}
	itemList := make([]string, 0, len(items))
	for k := range items {
		itemList = append(itemList, k)
	}
	b, _ := json.Marshal(itemList)
	m.Items = string(b)
	if p.Token != "" || p.Username != "" {
		m.CredentialSecretID = secretName(m.ID)
	}
	m.SourceOwner, m.SourceName = ownerNameOf(p.URL)
	if p.Token != "" && items[engine.ItemIssues] {
		if pv, err := src.Preview(ctx); err == nil {
			m.TokenLogin = pv.TokenLogin
			if pv.TokenLogin != "" {
				if _, set := authors[strings.ToLower(pv.TokenLogin)]; !set {
					authors[strings.ToLower(pv.TokenLogin)] = actor.ID // the token proves control of that account
				}
			}
		}
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.CreateRepo(ctx, r, now); err != nil {
			return err
		}
		if err := q.DeleteRepoRedirect(ctx, ownerSlug, r.Name); err != nil {
			return err
		}
		if err := q.SetRepoMigrationState(ctx, r.ID, "migrating"); err != nil {
			return err
		}
		if err := q.InsertMigration(ctx, m); err != nil {
			return err
		}
		for login, id := range authors {
			if err := q.SetMigrationAuthor(ctx, m.ID, login, id); err != nil {
				return err
			}
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "migration.create", Subject: ownerSlug + "/" + r.Name}, now)
	}); err != nil {
		return nil, nil, err
	}
	fail := func(err error) (*store.MigrationRow, *domain.Repo, error) {
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteRepoHard(ctx, r.ID) })
		return nil, nil, err
	}
	if err := s.Engine.Init(r.OwnerID, r.ID, branch); err != nil {
		return fail(err)
	}
	if m.CredentialSecretID != "" {
		val := p.Token
		if val == "" {
			val = "-"
		}
		if _, err := s.Secrets.PutSecretPurpose(ctx, actor.ID, s.scope(r, ownerSlug), m.CredentialSecretID, val, "mirror"); err != nil {
			_ = s.Engine.Remove(r.OwnerID, r.ID)
			return fail(err)
		}
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.SetMigrationUsername(ctx, m.ID, p.Username) })
	}
	s.kick()
	r, _ = q.RepoByID(ctx, r.ID)
	return m, r, nil
}

const minInterval = 10 * time.Minute

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func ownerNameOf(raw string) (string, string) {
	raw = strings.TrimSuffix(strings.TrimSuffix(raw, "/"), ".git")
	parts := strings.Split(raw, "/")
	if len(parts) < 2 {
		return "", ""
	}
	return parts[len(parts)-2], parts[len(parts)-1]
}

func secretName(id string) string {
	var b strings.Builder
	b.WriteString("MIGRATION_")
	for _, c := range strings.ToUpper(id) {
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		}
	}
	n := b.String()
	if len(n) > 40 {
		n = n[:40]
	}
	return n
}

func (s *Service) scope(r *domain.Repo, slug string) secrets.Scope {
	return secrets.Scope{Kind: store.ScopeRepo, ID: r.ID, Label: slug + "/" + r.Name}
}

func (s *Service) owner(ctx context.Context, actor *store.UserRow, owner string) (kind, id, slug string, org *domain.Org, err error) {
	owner = strings.ToLower(strings.TrimSpace(owner))
	if owner == "" || owner == actor.Username {
		return domain.OwnerUser, actor.ID, actor.Username, nil, nil
	}
	o, e := s.Store.Q().OrgBySlug(ctx, owner)
	if e != nil || !s.Access.CanCreate(ctx, actor, o) {
		return "", "", "", nil, domain.Err(domain.ErrDenied, "repo.owner_denied", "you cannot create Repositories in that account")
	}
	return domain.OwnerOrg, o.ID, o.Slug, o, nil
}

// resolveAuthors applies the D7 mapping rules: a non-admin may map only to themselves, an
// Organization owner to members of the target Organization, a site admin to anyone. There is never
// an automatic match by equal slug.
func (s *Service) resolveAuthors(ctx context.Context, actor *store.UserRow, org *domain.Org, in map[string]string) (map[string]string, error) {
	out := map[string]string{}
	q := s.Store.Q()
	for login, local := range in {
		login, local = strings.ToLower(strings.TrimSpace(login)), strings.ToLower(strings.TrimSpace(local))
		u, err := q.UserByUsername(ctx, local)
		if err != nil {
			return nil, invalid("migration.map.user", "no such user: "+local)
		}
		switch {
		case actor.IsSiteAdmin, u.ID == actor.ID:
		case org != nil && s.isOrgOwner(ctx, org, actor) && s.isMember(ctx, org, u.ID):
		default:
			return nil, domain.Err(domain.ErrDenied, "migration.map.denied", "you may map "+login+" only to yourself"+orgHint(org))
		}
		out[login] = u.ID
	}
	return out, nil
}

func orgHint(org *domain.Org) string {
	if org != nil {
		return " or to members of " + org.Slug
	}
	return ""
}

func (s *Service) isOrgOwner(ctx context.Context, org *domain.Org, u *store.UserRow) bool {
	role, err := s.Store.Q().OrgRole(ctx, org.ID, u.ID)
	return err == nil && role == domain.OrgOwner
}

func (s *Service) isMember(ctx context.Context, org *domain.Org, uid string) bool {
	role, err := s.Store.Q().OrgRole(ctx, org.ID, uid)
	return err == nil && role != ""
}
