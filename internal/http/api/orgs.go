package api

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// orgScope enforces the org:admin scope on Organization mutations made with a token.
func orgScope(c *gin.Context) bool { return scopeOK(c, domain.ScopeOrgAdmin, "") }

func (d *Deps) orgFor(c *gin.Context) (*domain.Org, bool) {
	o, _, err := d.Orgs.Get(c.Request.Context(), c.Param("org"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	return o, true
}

func (d *Deps) orgJSON(c *gin.Context, o *domain.Org) gin.H {
	a := actor(c)
	role := ""
	if a != nil {
		role, _ = d.Store.Q().OrgRole(c.Request.Context(), o.ID, a.ID)
	}
	return gin.H{"org": o, "role": role, "can_manage": d.Orgs.IsOwner(c.Request.Context(), a, o),
		"can_create_repo": d.Repos.Access.CanCreate(c.Request.Context(), a, o)}
}

type orgReq struct {
	Slug         string  `json:"slug"`
	DisplayName  *string `json:"display_name"`
	Description  *string `json:"description"`
	MemberCreate *bool   `json:"member_create"`
	Website      *string `json:"website"`
	Location     *string `json:"location"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (d *Deps) listOrgs(c *gin.Context) {
	var orgs []*domain.Org
	var err error
	if c.Query("all") == "1" && actor(c).IsSiteAdmin {
		orgs, err = d.Orgs.ListAll(c.Request.Context())
	} else {
		orgs, err = d.Orgs.ListForUser(c.Request.Context(), actor(c))
	}
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"orgs": orgs})
}

func (d *Deps) createOrg(c *gin.Context) {
	var req orgReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if !orgScope(c) || !d.orgCreationAllowed(c) {
		return
	}
	o, err := d.Orgs.Create(c.Request.Context(), actor(c), req.Slug, deref(req.DisplayName), deref(req.Description))
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, d.orgJSON(c, o))
}

func (d *Deps) getOrg(c *gin.Context) {
	if o, ok := d.orgFor(c); ok {
		c.JSON(http.StatusOK, d.orgJSON(c, o))
	}
}

func (d *Deps) updateOrg(c *gin.Context) {
	var req orgReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	o, err := d.Orgs.Update(c.Request.Context(), actor(c), o, req.DisplayName, req.Description, req.Website, req.Location, req.MemberCreate)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.orgJSON(c, o))
}

func (d *Deps) renameOrg(c *gin.Context) {
	var req orgReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	o, err := d.Orgs.Rename(c.Request.Context(), actor(c), o, req.Slug)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.orgJSON(c, o))
}

func (d *Deps) deleteOrg(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.Delete(c.Request.Context(), actor(c), o); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listOrgMembers(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok {
		return
	}
	m, err := d.Orgs.Members(c.Request.Context(), actor(c), o)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"members": m})
}

func (d *Deps) setOrgMember(c *gin.Context) {
	var req struct {
		Role string `json:"role"`
	}
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.SetMember(c.Request.Context(), actor(c), o, c.Param("user"), req.Role); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) removeOrgMember(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.RemoveMember(c.Request.Context(), actor(c), o, c.Param("user")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) transferOrgOwner(c *gin.Context) {
	var req struct {
		Owner string `json:"owner"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.TransferOwnership(c.Request.Context(), actor(c), o, req.Owner); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listTeams(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok {
		return
	}
	t, err := d.Orgs.Teams(c.Request.Context(), actor(c), o)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"teams": t})
}

func (d *Deps) createTeam(c *gin.Context) {
	var req struct {
		Slug        string `json:"slug"`
		Name        string `json:"name"`
		DefaultRole string `json:"default_role"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	t, err := d.Orgs.CreateTeam(c.Request.Context(), actor(c), o, req.Slug, req.Name, req.DefaultRole)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"team": t})
}

func (d *Deps) getTeam(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	t, err := d.Orgs.Team(ctx, actor(c), o, c.Param("team"))
	if err != nil {
		d.fail(c, err)
		return
	}
	m, err := d.Orgs.TeamMembers(ctx, actor(c), o, t.Slug)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"team": t, "members": m})
}

func (d *Deps) deleteTeam(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.DeleteTeam(c.Request.Context(), actor(c), o, c.Param("team")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) addTeamMember(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.AddTeamMember(c.Request.Context(), actor(c), o, c.Param("team"), c.Param("user")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) removeTeamMember(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.RemoveTeamMember(c.Request.Context(), actor(c), o, c.Param("team"), c.Param("user")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// createOrgRepo is POST /orgs/:org/repos: a Repository owned by the Organization.
func (d *Deps) createOrgRepo(c *gin.Context) {
	var req createRepoReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	if !scopeOK(c, domain.ScopeRepoWrite, "") {
		return
	}
	r, err := d.Repos.Create(c.Request.Context(), actor(c), repo.CreateParams{Owner: c.Param("org"), Name: req.Name,
		Description: req.Description, Visibility: req.Visibility, DefaultBranch: req.DefaultBranch, Readme: req.Readme,
		Gitignore: req.Gitignore, License: req.License, AgentsMD: req.AgentsMD})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, d.repoJSON(c, r))
}

// owner resolves a slug to a user or an Organization (old slugs answer with redirect_to).
func (d *Deps) owner(c *gin.Context) {
	ctx := c.Request.Context()
	slug := c.Param("slug")
	if u, err := d.Principal.Profile(ctx, slug); err == nil {
		c.JSON(http.StatusOK, gin.H{"kind": "user", "slug": u.Username, "display_name": u.DisplayName})
		return
	}
	o, redirected, err := d.Orgs.Get(ctx, slug)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := d.orgJSON(c, o)
	out["kind"] = "org"
	if redirected {
		out["redirect_to"] = o.Slug
	}
	c.JSON(http.StatusOK, out)
}

// ---- repository access ----

func (d *Deps) repoAdmin(c *gin.Context) (*domain.Repo, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	if !scopeOK(c, domain.ScopeRepoAdmin, r.ID) {
		return nil, false
	}
	return r, true
}

func (d *Deps) listAccess(c *gin.Context) {
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	g, err := d.Repos.Grants(c.Request.Context(), actor(c), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"grants": g})
}

func (d *Deps) putCollaborator(c *gin.Context) {
	var req struct {
		Role string `json:"role"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	if err := d.Repos.AddCollaborator(c.Request.Context(), actor(c), r, c.Param("user"), req.Role); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) deleteCollaborator(c *gin.Context) {
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	if err := d.Repos.RemoveCollaborator(c.Request.Context(), actor(c), r, c.Param("user")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) putTeamGrant(c *gin.Context) {
	var req struct {
		Role string `json:"role"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	if err := d.Repos.GrantTeam(c.Request.Context(), actor(c), r, c.Param("team"), req.Role); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) deleteTeamGrant(c *gin.Context) {
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	if err := d.Repos.RevokeTeam(c.Request.Context(), actor(c), r, c.Param("team")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) renameRepo(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	r, err := d.Repos.Rename(c.Request.Context(), actor(c), r, req.Name)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.repoJSON(c, r))
}

// transferRepo is POST /repos/{o}/{r}/transfer: it files a request the target must accept.
// A site administrator may pass force to move the Repository at once.
func (d *Deps) transferRepo(c *gin.Context) {
	var req struct {
		Owner string `json:"owner"`
		Name  string `json:"name"`
		Force bool   `json:"force"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	moved, t, err := d.Repos.RequestTransfer(c.Request.Context(), actor(c), r, req.Owner, req.Name, req.Force)
	if err != nil {
		d.fail(c, err)
		return
	}
	if moved != nil {
		c.JSON(http.StatusOK, d.repoJSON(c, moved))
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"transfer": t})
}

// pendingTransfer is GET /repos/{o}/{r}/transfer.
func (d *Deps) pendingTransfer(c *gin.Context) {
	r, err := d.Repos.Resolve(c.Request.Context(), c.Param("owner"), c.Param("name"))
	if err == nil {
		var t *store.RepoTransfer
		if t, err = d.Repos.PendingTransfer(c.Request.Context(), actor(c), r); err == nil {
			c.JSON(http.StatusOK, gin.H{"transfer": t})
			return
		}
	}
	d.fail(c, err)
}

// transferAction answers a pending transfer: accept, or reject/cancel.
func (d *Deps) transferAction(accept bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		r, err := d.Repos.Resolve(ctx, c.Param("owner"), c.Param("name"))
		if err != nil {
			d.fail(c, err)
			return
		}
		if accept {
			var moved *domain.Repo
			if moved, err = d.Repos.AcceptTransfer(ctx, actor(c), r); err == nil {
				c.JSON(http.StatusOK, d.repoJSON(c, moved))
				return
			}
		} else if err = d.Repos.RejectTransfer(ctx, actor(c), r); err == nil {
			c.Status(http.StatusNoContent)
			return
		}
		d.fail(c, err)
	}
}

// incomingTransfers is GET /user/transfers.
func (d *Deps) incomingTransfers(c *gin.Context) {
	ts, err := d.Repos.IncomingTransfers(c.Request.Context(), actor(c))
	if err != nil {
		d.fail(c, err)
		return
	}
	if ts == nil {
		ts = []*store.RepoTransfer{}
	}
	c.JSON(http.StatusOK, gin.H{"transfers": ts})
}

// renameUser is POST /user/rename: the old username redirects for 90 days.
func (d *Deps) renameUser(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	u, err := d.Principal.Rename(c.Request.Context(), actor(c), req.Username)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u})
}

