// Package mirror manages pull and push Mirrors (M18): creation, the read-only state of a pull
// Mirror, conversion to a regular Repository and the sync itself. Credentials are Repository
// Secrets with purpose "mirror"; they never appear in URLs, logs, Events or API objects.
package mirror

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/netguard"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Config holds the mirrors.* settings.
type Config struct {
	MaxConcurrent int
	MaxFetchSize  int64
	MinInterval   time.Duration
	AllowPrivate  bool
	SelfURL       string // this server's base URL, to refuse self-targets
}

// RepoOps is what Mirrors need from the Repository service.
type RepoOps interface {
	IndexTips(ctx context.Context, r *domain.Repo, tips []string) error
	RecordRefs(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command)
	PipelineReindex(ctx context.Context, r *domain.Repo)
}

// Service manages Mirrors.
type Service struct {
	Store   *store.Store
	Access  *access.Service
	Engine  *gitengine.Engine
	Secrets *secrets.Service
	Repos   RepoOps
	Cfg     Config
	Now     func() time.Time
	Log     *slog.Logger
	// OnFailed runs after a Mirror's third consecutive failure (the mirror_failed notification).
	OnFailed func(ctx context.Context, m *store.MirrorRow, r *domain.Repo)
	// TickEvery and Debounce override the scheduler's 30 s defaults (tests).
	TickEvery, Debounce time.Duration
	// NewProvider builds the source's API client for metadata sync (nil = provider.New).
	NewProvider func(provider.Config) (provider.Provider, error)

	sched sched
}

// New returns a Service.
func New(st *store.Store, a *access.Service, e *gitengine.Engine, sec *secrets.Service, r RepoOps, cfg Config, log *slog.Logger) *Service {
	return &Service{Store: st, Access: a, Engine: e, Secrets: sec, Repos: r, Cfg: cfg, Now: time.Now, Log: log, sched: sched{hosts: map[string]bool{}}}
}

func (s *Service) guard() *netguard.Guard { return &netguard.Guard{AllowPrivate: s.Cfg.AllowPrivate} }

func invalid(code, msg string) error { return domain.Err(domain.ErrInvalid, code, msg) }

// CreateParams are the "Add mirror" dialog's fields. Interval is seconds (nil = default 8 h,
// 0 = manual or push-driven only).
type CreateParams struct {
	Direction, Provider, URL, Username, Token string
	Interval                                  *int
	SyncOnPush, Prune                         *bool
	SyncMetadata, TriggerPipelines            bool
	// Confirm acknowledges that a push Mirror writes to the remote (and may delete refs there).
	Confirm bool
}

const defaultInterval = 8 * 3600

func (s *Service) admin(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if actor == nil || !s.Access.Can(ctx, actor, r, access.Admin) {
		return domain.Err(domain.ErrDenied, "mirror.admin_required", "you need admin access to this Repository to manage Mirrors")
	}
	return nil
}

func scope(r *domain.Repo) secrets.Scope {
	return secrets.Scope{Kind: store.ScopeRepo, ID: r.ID, Label: r.Owner + "/" + r.Name}
}

func secretName(id string) string {
	var b strings.Builder
	b.WriteString("MIRROR_")
	for _, c := range strings.ToUpper(id) {
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		}
	}
	if b.Len() > 40 {
		return b.String()[:40]
	}
	return b.String()
}

// normalize gives host/path (lower case, no scheme, userinfo or .git) for comparing remotes.
func normalize(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return strings.ToLower(raw)
	}
	return strings.ToLower(u.Hostname() + strings.TrimSuffix(strings.TrimSuffix(u.Path, "/"), ".git"))
}

