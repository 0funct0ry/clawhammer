package api

import (
	"encoding/xml"
	"errors"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/archive"
	"github.com/0funct0ry/clawhammer/internal/service/release"
	"github.com/0funct0ry/clawhammer/internal/store"
	"github.com/gin-gonic/gin"
)

// releaseRepo loads the Repository, checks the PAT scope and the Releases feature switch
// (a switched-off feature answers 404 everywhere).
func (d *Deps) releaseRepo(c *gin.Context, write bool) (*domain.Repo, bool) {
	name := c.Param("name")
	if name == "" {
		name = c.Param("repo") // web routes are /:owner/:repo/...
	}
	r, err := d.Repos.Get(c.Request.Context(), actor(c), c.Param("owner"), name)
	if err != nil {
		d.fail(c, err)
		return nil, false
	}
	scope := domain.ScopeRepoRead
	if write {
		scope = domain.ScopeRepoWrite
	}
	if !scopeOK(c, scope, r.ID) {
		return nil, false
	}
	if f, err := d.Repos.Features(c.Request.Context(), r); err == nil && !f.Releases {
		Problem(c, http.StatusNotFound, "feature.disabled", "Not found", "releases are switched off for this Repository")
		return nil, false
	}
	return r, true
}

type releaseAuthor struct {
	Slug string `json:"slug"`
	Kind string `json:"kind"`
}

type assetJSON struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	ContentType string `json:"content_type"`
	Downloads   int64  `json:"downloads"`
	Generated   bool   `json:"generated"`
	SourceRun   string `json:"source_run,omitempty"`
	URL         string `json:"url"`
}

func (d *Deps) assetJSON(c *gin.Context, r *domain.Repo, tag string, a *release.AssetView) assetJSON {
	base := d.baseURL(c) + "/" + r.Owner + "/" + r.Name + "/releases/download/" + tag + "/"
	return assetJSON{ID: a.ID, Name: a.Name, Size: a.Size, SHA256: a.SHA256, ContentType: a.ContentType, Downloads: a.Downloads,
		Generated: a.Generated, URL: base + url.PathEscape(a.Name)}
}

func (d *Deps) releaseJSON(c *gin.Context, r *domain.Repo, v *release.View) gin.H {
	ctx := c.Request.Context()
	web := d.baseURL(c) + "/" + r.Owner + "/" + r.Name
	api := d.baseURL(c) + "/api/v1/repos/" + r.Owner + "/" + r.Name
	assets := []assetJSON{}
	if list, err := d.Releases.Assets(ctx, v.ReleaseRow); err == nil {
		for _, a := range list {
			assets = append(assets, d.assetJSON(c, r, v.Tag, a))
		}
	}
	author := releaseAuthor{Slug: "clawhammer", Kind: "system"}
	if v.AuthorKind != "system" && v.AuthorID != "" {
		if u, err := d.Store.Q().UserByID(ctx, v.AuthorID); err == nil {
			author = releaseAuthor{Slug: u.Username, Kind: v.AuthorKind}
		}
	}
	enc := url.PathEscape(v.Tag)
	return gin.H{
		"id": v.ID, "tag": v.Tag, "target_sha": v.TargetSHA, "target_ref": v.TargetRef, "title": v.Title, "notes": v.Notes,
		"draft": v.Draft, "prerelease": v.Prerelease, "latest": v.Latest, "latest_mode": v.LatestMode,
		"tag_missing": v.TagMissing, "tag_moved": v.TagMoved, "created_at": v.CreatedAt, "published_at": v.PublishedAt,
		"author": author, "created_via": v.CreatedVia, "source_run": v.SourceRunID, "assets": assets,
		"checksums":       gin.H{"url": web + "/releases/download/" + v.Tag + "/" + release.ChecksumsName, "generated": true},
		"source_archives": gin.H{"zip": web + "/archive/" + v.Tag + ".zip", "tar_gz": web + "/archive/" + v.Tag + ".tar.gz"},
		"url":             api + "/releases/" + enc, "html_url": web + "/releases/tag/" + v.Tag,
	}
}

