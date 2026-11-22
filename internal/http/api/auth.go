package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/store"
)

type sessionBody struct {
	User any    `json:"user"`
	CSRF string `json:"csrf"`
}

func (d *Deps) setCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(CookieName, token, int(d.Auth.SessionTTL/time.Second), "/", "", d.SecureCookies, true)
}

func (d *Deps) startSession(c *gin.Context, u *store.UserRow, status int) {
	tok, s, err := d.Auth.StartSession(c.Request.Context(), u, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		d.fail(c, err)
		return
	}
	d.setCookie(c, tok)
	c.JSON(status, sessionBody{User: s.User.User, CSRF: s.CSRF})
}

func (d *Deps) setupStatus(c *gin.Context) {
	done, err := d.Principal.SetupComplete(c.Request.Context())
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"complete": done})
}

func (d *Deps) setup(c *gin.Context) {
	var in struct {
		Username  string `json:"username"`
		Email     string `json:"email"`
		Password  string `json:"password"`
		PublicURL string `json:"public_url"`
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	u, err := d.Principal.CompleteSetup(c.Request.Context(), in.Username, in.Email, in.Password, in.PublicURL)
	if err != nil {
		d.fail(c, err)
		return
	}
	d.startSession(c, u, http.StatusCreated)
}

func (d *Deps) signIn(c *gin.Context) {
	var in struct{ Login, Password string }
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	tok, s, err := d.Auth.SignIn(c.Request.Context(), in.Login, in.Password, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		d.fail(c, err)
		return
	}
	d.setCookie(c, tok)
	c.JSON(http.StatusOK, sessionBody{User: s.User.User, CSRF: s.CSRF})
}

func (d *Deps) signOut(c *gin.Context) {
	if tok, err := c.Cookie(CookieName); err == nil {
		_ = d.Auth.SignOut(c.Request.Context(), tok)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(CookieName, "", -1, "/", "", d.SecureCookies, true)
	c.Status(http.StatusNoContent)
}

func (d *Deps) register(c *gin.Context) {
	var in struct{ Username, Email, Password, Invite string }
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	u, err := d.Principal.Register(c.Request.Context(), in.Username, in.Email, in.Password, in.Invite)
	if err != nil {
		d.fail(c, err)
		return
	}
	d.startSession(c, u, http.StatusCreated)
}

func (d *Deps) inviteCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"valid": d.Principal.InviteValid(c.Request.Context(), c.Query("token"))})
}

func (d *Deps) currentUser(c *gin.Context) {
	s := session(c)
	c.JSON(http.StatusOK, sessionBody{User: s.User.User, CSRF: s.CSRF})
}

func (d *Deps) updateUser(c *gin.Context) {
	var in struct {
		DisplayName string `json:"display_name"`
		Email       string `json:"email"`
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	u, err := d.Principal.UpdateProfile(c.Request.Context(), session(c).User.ID, in.DisplayName, in.Email)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, sessionBody{User: u.User, CSRF: session(c).CSRF})
}

func (d *Deps) changePassword(c *gin.Context) {
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	tok, _ := c.Cookie(CookieName)
	if err := d.Auth.ChangePassword(c.Request.Context(), session(c).User.ID, in.Current, in.New, tok, d.Principal.PasswordMin); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) profile(c *gin.Context) {
	u, err := d.Principal.Profile(c.Request.Context(), c.Param("user"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u})
}

func (d *Deps) principalProfile(c *gin.Context) {
	u, err := d.Principal.Profile(c.Request.Context(), c.Param("slug"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"kind": "user", "slug": u.Username, "display_name": u.DisplayName})
}
