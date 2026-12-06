// Package app wires the server together and owns its lifecycle.
package app

import (
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/mcp"
	"github.com/0funct0ry/clawhammer/internal/metrics"
	"github.com/0funct0ry/clawhammer/internal/runner/agent"
	"github.com/0funct0ry/clawhammer/internal/service/archive"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
	"github.com/0funct0ry/clawhammer/internal/service/migration"
	"github.com/0funct0ry/clawhammer/internal/service/mirror"
	"github.com/0funct0ry/clawhammer/internal/service/plan"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/release"
	"github.com/0funct0ry/clawhammer/internal/service/runners"
	"github.com/0funct0ry/clawhammer/internal/service/trajectory"
	"net"
	"net/url"

	"context"
	"errors"
	"fmt"
	"github.com/go-viper/mapstructure/v2"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/http/api"
	"github.com/0funct0ry/clawhammer/internal/http/gitsmart"
	"github.com/0funct0ry/clawhammer/internal/http/sse"
	"github.com/0funct0ry/clawhammer/internal/http/web"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/netguard"
	"github.com/0funct0ry/clawhammer/internal/notify"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/activity"
	agentsvc "github.com/0funct0ry/clawhammer/internal/service/agent"
	"github.com/0funct0ry/clawhammer/internal/service/auth"
	"github.com/0funct0ry/clawhammer/internal/service/branch"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/eventstream"
	"github.com/0funct0ry/clawhammer/internal/service/explore"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/service/maintenance"
	"github.com/0funct0ry/clawhammer/internal/service/org"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	"github.com/0funct0ry/clawhammer/internal/service/principal"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"github.com/0funct0ry/clawhammer/internal/service/pull"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/review"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/service/signature"
	"github.com/0funct0ry/clawhammer/internal/service/sshkey"
	"github.com/0funct0ry/clawhammer/internal/service/token"
	"github.com/0funct0ry/clawhammer/internal/service/webedit"
	"github.com/0funct0ry/clawhammer/internal/service/webhook"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// BuildInfo identifies the running binary.
type BuildInfo struct{ Version, Commit, BuildTime string }

// NewDeps builds the handler dependencies on an open store.
func NewDeps(info BuildInfo, cfg *config.Config, st *store.Store, log *slog.Logger) *api.Deps {
	// Site settings saved from the admin panel override the file: the agents switch (applied at start) and registration.
	ctx := context.Background()
	if v, ok, err := st.Q().GetSetting(ctx, "agents_enabled"); err == nil && ok {
		cfg.Agents.Enabled = v == "true"
	}
	d := newDeps(info, cfg, st, log)
	d.Lockout = api.NewLockout()
	if v, ok, err := st.Q().GetSetting(ctx, "registration"); err == nil && ok {
		d.Principal.SetRegistration(v)
	}
	repoDir := filepath.Join(cfg.Server.DataDir, "repos")
	d.ReadyChecks = []func() error{
		func() error { return writableDir(repoDir, "repository directory not writable") },
		func() error {
			if cfg.Storage.Kind == "s3" {
				return nil // remote object store: reachability is not probed per request
			}
			return writableDir(filepath.Join(cfg.Server.DataDir, "blobs"), "blob store not writable")
		},
	}
	if cfg.Metrics.Enabled {
		d.Metrics = metrics.New()
		d.MetricsToken = cfg.Metrics.Token
		metrics.RegisterCollectors(d.Metrics, metrics.Deps{Store: st, SSEActive: d.SSE.Active, Agents: cfg.Agents.Enabled})
	}
	return d
}

// writableDir creates dir if needed and proves it accepts a new file.
func writableDir(dir, msg string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return errors.New(msg)
	}
	f, err := os.CreateTemp(dir, ".ready-*")
	if err != nil {
		return errors.New(msg)
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

func newDeps(info BuildInfo, cfg *config.Config, st *store.Store, log *slog.Logger) *api.Deps {
	eng := gitengine.New(filepath.Join(cfg.Server.DataDir, "repos"), gitLimits(cfg))
	eb := bus.New(st.Q(), 64)
	repos := repo.New(st, eng, log)
	repos.Agents = cfg.Agents.Enabled
	issues := issue.New(st, eng)
	repos.Closer = issues
	br := browse.New(eng)
	pulls := pull.New(st, eng, issues, repos, br, log)
	reviews := review.New(st, eng, repos, log)
	pulls.Reviews = reviews
	sigs := signature.New(st)
	protection := protect.New(st, access.New(st), eng, sigs)
	protection.RequireGeneratedBy = cfg.Agents.Enabled && cfg.Agents.RequireGeneratedByTrailer
	protection.Codeowners = reviews.CodeownerGap
	protection.Dismiss = reviews.DismissApprovals
	pulls.Protect = protection
	var leaseSvc *lease.Service // Leases exist only when Agent features are on (M22)
	var trajSvc *trajectory.Service
	var planSvc *plan.Service // Plans exist only when Agent features are on (M23)
	var pol *policy.Service   // Autonomy Policies exist only when Agent features are on (M21)
	if cfg.Agents.Enabled {
		pol = policy.New(st, repos.Access, cfg.Agents.DefaultTier)
		protection.Policy = pol
		pulls.Policy = pol
		defTTL, _ := time.ParseDuration(cfg.Agents.DefaultLeaseTTL)
		maxTTL, _ := time.ParseDuration(cfg.Agents.MaxLeaseTTL)
		leaseSvc = lease.New(st, repos.Access, lease.Settings{DefaultTTL: defTTL, MaxTTL: maxTTL, EnforceOnUsers: cfg.Leases.EnforceOnUsers})
		leaseSvc.RequireIssueLease = func(ctx context.Context, r *domain.Repo, ag *domain.Agent) bool {
			p, err := pol.Effective(ctx, r.OwnerID, r.ID, ag.Slug)
			return err == nil && p.Require.IssueLease
		}
		protection.Leases = leaseSvc
		planSvc = plan.New(st, repos.Access)
		planSvc.Policy = func(ctx context.Context, r *domain.Repo, slug string) (domain.Policy, error) {
			return pol.Effective(ctx, r.OwnerID, r.ID, slug)
		}
		protection.Plans = planSvc
		trajSvc = trajectory.New(st, repos.Access)
		if n, err := config.ParseSize(cfg.Agents.TrajectoryMaxBytes); err == nil && n > 0 {
			trajSvc.MaxBytes = n
		}
		showThoughts := cfg.Trajectories.ShowThoughts
		trajSvc.ShowThoughts = func(context.Context, *domain.Repo) bool { return showThoughts }
		pulls.Leases = leaseSvc
	}
	br.Verify = protection.CommitState
	br.Protected = protection.IsProtected
	reviews.Protect = protection
	branches := branch.New(repos, protection)
	pipelines := pipelinesvc.New(st, eng, log)
	if n, err := config.ParseSize(cfg.Pipelines.MaxFileBytes); err == nil && n > 0 {
		pipelines.MaxFileBytes = int(n)
	}
	repos.Pipelines = pipelines
	runs := runsvc.New(st)
	var relSvc *release.Service // set below, once the Release service exists
	blobs, err := NewBlobStore(cfg)
	if err != nil {
		panic(err) // endpoint syntax is validated by config.Load; this cannot happen with a loaded config
	}
	hub := logs.NewHub(st, blobs)
	if n, err := config.ParseSize(cfg.Pipelines.MaxLogBytes); err == nil && n > 0 {
		hub.MaxBytes = n
	}
	masker := secret.NewMasker()
	hub.Masker = masker
	var box *secret.Box
	if key, err := LoadMasterKey(cfg.Server.DataDir); err == nil {
		box, _ = secret.NewBox(key)
	} else if log != nil {
		log.Error("secrets unavailable", "err", err)
	}
	runs.Logs = hub
	runs.ServerURL = cfg.Server.URL
	runs.OnRunChanged = func(ctx context.Context, r *store.Run) {
		if r.Status == store.RunCompleted {
			go pulls.AutoMergeFor(context.WithoutCancel(ctx), r.SHA)
			if r.Conclusion == store.ConclSuccess && release.IsTagRun(r) && release.DecodeRelease(r.SpecSnapshot) != nil {
				id := r.ID
				go func() { // informational: never changes the Run's conclusion
					if relSvc != nil {
						_ = relSvc.AttachWithRetry(context.Background(), id, []time.Duration{time.Second, 4 * time.Second, 16 * time.Second})
					}
				}()
			}
		}
	}
	trig := &runsvc.Trigger{Runs: runs, Pipelines: pipelines, Engine: eng, Access: repos.Access, ServerURL: cfg.Server.URL, MaxRefsPerPush: cfg.Pipelines.MaxRefsPerPush, Lag: time.Second}
	runs.Triggers = trig
	runs.Policy = pol
	starter := &runsvc.Starter{Runs: runs, Pipelines: pipelines, Engine: eng, ServerURL: cfg.Server.URL}
	scheduler := &runsvc.Scheduler{Starter: starter, Store: st, Log: log}
	if cfg.Pipelines.MaxQueuedRuns > 0 {
		runs.MaxQueued = cfg.Pipelines.MaxQueuedRuns
	}
	hookMax, _ := config.ParseSize(cfg.Pipelines.MaxHookBody)
	runnerSvc := runners.New(st)
	runnerSvc.Release = runs.ReleaseRunner
	if d, err := time.ParseDuration(cfg.Runner.RegistrationTTL); err == nil && d > 0 {
		runnerSvc.TTL = d
	}
	evs := &eventstream.Service{Store: st, Access: repos.Access, Bus: eb, ServerURL: cfg.Server.URL}
	hooks := &webhook.Service{Store: st, Access: repos.Access, Box: box, Guard: &netguard.Guard{AllowPrivate: cfg.Webhooks.AllowPrivate},
		Events: evs, Bus: eb, Version: info.Version, Log: log, MaxConc: cfg.Webhooks.MaxConcurrency}
	nt := &notify.Service{Store: st, Access: repos.Access, Bus: eb, Log: log}
	hooks.OnDisabled = nt.WebhookDisabled
	secSvc := secrets.New(st, box)
	maxFetch, _ := config.ParseSize(cfg.Mirrors.MaxFetchSize)
	minInterval, err := time.ParseDuration(cfg.Mirrors.MinInterval)
	if err != nil || minInterval <= 0 {
		minInterval = 10 * time.Minute
	}
	mirrors := mirror.New(st, repos.Access, eng, secSvc, repos, mirror.Config{MaxConcurrent: cfg.Mirrors.MaxConcurrent, MaxFetchSize: maxFetch,
		MinInterval: minInterval, AllowPrivate: cfg.Migrations.AllowPrivate, SelfURL: cfg.Server.URL}, log)
	mirrors.OnFailed = nt.MirrorFailed
	if cfg.Migrations.AllowPrivate && log != nil {
		log.Warn("migrations.allow_private is on: Mirrors and migrations may reach private network addresses")
	}
	var migs *migration.Service
	if cfg.Migrations.Enabled {
		maxDur, err := time.ParseDuration(cfg.Migrations.MaxDuration)
		if err != nil || maxDur <= 0 {
			maxDur = 24 * time.Hour
		}
		migs = migration.New(st, repos.Access, eng, secSvc, repos, migration.Config{Enabled: true, MaxConcurrent: cfg.Migrations.MaxConcurrent,
			MaxPerUser: cfg.Migrations.MaxPerUser, MaxDuration: maxDur, MaxFetchSize: maxFetch, AllowPrivate: cfg.Migrations.AllowPrivate}, log)
		migs.OnFinish = nt.MigrationFinished
		migs.AfterImport = func(ctx context.Context, m *store.MigrationRow, r *domain.Repo) error {
			if !m.AsMirror {
				return nil
			}
			tok, _ := secSvc.RevealPurpose(ctx, secrets.Scope{Kind: store.ScopeRepo, ID: r.ID, Label: r.Owner + "/" + r.Name}, m.CredentialSecretID, "mirror")
			return mirrors.Adopt(ctx, m.RequestedBy, m.SourceURL, m.Provider, m.Username, tok, m.MirrorInterval, r)
		}
	}
	arch := archive.New(eng, st, blobs)
	if n, err := config.ParseSize(cfg.Archives.MaxSize); err == nil && n > 0 {
		arch.MaxSize = n
	}
	arch.MaxConcurrent = cfg.Archives.MaxConcurrent
	if d, err := model.ParseDuration(cfg.Archives.CacheRetention); err == nil && d.D > 0 {
		arch.Retention = d.D
	}
	rels := release.New(repos, protection, blobs)
	if cfg.Agents.Enabled {
		rels.Sponsor = func(slug string) string {
			if a, err := st.Q().AgentBySlug(context.Background(), slug); err == nil {
				return a.Sponsor
			}
			return ""
		}
	}
	relSvc = rels
	if migs != nil {
		migs.Releases = rels
	}
	rels.BaseURL = cfg.Server.URL
	if n, err := config.ParseSize(cfg.Releases.MaxAssetSize); err == nil && n > 0 {
		rels.MaxAssetSize = n
	}
	rels.MaxAssets = cfg.Releases.MaxAssetsPerRelease
	rels.OnPublish = func(ctx context.Context, r *domain.Repo, x *store.ReleaseRow) {
		go func() {
			bg := context.WithoutCancel(ctx)
			t, err := arch.Resolve(r, x.Tag)
			if err != nil {
				return
			}
			for _, f := range []string{archive.Zip, archive.TarGz} {
				_, _ = arch.Ensure(bg, r, t, f, true)
			}
		}()
	}
	tokens := token.New(st)
	tokens.Agents = cfg.Agents.Enabled
	sshKeys := newSSHKeys(st, cfg.Agents.Enabled)
	var agentSvc *agentsvc.Service
	if cfg.Agents.Enabled {
		agentSvc = agentsvc.New(st, tokens, sshKeys, true)
	}
	var mcpH api.Deps
	mcpEnv := mcp.NewEnv(&mcp.Env{Cfg: cfg.MCP, Tokens: tokens, Registry: mcp.DefaultRegistry(), Repos: repos, Browse: br, Issues: issues, Pulls: pulls, Reviews: reviews, Store: st, Runs: runs, Starter: starter, Pipelines: pipelines, Logs: hub, Releases: rels, Bus: eb, Log: log, ServerURL: cfg.Server.URL, Version: info.Version, Agents: cfg.Agents.Enabled, Policy: pol, Leases: leaseSvc, Plans: planSvc, Trajectories: trajSvc})
	mcpH.MCPPath = cfg.MCP.Path
	if cfg.MCP.Enabled {
		mcpH.MCP = mcp.NewHandler(mcpEnv)
	}
	return &api.Deps{
		MCP: mcpH.MCP, MCPPath: mcpH.MCPPath,
		Archives: arch, Releases: rels, Migrations: migs, Mirrors: mirrors,
		Webhooks:    hooks,
		Notify:      nt,
		RunnerSvc:   runnerSvc,
		MaxHookBody: hookMax, Starter: starter, Scheduler: scheduler,
		SecretBox: box, Masker: masker, Secrets: secSvc, RedirectDownloads: cfg.Storage.Kind == "s3" && cfg.Storage.S3.RedirectDownloads,
		Version: info.Version, Commit: info.Commit, Store: st, Log: log,
		Repos: repos, Pipelines: pipelines, Runs: runs, Logs: hub, SSE: sse.NewLimiter(cfg.HTTP.MaxSSE), Bus: eb, Events: evs, Streams: api.NewStreamLimits(cfg.Events.MaxPerPrincipal), Issues: issues, Pulls: pulls, Reviews: reviews, Protect: protection, Branches: branches, Activity: activity.New(st, eng), Sigs: sigs, Orgs: org.New(st), Explore: explore.New(st), Browse: br, WebEdit: newWebEdit(cfg, repos, protection), Tokens: tokens, SSHKeys: sshKeys, AgentSvc: agentSvc, Policy: pol, Leases: leaseSvc, Plans: planSvc, Trajectories: trajSvc, Maintenance: newMaintenance(cfg, st, eng, repos, log), Config: redactedConfig(cfg), ServerURL: cfg.Server.URL,
		Auth:          auth.New(st, cfg.Auth.SessionDuration()),
		Principal:     principal.New(st, cfg.Auth.Registration, cfg.Auth.PasswordMin),
		Registration:  cfg.Auth.Registration,
		SecureCookies: strings.HasPrefix(cfg.Server.URL, "https://"),
		Agents:        cfg.Agents.Enabled,
	}
}

// NewRouter builds the HTTP handler. ui may be nil.
func NewRouter(deps *api.Deps, trustedProxies []string, ui fs.FS) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	_ = r.SetTrustedProxies(trustedProxies)         // nil: trust no proxy header
	r.UseRawPath, r.UnescapePathValues = true, true // %2F inside a tag stays one path segment
	r.Use(gin.Recovery(), web.SecurityHeaders(strings.HasPrefix(deps.ServerURL, "https://")))
	if deps.Metrics != nil {
		r.Use(api.MetricsMiddleware(deps.Metrics))
	}
	api.Register(r, deps)
	if deps.MCP != nil {
		deps.MCP.Register(r)
	}
	(&gitsmart.Handler{Repos: deps.Repos, Tokens: deps.Tokens, Engine: deps.Repos.Engine, Protect: deps.Protect, Policy: deps.Policy, Log: deps.Log, Jobs: deps.Runs,
		Ready: func(c *gin.Context) bool { ok, _ := deps.Principal.SetupComplete(c.Request.Context()); return ok }}).Register(r)
	web.Register(r, ui)
	return r
}

// gitLimits converts the git.* config into engine limits.
func gitLimits(cfg *config.Config) gitengine.Limits {
	push, _ := config.ParseSize(cfg.Git.MaxPushSize)
	obj, _ := config.ParseSize(cfg.Git.MaxObjectSize)
	return gitengine.Limits{MaxPushSize: push, MaxObjects: int64(cfg.Git.MaxObjects), MaxObjectSize: obj}
}

// NewLogger builds the slog logger for cfg.
func NewLogger(cfg config.Log) *slog.Logger {
	var lvl slog.Level
	_ = lvl.UnmarshalText([]byte(cfg.Level))
	opts := &slog.HandlerOptions{Level: lvl}
	if cfg.Format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stderr, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, opts))
}

