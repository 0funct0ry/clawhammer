package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type scheduleJSON struct {
	Index      int        `json:"index"`
	Cron       string     `json:"cron"`
	Timezone   string     `json:"timezone"`
	Branch     string     `json:"branch"`
	NextAt     *time.Time `json:"next_at,omitempty"`
	LastFired  *time.Time `json:"last_fired_at,omitempty"`
	LastRunNum int        `json:"last_run_number,omitempty"`
}

// listSchedules is GET /repos/{o}/{r}/pipelines/{stem}/schedules: the registered `on.schedule`
// entries with their next fire time and last Run.
func (d *Deps) listSchedules(c *gin.Context) {
	r, ok := d.runsRepo(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := d.Store.Q().SchedulesOfRepo(ctx, r.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := []scheduleJSON{}
	for _, s := range rows {
		if s.Stem != c.Param("stem") {
			continue
		}
		j := scheduleJSON{Index: s.EntryIndex, Cron: s.Cron, Timezone: s.Timezone, Branch: s.Branch, NextAt: s.NextAt, LastFired: s.LastFiredAt}
		if j.Branch == "" {
			j.Branch = r.DefaultBranch
		}
		if s.LastRunID != "" {
			if run, err := d.Store.Q().RunByID(ctx, s.LastRunID); err == nil {
				j.LastRunNum = run.Number
			}
		}
		out = append(out, j)
	}
	respond(c, gin.H{"schedules": out})
}

// runSchedule is POST /repos/{o}/{r}/pipelines/{stem}/schedules/{index}/run (write access): fires the
// entry now as a `schedule` Run started by the caller, without touching its next fire time.
func (d *Deps) runSchedule(c *gin.Context) {
	r, ok := d.runsWrite(c)
	if !ok {
		return
	}
	idx, err := strconv.Atoi(c.Param("index"))
	if err != nil || idx < 0 {
		bad(c)
		return
	}
	var u = actor(c)
	rn, err := d.Scheduler.RunNow(c.Request.Context(), r, c.Param("stem"), idx, u)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toRun(rn))
}
