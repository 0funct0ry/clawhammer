package api

import (
	"time"

	"github.com/gin-gonic/gin"
)

type runnerJSON struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Kind         string     `json:"kind"`
	Executor     string     `json:"executor"`
	Labels       []string   `json:"labels"`
	Version      string     `json:"version"`
	OS           string     `json:"os"`
	Arch         string     `json:"arch"`
	Concurrency  int        `json:"max_concurrency"`
	AllowShell   bool       `json:"allow_shell"`
	Status       string     `json:"status"`
	StatusDetail string     `json:"status_detail,omitempty"`
	RegisteredAt time.Time  `json:"registered_at"`
	LastSeenAt   *time.Time `json:"last_seen_at,omitempty"`
}

// listRunners is GET /api/v1/runners (site admin): every registered Runner with its status.
func (d *Deps) listRunners(c *gin.Context) {
	rs, err := d.Store.Q().ListRunners(c.Request.Context())
	if err != nil {
		d.fail(c, err)
		return
	}
	out := make([]runnerJSON, 0, len(rs))
	for _, r := range rs {
		labels := r.Labels
		if labels == nil {
			labels = []string{}
		}
		out = append(out, runnerJSON{ID: r.ID, Name: r.Name, Kind: r.Kind, Executor: r.Executor, Labels: labels, Version: r.Version, OS: r.OS, Arch: r.Arch,
			Concurrency: r.MaxConcurrency, AllowShell: r.AllowShell, Status: r.Status, StatusDetail: r.StatusDetail, RegisteredAt: r.RegisteredAt, LastSeenAt: r.LastSeenAt})
	}
	respond(c, gin.H{"runners": out})
}