// OpenStore prepares the data dir and opens the database. When migrate is
// true, pending migrations are applied.
func OpenStore(ctx context.Context, cfg *config.Config, migrate bool) (*store.Store, error) {
	if err := EnsureDataDir(cfg.Server.DataDir); err != nil {
		return nil, err
	}
	if _, err := LoadMasterKey(cfg.Server.DataDir); err != nil {
		return nil, err
	}
	st, err := store.Open(ctx, cfg.Database.URL, cfg.Database.MaxOpen)
	if err != nil {
		return nil, err
	}
	if migrate {
		if _, err := st.Up(ctx); err != nil {
			_ = st.Close()
			return nil, err
		}
	}
	return st, nil
}

// RunServer serves until SIGINT/SIGTERM, then shuts down gracefully.
func RunServer(cfg *config.Config, info BuildInfo, ui fs.FS) error {
	log := NewLogger(cfg.Log)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := OpenStore(ctx, cfg, !cfg.NoMigrate)
	if err != nil {
		return err
	}
	defer st.Close()
	if cfg.NoMigrate {
		if n, err := st.Pending(ctx); err == nil && n > 0 {
			log.Warn("database has pending migrations; run `clawhammer migrate up`", "pending", n)
		}
	}
	logStartupConfig(log, cfg)
	for _, w := range Warnings(cfg) {
		log.Warn(w)
	}
	if done, _ := principal.New(st, cfg.Auth.Registration, cfg.Auth.PasswordMin).SetupComplete(ctx); !done {
		log.Info("setup not complete: open " + cfg.Server.URL + "/setup or run `clawhammer admin bootstrap`")
	}

	deps := NewDeps(info, cfg, st, log)
	sshSrv, err := NewSSH(cfg, deps, log)
	if err != nil {
		return err
	}
	runner := newRunner(ctx, cfg, info, st, deps, log)
	defer func() { stop(); runner.Wait() }() // running Jobs are returned to the queue before the store closes
	go sweepSessions(ctx, st)
	deps.Pipelines.Start(ctx)
	_ = deps.Runs.Reconcile(ctx)
	deps.Runs.Start(ctx)
	deps.Runs.Triggers.Start(ctx)
	go deps.Scheduler.Start(ctx)
	go deps.Logs.Run(ctx)
	runner.Start(ctx)
	go sweepLogs(ctx, deps.Logs, cfg.Pipelines.LogRetention)
	go deps.Maintenance.RunEvery(ctx, cfg.Git.GCIntervalDuration())
	go sweepCI(ctx, deps.Backend)
	go sweepArchives(ctx, deps.Archives)
	go sweepReleaseUploads(ctx, deps.Releases)
	go deps.Mirrors.Run(ctx, deps.Bus)
	if deps.Migrations != nil {
		go deps.Migrations.Run(ctx)
		go sweepMigrationCredentials(ctx, deps.Migrations)
	}
	go deps.Releases.Reconcile(ctx)
	st.SetEventHook(deps.Bus.Kick)
	go func() { _ = deps.Bus.Run(ctx) }()
	if w, ok := deps.MCP.(interface{ Watch(context.Context) }); ok && deps.MCP != nil {
		go w.Watch(ctx)
	}
	go sweepEvents(ctx, st, cfg.Events.Retention)
	deps.Webhooks.Start(ctx)
	deps.Notify.Start(ctx)
	if deps.Policy != nil {
		deps.Policy.Start(ctx, deps.Bus)
	}
	if deps.Leases != nil {
		deps.Leases.Start(ctx, deps.Bus)
		go sweepLeases(ctx, deps.Leases)
	}
	go sweepNotifications(ctx, st, cfg.Notifications.DoneRetention)
	go sweepDeliveries(ctx, st, cfg.Webhooks.DeliveryRetention)
	go func() {
		if n, err := deps.Pipelines.Backfill(ctx); err != nil {
			log.Warn("pipeline backfill stopped", "err", err)
		} else if n > 0 {
			log.Info("pipeline index backfilled", "repositories", n)
		}
	}()
	go purgeRepos(ctx, deps, time.Duration(cfg.Repo.RetentionDays)*24*time.Hour)
	srv := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           NewRouter(deps, cfg.Server.TrustedProxies, ui),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errc := make(chan error, 2)
	go func() {
		log.Info("clawhammer listening", "addr", cfg.Server.Listen, "version", info.Version, "db", st.Dialect)
		errc <- srv.ListenAndServe()
	}()
	if sshSrv != nil {
		go func() {
			log.Info("ssh listening", "addr", sshSrv.Addr().String(), "host_key", sshSrv.HostKeyFingerprint())
			if err := sshSrv.Serve(); err != nil {
				errc <- fmt.Errorf("ssh: %w", err)
			}
		}()
	}
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Info("shutting down")
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if sshSrv != nil {
			_ = sshSrv.Shutdown(sctx)
		}
		return srv.Shutdown(sctx)
	}
}

