// Package web serves the embedded SPA with history-API fallback and the
// security headers required by SPEC §21.1.
package web

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/http/api"
)

// CSP is the strict content security policy: no inline scripts, same-origin only.
const CSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; " +
	"base-uri 'self'; form-action 'self'; object-src 'none'"

// SecurityHeaders sets CSP and related headers on every response; with hsts true (the server is served over
// HTTPS) it also sends Strict-Transport-Security.
func SecurityHeaders(hsts ...bool) gin.HandlerFunc {
	useHSTS := len(hsts) > 0 && hsts[0]
	return func(c *gin.Context) {
		h := c.Writer.Header()
		if useHSTS {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		h.Set("Content-Security-Policy", CSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// Register mounts the SPA fallback as the NoRoute handler.
func Register(r *gin.Engine, ui fs.FS) {
	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			api.NotFound(c)
			return
		}
		if ui == nil {
			c.String(http.StatusServiceUnavailable, "UI not embedded: build with `make build` (tag embedui).")
			return
		}
		name := strings.TrimPrefix(path.Clean(c.Request.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if st, err := fs.Stat(ui, name); err != nil || st.IsDir() {
			name = "index.html"
		}
		b, err := fs.ReadFile(ui, name)
		if err != nil {
			c.String(http.StatusServiceUnavailable, "UI not built: run `make web`.")
			return
		}
		ct := "application/octet-stream"
		switch path.Ext(name) {
		case ".html":
			ct = "text/html; charset=utf-8"
			c.Header("Cache-Control", "no-cache")
		case ".js":
			ct = "text/javascript; charset=utf-8"
		case ".css":
			ct = "text/css; charset=utf-8"
		case ".svg":
			ct = "image/svg+xml"
		case ".woff2":
			ct = "font/woff2"
		case ".json":
			ct = "application/json"
		case ".png":
			ct = "image/png"
		}
		c.Data(http.StatusOK, ct, b)
	})
}
