package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

type protectionReq struct {
	Kind     string                 `json:"kind"`
	Pattern  string                 `json:"pattern"`
	Rules    domain.ProtectionRules `json:"rules"`
	Priority int                    `json:"priority"`
}

func (d *Deps) listProtection(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	rs, err := d.Protect.List(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"rules": rs})
}

func (d *Deps) createProtection(c *gin.Context) {
	var req protectionReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r := d.deployRepo(c)
	if r == nil {
		return
	}
	if req.Kind == "" {
		req.Kind = "branch"
	}
	p := &domain.ProtectionRule{Kind: req.Kind, Pattern: req.Pattern, Rules: req.Rules, Priority: req.Priority}
	if err := d.Protect.Create(c.Request.Context(), actor(c), r, p); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (d *Deps) updateProtection(c *gin.Context) {
	var req protectionReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r := d.deployRepo(c)
	if r == nil {
		return
	}
	p := &domain.ProtectionRule{ID: c.Param("id"), Pattern: req.Pattern, Rules: req.Rules, Priority: req.Priority}
	if err := d.Protect.Update(c.Request.Context(), actor(c), r, p); err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) deleteProtection(c *gin.Context) {
	r := d.deployRepo(c)
	if r == nil {
		return
	}
	if err := d.Protect.Delete(c.Request.Context(), actor(c), r, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) previewProtection(c *gin.Context) {
	r, ok := d.issueRepo(c)
	if !ok {
		return
	}
	kind := c.DefaultQuery("kind", "branch")
	m, err := d.Protect.Preview(c.Request.Context(), actor(c), r, kind, c.Query("pattern"))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"matches": m})
}

func (d *Deps) listGPGKeys(c *gin.Context) {
	ks, err := d.Sigs.ListGPGKeys(c.Request.Context(), actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": ks})
}

func (d *Deps) addGPGKey(c *gin.Context) {
	var req struct {
		Key string `json:"key"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	k, err := d.Sigs.AddGPGKey(c.Request.Context(), actor(c).ID, req.Key)
	if err != nil {
		d.fail(c, err)
		return
	}
	k.Armored = ""
	c.JSON(http.StatusCreated, gin.H{"key": k})
}

func (d *Deps) removeGPGKey(c *gin.Context) {
	if err := d.Sigs.RemoveGPGKey(c.Request.Context(), actor(c).ID, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) setSSHSigning(c *gin.Context) {
	var req struct {
		Signing bool `json:"signing"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if err := d.Sigs.SetSSHSigning(c.Request.Context(), actor(c).ID, c.Param("id"), req.Signing); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