// sweepSessions deletes expired sessions hourly.
func sweepSessions(ctx context.Context, st *store.Store) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = st.Q().DeleteExpiredSessions(ctx, time.Now())
		}
	}
}

// purgeRepos removes Repositories deleted longer ago than the retention period, hourly.
func purgeRepos(ctx context.Context, d *api.Deps, retention time.Duration) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = d.Repos.Purge(ctx, retention)
			_, _ = d.Repos.ExpireTransfers(ctx)
		}
	}
}

// redactedConfig returns the effective configuration keyed by its config-file names, with secrets replaced by "***".
func redactedConfig(cfg *config.Config) map[string]any {
	c := *cfg
	if c.Storage.S3.SecretKey != "" {
		c.Storage.S3.SecretKey = "***"
	}
	if c.Storage.S3.AccessKey != "" {
		c.Storage.S3.AccessKey = "***"
	}
	if u, err := url.Parse(c.Database.URL); err == nil && u.User != nil {
		if _, has := u.User.Password(); has {
			u.User = url.UserPassword(u.User.Username(), "***")
			c.Database.URL = u.String()
		}
	}
	out := map[string]any{}
	if err := mapstructure.Decode(c, &out); err != nil {
		return map[string]any{"error": err.Error()}
	}
	return out
}

