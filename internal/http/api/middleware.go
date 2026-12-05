package api

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/auth"
)

const (
	// CookieName is the session cookie (SPEC §6.4).
	CookieName = "cwh_session"
	// CSRFHeader carries the double-submit token.
	CSRFHeader = "X-Clawhammer-CSRF"
	sessionKey = "cwh.session"
	tokenKey   = "cwh.token"
	lockedKey  = "cwh.locked"
)

func noStore() gin.HandlerFunc {
	return func(c *gin.Context) { c.Header("Cache-Control", "no-store"); c.Next() }
}

// bodyLimit caps request bodies at 1 MiB, except the contents API, which carries file data
// (single edits as base64 JSON, uploads as multipart up to the upload limits).
func bodyLimit() gin.HandlerFunc {
	small, big := limitBody(1<<20), limitBody(112<<20)
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodPost && strings.Contains(c.Request.URL.Path, "/releases/") && strings.HasSuffix(c.Request.URL.Path, "/assets") {
			return // streamed; the handler enforces releases.max_asset_size
		}
		if strings.Contains(c.Request.URL.Path, "/contents") && (c.Request.Method == http.MethodPut || c.Request.Method == http.MethodPost || c.Request.Method == http.MethodDelete) {
			big(c)
			return
		}
		small(c)
	}
}

func limitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}

// requireSetup answers 503 until first-run setup has completed (SPEC §4.4).
func (d *Deps) requireSetup() gin.HandlerFunc {
	return func(c *gin.Context) {
		done, err := d.Principal.SetupComplete(c.Request.Context())
		if err != nil {
			d.fail(c, err)
			return
		}
		if !done {
			Problem(c, http.StatusServiceUnavailable, "setup.required", "Setup required", "clawhammer has not been set up yet; open /setup")
			return
		}
		c.Next()
	}
}

// loadSession authenticates the request from the session cookie or, failing
// that, from a Personal Access Token in "Authorization: Bearer".
func (d *Deps) loadSession(c *gin.Context) *auth.Session {
	if tok, err := c.Cookie(CookieName); err == nil {
		if s, err := d.Auth.Authenticate(c.Request.Context(), tok); err == nil {
			c.Set(sessionKey, s)
			return s
		}
	}
	if h := c.GetHeader("Authorization"); strings.HasPrefix(h, "Bearer ") && d.Tokens != nil {
		t, u, err := d.Tokens.Authenticate(c.Request.Context(), strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")))
		if err == nil {
			s := &auth.Session{User: u}
			c.Set(sessionKey, s)
			c.Set(tokenKey, t)
			return s
		}
		var de *domain.Error
		if errors.As(err, &de) && de.Kind == domain.ErrLocked {
			c.Set(lockedKey, err)
		}
	}
	return nil
}

// viaToken returns the PAT the request authenticated with, or nil for a session.
func viaToken(c *gin.Context) *domain.Token {
	v, _ := c.Get(tokenKey)
	t, _ := v.(*domain.Token)
	return t
}

// scopeOK reports whether a token-authenticated request carries scope (and may touch repoID,
// when non-empty). Session requests always pass. On failure it writes the 403.
func scopeOK(c *gin.Context, scope, repoID string) bool {
	t := viaToken(c)
	if t == nil || (t.HasScope(scope) && (repoID == "" || t.AllowsRepo(repoID))) {
		return true
	}
	Problem(c, http.StatusForbidden, "auth.scope", "Insufficient scope", "this token needs the "+scope+" scope"+map[bool]string{true: " for this Repository", false: ""}[repoID != ""])
	return false
}

// requireSession rejects token-authenticated requests (tokens cannot manage tokens).
func requireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		if viaToken(c) != nil {
			Problem(c, http.StatusForbidden, "auth.session_required", "Forbidden", "sign in with a browser session to do this")
			return
		}
		c.Next()
	}
}

func session(c *gin.Context) *auth.Session {
	v, _ := c.Get(sessionKey)
	s, _ := v.(*auth.Session)
	return s
}

func (d *Deps) optionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) { d.loadSession(c); c.Next() }
}

// requireAuth authenticates the session cookie and enforces CSRF on unsafe methods.
func (d *Deps) requireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		s := d.loadSession(c)
		if s == nil {
			if v, ok := c.Get(lockedKey); ok { // a paused Agent's token
				d.fail(c, v.(error))
				return
			}
			Problem(c, http.StatusUnauthorized, "auth.required", "Sign in required", "you are not signed in")
			return
		}
		switch {
		case viaToken(c) != nil: // bearer tokens are not ambient credentials: no CSRF check
		case c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions:
		default:
			if subtle.ConstantTimeCompare([]byte(c.GetHeader(CSRFHeader)), []byte(s.CSRF)) != 1 {
				Problem(c, http.StatusForbidden, "auth.csrf", "CSRF check failed", "missing or invalid "+CSRFHeader+" header")
				return
			}
		}
		c.Next()
	}
}

func (d *Deps) requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s := session(c); s == nil || !s.User.IsSiteAdmin {
			Problem(c, http.StatusForbidden, "auth.admin_required", "Forbidden", "site admin access is required")
			return
		}
		c.Next()
	}
}

// featureGate answers 404 `feature.disabled` for the Issues and Pull Requests routes of a
// Repository whose feature switch is off. It matches on the route pattern, so every present
// and future route under /repos/:owner/:name/issues and /pulls is covered; the pulls
// template and settings routes stay reachable because they configure the feature itself.
func (d *Deps) featureGate() gin.HandlerFunc {
	const base = "/api/v1/repos/:owner/:name/"
	return func(c *gin.Context) {
		p := c.FullPath()
		feature := ""
		switch {
		case strings.HasPrefix(p, base+"issues"):
			feature = "issues"
		case strings.HasPrefix(p, base+"pulls") && p != base+"pulls/template" && p != base+"pulls/settings":
			feature = "pulls"
		}
		if feature == "" {
			return
		}
		d.loadSession(c)
		r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
		if err != nil {
			return // the handler reports the lookup error itself
		}
		f, err := d.Repos.Features(c.Request.Context(), r)
		if err != nil {
			return
		}
		if (feature == "issues" && !f.Issues) || (feature == "pulls" && !f.Pulls) {
			Problem(c, http.StatusNotFound, "feature.disabled", "Not found", feature+" are switched off for this Repository")
		}
	}
}
