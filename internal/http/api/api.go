// Package api holds the REST handlers (SPEC §16). Handlers are thin adapters
// over the service packages.
package api

import (
	"context"
	"errors"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/http/sse"
	"github.com/0funct0ry/clawhammer/internal/logs"
	"github.com/0funct0ry/clawhammer/internal/metrics"
	"github.com/0funct0ry/clawhammer/internal/notify"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/service/archive"
	"github.com/0funct0ry/clawhammer/internal/service/eventstream"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
	"github.com/0funct0ry/clawhammer/internal/service/migration"
	"github.com/0funct0ry/clawhammer/internal/service/mirror"
	pipelinesvc "github.com/0funct0ry/clawhammer/internal/service/pipeline"
	"github.com/0funct0ry/clawhammer/internal/service/plan"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"github.com/0funct0ry/clawhammer/internal/service/release"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/service/runners"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/service/signature"
	"github.com/0funct0ry/clawhammer/internal/service/trajectory"
	"github.com/0funct0ry/clawhammer/internal/service/webhook"
	"log/slog"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/activity"
	"github.com/0funct0ry/clawhammer/internal/service/agent"
	"github.com/0funct0ry/clawhammer/internal/service/auth"
	"github.com/0funct0ry/clawhammer/internal/service/branch"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/explore"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/service/maintenance"
	"github.com/0funct0ry/clawhammer/internal/service/org"
	"github.com/0funct0ry/clawhammer/internal/service/principal"
	"github.com/0funct0ry/clawhammer/internal/service/pull"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/review"
	"github.com/0funct0ry/clawhammer/internal/service/sshkey"
	"github.com/0funct0ry/clawhammer/internal/service/token"
	"github.com/0funct0ry/clawhammer/internal/service/webedit"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Deps are the handler dependencies.
type Deps struct {
	// Lockout throttles sign-in attempts per IP and per account (SPEC §21.1); nil disables it.
	Lockout *Lockout
	// Metrics is the /metrics registry; nil when metrics.enabled is off. MetricsToken, when set, is the required bearer token.
	Metrics      *metrics.Registry
	MetricsToken string
	// ReadyChecks are extra /readyz probes (blob store and repository directory writable).
	ReadyChecks     []func() error
	Notify          *notify.Service
	Webhooks        *webhook.Service
	Events          *eventstream.Service
	Streams         *streamLimits
	Bus             *bus.Bus
	Version, Commit string
	Store           *store.Store
	Auth            *auth.Service
	Principal       *principal.Service
	Repos           *repo.Service
	Pipelines       *pipelinesvc.Service
	Runs            *runsvc.Service
	// Backend is the in-process Runner protocol server (set when the embedded Runner is built).
	Backend *runsvc.Backend
	// SecretBox encrypts Secrets; Masker hides their values in logs (M14).
	SecretBox *secret.Box
	Masker    *secret.Masker
	Secrets   *secrets.Service
	// Starter creates Runs for schedule and webhook triggers; Scheduler fires schedule entries.
	// MaxHookBody caps webhook trigger bodies (pipelines.max_hook_body).
	MaxHookBody int64
	hookLimit   *tokenBuckets
	hookOnce    sync.Once
	// RunnerSvc manages standalone Runners and their tokens.
	RunnerSvc *runners.Service
	Starter   *runsvc.Starter
	Scheduler *runsvc.Scheduler
	// RedirectDownloads answers Artifact downloads with a 302 to a presigned URL (storage.s3.redirect_downloads).
	RedirectDownloads bool
	Logs              *logs.Hub
	SSE               *sse.Limiter
	Orgs              *org.Service
	Issues            *issue.Service
	Explore           *explore.Service
	Pulls             *pull.Service
	Reviews           *review.Service
	Protect           *protect.Service
	Branches          *branch.Service
	Activity          *activity.Service
	Sigs              *signature.Service
	Browse            *browse.Service
	Archives          *archive.Service
	Releases          *release.Service
	Migrations        *migration.Service // nil when migrations.enabled is false
	Mirrors           *mirror.Service
	WebEdit           *webedit.Service
	Tokens            *token.Service
	SSHKeys           *sshkey.Service
	Maintenance       *maintenance.Service
	// Config is the effective configuration with secrets removed, shown read-only in site administration.
	Config any
	// SSH describes the built-in SSH server; nil when it is disabled.
	SSH           *SSHInfo
	ServerURL     string
	Registration  string
	SecureCookies bool
	Agents        bool
	// AgentSvc serves the Agent routes; nil unless agents.enabled.
	AgentSvc *agent.Service
	// Policy enforces and serves Autonomy Policies; nil unless agents.enabled.
	Policy *policy.Service
	// Leases serves Leases; nil unless agents.enabled.
	Leases *lease.Service
	// Plans and Trajectories serve Plans and Trajectories; nil unless agents.enabled (M23).
	Plans        *plan.Service
	Trajectories *trajectory.Service
	// MCP mounts the embedded MCP endpoint (nil: not served). MCPPath is advertised in /meta.
	MCP     interface{ Register(gin.IRouter) }
	MCPPath string
	Log     *slog.Logger
}

// Meta is the /api/v1/meta response.
type Meta struct {
	Version       string   `json:"version"`
	Commit        string   `json:"commit"`
	Features      Features `json:"features"`
	SetupComplete bool     `json:"setup_complete"`
	Registration  string   `json:"registration"`
	SSH           *SSHMeta `json:"ssh,omitempty"`
	MCP           *MCPMeta `json:"mcp,omitempty"`
}

// MCPMeta advertises the MCP endpoint.
type MCPMeta struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path,omitempty"`
}

