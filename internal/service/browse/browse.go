// Package browse is the read-only code-browser service: it turns the Git
// engine's plain read types into the JSON documents the UI, CLI and (later)
// MCP consume, with rendering (highlighting, Markdown) applied (SPEC §8).
package browse

import (
	"context"
	"errors"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/render"
)

// Limits.
const (
	MaxViewBytes   = 2 << 20 // larger blobs are offered as raw download only
	MaxRawBytes    = 100 << 20
	lastCommitScan = 2000
	graphCommits   = 400
	MaxPageSize    = 100
)

// Service reads repositories for the code browser.
type Service struct {
	Engine *gitengine.Engine
	// Verify returns the signature verdict ("verified"/"unverified") of a signed commit; optional.
	Verify func(ctx context.Context, r *domain.Repo, sha string) string
	// Protected reports whether a protection rule covers the branch or tag; optional.
	Protected func(ctx context.Context, r *domain.Repo, kind, name string) bool

	mu    sync.Mutex
	last  map[string]map[string]CommitRef
	blame map[string][]BlameGroup
}

// New returns a Service over the engine.
func New(e *gitengine.Engine) *Service {
	return &Service{Engine: e, last: map[string]map[string]CommitRef{}, blame: map[string][]BlameGroup{}}
}

// View is the browse handle for one Repository.
type View struct {
	s    *Service
	Repo *domain.Repo
	R    *gitengine.Reader
}

// Open returns the View for a Repository the caller already authorised.
func (s *Service) Open(r *domain.Repo) *View {
	return &View{s: s, Repo: r, R: s.Engine.Reader(r.OwnerID, r.ID)}
}

func notFound(rule, msg string) error { return domain.Err(domain.ErrNotFound, rule, msg) }

func mapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gitengine.ErrRevNotFound):
		return notFound("repo.ref_not_found", "that branch, tag or commit does not exist")
	case errors.Is(err, gitengine.ErrPathNotFound):
		return notFound("repo.path_not_found", "that path does not exist at this ref")
	case errors.Is(err, gitengine.ErrNotBlob):
		return domain.Err(domain.ErrInvalid, "repo.not_a_file", "that path is a directory")
	}
	return err
}

// Resolved is a ref and path split out of a "<ref>/<path>" URL tail.
type Resolved struct {
	Ref  string
	SHA  string
	Kind string // branch | tag | commit
	Path string
}

// Resolve splits "main/src/a.go" or "feature/x/src/a.go" into ref and path by
// finding the longest leading segment run that names a branch, tag or commit.
func (v *View) Resolve(rest string) (Resolved, error) {
	rest = strings.Trim(rest, "/")
	if rest == "" {
		sha, kind, err := v.R.ResolveRev("")
		if err != nil {
			return Resolved{}, mapErr(err)
		}
		return Resolved{Ref: v.Repo.DefaultBranch, SHA: sha, Kind: kind}, nil
	}
	segs := strings.Split(rest, "/")
	for n := len(segs); n >= 1; n-- {
		ref := strings.Join(segs[:n], "/")
		if sha, kind, err := v.R.ResolveRev(ref); err == nil {
			if ref == "HEAD" {
				ref = v.Repo.DefaultBranch
			}
			return Resolved{Ref: ref, SHA: sha, Kind: kind, Path: strings.Join(segs[n:], "/")}, nil
		}
	}
	return Resolved{}, notFound("repo.ref_not_found", "that branch, tag or commit does not exist")
}

// Person is an author or committer.
type Person struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	When  time.Time `json:"when"`
}

// CommitRef is a compact commit reference shown next to tree entries and refs.
type CommitRef struct {
	SHA     string    `json:"sha"`
	Subject string    `json:"subject"`
	Author  string    `json:"author"`
	When    time.Time `json:"when"`
}

func subject(msg string) string {
	s, _, _ := strings.Cut(strings.TrimSpace(msg), "\n")
	return s
}

func ref(c gitengine.CommitDetail) CommitRef {
	return CommitRef{SHA: c.SHA, Subject: subject(c.Message), Author: c.Author.Name, When: c.Author.When}
}

