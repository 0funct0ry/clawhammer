package api

import (
	"net"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// SSHInfo describes the running SSH server to the HTTP layer.
type SSHInfo struct {
	// CloneHost is the configured ssh.clone_host ("" to derive it from the public URL).
	CloneHost string
	// Port is the port the SSH server listens on.
	Port string
	// HostKeyFingerprint is the SHA256 fingerprint of the host key; HostKeyType its algorithm.
	HostKeyFingerprint, HostKeyType string
}

// SSHMeta is the ssh part of /api/v1/meta.
type SSHMeta struct {
	Host               string `json:"host"`
	HostKeyFingerprint string `json:"host_key_fingerprint"`
	HostKeyType        string `json:"host_key_type"`
}

// sshCloneHost returns the host[:port] shown in SSH clone URLs, or "" when SSH is off. Port
// 22 is omitted.
func (d *Deps) sshCloneHost(c *gin.Context) string {
	if d.SSH == nil {
		return ""
	}
	if d.SSH.CloneHost != "" {
		return d.SSH.CloneHost
	}
	host := "localhost"
	if u, err := url.Parse(d.baseURL(c)); err == nil && u.Hostname() != "" {
		host = u.Hostname()
	}
	if d.SSH.Port == "" || d.SSH.Port == "22" {
		return host
	}
	return net.JoinHostPort(host, d.SSH.Port)
}

func (d *Deps) sshMeta(c *gin.Context) *SSHMeta {
	if d.SSH == nil {
		return nil
	}
	return &SSHMeta{Host: d.sshCloneHost(c), HostKeyFingerprint: d.SSH.HostKeyFingerprint, HostKeyType: d.SSH.HostKeyType}
}

type addKeyReq struct {
	Title    string `json:"title"`
	Key      string `json:"key"`
	ReadOnly *bool  `json:"read_only"`
}

func (d *Deps) listSSHKeys(c *gin.Context) {
	ks, err := d.SSHKeys.List(c.Request.Context(), actor(c).ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": ks})
}

func (d *Deps) addSSHKey(c *gin.Context) {
	var req addKeyReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	k, err := d.SSHKeys.Add(c.Request.Context(), actor(c).ID, req.Title, req.Key)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"key": k})
}

func (d *Deps) removeSSHKey(c *gin.Context) {
	if err := d.SSHKeys.Remove(c.Request.Context(), actor(c).ID, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// deployRepo resolves the Repository of a deploy-key route and checks the token scope.
func (d *Deps) deployRepo(c *gin.Context) *domain.Repo {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil
	}
	if !scopeOK(c, domain.ScopeRepoAdmin, r.ID) {
		return nil
	}
	return r
}

func (d *Deps) listDeployKeys(c *gin.Context) {
	r := d.deployRepo(c)
	if r == nil {
		return
	}
	ks, err := d.SSHKeys.ListDeploy(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": ks})
}

func (d *Deps) addDeployKey(c *gin.Context) {
	var req addKeyReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r := d.deployRepo(c)
	if r == nil {
		return
	}
	readOnly := req.ReadOnly == nil || *req.ReadOnly // deploy keys are read-only unless asked otherwise
	k, err := d.SSHKeys.AddDeploy(c.Request.Context(), actor(c), r, req.Title, req.Key, readOnly)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"key": k})
}

func (d *Deps) removeDeployKey(c *gin.Context) {
	r := d.deployRepo(c)
	if r == nil {
		return
	}
	if err := d.SSHKeys.RemoveDeploy(c.Request.Context(), actor(c), r, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
