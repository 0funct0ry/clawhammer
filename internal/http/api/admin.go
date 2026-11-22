package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
