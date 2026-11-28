package api

import (
	"encoding/base64"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/review/codeowners"
	"github.com/0funct0ry/clawhammer/internal/service/webedit"
)

type contentsReq struct {
	Message   string `json:"message"`
	Content   string `json:"content"` // base64
	SHA       string `json:"sha"`
	Branch    string `json:"branch"`
	NewBranch string `json:"new_branch"`
	FromPath  string `json:"from_path"`
	SignOff   bool   `json:"signoff"`
}

func (d *Deps) writeRepo(c *gin.Context) (*domain.Repo, bool) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	if !scopeOK(c, domain.ScopeRepoWrite, r.ID) {
		return nil, false
	}
	return r, true
}

// getContents is GET /repos/{o}/{r}/contents/{path}?ref=: the editable text of a file with its
// blob SHA, plus the protection preview for the branch. Binary, oversize and non-branch refs are
// reported as not editable.
func (d *Deps) getContents(c *gin.Context) {
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	p := strings.TrimPrefix(c.Param("path"), "/")
	ref := c.DefaultQuery("ref", r.DefaultBranch)
	rd := d.Repos.Engine.Reader(r.OwnerID, r.ID)
	sha, kind, err := rd.ResolveRev(ref)
	if err != nil {
		d.fail(c, domain.Err(domain.ErrNotFound, "repo.ref_not_found", "ref not found"))
		return
	}
	out := gin.H{"ref": ref, "path": p, "editable": kind == "branch"}
	if kind == "branch" {
		out["preview"] = d.WebEdit.Preview(c.Request.Context(), actor(c), r, ref)
	} else {
		out["reason"] = "files can be edited on branches only"
	}
	if p != "" {
		b, err := rd.Blob(sha, p, d.WebEdit.MaxEditBytes)
		if err != nil {
			d.fail(c, domain.Err(domain.ErrNotFound, "edit.not_found", "file not found"))
			return
		}
		out["sha"], out["size"] = b.SHA, b.Size
		if b.Binary || b.Truncated || b.Mode == "120000" {
			out["editable"], out["reason"] = false, "binary, oversize or linked files cannot be edited here; use Git"
		} else {
			out["content"] = string(b.Content)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (d *Deps) commitResult(c *gin.Context, status int, res *webedit.Result, err error) {
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(status, res)
}

// putContents is PUT /repos/{o}/{r}/contents/{path}: create (no sha), update (sha) or rename (from_path).
func (d *Deps) putContents(c *gin.Context) {
	var req contentsReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	data, err := base64.StdEncoding.DecodeString(req.Content)
	if err != nil {
		bad(c)
		return
	}
	r, ok := d.writeRepo(c)
	if !ok {
		return
	}
	res, err := d.WebEdit.Commit(c.Request.Context(), actor(c), r, webedit.Input{
		Branch: req.Branch, NewBranch: req.NewBranch, Message: req.Message, SignOff: req.SignOff,
		Files: []webedit.File{{Path: strings.TrimPrefix(c.Param("path"), "/"), Content: data, SHA: req.SHA, FromPath: req.FromPath}},
	})
	status := http.StatusOK
	if req.SHA == "" && req.FromPath == "" {
		status = http.StatusCreated
	}
	d.commitResult(c, status, res, err)
}

// deleteContents is DELETE /repos/{o}/{r}/contents/{path}.
func (d *Deps) deleteContents(c *gin.Context) {
	var req contentsReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.writeRepo(c)
	if !ok {
		return
	}
	res, err := d.WebEdit.Commit(c.Request.Context(), actor(c), r, webedit.Input{
		Branch: req.Branch, NewBranch: req.NewBranch, Message: req.Message, SignOff: req.SignOff,
		Files: []webedit.File{{Path: strings.TrimPrefix(c.Param("path"), "/"), Delete: true, SHA: req.SHA}},
	})
	d.commitResult(c, http.StatusOK, res, err)
}

// uploadContents is POST /repos/{o}/{r}/contents (multipart): files[] with a paths[] entry each,
// plus message, branch, new_branch, signoff and overwrite=1 to replace existing files. Files are
// streamed from the request; nothing is buffered beyond the per-file limit.
func (d *Deps) uploadContents(c *gin.Context) {
	r, ok := d.writeRepo(c)
	if !ok {
		return
	}
	mr, err := c.Request.MultipartReader()
	if err != nil {
		bad(c)
		return
	}
	in := webedit.Input{}
	overwrite := false
	var paths []string
	var contents [][]byte
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			bad(c)
			return
		}
		name := part.FormName()
		if name == "files" {
			if len(contents) >= webedit.MaxFiles {
				d.fail(c, domain.Err(domain.ErrInvalid, "edit.files", "too many files"))
				return
			}
			b, err := io.ReadAll(io.LimitReader(part, d.WebEdit.MaxUploadBytes+1))
			if err != nil {
				bad(c)
				return
			}
			contents = append(contents, b)
			continue
		}
		v, _ := io.ReadAll(io.LimitReader(part, 1<<16))
		switch name {
		case "paths":
			paths = append(paths, string(v))
		case "message":
			in.Message = string(v)
		case "branch":
			in.Branch = string(v)
		case "new_branch":
			in.NewBranch = string(v)
		case "signoff":
			in.SignOff, _ = strconv.ParseBool(string(v))
		case "overwrite":
			overwrite, _ = strconv.ParseBool(string(v))
		}
	}
	if len(paths) != len(contents) {
		bad(c)
		return
	}
	for i, p := range paths {
		in.Files = append(in.Files, webedit.File{Path: p, Content: contents[i], Overwrite: overwrite})
	}
	res, err := d.WebEdit.Commit(c.Request.Context(), actor(c), r, in)
	d.commitResult(c, http.StatusCreated, res, err)
}

// checkCodeowners is POST /repos/{o}/{r}/codeowners/check {content}: it returns the owners that
// are not a user, an Organization Team ("org/team") or an Agent, so the editor can flag them before commit.
func (d *Deps) checkCodeowners(c *gin.Context) {
	var req struct {
		Content string `json:"content"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), c.Param("name"))
	if err != nil {
		d.fail(c, err)
		return
	}
	if !scopeOK(c, domain.ScopeRepoRead, r.ID) {
		return
	}
	ctx, q := c.Request.Context(), d.Store.Q()
	unknown := []string{}
	for _, o := range codeowners.Owners(req.Content) {
		ok := false
		if org, team, isTeam := strings.Cut(o, "/"); isTeam {
			if og, err := q.OrgBySlug(ctx, strings.ToLower(org)); err == nil {
				_, err = q.TeamBySlug(ctx, og.ID, strings.ToLower(team))
				ok = err == nil
			}
		} else if _, err := q.UserByUsername(ctx, strings.ToLower(o)); err == nil {
			ok = true
		}
		if !ok {
			unknown = append(unknown, o)
		}
	}
	c.JSON(http.StatusOK, gin.H{"unknown": unknown})
}