func pageParams(c *gin.Context) (offset, limit int) {
	limit, _ = strconv.Atoi(c.Query("limit"))
	if limit < 1 || limit > 100 {
		limit = 30
	}
	offset, _ = strconv.Atoi(c.Query("cursor"))
	if offset < 0 {
		offset = 0
	}
	return
}

func (d *Deps) listReleases(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	off, limit := pageParams(c)
	list, err := d.Releases.List(c.Request.Context(), actor(c), r, 0, 5000)
	if err != nil {
		d.fail(c, err)
		return
	}
	var filtered []*release.View
	for _, v := range list {
		if q := c.Query("draft"); q != "" && v.Draft != (q == "true") {
			continue
		}
		if q := c.Query("prerelease"); q != "" && v.Prerelease != (q == "true") {
			continue
		}
		filtered = append(filtered, v)
	}
	items, next := []gin.H{}, ""
	for i := off; i < len(filtered) && i < off+limit; i++ {
		items = append(items, d.releaseJSON(c, r, filtered[i]))
	}
	if off+limit < len(filtered) {
		next = strconv.Itoa(off + limit)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "next_cursor": next})
}

func (d *Deps) getLatestRelease(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	v, err := d.Releases.Latest(c.Request.Context(), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	respond(c, d.releaseJSON(c, r, v))
}

func (d *Deps) getRelease(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	tag := c.Param("tag")
	if t := c.Param("rest"); t != "" {
		tag = strings.TrimPrefix(t, "/")
	}
	v, err := d.Releases.Get(c.Request.Context(), actor(c), r, tag)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", etag(v.UpdatedAt))
	c.JSON(http.StatusOK, d.releaseJSON(c, r, v))
}

type createReleaseReq struct {
	TagName       string `json:"tag_name"`
	Target        string `json:"target"`
	Title         string `json:"title"`
	Notes         string `json:"notes"`
	Draft         bool   `json:"draft"`
	Prerelease    *bool  `json:"prerelease"`
	MakeLatest    string `json:"make_latest"`
	GenerateNotes bool   `json:"generate_notes"`
}

func (d *Deps) createRelease(c *gin.Context) {
	var req createReleaseReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	notes := req.Notes
	if req.GenerateNotes && notes == "" {
		g, err := d.Releases.GenerateNotes(c.Request.Context(), actor(c), r, release.NotesInput{Tag: req.TagName, Target: req.Target})
		if err != nil {
			d.fail(c, err)
			return
		}
		notes = g.Body
		if req.Title == "" {
			req.Title = g.Title
		}
	}
	via := "api"
	if c.GetHeader("X-Clawhammer-Client") == "cli" {
		via = "cli"
	} else if session(c) != nil && viaToken(c) == nil {
		via = "ui"
	}
	v, err := d.Releases.Create(c.Request.Context(), actor(c), r, release.CreateInput{Tag: req.TagName, Target: req.Target, Title: req.Title,
		Notes: notes, Draft: req.Draft, Prerelease: req.Prerelease, MakeLatest: req.MakeLatest, Via: via})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", etag(v.UpdatedAt))
	c.JSON(http.StatusCreated, d.releaseJSON(c, r, v))
}

type patchReleaseReq struct {
	TagName    *string `json:"tag_name"`
	Target     *string `json:"target"`
	Title      *string `json:"title"`
	Notes      *string `json:"notes"`
	Draft      *bool   `json:"draft"`
	Prerelease *bool   `json:"prerelease"`
	MakeLatest *string `json:"make_latest"`
}

func (d *Deps) patchRelease(c *gin.Context) {
	var req patchReleaseReq
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	ctx, tag := c.Request.Context(), c.Param("tag")
	if m := c.GetHeader("If-Match"); m != "" {
		cur, err := d.Releases.Get(ctx, actor(c), r, tag)
		if err != nil {
			d.fail(c, err)
			return
		}
		if m != etag(cur.UpdatedAt) {
			Problem(c, http.StatusPreconditionFailed, "release.stale", "Precondition failed", "the Release changed since you loaded it")
			return
		}
	}
	v, err := d.Releases.Update(ctx, actor(c), r, tag, release.UpdateInput{Tag: req.TagName, Target: req.Target, Title: req.Title,
		Notes: req.Notes, Draft: req.Draft, Prerelease: req.Prerelease, MakeLatest: req.MakeLatest})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Header("ETag", etag(v.UpdatedAt))
	c.JSON(http.StatusOK, d.releaseJSON(c, r, v))
}

func (d *Deps) deleteRelease(c *gin.Context) {
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	if err := d.Releases.Delete(c.Request.Context(), actor(c), r, c.Param("tag"), c.Query("delete_tag") == "true"); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (d *Deps) listReleaseAssets(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	v, err := d.Releases.Get(c.Request.Context(), actor(c), r, c.Param("tag"))
	if err != nil {
		d.fail(c, err)
		return
	}
	list, _ := d.Releases.Assets(c.Request.Context(), v.ReleaseRow)
	items := []assetJSON{}
	for _, a := range list {
		items = append(items, d.assetJSON(c, r, v.Tag, a))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "next_cursor": ""})
}

func (d *Deps) uploadReleaseAsset(c *gin.Context) {
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	max := d.Releases.MaxAssetSize
	if max <= 0 {
		max = release.DefaultMaxAssetSize
	}
	if c.Request.ContentLength > max+(1<<20) {
		d.fail(c, domain.Err(domain.ErrTooLarge, "release.asset_too_large", "the asset exceeds the size limit"))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max+(1<<20))
	in := release.UploadInput{Name: strings.TrimSpace(c.Query("name")), Declared: -1, Replace: c.Query("replace") == "true"}
	ct, params, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if ct == "multipart/form-data" {
		mr := multipart.NewReader(c.Request.Body, params["boundary"])
		for {
			p, err := mr.NextPart()
			if err != nil {
				d.fail(c, domain.Err(domain.ErrInvalid, "release.asset_missing", "no attachment part in the upload"))
				return
			}
			if p.FormName() != "attachment" {
				continue
			}
			if in.Name == "" {
				in.Name = strings.TrimSpace(p.FileName())
			}
			in.ContentType, in.Body = p.Header.Get("Content-Type"), p
			break
		}
	} else {
		in.ContentType, in.Body, in.Declared = c.GetHeader("Content-Type"), c.Request.Body, c.Request.ContentLength
	}
	a, err := d.Releases.Upload(c.Request.Context(), actor(c), r, c.Param("tag"), in)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			err = domain.Err(domain.ErrTooLarge, "release.asset_too_large", "the asset exceeds the size limit")
		}
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, d.assetJSON(c, r, c.Param("tag"), a))
}