// newWebEdit builds the web editor service with the configured size limits (an upload is never larger than a pushed object).
func newWebEdit(cfg *config.Config, r *repo.Service, p *protect.Service) *webedit.Service {
	w := webedit.New(r, p)
	if n, err := config.ParseSize(cfg.Web.MaxEditBytes); err == nil && n > 0 {
		w.MaxEditBytes = n
	}
	if n, err := config.ParseSize(cfg.Web.MaxUploadBytes); err == nil && n > 0 {
		w.MaxUploadBytes = n
	}
	if n, err := config.ParseSize(cfg.Web.MaxUploadTotalBytes); err == nil && n > 0 {
		w.MaxTotalBytes = n
	}
	if max, err := config.ParseSize(cfg.Git.MaxObjectSize); err == nil && max > 0 && w.MaxUploadBytes > max {
		w.MaxUploadBytes = max
	}
	return w
}

// ciLimits turns the pipelines.* artifact and cache keys into service limits (bad values keep the defaults).
func ciLimits(cfg *config.Config) runsvc.CILimits {
	l := runsvc.DefaultCILimits()
	p := cfg.Pipelines
	for dst, src := range map[*int64]string{&l.MaxArtifactBytes: p.MaxArtifactBytes, &l.ArtifactQuota: p.ArtifactQuota, &l.MaxCacheBytes: p.MaxCacheBytes, &l.CacheQuota: p.CacheQuota} {
		if n, err := config.ParseSize(src); err == nil && n > 0 {
			*dst = n
		}
	}
	if d, err := model.ParseDuration(p.ArtifactRetention); err == nil && d.D > 0 {
		l.ArtifactRetention = d.D
	}
	if d, err := model.ParseDuration(p.CacheRetention); err == nil && d.D > 0 {
		l.CacheRetention = d.D
	}
	return l
}

