package browse

import (
	"context"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
	"github.com/0funct0ry/clawhammer/internal/render"
)

// Trailer is a "Key: value" line from the end of a commit message.
type Trailer struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

var trailerRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*): (.+)$`)

// SplitMessage returns the subject, the body without its trailer block, and
// the parsed trailers (git interpret-trailers rules, simplified).
func SplitMessage(msg string) (subj, body string, trailers []Trailer) {
	msg = strings.TrimRight(strings.ReplaceAll(msg, "\r\n", "\n"), "\n ")
	subj, rest, _ := strings.Cut(msg, "\n")
	rest = strings.Trim(rest, "\n")
	if rest == "" {
		return subj, "", nil
	}
	paras := strings.Split(rest, "\n\n")
	last := strings.Split(paras[len(paras)-1], "\n")
	var ts []Trailer
	ok := len(paras) >= 1
	for _, l := range last {
		m := trailerRe.FindStringSubmatch(l)
		if m == nil {
			ok = false
			break
		}
		ts = append(ts, Trailer{Key: m[1], Value: m[2]})
	}
	if ok && len(ts) > 0 {
		return subj, strings.Join(paras[:len(paras)-1], "\n\n"), ts
	}
	return subj, rest, nil
}

// Edge is a graph line from a lane in this row to a lane in the next.
type Edge struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// Graph is the lane-graph data for one commit row.
type Graph struct {
	Col   int    `json:"col"`
	Cols  int    `json:"cols"`
	Edges []Edge `json:"edges"`
}

// CommitDoc is a commit in lists and on its own page.
type CommitDoc struct {
	SHA       string    `json:"sha"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body,omitempty"`
	Author    Person    `json:"author"`
	Committer Person    `json:"committer"`
	Parents   []string  `json:"parents"`
	Trailers  []Trailer `json:"trailers,omitempty"`
	Signed    bool      `json:"signed"`
	// Verification is "verified", "unverified" or "" (no signature).
	Verification string `json:"verification,omitempty"`
	// CoAuthors are the Co-authored-by trailer values; GeneratedBy is the Generated-by value.
	CoAuthors   []string `json:"co_authors,omitempty"`
	GeneratedBy string   `json:"generated_by,omitempty"`
	Graph       *Graph   `json:"graph,omitempty"`
	// Status is the rolled-up commit status (success, pending or failure); empty when none exists.
	Status string `json:"status,omitempty"`
}

func person(p gitengine.Person) Person { return Person{Name: p.Name, Email: p.Email, When: p.When} }

func (v *View) commitDoc(c gitengine.CommitDetail) CommitDoc {
	subj, body, tr := SplitMessage(c.Message)
	d := CommitDoc{
		SHA: c.SHA, Subject: subj, Body: body, Author: person(c.Author), Committer: person(c.Committer),
		Parents: append([]string{}, c.Parents...), Trailers: tr, Signed: c.Signature != "",
	}
	for _, t := range tr {
		switch strings.ToLower(t.Key) {
		case "co-authored-by":
			d.CoAuthors = append(d.CoAuthors, t.Value)
		case "generated-by":
			d.GeneratedBy = t.Value
		}
	}
	if d.Signed {
		d.Verification = "unverified"
		if v.s.Verify != nil {
			d.Verification = v.s.Verify(context.Background(), v.Repo, c.SHA)
		}
	}
	return d
}

