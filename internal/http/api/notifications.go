package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/notify"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func notificationJSON(n *store.Notification) gin.H {
	repo := ""
	if n.RepoName != "" && n.SubjectRef != "" {
		repo = strings.SplitN(n.SubjectRef, "#", 2)[0]
	}
	return gin.H{"id": n.ID, "repo": repo, "subject_kind": n.SubjectKind, "subject_ref": n.SubjectRef, "reason": n.Reason, "title": n.Title,
		"url": n.URL, "state": n.State, "pinned": n.Pinned, "actor": n.ActorSlug, "created_at": n.CreatedAt, "updated_at": n.UpdatedAt}
}

var notifStates = map[string]bool{"unread": true, "read": true, "done": true, "all": true}

func (d *Deps) notifFilter(c *gin.Context) (store.NotificationFilter, bool) {
	f := store.NotificationFilter{PrincipalID: actor(c).ID, State: c.DefaultQuery("state", "unread"), Reason: c.Query("reason")}
	if !notifStates[f.State] {
		Problem(c, http.StatusBadRequest, "notification.state", "Bad state", "state must be unread, read, done or all")
		return f, false
	}
	if slug := c.Query("repo"); slug != "" {
		parts := strings.SplitN(slug, "/", 2)
		if len(parts) != 2 {
			Problem(c, http.StatusBadRequest, "notification.repo", "Bad repo", "repo must be owner/name")
			return f, false
		}
		r, err := d.Repos.Get(c.Request.Context(), actor(c), parts[0], parts[1])
		if err != nil {
			d.fail(c, err)
			return f, false
		}
		f.RepoID = r.ID
	}
	return f, true
}

func (d *Deps) listNotifications(c *gin.Context) {
	f, ok := d.notifFilter(c)
	if !ok {
		return
	}
	if v := c.Query("cursor"); v != "" {
		t, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			Problem(c, http.StatusBadRequest, "request.cursor", "Bad cursor", "the cursor is not valid")
			return
		}
		f.Before = t
	}
	f.Limit, _ = strconv.Atoi(c.Query("limit"))
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 30
	}
	ns, err := d.Store.Q().ListNotifications(c.Request.Context(), f)
	if err != nil {
		d.fail(c, err)
		return
	}
	out, next := make([]gin.H, 0, len(ns)), ""
	for _, n := range ns {
		out = append(out, notificationJSON(n))
	}
	if len(ns) == f.Limit {
		next = ns[len(ns)-1].UpdatedAt.Format(time.RFC3339Nano)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "next_cursor": next})
}

func (d *Deps) notificationCount(c *gin.Context) {
	n, err := d.Store.Q().CountUnread(c.Request.Context(), actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread": n})
}

func (d *Deps) patchNotification(c *gin.Context) {
	var b struct {
		State  *string `json:"state"`
		Pinned *bool   `json:"pinned"`
	}
	if c.ShouldBindJSON(&b) != nil {
		bad(c)
		return
	}
	if b.State != nil && (*b.State == "all" || !notifStates[*b.State]) {
		Problem(c, http.StatusBadRequest, "notification.state", "Bad state", "state must be unread, read or done")
		return
	}
	ctx := c.Request.Context()
	n, err := d.Store.Q().NotificationByID(ctx, c.Param("id"))
	if err != nil || n.PrincipalID != actor(c).ID {
		Problem(c, http.StatusNotFound, "notification.not_found", "Not found", "notification not found")
		return
	}
	if err := d.Store.Tx(ctx, func(q *store.Q) error { return q.PatchNotification(ctx, n.ID, b.State, b.Pinned, time.Now()) }); err != nil {
		d.fail(c, err)
		return
	}
	n, _ = d.Store.Q().NotificationByID(ctx, n.ID)
	c.JSON(http.StatusOK, notificationJSON(n))
}

// markNotifications is PUT /user/notifications: mark every matching notification read or done.
func (d *Deps) markNotifications(c *gin.Context) {
	var b struct {
		State string `json:"state"`
	}
	if c.ShouldBindJSON(&b) != nil || (b.State != "read" && b.State != "done") {
		Problem(c, http.StatusBadRequest, "notification.state", "Bad state", "state must be read or done")
		return
	}
	f, ok := d.notifFilter(c)
	if !ok {
		return
	}
	if c.Query("state") == "" {
		f.State = "all"
		if b.State == "done" {
			f.State = "all" // read and unread rows move to done; done rows stay
		}
	}
	var n int64
	err := d.Store.Tx(c.Request.Context(), func(q *store.Q) (e error) { n, e = q.MarkNotifications(c.Request.Context(), f, b.State); return })
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": n})
}

func (d *Deps) getNotificationSettings(c *gin.Context) {
	prefs, err := d.Store.Q().NotificationPrefs(c.Request.Context(), actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	reasons := gin.H{}
	for _, r := range notify.Reasons {
		on, set := prefs[r]
		reasons[r] = !set || on
	}
	c.JSON(http.StatusOK, gin.H{"reasons": reasons})
}

func (d *Deps) putNotificationSettings(c *gin.Context) {
	var b struct {
		Reasons map[string]bool `json:"reasons"`
	}
	if c.ShouldBindJSON(&b) != nil {
		bad(c)
		return
	}
	known := map[string]bool{}
	for _, r := range notify.Reasons {
		known[r] = true
	}
	for r := range b.Reasons {
		if !known[r] {
			Problem(c, http.StatusBadRequest, "notification.reason", "Unknown reason", "unknown notification reason "+r)
			return
		}
	}
	ctx := c.Request.Context()
	err := d.Store.Tx(ctx, func(q *store.Q) error {
		for r, on := range b.Reasons {
			if err := q.SetNotificationPref(ctx, actor(c).ID, r, on); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		d.fail(c, err)
		return
	}
	d.getNotificationSettings(c)
}

func (d *Deps) mountNotifications(a gin.IRoutes) {
	a.GET("/user/notifications", d.listNotifications)
	a.GET("/user/notifications/count", d.notificationCount)
	a.PUT("/user/notifications", d.markNotifications)
	a.PATCH("/user/notifications/:id", d.patchNotification)
	a.GET("/user/notification_settings", d.getNotificationSettings)
	a.PUT("/user/notification_settings", d.putNotificationSettings)
}