// sweepCI removes expired Artifacts and stale cache entries once a day.
func sweepCI(ctx context.Context, be *runsvc.Backend) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = be.SweepArtifacts(ctx)
			_, _ = be.SweepCaches(ctx)
		}
	}
}

// sweepArchives evicts unpinned source archives unused for archives.cache_retention once a day.
func sweepArchives(ctx context.Context, a *archive.Service) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = a.Sweep(ctx)
		}
	}
}

// sweepMigrationCredentials deletes credentials of migrations that ended more than seven days ago.
func sweepMigrationCredentials(ctx context.Context, s *migration.Service) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		s.SweepCredentials(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// sweepLeases expires Leases past their TTL every 30 seconds, emitting lease.expired (SPEC §14.5).
func sweepLeases(ctx context.Context, s *lease.Service) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = s.SweepExpired(ctx)
		}
	}
}

// sweepReleaseUploads removes asset uploads abandoned for over an hour.
func sweepReleaseUploads(ctx context.Context, s *release.Service) {
	t := time.NewTicker(15 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = s.SweepUploads(ctx)
		}
	}
}

// sweepLogs deletes log segments past pipelines.log_retention once a day.
func sweepLogs(ctx context.Context, h *logs.Hub, retention string) {
	d, err := model.ParseDuration(retention)
	if err != nil {
		return
	}
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = h.Sweep(ctx, time.Now().Add(-d.D))
		}
	}
}