// TreeEntry is one row of a directory listing.
type TreeEntry struct {
	Name   string     `json:"name"`
	Type   string     `json:"type"`
	Mode   string     `json:"mode"`
	SHA    string     `json:"sha"`
	Size   int64      `json:"size,omitempty"`
	Commit *CommitRef `json:"commit,omitempty"`
}

// Readme is a rendered README.
type Readme struct {
	Path string `json:"path"`
	HTML string `json:"html"`
}

// AgentsCard is the Agent context card (SPEC §8.3).
type AgentsCard struct {
	Path    string `json:"path"`
	Preview string `json:"preview"`
	Lines   int    `json:"lines"`
}

// TreeDoc is the response for a directory.
type TreeDoc struct {
	Ref     string      `json:"ref"`
	Kind    string      `json:"kind"`
	SHA     string      `json:"sha"`
	Path    string      `json:"path"`
	Entries []TreeEntry `json:"entries"`
	Head    *CommitRef  `json:"head,omitempty"`
	Readme  *Readme     `json:"readme,omitempty"`
	Agents  *AgentsCard `json:"agents,omitempty"`
}

var readmeNames = []string{"README.md", "readme.md", "Readme.md", "README.markdown", "README", "README.txt", "readme.txt"}

// Tree lists a directory with lazily computed last commits, a README and the
// nearest AGENTS.md.
func (v *View) Tree(rest string) (*TreeDoc, error) {
	res, err := v.Resolve(rest)
	if err != nil {
		return nil, err
	}
	ents, err := v.R.Tree(res.SHA, res.Path)
	if err != nil {
		return nil, mapErr(err)
	}
	doc := &TreeDoc{Ref: res.Ref, Kind: res.Kind, SHA: res.SHA, Path: res.Path}
	last := v.lastCommits(res.SHA, res.Path)
	byName := map[string]gitengine.Entry{}
	for _, e := range ents {
		byName[e.Name] = e
		te := TreeEntry{Name: e.Name, Type: e.Type, Mode: e.Mode, SHA: e.SHA, Size: e.Size}
		if c, ok := last[e.Name]; ok {
			c := c
			te.Commit = &c
		}
		doc.Entries = append(doc.Entries, te)
	}
	if c, err := v.R.Commit(res.SHA); err == nil {
		r := ref(c)
		doc.Head = &r
	}
	for _, n := range readmeNames {
		if e, ok := byName[n]; ok && e.Type == "blob" {
			if b, err := v.R.Blob(res.SHA, path.Join(res.Path, n), 512<<10); err == nil && !b.Binary {
				doc.Readme = v.readme(res, path.Join(res.Path, n), b.Content)
			}
			break
		}
	}
	doc.Agents = v.agents(res)
	return doc, nil
}

func (v *View) readme(res Resolved, p string, content []byte) *Readme {
	html, err := render.Markdown(content, render.MarkdownContext{Owner: v.Repo.Owner, Repo: v.Repo.Name, Ref: res.Ref, Dir: path.Dir(p)})
	if err != nil {
		return nil
	}
	return &Readme{Path: p, HTML: html}
}

// agents finds the nearest AGENTS.md at or above the directory.
func (v *View) agents(res Resolved) *AgentsCard {
	dir := res.Path
	for {
		p := path.Join(dir, "AGENTS.md")
		if b, err := v.R.Blob(res.SHA, p, 64<<10); err == nil && !b.Binary {
			lines := strings.Split(strings.TrimSuffix(string(b.Content), "\n"), "\n")
			n := len(lines)
			if n > 12 {
				lines = lines[:12]
			}
			return &AgentsCard{Path: p, Preview: strings.Join(lines, "\n"), Lines: n}
		}
		if dir == "" || dir == "." {
			return nil
		}
		dir = path.Dir(dir)
		if dir == "." {
			dir = ""
		}
	}
}

func (v *View) lastCommits(sha, dir string) map[string]CommitRef {
	key := v.Repo.ID + "\x00" + sha + "\x00" + dir
	v.s.mu.Lock()
	if m, ok := v.s.last[key]; ok {
		v.s.mu.Unlock()
		return m
	}
	v.s.mu.Unlock()
	raw, err := v.R.LastCommits(sha, dir, lastCommitScan)
	if err != nil {
		return nil
	}
	m := make(map[string]CommitRef, len(raw))
	for k, c := range raw {
		m[k] = ref(c)
	}
	v.s.mu.Lock()
	if len(v.s.last) > 512 {
		v.s.last = map[string]map[string]CommitRef{}
	}
	v.s.last[key] = m
	v.s.mu.Unlock()
	return m
}