// CommitsDoc is a page of history.
type CommitsDoc struct {
	Ref        string      `json:"ref"`
	Items      []CommitDoc `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
}

// Commits returns a page of history (cursor = numeric offset). The lane graph
// is computed for the first graphCommits commits of an unfiltered history.
func (v *View) Commits(rest, path, cursor string, limit int) (*CommitsDoc, error) {
	return v.CommitsFiltered(rest, path, cursor, limit, gitengine.LogFilter{})
}

// CommitsFiltered is Commits restricted by a search filter (message/author/SHA, author, dates).
// Filtered history carries no lane graph.
func (v *View) CommitsFiltered(rest, path, cursor string, limit int, f gitengine.LogFilter) (*CommitsDoc, error) {
	res, err := v.Resolve(rest)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > MaxPageSize {
		limit = 50
	}
	skip := 0
	for _, ch := range cursor {
		if ch < '0' || ch > '9' {
			return nil, domain.Err(domain.ErrInvalid, "request.bad_cursor", "invalid cursor")
		}
		skip = skip*10 + int(ch-'0')
	}
	// For the graph, always walk from the start so lane state is right.
	fetch := skip + limit
	withGraph := path == "" && skip < graphCommits && f == (gitengine.LogFilter{})
	var all []gitengine.CommitDetail
	var more bool
	if withGraph {
		n := graphCommits
		if fetch > n {
			n = fetch
		}
		all, more, err = v.R.Log(res.SHA, "", 0, n)
	} else {
		all, more, err = v.R.LogFiltered(res.SHA, path, f, skip, limit)
	}
	if err != nil {
		return nil, mapErr(err)
	}
	doc := &CommitsDoc{Ref: res.Ref}
	if withGraph {
		graphs := laneGraph(all)
		end := skip + limit
		if end > len(all) {
			end = len(all)
		}
		for i := skip; i < end; i++ {
			cd := v.commitDoc(all[i])
			if i < graphCommits {
				g := graphs[i]
				cd.Graph = &g
			}
			doc.Items = append(doc.Items, cd)
		}
		if end < len(all) || more {
			doc.NextCursor = itoa(end)
		}
		return doc, nil
	}
	for _, c := range all {
		doc.Items = append(doc.Items, v.commitDoc(c))
	}
	if more {
		doc.NextCursor = itoa(skip + len(all))
	}
	return doc, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// laneGraph assigns each commit (newest first) a column and the edges toward
// the next row.
func laneGraph(commits []gitengine.CommitDetail) []Graph {
	out := make([]Graph, len(commits))
	var active []string // sha expected at each lane ("" = free)
	for i, c := range commits {
		col := -1
		for k, s := range active {
			if s == c.SHA {
				col = k
				break
			}
		}
		if col < 0 {
			for k, s := range active {
				if s == "" {
					col = k
					break
				}
			}
			if col < 0 {
				active = append(active, "")
				col = len(active) - 1
			}
		}
		edges := []Edge{}
		// other lanes converging on this commit merge into col
		for k, s := range active {
			if k != col && s == c.SHA {
				edges = append(edges, Edge{k, col})
				active[k] = ""
			}
		}
		for k, s := range active {
			if k != col && s != "" && s != c.SHA {
				edges = append(edges, Edge{k, k})
			}
		}
		active[col] = ""
		for pi, p := range c.Parents {
			target := -1
			for k, s := range active {
				if s == p {
					target = k
					break
				}
			}
			if target < 0 {
				if pi == 0 {
					target = col
				} else {
					for k, s := range active {
						if s == "" {
							target = k
							break
						}
					}
					if target < 0 {
						active = append(active, "")
						target = len(active) - 1
					}
				}
				active[target] = p
			}
			edges = append(edges, Edge{col, target})
		}
		cols := len(active)
		for cols > 0 && active[cols-1] == "" && cols-1 != col {
			cols--
		}
		if cols < col+1 {
			cols = col + 1
		}
		out[i] = Graph{Col: col, Cols: cols, Edges: edges}
		_ = i
	}
	return out
}

// FileDoc is one changed file in a diff.
type FileDoc struct {
	Path    string      `json:"path"`
	OldPath string      `json:"old_path,omitempty"`
	Status  string      `json:"status"`
	Binary  bool        `json:"binary,omitempty"`
	Added   int         `json:"added"`
	Deleted int         `json:"deleted"`
	Lazy    bool        `json:"lazy,omitempty"`
	Hunks   []diff.Hunk `json:"hunks,omitempty"`
}

// DiffOptions are the query options for diff endpoints.
type DiffOptions struct {
	IgnoreWhitespace bool
	Path             string
}

func fileDocs(fs []gitengine.FileDiff) []FileDoc {
	out := make([]FileDoc, len(fs))
	for i, f := range fs {
		out[i] = FileDoc{Path: f.Path, OldPath: f.OldPath, Status: f.Status, Binary: f.Binary, Added: f.Added, Deleted: f.Deleted, Lazy: f.Lazy, Hunks: f.Hunks}
	}
	return out
}

// CommitDetailDoc is the commit page document.
type CommitDetailDoc struct {
	CommitDoc
	Files []FileDoc `json:"files"`
}

// Commit returns a commit with its diff against the first parent.
func (v *View) Commit(sha string, opt DiffOptions) (*CommitDetailDoc, error) {
	res, err := v.Resolve(sha)
	if err != nil {
		return nil, err
	}
	c, err := v.R.Commit(res.SHA)
	if err != nil {
		return nil, mapErr(err)
	}
	base := ""
	if len(c.Parents) > 0 {
		base = c.Parents[0]
	}
	files, err := v.R.Diff(base, c.SHA, gitengine.DiffOptions{IgnoreWhitespace: opt.IgnoreWhitespace, Path: opt.Path})
	if err != nil {
		return nil, mapErr(err)
	}
	return &CommitDetailDoc{CommitDoc: v.commitDoc(c), Files: fileDocs(files)}, nil
}

// CompareDoc is the compare view document.
type CompareDoc struct {
	Base      string      `json:"base"`
	Head      string      `json:"head"`
	BaseSHA   string      `json:"base_sha"`
	HeadSHA   string      `json:"head_sha"`
	MergeBase string      `json:"merge_base,omitempty"`
	Ahead     int         `json:"ahead"`
	Behind    int         `json:"behind"`
	Commits   []CommitDoc `json:"commits"`
	Files     []FileDoc   `json:"files"`
	// Mergeable is "clean", "conflicts" or "unknown" for a head ahead of base; empty when nothing to merge.
	Mergeable string `json:"mergeable,omitempty"`
	// Contributors are the distinct commit authors in the range, in order of first appearance.
	Contributors []string `json:"contributors"`
}

// Compare compares head against base (three-dot semantics: from the merge base).
func (v *View) Compare(base, head string, opt DiffOptions) (*CompareDoc, error) {
	b, err := v.Resolve(base)
	if err != nil {
		return nil, err
	}
	h, err := v.Resolve(head)
	if err != nil {
		return nil, err
	}
	mb, err := v.R.MergeBase(b.SHA, h.SHA)
	if err != nil {
		return nil, mapErr(err)
	}
	ahead, behind, err := v.R.AheadBehind(b.SHA, h.SHA)
	if err != nil {
		return nil, mapErr(err)
	}
	cs, err := v.R.RangeLog(b.SHA, h.SHA, MaxPageSize)
	if err != nil {
		return nil, mapErr(err)
	}
	files, err := v.R.Diff(mb, h.SHA, gitengine.DiffOptions{IgnoreWhitespace: opt.IgnoreWhitespace, Path: opt.Path})
	if err != nil {
		return nil, mapErr(err)
	}
	doc := &CompareDoc{Base: b.Ref, Head: h.Ref, BaseSHA: b.SHA, HeadSHA: h.SHA, MergeBase: mb, Ahead: ahead, Behind: behind, Files: fileDocs(files)}
	seen := map[string]bool{}
	doc.Contributors = []string{}
	for _, c := range cs {
		doc.Commits = append(doc.Commits, v.commitDoc(c))
		if !seen[c.Author.Name] {
			seen[c.Author.Name] = true
			doc.Contributors = append(doc.Contributors, c.Author.Name)
		}
	}
	if ahead > 0 && opt.Path == "" {
		doc.Mergeable = "unknown"
		if res, _, err := v.s.Engine.Mergeability(v.Repo.OwnerID, v.Repo.ID, b.SHA, h.SHA); err == nil {
			switch {
			case res.Clean():
				doc.Mergeable = "clean"
			case !res.Unknown:
				doc.Mergeable = "conflicts"
			}
		}
	}
	return doc, nil
}

// RefDoc is a branch or tag row.
type RefDoc struct {
	Name      string     `json:"name"`
	Kind      string     `json:"kind"`
	SHA       string     `json:"sha"`
	Default   bool       `json:"default,omitempty"`
	Commit    *CommitRef `json:"commit,omitempty"`
	Ahead     int        `json:"ahead"`
	Behind    int        `json:"behind"`
	Protected bool       `json:"protected,omitempty"`
	// Status is the rolled-up commit status of the tip (success, failure, pending); empty without checks.
	Status string `json:"status,omitempty"`
}

// Refs lists branches (with ahead/behind against the default branch) and tags.
func (v *View) Refs() (branches, tags []RefDoc, err error) {
	bs, ts, err := v.R.Refs()
	if err != nil {
		return nil, nil, err
	}
	defSHA, _, _ := v.R.ResolveRev(v.Repo.DefaultBranch)
	conv := func(r gitengine.Ref) RefDoc {
		d := RefDoc{Name: r.Name, Kind: r.Kind, SHA: r.SHA}
		if c, e := v.R.Commit(r.SHA); e == nil {
			cr := ref(c)
			d.Commit = &cr
		}
		return d
	}
	for _, b := range bs {
		d := conv(b)
		d.Default = b.Name == v.Repo.DefaultBranch
		if v.s.Protected != nil {
			d.Protected = v.s.Protected(context.Background(), v.Repo, "branch", b.Name)
		}
		if defSHA != "" && !d.Default {
			d.Ahead, d.Behind, _ = v.R.AheadBehind(defSHA, b.SHA)
		}
		branches = append(branches, d)
	}
	sort.SliceStable(branches, func(i, j int) bool {
		if branches[i].Default != branches[j].Default {
			return branches[i].Default
		}
		ti, tj := time.Time{}, time.Time{}
		if branches[i].Commit != nil {
			ti = branches[i].Commit.When
		}
		if branches[j].Commit != nil {
			tj = branches[j].Commit.When
		}
		return ti.After(tj)
	})
	for _, t := range ts {
		tags = append(tags, conv(t))
	}
	sort.SliceStable(tags, func(i, j int) bool {
		ti, tj := time.Time{}, time.Time{}
		if tags[i].Commit != nil {
			ti = tags[i].Commit.When
		}
		if tags[j].Commit != nil {
			tj = tags[j].Commit.When
		}
		return ti.After(tj)
	})
	return branches, tags, nil
}

// BlameGroup is a run of consecutive lines from one commit.
type BlameGroup struct {
	SHA     string    `json:"sha"`
	Subject string    `json:"subject"`
	Author  string    `json:"author"`
	When    time.Time `json:"when"`
	Start   int       `json:"start"`
	// GeneratedBy is the commit's Generated-by trailer value (an Agent badge when agent features are on).
	GeneratedBy string   `json:"generated_by,omitempty"`
	Lines       []string `json:"lines"` // highlighted HTML
}

// BlameDoc is the blame view document.
type BlameDoc struct {
	Ref    string       `json:"ref"`
	SHA    string       `json:"sha"`
	Path   string       `json:"path"`
	Groups []BlameGroup `json:"groups"`
}

// Blame returns blame grouped by commit, cached by (commit, path).
func (v *View) Blame(rest string) (*BlameDoc, error) {
	res, err := v.Resolve(rest)
	if err != nil {
		return nil, err
	}
	if res.Path == "" {
		return nil, domain.Err(domain.ErrInvalid, "repo.not_a_file", "that path is a directory")
	}
	key := v.Repo.ID + "\x00" + res.SHA + "\x00" + res.Path
	v.s.mu.Lock()
	groups, ok := v.s.blame[key]
	v.s.mu.Unlock()
	if !ok {
		lines, err := v.R.BlameFile(res.SHA, res.Path)
		if err != nil {
			return nil, mapErr(err)
		}
		var text strings.Builder
		for _, l := range lines {
			text.WriteString(l.Text)
			text.WriteByte('\n')
		}
		hl := render.Highlight(res.Path, text.String())
		subjects, gens := map[string]string{}, map[string]string{}
		for i, l := range lines {
			if n := len(groups); n == 0 || groups[n-1].SHA != l.SHA {
				if _, ok := subjects[l.SHA]; !ok {
					if c, e := v.R.Commit(l.SHA); e == nil {
						subjects[l.SHA] = subject(c.Message)
						gens[l.SHA], _ = domain.GeneratedBy(c.Message)
					}
				}
				groups = append(groups, BlameGroup{SHA: l.SHA, Subject: subjects[l.SHA], Author: l.Author, When: l.When, Start: l.Line, GeneratedBy: gens[l.SHA]})
			}
			g := &groups[len(groups)-1]
			if i < len(hl.Lines) {
				g.Lines = append(g.Lines, hl.Lines[i])
			}
		}
		v.s.mu.Lock()
		if len(v.s.blame) > 64 {
			v.s.blame = map[string][]BlameGroup{}
		}
		v.s.blame[key] = groups
		v.s.mu.Unlock()
	}
	return &BlameDoc{Ref: res.Ref, SHA: res.SHA, Path: res.Path, Groups: groups}, nil
}

// Archive streams the tree at rest (a branch, tag or commit) as zip or tar.gz, every entry under
// <repo>-<ref>/. It returns the file name for Content-Disposition.
func (v *View) Archive(rest, format string, w io.Writer) (string, error) {
	if format != gitengine.ArchiveZip && format != gitengine.ArchiveTarGz {
		return "", domain.Err(domain.ErrInvalid, "archive.format", "archive format must be zip or tar.gz")
	}
	res, err := v.Resolve(rest)
	if err != nil {
		return "", err
	}
	base := v.Repo.Name + "-" + strings.ReplaceAll(res.Ref, "/", "-")
	if err := v.R.Archive(res.SHA, base, format, w); err != nil {
		return "", mapErr(err)
	}
	return base + "." + format, nil
}
