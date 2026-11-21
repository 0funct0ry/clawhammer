// Package api holds the REST handlers. M1 only serves health and meta.
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Meta is the /api/v1/meta response.
type Meta struct {
	Version  string   `json:"version"`
	Commit   string   `json:"commit"`
	Features Features `json:"features"`
}

// Features reports which optional feature sets are enabled.
type Features struct {
	Agents bool `json:"agents"`
}

// NotFound answers unknown /api/ paths with a problem+json body.
func NotFound(c *gin.Context) {
	c.Header("Content-Type", "application/problem+json")
	c.JSON(http.StatusNotFound, gin.H{"title": "Not found", "status": 404, "rule": "api.not_found"})
}

// Register mounts API routes on r.
func Register(r gin.IRouter, version, commit string) {
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	v1 := r.Group("/api/v1")
	v1.GET("/meta", func(c *gin.Context) {
		c.JSON(http.StatusOK, Meta{Version: version, Commit: commit, Features: Features{Agents: false}})
	})
}