// BlobDoc is the response for a file.
type BlobDoc struct {
	Ref       string   `json:"ref"`
	Kind      string   `json:"kind"` // text | image | binary | toolarge
	SHA       string   `json:"sha"`
	Commit    string   `json:"commit"` // the commit the ref resolved to (for permalinks)
	Path      string   `json:"path"`
	Name      string   `json:"name"`
	Size      int64    `json:"size"`
	Mode      string   `json:"mode"`
	Lang      string   `json:"lang,omitempty"`
	Plain     bool     `json:"plain,omitempty"` // highlighting skipped (too large)
	LineCount int      `json:"line_count"`
	Lines     []string `json:"lines,omitempty"` // highlighted HTML per line
	Markdown  string   `json:"markdown,omitempty"`
	Symlink   string   `json:"symlink,omitempty"`
}

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".ico": true, ".bmp": true}

// IsImage reports whether the file name is a previewable image.
func IsImage(name string) bool { return imageExt[strings.ToLower(path.Ext(name))] }

// Blob returns a highlighted file view.
func (v *View) Blob(rest string) (*BlobDoc, error) {
	res, err := v.Resolve(rest)
	if err != nil {
		return nil, err
	}
	if res.Path == "" {
		return nil, domain.Err(domain.ErrInvalid, "repo.not_a_file", "that path is a directory")
	}
	b, err := v.R.Blob(res.SHA, res.Path, MaxViewBytes)
	if err != nil {
		return nil, mapErr(err)
	}
	doc := &BlobDoc{Ref: res.Ref, Commit: res.SHA, SHA: b.SHA, Path: res.Path, Name: path.Base(res.Path), Size: b.Size, Mode: b.Mode}
	switch {
	case IsImage(doc.Name):
		doc.Kind = "image"
	case b.Truncated:
		doc.Kind = "toolarge"
	case b.Binary:
		doc.Kind = "binary"
	default:
		doc.Kind = "text"
	}
	if doc.Kind != "text" {
		return doc, nil
	}
	if b.Mode == "120000" {
		doc.Symlink = string(b.Content)
	}
	h := render.Highlight(doc.Name, string(b.Content))
	doc.Lines, doc.Lang, doc.Plain, doc.LineCount = h.Lines, h.Lang, h.Raw, len(h.Lines)
	if ext := strings.ToLower(path.Ext(doc.Name)); ext == ".md" || ext == ".markdown" {
		if html, err := render.Markdown(b.Content, render.MarkdownContext{Owner: v.Repo.Owner, Repo: v.Repo.Name, Ref: res.Ref, Dir: path.Dir(res.Path)}); err == nil {
			doc.Markdown = html
		}
	}
	return doc, nil
}

// RawFile is a file for /raw/ serving.
type RawFile struct {
	Name    string
	Size    int64
	Content []byte
	Image   bool
}

// Raw reads a file for download (capped at MaxRawBytes).
func (v *View) Raw(rest string) (*RawFile, error) {
	res, err := v.Resolve(rest)
	if err != nil {
		return nil, err
	}
	if res.Path == "" {
		return nil, domain.Err(domain.ErrInvalid, "repo.not_a_file", "that path is a directory")
	}
	b, err := v.R.Blob(res.SHA, res.Path, MaxRawBytes)
	if err != nil {
		return nil, mapErr(err)
	}
	if b.Truncated {
		return nil, domain.Err(domain.ErrInvalid, "repo.blob_too_large", "file is too large to serve; clone the repository instead")
	}
	n := path.Base(res.Path)
	return &RawFile{Name: n, Size: b.Size, Content: b.Content, Image: IsImage(n) && !strings.HasSuffix(strings.ToLower(n), ".svg")}, nil
}

// Files lists all file paths at a ref for the file finder.
func (v *View) Files(rest string) ([]string, error) {
	res, err := v.Resolve(rest)
	if err != nil {
		return nil, err
	}
	f, err := v.R.Files(res.SHA, 50000)
	return f, mapErr(err)
}