// Create adds a pull or push Mirror to r. A push Mirror over ssh:// gets a generated Ed25519 key:
// its public half is on the returned row, the private half is the Mirror's Secret.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, r *domain.Repo, p CreateParams) (*store.MirrorRow, error) {
	if err := s.admin(ctx, actor, r); err != nil {
		return nil, err
	}
	switch p.Direction {
	case store.MirrorPull:
	case store.MirrorPush:
		if !p.Confirm {
			return nil, invalid("mirror.confirm_required", "a push Mirror writes to the remote and may delete refs there: confirm it")
		}
	default:
		return nil, invalid("mirror.direction", "direction must be pull or push")
	}
	if p.Provider == "" {
		p.Provider = provider.Git
	}
	if p.Provider != provider.Git && p.Provider != provider.GitHub && p.Provider != provider.Gitea && p.Provider != provider.Forgejo {
		return nil, invalid("remote.provider.unknown", "unknown provider "+p.Provider)
	}
	if p.SyncMetadata && (p.Direction != store.MirrorPull || p.Provider == provider.Git) {
		return nil, domain.Err(domain.ErrConflict, "mirror.metadata_unavailable", "metadata sync needs a pull Mirror of a GitHub, Gitea or Forgejo Repository")
	}
	if p.TriggerPipelines && p.Direction != store.MirrorPull {
		return nil, invalid("mirror.trigger_invalid", "only a pull Mirror can trigger Pipelines")
	}
	clone, user := p.URL, p.Username
	if p.Provider == provider.Git {
		c, u, err := provider.NormalizeGitURL(p.URL)
		if err != nil {
			return nil, ruleErr(err)
		}
		clone = c
		if user == "" {
			user = u
		}
	} else if _, err := provider.New(provider.Config{Kind: p.Provider, WebURL: p.URL}); err != nil {
		return nil, ruleErr(err)
	}
	isSSH := strings.HasPrefix(clone, "ssh://")
	if isSSH && p.Direction == store.MirrorPull {
		return nil, invalid("mirror.ssh_unavailable", "pull Mirrors use an https:// URL; ssh:// is for push Mirrors")
	}
	if s.Cfg.SelfURL != "" && normalize(clone) == normalize(s.Cfg.SelfURL+"/"+r.Owner+"/"+r.Name) {
		return nil, invalid("mirror.self_target", "a Mirror cannot target its own Repository")
	}
	if err := s.validateRemote(ctx, clone); err != nil {
		code := "remote.url.private"
		if strings.Contains(err.Error(), "credentials") {
			code = "remote.url.userinfo"
		}
		return nil, invalid(code, err.Error())
	}
	iv := defaultInterval
	if p.Interval != nil {
		iv = *p.Interval
	}
	if iv != 0 && time.Duration(iv)*time.Second < s.Cfg.MinInterval {
		return nil, invalid("mirror.interval_too_short", "the interval must be at least "+s.Cfg.MinInterval.String())
	}
	q := s.Store.Q()
	pull, _ := q.PullMirrorOfRepo(ctx, r.ID)
	if p.Direction == store.MirrorPull {
		if pull != nil {
			return nil, domain.Err(domain.ErrConflict, "mirror.exists", "the Repository already has a pull Mirror")
		}
		if has, err := q.RepoHasIssues(ctx, r.ID); err != nil {
			return nil, err
		} else if !r.Empty || has {
			return nil, domain.Err(domain.ErrConflict, "mirror.repo_not_empty", "a pull Mirror needs an empty Repository (no commits, Issues or Pull Requests)")
		}
	} else if pull != nil && normalize(pull.RemoteURL) == normalize(clone) {
		// Pushing back to where this Repository is pulled from would overwrite the source.
		return nil, invalid("mirror.push_to_source", "a push Mirror cannot target the pull Mirror's own source")
	}
	now := s.Now()
	m := &store.MirrorRow{ID: domain.NewID(), RepoID: r.ID, Direction: p.Direction, Provider: p.Provider, RemoteURL: clone, Username: user, Enabled: true,
		Interval: iv, SyncOnPush: true, Prune: p.Direction == store.MirrorPull, CreatedBy: actor.ID, CreatedAt: now, UpdatedAt: now}
	if p.SyncOnPush != nil {
		m.SyncOnPush = *p.SyncOnPush
	}
	if p.Prune != nil {
		m.Prune = *p.Prune
	}
	secret := p.Token
	if isSSH {
		priv, pub, err := genKey("clawhammer-mirror-" + r.Name)
		if err != nil {
			return nil, err
		}
		secret, m.PublicKey = priv, pub
	}
	m.SourceOwner, m.SourceName = ownerName(p.URL)
	first := now
	m.NextSyncAt = &first // the first sync starts at once
	if secret != "" {
		m.CredentialSecretID = secretName(m.ID)
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.InsertMirror(ctx, m); err != nil {
			return err
		}
		if m.Direction == store.MirrorPull {
			if err := q.SetRepoIsMirror(ctx, r.ID, true); err != nil {
				return err
			}
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "mirror.create", Subject: r.Owner + "/" + r.Name}, now)
	}); err != nil {
		return nil, err
	}
	if secret != "" {
		if _, err := s.Secrets.PutSecretPurpose(ctx, actor.ID, scope(r), m.CredentialSecretID, secret, "mirror"); err != nil {
			_ = s.Store.Tx(ctx, func(q *store.Q) error {
				if m.Direction == store.MirrorPull {
					_ = q.SetRepoIsMirror(ctx, r.ID, false)
				}
				return q.DeleteMirror(ctx, m.ID)
			})
			return nil, err
		}
	}
	return m, nil
}

