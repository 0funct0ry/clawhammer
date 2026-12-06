package api

import (
	"net/http"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/service/maintenance"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func (d *Deps) listInvites(c *gin.Context) {
	items, err := d.Principal.ListInvites(c.Request.Context())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (d *Deps) createInvite(c *gin.Context) {
	var in struct{ Email string }
	_ = c.ShouldBindJSON(&in)
	tok, info, err := d.Principal.CreateInvite(c.Request.Context(), session(c).User.ID, in.Email)
	if err != nil {
		d.fail(c, err)
		return
	}
	path := "/register?invite=" + tok
	url := d.Principal.PublicURL(c.Request.Context())
	c.JSON(http.StatusCreated, gin.H{"invite": info, "token": tok, "path": path, "url": url + path})
}

func (d *Deps) revokeInvite(c *gin.Context) {
	if err := d.Principal.RevokeInvite(c.Request.Context(), session(c).User.ID, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listUsers(c *gin.Context) {
	items, err := d.Principal.ListUsers(c.Request.Context())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (d *Deps) createUser(c *gin.Context) {
	var in struct {
		Username, Email, Password string
		Admin                     bool
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	u, err := d.Principal.AdminCreateUser(c.Request.Context(), session(c).User.ID, in.Username, in.Email, in.Password, in.Admin)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": u.User})
}

func (d *Deps) disableUser(c *gin.Context) { d.setDisabled(c, true) }
func (d *Deps) enableUser(c *gin.Context)  { d.setDisabled(c, false) }

func (d *Deps) setDisabled(c *gin.Context, disabled bool) {
	if err := d.Principal.SetDisabled(c.Request.Context(), session(c).User.ID, c.Param("user"), disabled); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) promoteUser(c *gin.Context) {
	if err := d.Principal.Promote(c.Request.Context(), session(c).User.ID, c.Param("user")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

var startedAt = time.Now()

func (d *Deps) adminStats(c *gin.Context) {
	ctx := c.Request.Context()
	n, err := d.Store.Q().InstanceCounts(ctx, time.Now())
	if err != nil {
		d.fail(c, err)
		return
	}
	repos, _ := d.Store.Q().ListAllRepos(ctx)
	var disk int64
	for _, r := range repos {
		disk += d.Repos.Engine.DiskSize(r.OwnerID, r.ID)
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var queued int64
	if js, err := d.Store.Q().JobStatusCounts(ctx); err == nil {
		for _, j := range js {
			if j.Label == "queued" {
				queued = j.N
			}
		}
	}
	pending, _ := d.Store.Q().TaskQueueDepth(ctx)
	c.JSON(http.StatusOK, gin.H{"users": n.Users, "orgs": n.Orgs, "repos": n.Repos, "issues": n.Issues, "pulls": n.Pulls, "sessions": n.Sessions,
		"repo_bytes": disk, "db": d.Store.Dialect, "version": d.Version, "uptime_seconds": int(time.Since(startedAt).Seconds()),
		"goroutines": runtime.NumGoroutine(), "heap_bytes": m.HeapAlloc, "sys_bytes": m.Sys,
		"queue_depth": queued, "tasks_pending": pending})
}

func (d *Deps) adminOrgs(c *gin.Context) {
	ctx := c.Request.Context()
	orgs, err := d.Orgs.ListAll(ctx)
	if err != nil {
		d.fail(c, err)
		return
	}
	counts, _ := d.Store.Q().OrgMemberCounts(ctx)
	out := []gin.H{}
	for _, o := range orgs {
		out = append(out, gin.H{"slug": o.Slug, "display_name": o.DisplayName, "members": counts[o.ID], "created_at": o.CreatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"orgs": out})
}

// adminRepos lists every Repository with its size on disk: ?q= filters by name, ?sort=name|size|created, ?page= and ?per= paginate.
func (d *Deps) adminRepos(c *gin.Context) {
	ctx := c.Request.Context()
	all, err := d.Store.Q().ListAllRepos(ctx)
	if err != nil {
		d.fail(c, err)
		return
	}
	type row struct {
		Owner, Name, Visibility string
		Bytes                   int64
		CreatedAt               time.Time
	}
	q := strings.ToLower(c.Query("q"))
	rows := []row{}
	for _, r := range all {
		if q == "" || strings.Contains(strings.ToLower(r.Owner+"/"+r.Name), q) {
			rows = append(rows, row{r.Owner, r.Name, r.Visibility, d.Repos.Engine.DiskSize(r.OwnerID, r.ID), r.CreatedAt})
		}
	}
	switch c.Query("sort") {
	case "size":
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Bytes > rows[j].Bytes })
	case "name":
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Owner+"/"+rows[i].Name < rows[j].Owner+"/"+rows[j].Name })
	}
	per, _ := strconv.Atoi(c.DefaultQuery("per", "25"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if per < 1 || per > 100 {
		per = 25
	}
	if page < 1 {
		page = 1
	}
	total := len(rows)
	lo, hi := (page-1)*per, page*per
	if lo > total {
		lo = total
	}
	if hi > total {
		hi = total
	}
	out := []gin.H{}
	for _, r := range rows[lo:hi] {
		out = append(out, gin.H{"owner": r.Owner, "name": r.Name, "visibility": r.Visibility, "size_bytes": r.Bytes, "created_at": r.CreatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"repos": out, "total": total, "page": page, "per": per})
}

func (d *Deps) adminDeleteRepo(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err == nil {
		err = d.Repos.Delete(c.Request.Context(), actor(c), r)
	}
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) adminStorage(c *gin.Context) {
	ctx := c.Request.Context()
	repos, err := d.Store.Q().ListAllRepos(ctx)
	if err != nil {
		d.fail(c, err)
		return
	}
	var total int64
	known := map[[2]string]bool{}
	for _, r := range repos {
		total += d.Repos.Engine.DiskSize(r.OwnerID, r.ID)
	}
	keys, _ := d.Store.Q().AllRepoKeys(ctx)
	for _, k := range keys {
		known[k] = true
	}
	orphans := 0
	for _, k := range d.Repos.Engine.Dirs() {
		if !known[k] {
			orphans++
		}
	}
	out := gin.H{"repos": len(repos), "repo_bytes": total, "orphans": orphans}
	if u, err := d.Store.Q().ArtifactUsage(ctx, time.Now()); err == nil {
		out["artifacts"] = gin.H{"count": u.Count, "bytes": u.Bytes, "expired_count": u.ExpiredCount, "expired_bytes": u.ExpiredBytes}
	}
	c.JSON(http.StatusOK, out)
}

func (d *Deps) adminConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"config": d.Config})
}

// auditFilter reads the audit viewers' filters: actor, action (prefix), decision, rule, sponsor, since, until.
func auditFilter(c *gin.Context) store.AuditFilter {
	f := store.AuditFilter{Actor: c.Query("actor"), Action: c.Query("action"), Decision: c.Query("decision"),
		Rule: c.Query("rule"), OnBehalfOf: c.Query("sponsor")}
	if t, err := time.Parse(time.RFC3339, c.Query("since")); err == nil {
		f.Since = &t
	}
	if t, err := time.Parse(time.RFC3339, c.Query("until")); err == nil {
		f.Until = &t
	}
	return f
}

func (d *Deps) adminAudit(c *gin.Context) {
	per, _ := strconv.Atoi(c.DefaultQuery("per", "50"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if per < 1 || per > 200 {
		per = 50
	}
	if page < 1 {
		page = 1
	}
	rows, err := d.Store.Q().ListAudit(c.Request.Context(), auditFilter(c), per, (page-1)*per)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"entries": rows, "page": page, "per": per})
}

func (d *Deps) adminTasks(c *gin.Context) {
	ts, err := d.Maintenance.List(c.Request.Context())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"tasks": ts, "kinds": maintenance.Kinds})
}

func (d *Deps) adminStartTask(c *gin.Context) {
	var in struct{ Kind string }
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	t, err := d.Maintenance.Start(c.Request.Context(), in.Kind)
	if err != nil {
		d.fail(c, err)
		return
	}
	_ = d.Store.Tx(c.Request.Context(), func(q *store.Q) error {
		return q.WriteAudit(c.Request.Context(), store.AuditEntry{ActorID: session(c).User.ID, Action: "admin.task." + in.Kind, Subject: t.ID}, time.Now())
	})
	c.JSON(http.StatusAccepted, gin.H{"task": t})
}