func (d *Deps) patchReleaseAsset(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	a, err := d.Releases.RenameAsset(c.Request.Context(), actor(c), r, c.Param("tag"), c.Param("id"), req.Name)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d.assetJSON(c, r, c.Param("tag"), a))
}

func (d *Deps) deleteReleaseAsset(c *gin.Context) {
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	if err := d.Releases.DeleteAsset(c.Request.Context(), actor(c), r, c.Param("tag"), c.Param("id")); err != nil {
		d.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// serveAsset sends an asset (or the generated checksums.txt) with the headers that keep uploaded
// content from ever executing on the forge's origin, and counts the download.
func (d *Deps) serveAsset(c *gin.Context, r *domain.Repo, a *release.AssetView, rows func() string) {
	ctx := c.Request.Context()
	headers := map[string]string{"X-Content-Type-Options": "nosniff", "Content-Security-Policy": "sandbox"}
	cc := "private, no-cache"
	if a.Generated {
		body := rows()
		c.Header("Content-Disposition", contentDisposition(a.Name))
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "sandbox")
		c.Header("ETag", `"`+a.SHA256+`"`)
		c.Header("Cache-Control", cc)
		c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(body))
		return
	}
	if d.RedirectDownloads && c.Request.Method != http.MethodHead {
		if u, err := d.Releases.Blobs.Presign(ctx, http.MethodGet, a.BlobKey, 5*time.Minute); err == nil {
			_ = d.Store.Tx(ctx, func(q *store.Q) error { return q.BumpDownloads(ctx, a.ID) })
			c.Redirect(http.StatusFound, u)
			return
		}
	}
	sent, from := serveBlob(ctx, c, blobResponse{Store: d.Releases.Blobs, Key: a.BlobKey, Size: a.Size, ETag: a.SHA256,
		Filename: a.Name, ContentType: a.ContentType, CacheControl: cc, Headers: headers})
	if sent && from {
		_ = d.Store.Tx(ctx, func(q *store.Q) error { return q.BumpDownloads(ctx, a.ID) })
	}
}