// validateRemote applies the SSRF guard to the remote: http(s) URLs fully, ssh:// URLs by the
// addresses their host resolves to.
func (s *Service) validateRemote(ctx context.Context, raw string) error {
	if !strings.HasPrefix(raw, "ssh://") {
		return s.guard().ValidateURL(ctx, raw)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return errors.New("not a valid URL")
	}
	if u.User != nil {
		return errors.New("URL must not contain credentials")
	}
	_, err = s.guard().Resolve(ctx, u.Hostname())
	return err
}

// Retrust forgets a push Mirror's pinned SSH host key and syncs again at once: the next
// connection pins whatever key the server presents (use it after a legitimate key change).
func (s *Service) Retrust(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) (*store.MirrorRow, error) {
	m, err := s.Get(ctx, actor, r, id)
	if err != nil {
		return nil, err
	}
	if m.Direction != store.MirrorPush || !strings.HasPrefix(m.RemoteURL, "ssh://") {
		return nil, domain.Err(domain.ErrConflict, "mirror.not_ssh", "only an SSH push Mirror has a host key")
	}
	now := s.Now()
	m.SSHHostKey, m.NextSyncAt = "", &now
	return m, s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateMirrorConfig(ctx, m, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "mirror.retrust", Subject: m.ID}, now)
	})
}

func ownerName(raw string) (string, string) {
	parts := strings.Split(strings.TrimSuffix(strings.TrimSuffix(raw, "/"), ".git"), "/")
	if len(parts) < 2 {
		return "", ""
	}
	return parts[len(parts)-2], parts[len(parts)-1]
}

func ruleErr(err error) error {
	if i := strings.Index(err.Error(), ": "); i > 0 && strings.Contains(err.Error()[:i], ".") {
		return invalid(err.Error()[:i], err.Error()[i+2:])
	}
	return invalid("remote.url.invalid", err.Error())
}

// Get returns a Mirror of r.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) (*store.MirrorRow, error) {
	if err := s.admin(ctx, actor, r); err != nil {
		return nil, err
	}
	m, err := s.Store.Q().MirrorByID(ctx, id)
	if err != nil || m.RepoID != r.ID {
		return nil, domain.Err(domain.ErrNotFound, "mirror.not_found", "mirror not found")
	}
	return m, nil
}

// List lists r's Mirrors.
func (s *Service) List(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]*store.MirrorRow, error) {
	if err := s.admin(ctx, actor, r); err != nil {
		return nil, err
	}
	return s.Store.Q().MirrorsOfRepo(ctx, r.ID)
}

// SetEnabled enables or disables syncing without deleting the Mirror.
func (s *Service) SetEnabled(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string, on bool) (*store.MirrorRow, error) {
	m, err := s.Get(ctx, actor, r, id)
	if err != nil {
		return nil, err
	}
	m.Enabled = on
	if on && m.NextSyncAt == nil && m.Interval > 0 {
		n := s.Now()
		m.NextSyncAt = &n
	}
	now := s.Now()
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateMirrorConfig(ctx, m, now); err != nil {
			return err
		}
		act := "mirror.enable"
		if !on {
			act = "mirror.disable"
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: act, Subject: m.ID}, now)
	}); err != nil {
		return nil, err
	}
	return m, nil
}