// newRunner builds the embedded Runner around the in-process Runner protocol. Nothing contacts the
// container runtime until Start, and its absence is never fatal.
func newRunner(ctx context.Context, cfg *config.Config, info BuildInfo, st *store.Store, deps *api.Deps, log *slog.Logger) *agent.Agent {
	q := st.Q()
	id, ok, _ := q.GetSetting(ctx, "instance_id")
	if !ok || id == "" {
		id = domain.NewID()
		_ = q.SetSetting(ctx, "instance_id", id)
	}
	mem, _ := config.ParseSize(cfg.Runner.Embedded.Memory)
	maxMem, _ := config.ParseSize(cfg.Runner.Embedded.MaxMemory)
	blobs, err := NewBlobStore(cfg)
	if err != nil {
		panic(err)
	}
	svcMem, _ := config.ParseSize(cfg.Runner.Embedded.ServiceMemory)
	var svcWait time.Duration
	if d, err := model.ParseDuration(cfg.Pipelines.ServiceWait); err == nil {
		svcWait = d.D
	}
	be := &runsvc.Backend{Service: deps.Runs, CloneBase: loopbackURL(cfg.Server.Listen), ServerURL: cfg.Server.URL, Box: deps.SecretBox, Masker: deps.Masker,
		Blobs: blobs, Engine: deps.Repos.Engine, Limits: ciLimits(cfg)}
	deps.Backend = be
	deps.Maintenance.Purge = func(ctx context.Context) (int, error) {
		a, err := be.SweepArtifacts(ctx)
		if err != nil {
			return a, err
		}
		c, err := be.SweepCaches(ctx)
		return a + c, err
	}
	e := cfg.Runner.Embedded
	return &agent.Agent{Server: be, Store: st, Log: log, Cfg: agent.Config{Enabled: e.Enabled, Concurrency: e.Concurrency, Executor: e.Executor, DockerHost: e.DockerHost,
		AllowShell: e.AllowShell, Labels: e.Labels, Version: info.Version, DataDir: cfg.Server.DataDir, ServerURL: cfg.Server.URL, CloneBase: be.CloneBase,
		InstanceID: id, CPUs: e.CPUs, Memory: mem, MaxCPUs: e.MaxCPUs, MaxMemory: maxMem, Storage: blobs, ServiceMemory: svcMem, ServiceWait: svcWait}}
}

