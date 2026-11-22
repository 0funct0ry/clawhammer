package api

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/service/auth"
)

const (
	// CookieName is the session cookie (SPEC §6.4).
	CookieName = "cwh_session"
	// CSRFHeader carries the double-submit token.
	CSRFHeader = "X-Clawhammer-CSRF"
	sessionKey = "cwh.session"
)

func noStore() gin.HandlerFunc {
	return func(c *gin.Context) { c.Header("Cache-Control", "no-store"); c.Next() }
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

func (d *Deps) loadSession(c *gin.Context) *auth.Session {
	tok, err := c.Cookie(CookieName)
	if err != nil {
		return nil
	}
	s, err := d.Auth.Authenticate(c.Request.Context(), tok)
	if err != nil {
		return nil
	}
	c.Set(sessionKey, s)
	return s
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
			Problem(c, http.StatusUnauthorized, "auth.required", "Sign in required", "you are not signed in")
			return
		}
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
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