// SetInterval changes the sync interval (0 = manual).
func (s *Service) SetInterval(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string, seconds int) (*store.MirrorRow, error) {
	m, err := s.Get(ctx, actor, r, id)
	if err != nil {
		return nil, err
	}
	if seconds != 0 && time.Duration(seconds)*time.Second < s.Cfg.MinInterval {
		return nil, invalid("mirror.interval_too_short", "the interval must be at least "+s.Cfg.MinInterval.String())
	}
	m.Interval = seconds
	if seconds == 0 {
		m.NextSyncAt = nil
	} else {
		n := s.Now().Add(time.Duration(seconds) * time.Second)
		m.NextSyncAt = &n
	}
	now := s.Now()
	return m, s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateMirrorConfig(ctx, m, now); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "mirror.edit", Subject: m.ID}, now)
	})
}

// Delete removes a Mirror. Deleting a pull Mirror also makes the Repository writable (a Repository
// never stays read-only without a Mirror), exactly like Convert.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) error {
	return s.remove(ctx, actor, r, id, "mirror.delete")
}

// Convert turns a pull Mirror's Repository into a regular one and keeps all data.
func (s *Service) Convert(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) error {
	m, err := s.Get(ctx, actor, r, id)
	if err != nil {
		return err
	}
	if m.Direction != store.MirrorPull {
		return domain.Err(domain.ErrConflict, "mirror.not_pull", "only a pull Mirror can be converted")
	}
	return s.remove(ctx, actor, r, id, "mirror.convert")
}

func (s *Service) remove(ctx context.Context, actor *store.UserRow, r *domain.Repo, id, action string) error {
	m, err := s.Get(ctx, actor, r, id)
	if err != nil {
		return err
	}
	now := s.Now()
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteMirror(ctx, m.ID); err != nil {
			return err
		}
		if m.Direction == store.MirrorPull {
			if err := q.SetRepoIsMirror(ctx, r.ID, false); err != nil {
				return err
			}
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: action, Subject: m.ID}, now)
	}); err != nil {
		return err
	}
	if m.CredentialSecretID != "" {
		_ = s.Secrets.DeleteSecretPurpose(ctx, actor.ID, scope(r), m.CredentialSecretID, "mirror")
	}
	return nil
}

// SyncNow schedules an immediate sync (it ignores any backoff); the scheduler picks it up.
func (s *Service) SyncNow(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) error {
	m, err := s.Get(ctx, actor, r, id)
	if err != nil {
		return err
	}
	if !m.Enabled {
		return domain.Err(domain.ErrConflict, "mirror.disabled", "the Mirror is disabled")
	}
	n := s.Now()
	m.NextSyncAt = &n
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateMirrorConfig(ctx, m, n); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "mirror.sync_now", Subject: m.ID}, n)
	})
}

// Adopt turns a finished migration into a pull Mirror of its Repository (mirror-mode migration).
// The data was just imported, so the first scheduled sync is one interval away. token is the
// migration's credential; it moves to the Mirror's own Secret.
func (s *Service) Adopt(ctx context.Context, requestedBy, remoteURL, prov, username, token string, interval int, r *domain.Repo) error {
	now := s.Now()
	m := &store.MirrorRow{ID: domain.NewID(), RepoID: r.ID, Direction: store.MirrorPull, Provider: prov, RemoteURL: remoteURL, Username: username,
		Enabled: true, Interval: interval, SyncOnPush: true, Prune: true, CreatedBy: requestedBy, CreatedAt: now, UpdatedAt: now, LastSyncAt: &now}
	m.SourceOwner, m.SourceName = ownerName(remoteURL)
	if interval > 0 {
		n := now.Add(time.Duration(interval) * time.Second)
		m.NextSyncAt = &n
	}
	if token != "" {
		m.CredentialSecretID = secretName(m.ID)
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.InsertMirror(ctx, m); err != nil {
			return err
		}
		return q.SetRepoIsMirror(ctx, r.ID, true)
	}); err != nil {
		return err
	}
	if token != "" {
		_, err := s.Secrets.PutSecretPurpose(ctx, requestedBy, scope(r), m.CredentialSecretID, token, "mirror")
		return err
	}
	return nil
}