// loopbackURL turns the listen address into a URL the server can reach itself on, whatever
// proxy or public name sits in front of it.
func loopbackURL(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "http://" + listen
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// sweepEvents deletes outbox Events past events.retention once a day.
func sweepEvents(ctx context.Context, st *store.Store, retention string) {
	d, err := model.ParseDuration(retention)
	if err != nil || d.D <= 0 {
		return
	}
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = st.Q().SweepEvents(ctx, time.Now().Add(-d.D))
			_, _ = st.Q().SweepIdempotency(ctx, time.Now().Add(-api.IdempotencyTTL))
		}
	}
}

// sweepDeliveries deletes finished Webhook deliveries past webhooks.delivery_retention once a day.
func sweepDeliveries(ctx context.Context, st *store.Store, retention string) {
	d, err := model.ParseDuration(retention)
	if err != nil || d.D <= 0 {
		return
	}
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = st.Q().SweepDeliveries(ctx, time.Now().Add(-d.D))
		}
	}
}

// sweepNotifications deletes done notifications past notifications.done_retention once a day.
func sweepNotifications(ctx context.Context, st *store.Store, retention string) {
	d, err := model.ParseDuration(retention)
	if err != nil || d.D <= 0 {
		return
	}
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = st.Q().SweepDoneNotifications(ctx, time.Now().Add(-d.D))
		}
	}
}

func newSSHKeys(st *store.Store, agents bool) *sshkey.Service {
	k := sshkey.New(st)
	k.Agents = agents
	return k
}

// newMaintenance builds the maintenance Service with the git.prune_grace and indexing hooks (SPEC §7.6).
func newMaintenance(cfg *config.Config, st *store.Store, eng *gitengine.Engine, repos *repo.Service, log *slog.Logger) *maintenance.Service {
	m := maintenance.New(st, eng, log)
	m.Maintain = gitengine.MaintainOptions{PruneGrace: cfg.Git.PruneGraceDuration(), MaxLoose: 200, MaxPacks: 8}
	m.Indexer = repos.IndexTips
	return m
}
