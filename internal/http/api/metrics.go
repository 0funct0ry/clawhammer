package api

import (
	"crypto/subtle"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/metrics"
)

// routeGroup classifies a matched route pattern for the HTTP metrics (SPEC §20.2).
func routeGroup(pattern string) string {
	switch {
	case strings.HasPrefix(pattern, "/api/"):
		return "api"
	case strings.HasPrefix(pattern, "/mcp"):
		return "mcp"
	case pattern == "/healthz" || pattern == "/readyz" || pattern == "/metrics":
		return "ops"
	case strings.HasSuffix(pattern, "/info/refs") || strings.HasSuffix(pattern, "/git-upload-pack") || strings.HasSuffix(pattern, "/git-receive-pack"):
		return "git"
	}
	return "web"
}

type countingBody struct {
	io.ReadCloser
	n int64
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.n += int64(n)
	return n, err
}

// MetricsMiddleware records request counts, latency by route group, Git operations by kind and push bytes.
func MetricsMiddleware(reg *metrics.Registry) gin.HandlerFunc {
	reqs := reg.Counter("clawhammer_http_requests_total", "HTTP requests by route group, method and status class.")
	lat := reg.Histogram("clawhammer_http_request_duration_seconds", "HTTP request latency by route group.", nil)
	gitOps := reg.Counter("clawhammer_git_operations_total", "Git smart-protocol operations by kind.")
	pushBytes := reg.Counter("clawhammer_git_push_bytes_total", "Bytes received by git-receive-pack.")
	return func(c *gin.Context) {
		start := time.Now()
		var body *countingBody
		path := c.FullPath()
		if strings.HasSuffix(path, "/git-receive-pack") && c.Request.Body != nil {
			body = &countingBody{ReadCloser: c.Request.Body}
			c.Request.Body = body
		}
		c.Next()
		group := routeGroup(path)
		if path == "" {
			group = "unmatched"
		}
		class := strconv.Itoa(c.Writer.Status()/100) + "xx"
		reqs.Inc("group", group, "method", c.Request.Method, "code", class)
		lat.Observe(time.Since(start).Seconds(), "group", group)
		if group == "git" {
			kind := "info-refs"
			if i := strings.LastIndex(path, "/git-"); i >= 0 {
				kind = path[i+5:]
			}
			gitOps.Inc("kind", kind)
		}
		if body != nil {
			pushBytes.Add(float64(body.n))
		}
	}
}

// metricsHandler serves the exposition, behind the optional bearer token (constant-time compare).
func (d *Deps) metricsHandler(c *gin.Context) {
	if d.MetricsToken != "" {
		got := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if got == c.GetHeader("Authorization") || subtle.ConstantTimeCompare([]byte(got), []byte(d.MetricsToken)) != 1 {
			c.Header("WWW-Authenticate", `Bearer realm="metrics"`)
			c.String(http.StatusUnauthorized, "unauthorized")
			return
		}
	}
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.Header("Cache-Control", "no-store")
	c.Status(http.StatusOK)
	_ = d.Metrics.Write(c.Writer)
}
