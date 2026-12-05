package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/service/review"
)

func (d *Deps) getReviews(c *gin.Context) {
	r, ok := d.issueRepoRead(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 {
		return
	}
	o, err := d.Reviews.Get(c.Request.Context(), actor(c), r, n)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

type reviewCommentReq struct {
	Path      string `json:"path"`
	Side      string `json:"side"`
	Line      int    `json:"line"`
	StartLine int    `json:"start_line"`
	Body      string `json:"body"`
	ReplyTo   string `json:"reply_to"`
	Single    bool   `json:"single"`
}

func (d *Deps) addReviewComment(c *gin.Context) {
	var req reviewCommentReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	cm, err := d.Reviews.AddComment(c.Request.Context(), actor(c), r, n, review.CommentInput{
		Path: req.Path, Side: req.Side, Line: req.Line, StartLine: req.StartLine, Body: req.Body, ReplyTo: req.ReplyTo, Single: req.Single})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, cm)
}

func (d *Deps) editReviewComment(c *gin.Context) {
	var req struct {
		Body string `json:"body"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	cm, err := d.Reviews.EditComment(c.Request.Context(), actor(c), r, n, c.Param("id"), req.Body)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cm)
}

func (d *Deps) deleteReviewComment(c *gin.Context) {
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	if err := d.Reviews.DeleteComment(c.Request.Context(), actor(c), r, n, c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) resolveReviewThread(c *gin.Context) {
	var req struct {
		Resolved bool `json:"resolved"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	if err := d.Reviews.Resolve(c.Request.Context(), actor(c), r, n, c.Param("id"), req.Resolved); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) submitReview(c *gin.Context) {
	var req struct {
		State string `json:"state"`
		Body  string `json:"body"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	v, err := d.Reviews.Submit(c.Request.Context(), actor(c), r, n, review.SubmitInput{State: req.State, Body: req.Body})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, v)
}

func (d *Deps) dismissReview(c *gin.Context) {
	var req struct {
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	v, err := d.Reviews.Dismiss(c.Request.Context(), actor(c), r, n, c.Param("id"), req.Reason)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (d *Deps) requestReviewers(c *gin.Context) {
	var req struct {
		Reviewers []string `json:"reviewers"`
	}
	if c.ShouldBindJSON(&req) != nil || len(req.Reviewers) == 0 {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	rr, err := d.Reviews.RequestReviewers(c.Request.Context(), actor(c), r, n, req.Reviewers)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rr)
}

func (d *Deps) removeReviewer(c *gin.Context) {
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	if err := d.Reviews.RemoveReviewer(c.Request.Context(), actor(c), r, n, c.Param("slug")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) applySuggestions(c *gin.Context) {
	var req struct {
		Comments []string `json:"comments"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.issueRepo(c)
	n, ok2 := pullNumber(c)
	if !ok || !ok2 || !pullsWrite(c, r.ID) {
		return
	}
	sha, err := d.Reviews.ApplySuggestions(c.Request.Context(), actor(c), r, n, req.Comments)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"commit": sha})
}