// downloadByTag serves GET|HEAD /{owner}/{repo}/releases/download/{tag}/{name} (the tag may contain /).
func (d *Deps) downloadByTag(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	rest := strings.Trim(c.Param("rest"), "/")
	i := strings.LastIndex(rest, "/")
	if i < 0 {
		d.fail(c, domain.Err(domain.ErrNotFound, "release.asset_not_found", "asset not found"))
		return
	}
	tag, name := rest[:i], rest[i+1:]
	x, a, err := d.Releases.FindAsset(c.Request.Context(), actor(c), r, tag, name)
	if err != nil {
		d.fail(c, err)
		return
	}
	d.serveAsset(c, r, a, func() string {
		rows, _ := d.Store.Q().AssetsOfRelease(c.Request.Context(), x.ID)
		return release.Checksums(rows)
	})
}

// downloadLatest redirects /releases/latest/download/{name} to the latest tag's download URL.
func (d *Deps) downloadLatest(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	v, err := d.Releases.Latest(c.Request.Context(), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	name := c.Param("asset")
	if _, _, err := d.Releases.FindAsset(c.Request.Context(), actor(c), r, v.Tag, name); err != nil {
		d.fail(c, err)
		return
	}
	c.Redirect(http.StatusFound, "/"+r.Owner+"/"+r.Name+"/releases/download/"+v.Tag+"/"+url.PathEscape(name))
}

func (d *Deps) downloadAssetByID(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	v, err := d.Releases.Get(c.Request.Context(), actor(c), r, c.Param("tag"))
	if err != nil {
		d.fail(c, err)
		return
	}
	a, err := d.Store.Q().AssetByID(c.Request.Context(), v.ID, c.Param("id"))
	if err != nil || a.State != "available" {
		d.fail(c, domain.Err(domain.ErrNotFound, "release.asset_not_found", "asset not found"))
		return
	}
	d.serveAsset(c, r, &release.AssetView{AssetRow: a}, nil)
}

// latestRedirect sends /releases/latest (web) to the latest Release page.
func (d *Deps) latestRedirect(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	v, err := d.Releases.Latest(c.Request.Context(), r)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.Redirect(http.StatusFound, "/"+r.Owner+"/"+r.Name+"/releases/tag/"+v.Tag)
}

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Title   string      `xml:"title"`
	ID      string      `xml:"id"`
	Updated string      `xml:"updated"`
	Link    atomLink    `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr,omitempty"`
}

type atomEntry struct {
	Title   string   `xml:"title"`
	ID      string   `xml:"id"`
	Updated string   `xml:"updated"`
	Link    atomLink `xml:"link"`
	Content struct {
		Type string `xml:"type,attr"`
		Body string `xml:",chardata"`
	} `xml:"content"`
}

// releasesAtom serves /{owner}/{repo}/releases.atom: the 20 latest published Releases.
func (d *Deps) releasesAtom(c *gin.Context) {
	r, ok := d.releaseRepo(c, false)
	if !ok {
		return
	}
	list, err := d.Store.Q().ListReleases(c.Request.Context(), r.ID, false, 0, 20)
	if err != nil {
		d.fail(c, err)
		return
	}
	web := d.baseURL(c) + "/" + r.Owner + "/" + r.Name
	f := atomFeed{Title: r.Owner + "/" + r.Name + " releases", ID: web + "/releases", Link: atomLink{Href: web + "/releases", Rel: "alternate"}}
	updated := r.CreatedAt
	for _, x := range list {
		pub := x.CreatedAt
		if x.PublishedAt != nil {
			pub = *x.PublishedAt
		}
		if pub.After(updated) {
			updated = pub
		}
		e := atomEntry{Title: x.Title, ID: web + "/releases/tag/" + x.Tag, Updated: pub.UTC().Format(time.RFC3339), Link: atomLink{Href: web + "/releases/tag/" + x.Tag, Rel: "alternate"}}
		e.Content.Type = "html"
		e.Content.Body = "<pre>" + html.EscapeString(x.Notes) + "</pre>"
		f.Entries = append(f.Entries, e)
	}
	f.Updated = updated.UTC().Format(time.RFC3339)
	c.Header("Content-Type", "application/atom+xml; charset=utf-8")
	c.Status(http.StatusOK)
	_, _ = io.WriteString(c.Writer, xml.Header)
	_ = xml.NewEncoder(c.Writer).Encode(f)
}