// Features reports which optional feature sets are enabled.
type Features struct {
	Agents bool `json:"agents"`
}

// Problem writes an RFC 7807 problem+json error (SPEC §16.3).
func Problem(c *gin.Context, status int, rule, title, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, gin.H{
		"type":   "https://clawhammer.dev/errors/" + rule,
		"title":  title,
		"status": status,
		"rule":   rule,
		"detail": detail,
	})
}

// NotFound answers unknown /api/ paths with a problem+json body.
func NotFound(c *gin.Context) {
	c.Header("Content-Type", "application/problem+json")
	c.JSON(http.StatusNotFound, gin.H{"title": "Not found", "status": 404, "rule": "api.not_found"})
}

// fail maps a service error to a problem response.
func (d *Deps) fail(c *gin.Context, err error) {
	var locked *auth.LockedError
	var de *domain.Error
	switch {
	case errors.As(err, &locked):
		c.Header("Retry-After", strconv.Itoa(int(locked.RetryAfter.Seconds())+1))
		Problem(c, http.StatusTooManyRequests, "auth.locked", "Too many attempts", locked.Error())
	case errors.As(err, &de):
		status := map[error]int{
			domain.ErrNotFound: http.StatusNotFound, domain.ErrConflict: http.StatusConflict,
			domain.ErrInvalid: http.StatusUnprocessableEntity, domain.ErrDenied: http.StatusForbidden,
			domain.ErrTooLarge: http.StatusRequestEntityTooLarge, domain.ErrUnavailable: http.StatusServiceUnavailable,
			domain.ErrLocked: http.StatusLocked, domain.ErrQuota: http.StatusTooManyRequests,
		}[de.Kind]
		if de.RetryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(de.RetryAfter))
		}
		if de.Kind == domain.ErrUnavailable {
			c.Header("Retry-After", "5")
		}
		if de.Rule == "auth.invalid_credentials" {
			status = http.StatusUnauthorized
		}
		Problem(c, status, de.Rule, http.StatusText(status), de.Msg)
	default:
		if d.Log != nil {
			d.Log.Error("request failed", "path", c.Request.URL.Path, "err", err)
		}
		Problem(c, http.StatusInternalServerError, "internal", "Internal error", "something went wrong")
	}
}

func bad(c *gin.Context) {
	Problem(c, http.StatusBadRequest, "request.malformed", "Bad request", "the request body is not valid JSON")
}

