package api

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/service/principal"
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
	ip := c.ClientIP()
	if d.Lockout != nil {
		if wait := d.Lockout.Check(ip, in.Login); wait > 0 {
			c.Header("Retry-After", retryAfter(wait))
			Problem(c, http.StatusTooManyRequests, "auth.rate_limited", "Too many sign-in attempts", "Too many failed sign-ins for this account or address. Wait "+retryAfter(wait)+" seconds and try again.")
			return
		}
	}
	tok, s, err := d.Auth.SignIn(c.Request.Context(), in.Login, in.Password, ip, c.Request.UserAgent())
	if err != nil {
		if d.Lockout != nil {
			d.Lockout.Fail(ip, in.Login)
		}
		d.fail(c, err)
		return
	}
	if d.Lockout != nil {
		d.Lockout.Succeed(ip, in.Login)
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
		if d.Agents && d.AgentSvc != nil {
			if a, aerr := d.AgentSvc.Get(c.Request.Context(), actor(c), c.Param("slug")); aerr == nil {
				c.JSON(http.StatusOK, gin.H{"kind": "agent", "slug": a.Slug, "display_name": a.DisplayName, "sponsor": a.Sponsor,
					"client": a.Client, "provider": a.Provider, "model": a.Model, "paused": a.Paused})
				return
			}
		}
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"kind": "user", "slug": u.Username, "display_name": u.DisplayName})
}

func (d *Deps) updatePublicProfile(c *gin.Context) {
	var in struct {
		DisplayName string `json:"display_name"`
		Bio         string `json:"bio"`
		Website     string `json:"website"`
		Location    string `json:"location"`
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	ctx, me := c.Request.Context(), session(c).User
	if err := d.Principal.UpdatePublicProfile(ctx, me.ID, in.Bio, in.Website, in.Location); err != nil {
		d.fail(c, err)
		return
	}
	u, err := d.Principal.UpdateProfile(ctx, me.ID, in.DisplayName, me.Email)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, sessionBody{User: u.User, CSRF: session(c).CSRF})
}

func (d *Deps) setPreferences(c *gin.Context) {
	var in struct {
		Theme    string `json:"theme"`
		TabSize  int    `json:"tab_size"`
		DiffView string `json:"diff_view"`
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	if err := d.Principal.SetPreferences(c.Request.Context(), session(c).User.ID, in.Theme, in.TabSize, in.DiffView); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listSessions(c *gin.Context) {
	ss, err := d.Principal.Sessions(c.Request.Context(), session(c).User.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"sessions": ss, "current": session(c).ID})
}

func (d *Deps) revokeSession(c *gin.Context) {
	if err := d.Principal.RevokeSession(c.Request.Context(), session(c).User.ID, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listEmails(c *gin.Context) {
	es, err := d.Principal.Emails(c.Request.Context(), session(c).User)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"emails": es})
}

func (d *Deps) addEmail(c *gin.Context) {
	var in struct{ Email string }
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	tok, err := d.Principal.AddEmail(c.Request.Context(), session(c).User, in.Email)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"verification_token": tok})
}

func (d *Deps) verifyEmail(c *gin.Context) {
	var in struct{ Token string }
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	if err := d.Principal.VerifyEmail(c.Request.Context(), session(c).User.ID, in.Token); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) removeEmail(c *gin.Context) {
	if err := d.Principal.RemoveEmail(c.Request.Context(), session(c).User.ID, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) makePrimaryEmail(c *gin.Context) {
	if err := d.Principal.MakePrimaryEmail(c.Request.Context(), session(c).User, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) uploadAvatar(c *gin.Context) {
	b, err := io.ReadAll(io.LimitReader(c.Request.Body, principal.MaxAvatarBytes+1))
	if err != nil {
		bad(c)
		return
	}
	if err := d.Principal.SetAvatar(c.Request.Context(), session(c).User.ID, b); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) deleteAvatar(c *gin.Context) {
	if err := d.Principal.SetAvatar(c.Request.Context(), session(c).User.ID, nil); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) serveAvatar(c *gin.Context) {
	b, ct, ok := d.Principal.AvatarBytes(c.Request.Context(), c.Param("slug"))
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, ct, b)
}

func (d *Deps) deleteAccount(c *gin.Context) {
	var in struct{ Password string }
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	if err := d.Principal.DeleteAccount(c.Request.Context(), session(c).User, in.Password); err != nil {
		d.fail(c, err)
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(CookieName, "", -1, "/", "", d.SecureCookies, true)
	c.Status(http.StatusNoContent)
}