func (d *Deps) generateReleaseNotes(c *gin.Context) {
	var req struct {
		Tag         string `json:"tag"`
		Target      string `json:"target"`
		PreviousTag string `json:"previous_tag"`
	}
	if c.ShouldBindJSON(&req) != nil {
		bad(c)
		return
	}
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	n, err := d.Releases.GenerateNotes(c.Request.Context(), actor(c), r, release.NotesInput{Tag: req.Tag, Target: req.Target, PreviousTag: req.PreviousTag})
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (d *Deps) mountReleasesRead(rb *gin.RouterGroup) {
	rb.GET("/releases", d.listReleases)
	rb.GET("/releases/latest", d.getLatestRelease)
	rb.GET("/releases/tags/*rest", d.getRelease)
	rb.GET("/releases/:tag", d.getRelease)
	rb.GET("/releases/:tag/assets", d.listReleaseAssets)
	rb.GET("/releases/:tag/assets/:id/download", d.downloadAssetByID)
}

func (d *Deps) mountReleasesWrite(a *gin.RouterGroup) {
	a.POST("/repos/:owner/:name/releases", d.createRelease)
	a.POST("/repos/:owner/:name/releases/generate-notes", d.generateReleaseNotes)
	a.PATCH("/repos/:owner/:name/releases/:tag", d.patchRelease)
	a.DELETE("/repos/:owner/:name/releases/:tag", d.deleteRelease)
	a.PATCH("/repos/:owner/:name/releases/:tag/assets/:id", d.patchReleaseAsset)
	a.DELETE("/repos/:owner/:name/releases/:tag/assets/:id", d.deleteReleaseAsset)
}

var _ = archive.Zip

// runRelease is GET /repos/{o}/{r}/runs/{n}/release: the outcome of the Run's release finalisation.
func (d *Deps) runRelease(c *gin.Context) {
	r, ok := d.runsRepo(c)
	if !ok {
		return
	}
	rn, ok := d.runByRef(c, r)
	if !ok {
		return
	}
	o, err := d.Store.Q().RunReleaseByRun(c.Request.Context(), rn.ID)
	if err != nil {
		d.fail(c, err)
		return
	}
	out := gin.H{"run_id": o.RunID, "status": o.Status, "message": o.Message, "assets_attached": o.AssetsAttached, "finished_at": o.FinishedAt}
	if o.ReleaseID != "" {
		if x, err := d.Store.Q().ReleaseByID(c.Request.Context(), r.ID, o.ReleaseID); err == nil {
			out["release"] = gin.H{"tag": x.Tag, "draft": x.Draft, "html_url": d.baseURL(c) + "/" + r.Owner + "/" + r.Name + "/releases/tag/" + x.Tag}
		}
	}
	c.JSON(http.StatusOK, out)
}

// retryRunRelease is POST /repos/{o}/{r}/runs/{n}/release/retry (write access).
func (d *Deps) retryRunRelease(c *gin.Context) {
	r, ok := d.releaseRepo(c, true)
	if !ok {
		return
	}
	if !d.Repos.Can(c.Request.Context(), actor(c), r, "write") {
		Problem(c, http.StatusForbidden, "repo.write_required", "Forbidden", "you need write access to this Repository")
		return
	}
	rn, ok := d.runByRef(c, r)
	if !ok {
		return
	}
	if err := d.Releases.AttachRun(c.Request.Context(), rn.ID); err != nil {
		d.fail(c, err)
		return
	}
	d.runRelease(c)
}