// searchUsers is GET /users?q=: signed-in users get up to 8 name suggestions for the add-member
// and collaborator fields. It needs a non-empty prefix, so it cannot dump the user list.
func (d *Deps) searchUsers(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusOK, gin.H{"users": []domain.OrgMemberRow{}})
		return
	}
	us, err := d.Store.Q().SearchUsers(c.Request.Context(), q, 8)
	if err != nil {
		d.fail(c, err)
		return
	}
	if us == nil {
		us = []domain.OrgMemberRow{}
	}
	c.JSON(http.StatusOK, gin.H{"users": us})
}

func (d *Deps) deleteRepo(c *gin.Context) {
	r, ok := d.repoAdmin(c)
	if !ok {
		return
	}
	if err := d.Repos.Delete(c.Request.Context(), actor(c), r); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listOrgLabels(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok {
		return
	}
	ls, err := d.Orgs.Labels(c.Request.Context(), o)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"labels": ls})
}

func (d *Deps) createOrgLabel(c *gin.Context) {
	var req domain.Label
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	l, err := d.Orgs.CreateLabel(c.Request.Context(), actor(c), o, req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, l)
}

func (d *Deps) updateOrgLabel(c *gin.Context) {
	var req domain.Label
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	l, err := d.Orgs.UpdateLabel(c.Request.Context(), actor(c), o, c.Param("label"), req)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, l)
}

func (d *Deps) deleteOrgLabel(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.DeleteLabel(c.Request.Context(), actor(c), o, c.Param("label")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) uploadOrgAvatar(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	b, err := io.ReadAll(io.LimitReader(c.Request.Body, domain.MaxAvatarBytes+1))
	if err != nil {
		bad(c)
		return
	}
	if err := d.Orgs.SetAvatar(c.Request.Context(), actor(c), o, b); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) deleteOrgAvatar(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	if err := d.Orgs.SetAvatar(c.Request.Context(), actor(c), o, nil); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) orgAuditLog(c *gin.Context) {
	o, ok := d.orgFor(c)
	if !ok || !orgScope(c) {
		return
	}
	per, _ := strconv.Atoi(c.DefaultQuery("per", "50"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if per < 1 || per > 200 {
		per = 50
	}
	if page < 1 {
		page = 1
	}
	rows, err := d.Orgs.AuditLog(c.Request.Context(), actor(c), o, auditFilter(c), per, (page-1)*per)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"entries": rows, "page": page, "per": per})
}