// Register mounts all routes on r.
func Register(r gin.IRouter, d *Deps) {
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/readyz", d.readyz)
	if d.Metrics != nil {
		r.GET("/metrics", d.metricsHandler)
	}

	v1 := r.Group("/api/v1", noStore(), bodyLimit())
	v1.GET("/setup/status", d.setupStatus)
	v1.POST("/setup", d.setup)
	v1.GET("/schema/pipeline.json", pipelineSchema)

	// Everything below needs a completed setup.
	g := v1.Group("", d.requireSetup())
	g.Use(d.featureGate())
	g.GET("/meta", d.meta)
	g.POST("/auth/sign-in", d.signIn)
	g.POST("/auth/register", d.register)
	g.GET("/auth/invite", d.inviteCheck)
	g.GET("/users/:user", d.optionalAuth(), d.profile)
	g.GET("/users/:user/pins", d.optionalAuth(), d.userRepos(func(d *Deps, c *gin.Context) ([]*domain.Repo, error) {
		return d.Repos.PinnedBy(c.Request.Context(), actor(c), c.Param("user"))
	}))
	g.GET("/users/:user/starred", d.optionalAuth(), d.userRepos(func(d *Deps, c *gin.Context) ([]*domain.Repo, error) {
		return d.Repos.StarredBy(c.Request.Context(), actor(c), c.Param("user"))
	}))
	g.GET("/users/:user/contributions", d.optionalAuth(), d.contributions)
	g.GET("/avatars/:slug", d.serveAvatar)
	g.GET("/principals/:slug", d.optionalAuth(), d.principalProfile)
	g.GET("/owners/:slug", d.optionalAuth(), d.owner)
	g.GET("/orgs/:org", d.optionalAuth(), d.getOrg)
	g.GET("/orgs/:org/members", d.optionalAuth(), d.listOrgMembers)
	g.GET("/orgs/:org/teams", d.optionalAuth(), d.listTeams)
	g.GET("/orgs/:org/labels", d.optionalAuth(), d.listOrgLabels)
	g.GET("/orgs/:org/teams/:team", d.optionalAuth(), d.getTeam)
	g.GET("/repos", d.optionalAuth(), d.listRepos)
	g.GET("/repos/:owner/:name", d.optionalAuth(), d.getRepo)
	g.GET("/repo-templates", d.repoTemplates)
	rb := g.Group("/repos/:owner/:name", d.optionalAuth())
	rb.GET("/tree/*rest", d.browseTree)
	rb.GET("/blob/*rest", d.browseBlob)
	rb.GET("/blame/*rest", d.browseBlame)
	rb.GET("/files/*rest", d.browseFiles)
	rb.GET("/grep", d.browseGrep)
	rb.GET("/commits", d.browseCommits)
	rb.GET("/commits/:sha", d.browseCommit)
	rb.GET("/commits/:sha/statuses", d.commitStatuses)
	rb.GET("/pipelines", d.listPipelines)
	rb.GET("/runs", d.listRuns)
	rb.GET("/runs/:n", d.getRun)
	rb.GET("/runs/:n/artifacts", d.listArtifacts)
	rb.GET("/runs/:n/failures", d.runFailures)
	rb.GET("/runs/:n/release", d.runRelease)
	rb.GET("/jobs/:id/failures", d.jobFailures)
	rb.GET("/pipelines/:stem/schedules", d.listSchedules)
	g.POST("/repos/:owner/:name/pipelines/:stem/hooks", d.webhookTrigger)
	d.mountRunnerProtocol(g)
	g.GET("/events", d.optionalAuth(), d.streamEvents)
	g.GET("/openapi.json", d.openapiJSON)
	g.GET("/jobs/:id", d.optionalAuth(), d.getJob)
	g.GET("/jobs/:id/logs", d.optionalAuth(), d.jobLogs)
	g.GET("/jobs/:id/logs.txt", d.optionalAuth(), d.jobLogsTxt)
	rb.GET("/pipelines/:stem", d.getPipeline)
	rb.GET("/compare/*range", d.browseCompare)
	rb.GET("/refs/:kind", d.browseRefs)
	rb.GET("/archive/*ref", d.archiveDownload)
	rb.HEAD("/archive/*ref", d.archiveDownload)
	d.mountReleasesRead(rb)
	rb.GET("/languages", d.repoLanguages)
	rb.GET("/activity", d.repoActivity)
	rb.GET("/branches/trash", d.trashedBranches)
	rb.GET("/issues", d.listIssues)
	rb.GET("/issues/:n", d.getIssue)
	rb.GET("/issues/:n/subscription", d.getIssueSubscription)
	rb.GET("/pulls/:n/viewed", d.getPullViewed)
	rb.GET("/pulls", d.listPulls)
	rb.GET("/pulls/template", d.pullTemplate)
	rb.GET("/pulls/settings", d.pullSettings)
	rb.GET("/features", d.getFeatures)
	rb.GET("/pulls/:n", d.getPull)
	rb.GET("/pulls/:n/status", d.pullStatus)
	rb.GET("/pulls/:n/checks", d.pullChecks)
	rb.GET("/pulls/:n/failures", d.pullFailures)
	rb.GET("/pulls/:n/compare", d.pullCompare)
	rb.GET("/pulls/:n/reviews", d.getReviews)
	rb.GET("/labels", d.listLabels)
	rb.GET("/milestones", d.listMilestones)
	rb.GET("/issue-templates", d.issueTemplates)
	g.GET("/search/issues", d.optionalAuth(), d.searchIssues)
	g.GET("/search/pulls", d.optionalAuth(), d.searchPulls)
	g.GET("/search/milestones", d.optionalAuth(), d.searchMilestones)
	g.GET("/explore/repos", d.optionalAuth(), d.exploreRepos)
	g.GET("/explore/users", d.optionalAuth(), d.exploreUsers)
	g.GET("/explore/orgs", d.optionalAuth(), d.exploreOrgs)
	r.GET("/:owner/:repo/raw/*rest", d.requireSetup(), d.optionalAuth(), d.raw)
	r.GET("/:owner/:repo/archive/*ref", d.requireSetup(), d.optionalAuth(), d.archiveDownload)
	r.HEAD("/:owner/:repo/archive/*ref", d.requireSetup(), d.optionalAuth(), d.archiveDownload)
	for _, m := range []string{http.MethodGet, http.MethodHead} {
		r.Handle(m, "/:owner/:repo/releases/download/*rest", d.requireSetup(), d.optionalAuth(), d.downloadByTag)
		r.Handle(m, "/:owner/:repo/releases/latest/download/:asset", d.requireSetup(), d.optionalAuth(), d.downloadLatest)
	}
	r.GET("/:owner/:repo/releases/latest", d.requireSetup(), d.optionalAuth(), d.latestRedirect)
	r.GET("/:owner/:repo/releases.atom", d.requireSetup(), d.optionalAuth(), d.releasesAtom)

	a := g.Group("", d.requireAuth(), d.agentGuard(), d.idempotency())
	a.POST("/auth/sign-out", d.signOut)
	a.POST("/pipelines/validate", d.validatePipelines)
	a.POST("/repos/:owner/:name/pipelines/:stem/plan", d.planPipeline)
	a.POST("/repos/:owner/:name/pipelines/:stem/runs", d.dispatchRun)
	a.POST("/repos/:owner/:name/runs/:n/cancel", d.cancelRun)
	a.POST("/repos/:owner/:name/runs/:n/rerun", d.rerunRun)
	a.POST("/repos/:owner/:name/runs/:n/approve", d.approveRun)
	d.mountSecrets(a)
	d.mountReleasesWrite(a)
	a.POST("/repos/:owner/:name/runs/:n/release/retry", d.retryRunRelease)
	g.POST("/repos/:owner/:name/releases/:tag/assets", d.requireAuth(), d.uploadReleaseAsset)
	d.mountWebhooks(a)
	d.mountAgents(a)
	d.mountPolicy(a)
	d.mountLeases(a)
	d.mountPlans(a)
	d.mountMigrations(a)
	d.mountMirrors(a)
	d.mountNotifications(a)
	d.mountRunners(a)
	a.POST("/repos/:owner/:name/pipelines/:stem/schedules/:index/run", d.runSchedule)
	a.GET("/artifacts/:id/download", d.downloadArtifact)
	a.GET("/repos/:owner/:name/caches", d.listCaches)
	a.DELETE("/repos/:owner/:name/caches", d.deleteAllCaches)
	a.DELETE("/repos/:owner/:name/caches/:id", d.deleteCache)
	a.GET("/user", d.currentUser)
	a.GET("/feed", d.feed)
	a.PATCH("/user", d.updateUser)
	a.PUT("/user/password", d.changePassword)
	a.POST("/repos", d.createRepo)
	a.POST("/repos/:owner/:name/branches", d.createBranch)
	a.POST("/repos/:owner/:name/branches/restore", d.restoreBranch)
	a.PATCH("/repos/:owner/:name/branches/*branch", d.renameBranch)
	a.DELETE("/repos/:owner/:name/branches/*branch", d.deleteBranch)
	a.GET("/user/starred", d.listStarred)
	a.PUT("/user/starred/:owner/:name", d.starRepo(true))
	a.PUT("/user/pins/:owner/:name", d.pinRepo(true))
	a.DELETE("/user/pins/:owner/:name", d.pinRepo(false))
	a.DELETE("/user/starred/:owner/:name", d.starRepo(false))
	a.GET("/repos/:owner/:name/subscription", d.getSubscription)
	a.PUT("/repos/:owner/:name/subscription", d.putSubscription)
	a.DELETE("/repos/:owner/:name/subscription", d.deleteSubscription)
	a.GET("/mentionables", d.mentionables)
	a.POST("/markdown", d.renderMarkdown)
	a.POST("/repos/:owner/:name/issues", d.createIssue)
	a.POST("/repos/:owner/:name/pulls", d.createPull)
	a.PATCH("/repos/:owner/:name/pulls/:n", d.updatePull)
	a.POST("/repos/:owner/:name/pulls/:n/merge", d.mergePull)
	a.POST("/repos/:owner/:name/pulls/:n/review-comments", d.addReviewComment)
	a.PATCH("/repos/:owner/:name/pulls/:n/review-comments/:id", d.editReviewComment)
	a.DELETE("/repos/:owner/:name/pulls/:n/review-comments/:id", d.deleteReviewComment)
	a.PUT("/repos/:owner/:name/pulls/:n/review-comments/:id/resolve", d.resolveReviewThread)
	a.POST("/repos/:owner/:name/pulls/:n/reviews", d.submitReview)
	a.POST("/repos/:owner/:name/pulls/:n/reviews/:id/dismiss", d.dismissReview)
	a.POST("/repos/:owner/:name/pulls/:n/reviewers", d.requestReviewers)
	a.DELETE("/repos/:owner/:name/pulls/:n/reviewers/:slug", d.removeReviewer)
	a.POST("/repos/:owner/:name/pulls/:n/suggestions/apply", d.applySuggestions)
	a.PUT("/repos/:owner/:name/pulls/settings", d.setPullSettings)
	a.PUT("/repos/:owner/:name/features", d.putFeatures)
	a.GET("/repos/:owner/:name/protection", d.listProtection)
	a.GET("/repos/:owner/:name/protection/preview", d.previewProtection)
	a.POST("/repos/:owner/:name/protection", d.createProtection)
	a.PATCH("/repos/:owner/:name/protection/:id", d.updateProtection)
	a.DELETE("/repos/:owner/:name/protection/:id", d.deleteProtection)
	a.PUT("/orgs/:org/avatar", d.uploadOrgAvatar)
	a.DELETE("/orgs/:org/avatar", d.deleteOrgAvatar)
	a.GET("/orgs/:org/audit-log", d.orgAuditLog)
	a.GET("/user/gpg_keys", d.listGPGKeys)
	a.POST("/user/gpg_keys", d.addGPGKey)
	a.DELETE("/user/gpg_keys/:id", d.removeGPGKey)
	a.PUT("/user/keys/:id/signing", d.setSSHSigning)
	a.PATCH("/repos/:owner/:name/issues", d.bulkIssues)
	a.PATCH("/repos/:owner/:name/issues/:n", d.updateIssue)
	a.PUT("/repos/:owner/:name/issues/:n/lock", d.lockIssue(true))
	a.DELETE("/repos/:owner/:name/issues/:n/lock", d.lockIssue(false))
	a.PUT("/repos/:owner/:name/issues/:n/pin", d.pinIssue(true))
	a.DELETE("/repos/:owner/:name/issues/:n/pin", d.pinIssue(false))
	a.POST("/repos/:owner/:name/issues/:n/transfer", d.transferIssue)
	a.DELETE("/repos/:owner/:name/issues/:n", d.deleteIssue)
	a.PUT("/repos/:owner/:name/issues/:n/subscription", d.subscribeIssue(true))
	a.DELETE("/repos/:owner/:name/issues/:n/subscription", d.subscribeIssue(false))
	a.PUT("/repos/:owner/:name/pulls/:n/auto-merge", d.pullAutoMerge(true))
	a.DELETE("/repos/:owner/:name/pulls/:n/auto-merge", d.pullAutoMerge(false))
	a.PUT("/repos/:owner/:name/pulls/:n/viewed", d.setPullViewed(true))
	a.DELETE("/repos/:owner/:name/pulls/:n/viewed", d.setPullViewed(false))
	a.POST("/repos/:owner/:name/issues/:n/comments", d.addIssueComment)
	a.PATCH("/repos/:owner/:name/issues/:n/comments/:id", d.editIssueComment)
	a.DELETE("/repos/:owner/:name/issues/:n/comments/:id", d.deleteIssueComment)
	a.POST("/repos/:owner/:name/issues/:n/reactions", d.reactIssue)
	a.POST("/repos/:owner/:name/labels", d.createLabel)
	a.PATCH("/repos/:owner/:name/labels/:label", d.updateLabel)
	a.DELETE("/repos/:owner/:name/labels/:label", d.deleteLabel)
	a.POST("/repos/:owner/:name/milestones", d.createMilestone)
	a.PATCH("/repos/:owner/:name/milestones/:title", d.updateMilestone)
	a.DELETE("/repos/:owner/:name/milestones/:title", d.deleteMilestone)
	a.PATCH("/repos/:owner/:name", d.updateRepo)
	a.POST("/repos/:owner/:name/rename", d.renameRepo)
	a.PUT("/repos/:owner/:name/archived", d.putArchived)
	a.POST("/repos/:owner/:name/fork", d.forkRepo)
	a.GET("/repos/:owner/:name/forks", d.listForks)
	rb.GET("/contents/*path", d.getContents)
	a.PUT("/repos/:owner/:name/contents/*path", d.putContents)
	a.DELETE("/repos/:owner/:name/contents/*path", d.deleteContents)
	a.POST("/repos/:owner/:name/contents", d.uploadContents)
	a.POST("/repos/:owner/:name/codeowners/check", d.checkCodeowners)
	a.PUT("/repos/:owner/:name/template", d.putTemplate)
	a.DELETE("/repos/:owner/:name", d.deleteRepo)
	a.POST("/repos/:owner/:name/transfer", d.transferRepo)
	a.GET("/repos/:owner/:name/transfer", d.pendingTransfer)
	a.DELETE("/repos/:owner/:name/transfer", d.transferAction(false))
	a.POST("/repos/:owner/:name/transfer/accept", d.transferAction(true))
	a.POST("/repos/:owner/:name/transfer/reject", d.transferAction(false))
	a.GET("/user/transfers", d.incomingTransfers)
	a.GET("/repos/:owner/:name/access", d.listAccess)
	a.PUT("/repos/:owner/:name/collaborators/:user", d.putCollaborator)
	a.DELETE("/repos/:owner/:name/collaborators/:user", d.deleteCollaborator)
	a.PUT("/repos/:owner/:name/teams/:team", d.putTeamGrant)
	a.DELETE("/repos/:owner/:name/teams/:team", d.deleteTeamGrant)
	a.POST("/user/rename", requireSession(), d.renameUser)
	a.GET("/users", d.searchUsers)
	a.GET("/orgs", d.listOrgs)
	a.POST("/orgs", d.createOrg)
	a.PATCH("/orgs/:org", d.updateOrg)
	a.POST("/orgs/:org/rename", d.renameOrg)
	a.DELETE("/orgs/:org", d.deleteOrg)
	a.PUT("/orgs/:org/members/:user", d.setOrgMember)
	a.DELETE("/orgs/:org/members/:user", d.removeOrgMember)
	a.POST("/orgs/:org/transfer", d.transferOrgOwner)
	a.POST("/orgs/:org/teams", d.createTeam)
	a.POST("/orgs/:org/labels", d.createOrgLabel)
	a.PATCH("/orgs/:org/labels/:label", d.updateOrgLabel)
	a.DELETE("/orgs/:org/labels/:label", d.deleteOrgLabel)
	a.DELETE("/orgs/:org/teams/:team", d.deleteTeam)
	a.PUT("/orgs/:org/teams/:team/members/:user", d.addTeamMember)
	a.DELETE("/orgs/:org/teams/:team/members/:user", d.removeTeamMember)
	a.POST("/orgs/:org/repos", d.createOrgRepo)
	a.PATCH("/user/profile", requireSession(), d.updatePublicProfile)
	a.PUT("/user/preferences", requireSession(), d.setPreferences)
	a.GET("/user/sessions", requireSession(), d.listSessions)
	a.DELETE("/user/sessions/:id", requireSession(), d.revokeSession)
	a.GET("/user/emails", requireSession(), d.listEmails)
	a.POST("/user/emails", requireSession(), d.addEmail)
	a.POST("/user/emails/verify", requireSession(), d.verifyEmail)
	a.DELETE("/user/emails/:id", requireSession(), d.removeEmail)
	a.POST("/user/emails/:id/primary", requireSession(), d.makePrimaryEmail)
	a.PUT("/user/avatar", requireSession(), d.uploadAvatar)
	a.DELETE("/user/avatar", requireSession(), d.deleteAvatar)
	a.DELETE("/user", requireSession(), d.deleteAccount)
	a.GET("/user/tokens", requireSession(), d.listTokens)
	a.POST("/user/tokens", requireSession(), d.createToken)
	a.DELETE("/user/tokens/:id", requireSession(), d.revokeToken)
	a.GET("/user/keys", requireSession(), d.listSSHKeys)
	a.POST("/user/keys", requireSession(), d.addSSHKey)
	a.DELETE("/user/keys/:id", requireSession(), d.removeSSHKey)
	a.GET("/repos/:owner/:name/deploy_keys", d.listDeployKeys)
	a.POST("/repos/:owner/:name/deploy_keys", d.addDeployKey)
	a.DELETE("/repos/:owner/:name/deploy_keys/:id", d.removeDeployKey)

	a.GET("/runs", d.listAllRuns)
	adm := a.Group("/admin", d.requireAdmin())
	adm.GET("/invites", d.listInvites)
	adm.POST("/invites", d.createInvite)
	adm.DELETE("/invites/:id", d.revokeInvite)
	adm.GET("/users", d.listUsers)
	adm.POST("/users", d.createUser)
	adm.POST("/users/:user/disable", d.disableUser)
	adm.POST("/users/:user/enable", d.enableUser)
	adm.POST("/users/:user/promote", d.promoteUser)
	adm.GET("/stats", d.adminStats)
	adm.GET("/mirrors", d.adminMirrors)
	adm.GET("/orgs", d.adminOrgs)
	adm.GET("/repos", d.adminRepos)
	adm.DELETE("/repos/:owner/:name", d.adminDeleteRepo)
	adm.GET("/repos-deleted", d.adminDeletedRepos)
	adm.POST("/repos/:owner/restore", d.adminRestoreRepo)
	adm.GET("/storage", d.adminStorage)
	adm.GET("/config", d.adminConfig)
	adm.GET("/audit", d.adminAudit)
	adm.GET("/tasks", d.adminTasks)
	adm.POST("/tasks", d.adminStartTask)
	adm.POST("/tasks/:id/cancel", d.adminCancelTask)
	adm.POST("/tasks/:id/retry", d.adminRetryTask)
	adm.POST("/storage/purge", d.adminPurgeStorage)
	adm.GET("/settings", d.adminSettings)
	adm.PUT("/settings", d.adminUpdateSettings)
	adm.GET("/audit/export", d.adminAuditExport)
}

func (d *Deps) readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2e9)
	defer cancel()
	if err := d.Store.Ping(ctx); err != nil {
		c.String(http.StatusServiceUnavailable, "database unavailable")
		return
	}
	if n, err := d.Store.Pending(ctx); err != nil || n > 0 {
		c.String(http.StatusServiceUnavailable, "migrations pending")
		return
	}
	for _, chk := range d.ReadyChecks {
		if err := chk(); err != nil {
			c.String(http.StatusServiceUnavailable, err.Error())
			return
		}
	}
	c.String(http.StatusOK, "ready")
}

func (d *Deps) meta(c *gin.Context) {
	c.JSON(http.StatusOK, Meta{
		Version: d.Version, Commit: d.Commit, Features: Features{Agents: d.Agents},
		SetupComplete: true, Registration: d.Principal.RegistrationMode(), SSH: d.sshMeta(c),
		MCP: d.mcpMeta(),
	})
}

func (d *Deps) mcpMeta() *MCPMeta {
	if d.MCPPath == "" {
		return &MCPMeta{}
	}
	return &MCPMeta{Enabled: d.MCP != nil, Path: d.MCPPath}
}
