// Package gitsmart is the smart HTTP adapter over the built-in Git engine
// (SPEC §7.3): /{owner}/{repo}.git/info/refs, git-upload-pack, git-receive-pack.
// Basic auth carries a Personal Access Token as the password; public
// Repositories can be read anonymously. Dumb HTTP is not supported.
package gitsmart

import (
	"compress/gzip"
	"context"
	"errors"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/token"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Handler serves Git over HTTP.
type Handler struct {
	Repos   *repo.Service
	Tokens  *token.Service
	Engine  *gitengine.Engine
	Protect *protect.Service
	// Policy answers 423 agent.paused for a paused Agent; may be nil.
	Policy *policy.Service
	Log    *slog.Logger
	// Jobs authenticates Runner clone tokens (read-only, one Repository); may be nil.
	Jobs interface {
		AuthenticateJobToken(secret string) (repoID string, ok bool)
	}
	// Ready reports whether first-run setup has completed; until then Git is 503.
	Ready func(c *gin.Context) bool
}

// Register mounts the three Git endpoints.
func (h *Handler) Register(r gin.IRouter) {
	r.GET("/:owner/:repo/info/refs", h.infoRefs)
	r.POST("/:owner/:repo/git-upload-pack", func(c *gin.Context) { h.rpc(c, gitengine.UploadPackService) })
	r.POST("/:owner/:repo/git-receive-pack", func(c *gin.Context) { h.rpc(c, gitengine.ReceivePackService) })
}

func noCache(c *gin.Context) {
	c.Header("Cache-Control", "no-cache, max-age=0, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "Fri, 01 Jan 1980 00:00:00 GMT")
}

func (h *Handler) challenge(c *gin.Context) {
	c.Header("WWW-Authenticate", `Basic realm="clawhammer"`)
	c.String(http.StatusUnauthorized, "authentication required: use a Personal Access Token as the password\n")
	c.Abort()
}

func (h *Handler) refuse(c *gin.Context, status int, msg string) {
	c.String(status, msg+"\n")
	c.Abort()
}

// authorize resolves the Repository and the caller and applies M3's permission check
// (the full effective-permission function arrives in M6). It returns nil after
// writing the response when access is refused.
func (h *Handler) authorize(c *gin.Context, write bool) (*domain.Repo, *store.UserRow) {
	if h.Ready != nil && !h.Ready(c) {
		h.refuse(c, http.StatusServiceUnavailable, "clawhammer has not been set up yet")
		return nil, nil
	}
	name := c.Param("repo")
	if !strings.HasSuffix(name, ".git") {
		h.refuse(c, http.StatusNotFound, "not found")
		return nil, nil
	}
	name = strings.TrimSuffix(name, ".git")

	var user *store.UserRow
	var tok *domain.Token
	secret := ""
	if user, pass, ok := c.Request.BasicAuth(); ok {
		// The token is normally the password. Like GitHub and Gitea, also accept it as
		// the user name with an empty password (https://<token>@host/...).
		if secret = pass; secret == "" {
			secret = user
		}
	} else if b := c.GetHeader("Authorization"); strings.HasPrefix(b, "Bearer ") {
		secret = strings.TrimSpace(strings.TrimPrefix(b, "Bearer "))
	}
	if strings.HasPrefix(secret, "cwj_") {
		repoID, ok := "", false
		if h.Jobs != nil {
			repoID, ok = h.Jobs.AuthenticateJobToken(secret)
		}
		if !ok {
			h.challenge(c)
			return nil, nil
		}
		r, _, err := h.Repos.ResolveMoved(c.Request.Context(), c.Param("owner"), name)
		if err != nil || r.ID != repoID {
			h.refuse(c, http.StatusNotFound, "repository not found")
			return nil, nil
		}
		if write {
			h.refuse(c, http.StatusForbidden, "a Job token is read-only")
			return nil, nil
		}
		return r, nil
	}
	if secret != "" {
		var err error
		if tok, user, err = h.Tokens.Authenticate(c.Request.Context(), secret); err != nil {
			var de *domain.Error
			if errors.As(err, &de) && de.Kind == domain.ErrLocked {
				h.refuse(c, http.StatusLocked, de.Rule+": "+de.Msg)
				return nil, nil
			}
			h.challenge(c)
			return nil, nil
		}
	}

	if user != nil && user.IsAgent() {
		if err := h.Policy.Locked(c.Request.Context(), user.ID); err != nil {
			h.refuse(c, http.StatusLocked, policy.RulePaused+": "+err.Error())
			return nil, nil
		}
	}
	r, moved, err := h.Repos.ResolveMoved(c.Request.Context(), c.Param("owner"), name)
	if user == nil {
		// Anonymous: only reads of public Repositories pass. Everything else gets a
		// credentials challenge, so a private Repository looks the same as a missing one.
		if err != nil || write || r.Visibility != domain.VisPublic {
			h.challenge(c)
			return nil, nil
		}
		if moved && h.redirect(c, r) {
			return nil, nil
		}
		return r, nil
	}
	ctx := c.Request.Context()
	sub := access.Subject{User: user, Token: tok}
	if err != nil || !h.Repos.Access.Effective(ctx, access.Subject{User: user}, r, access.Read).Allow {
		h.refuse(c, http.StatusNotFound, "repository not found")
		return nil, nil
	}
	scope := domain.ScopeRepoRead
	action := access.Read
	if write {
		scope, action = domain.ScopeRepoWrite, access.Write
	}
	var d access.Decision
	if write && user.IsAgent() {
		d = h.Repos.Access.EffectiveCap(ctx, sub, r, action, domain.CapPush)
	} else {
		d = h.Repos.Access.Effective(ctx, sub, r, action)
	}
	if !d.Allow {
		switch d.Rule {
		case "agent.capability", "agent.paused":
			h.refuse(c, http.StatusForbidden, d.Rule+": this Agent may not push to this Repository")
		case "access.token_scope":
			h.refuse(c, http.StatusForbidden, "this token needs the "+scope+" scope for this Repository")
		case "access.archived":
			h.refuse(c, http.StatusForbidden, "this Repository is archived and read-only")
		case "repo.mirror_readonly":
			h.refuse(c, http.StatusForbidden, "repo.mirror_readonly: this Repository is a Mirror and is read-only")
		case "repo.migrating":
			h.refuse(c, http.StatusForbidden, "repo.migrating: this Repository is still being migrated")
		default:
			h.refuse(c, http.StatusForbidden, "you do not have write access to this Repository")
		}
		return nil, nil
	}
	if moved && h.redirect(c, r) {
		return nil, nil
	}
	return r, user
}

// redirect sends a client that used an old Repository path to the current one: 301 for the
// GET advertisement, 308 for POSTs so the method and body are replayed (SPEC §6.1).
func (h *Handler) redirect(c *gin.Context, r *domain.Repo) bool {
	rest := strings.TrimPrefix(c.Request.URL.Path, "/"+c.Param("owner")+"/"+c.Param("repo"))
	loc := "/" + r.Owner + "/" + r.Name + ".git" + rest
	if c.Request.URL.RawQuery != "" {
		loc += "?" + c.Request.URL.RawQuery
	}
	code := http.StatusMovedPermanently
	if c.Request.Method != http.MethodGet {
		code = http.StatusPermanentRedirect
	}
	c.Redirect(code, loc)
	c.Abort()
	return true
}

func (h *Handler) infoRefs(c *gin.Context) {
	svc := c.Query("service")
	if svc != gitengine.UploadPackService && svc != gitengine.ReceivePackService {
		h.refuse(c, http.StatusForbidden, "dumb HTTP is not supported; use a Git client with smart HTTP")
		return
	}
	r, _ := h.authorize(c, svc == gitengine.ReceivePackService)
	if r == nil {
		return
	}
	noCache(c)
	c.Header("Content-Type", "application/x-"+svc+"-advertisement")
	if err := h.Engine.Advertise(c.Request.Context(), r.OwnerID, r.ID, svc, c.GetHeader("Git-Protocol"), c.Writer); err != nil {
		h.fail(c, "advertise", err)
	}
}

func (h *Handler) rpc(c *gin.Context, svc string) {
	r, user := h.authorize(c, svc == gitengine.ReceivePackService)
	if r == nil {
		return
	}
	var body io.Reader = c.Request.Body
	if strings.EqualFold(c.GetHeader("Content-Encoding"), "gzip") {
		z, err := gzip.NewReader(body)
		if err != nil {
			h.refuse(c, http.StatusBadRequest, "invalid gzip body")
			return
		}
		defer z.Close()
		body = z
	}
	noCache(c)
	c.Header("Content-Type", "application/x-"+svc+"-result")
	ctx := c.Request.Context()
	var err error
	if svc == gitengine.UploadPackService {
		err = h.Engine.UploadPack(ctx, r.OwnerID, r.ID, c.GetHeader("Git-Protocol"), body, c.Writer)
	} else {
		err = h.Engine.ReceivePack(ctx, r.OwnerID, r.ID, body, c.Writer, gitengine.Hooks{
			Check: h.Protect.PushCheck(r, user.ID),
			Warn:  h.Protect.PushWarn(r, user.ID),
			After: func(ctx context.Context, cmds []gitengine.Command) { h.Repos.PushAccepted(ctx, r, user.ID, cmds) },
		})
	}
	if err != nil {
		h.fail(c, svc, err)
	}
}

func (h *Handler) fail(c *gin.Context, what string, err error) {
	if h.Log != nil {
		h.Log.Warn("git request failed", "op", what, "path", c.Request.URL.Path, "err", err)
	}
	if !c.Writer.Written() {
		c.String(http.StatusInternalServerError, "internal error\n")
	}
}
