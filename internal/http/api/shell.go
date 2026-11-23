package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (d *Deps) searchMilestones(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Explore.Milestones(c.Request.Context(), actor(c), c.Query("q"), c.Query("state"), c.Query("sort"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) exploreRepos(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Explore.Repos(c.Request.Context(), actor(c), c.Query("q"), c.Query("sort"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) exploreUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Explore.Users(c.Request.Context(), c.Query("q"), c.Query("sort"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) exploreOrgs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Explore.Orgs(c.Request.Context(), c.Query("q"), c.Query("sort"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (d *Deps) feed(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	p, err := d.Explore.Feed(c.Request.Context(), actor(c), c.Query("context"), c.Query("cursor"), limit)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}
