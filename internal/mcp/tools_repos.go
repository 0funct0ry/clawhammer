package mcp

import (
	"context"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
)

const (
	maxReadLines = 400
	maxReadBytes = 32 << 10
	maxLineChars = 500
	maxBlobBytes = 4 << 20
	maxTreeItems = 200
)

type repoItem struct {
	Owner       string     `json:"owner"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Visibility  string     `json:"visibility"`
	Default     string     `json:"default_branch,omitempty"`
	Archived    bool       `json:"archived,omitempty"`
	Mirror      bool       `json:"mirror,omitempty"`
	Fork        bool       `json:"fork,omitempty"`
	Pushed      *time.Time `json:"pushed_at,omitempty"`
}

func toRepoItem(r *domain.Repo) repoItem {
	return repoItem{Owner: r.Owner, Name: r.Name, Description: r.Description, Visibility: r.Visibility, Default: r.DefaultBranch,
		Archived: r.IsArchived, Mirror: r.IsMirror, Fork: r.ForkedFromID != "", Pushed: r.PushedAt}
}

type repoListArgs struct {
	Query      string   `json:"query,omitempty" jsonschema:"substring of name or description"`
	Owner      string   `json:"owner,omitempty" jsonschema:"owner slug; default: the caller"`
	Visibility string   `json:"visibility,omitempty" jsonschema:"public, internal or private"`
	Limit      int      `json:"limit,omitempty" jsonschema:"page size, default 20, max 100"`
	Cursor     string   `json:"cursor,omitempty" jsonschema:"next_cursor from a previous page"`
	Fields     []string `json:"fields,omitempty"`
}

func repoList() *Tool {
	return &Tool{
		Name: "repo_list", Group: GroupRepos, Title: "List Repositories",
		Description: "List Repositories of an owner that the caller can see (default: the caller). Paged; use `fields` to shrink items.",
		RESTOp:      "GET /repos", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: repoListArgs{}, View: repoItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a repoListArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if err := c.P.checkScope(domain.ScopeRepoRead, ""); err != nil {
				return nil, err
			}
			owner := a.Owner
			if owner == "" {
				owner = c.P.User.Username
			}
			rs, err := c.Env.Repos.ListByOwner(ctx, c.P.User, owner)
			if err != nil {
				return nil, err
			}
			off, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			q := strings.ToLower(a.Query)
			var items []repoItem
			for _, r := range rs {
				if !c.P.Token.AllowsRepo(r.ID) || (a.Visibility != "" && r.Visibility != a.Visibility) {
					continue
				}
				if q != "" && !strings.Contains(strings.ToLower(r.Name+" "+r.Description), q) {
					continue
				}
				items = append(items, toRepoItem(r))
			}
			return page(items, off, ClampLimit(a.Limit)), nil
		},
	}
}

// page slices items into a List starting at off.
func page[T any](items []T, off, limit int) *List {
	total := len(items)
	l := &List{Offset: off, Total: &total, Items: []any{}}
	if off > total {
		off = total
	}
	end := min(off+limit, total)
	for _, it := range items[off:end] {
		l.Items = append(l.Items, it)
	}
	if end < total {
		l.NextCursor = EncodeCursor(end)
	}
	return l
}

type repoGetView struct {
	Owner       string          `json:"owner"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Visibility  string          `json:"visibility"`
	Default     string          `json:"default_branch,omitempty"`
	Archived    bool            `json:"archived,omitempty"`
	Mirror      bool            `json:"mirror,omitempty"`
	Fork        bool            `json:"fork,omitempty"`
	Migrating   string          `json:"migration_state,omitempty"`
	Role        string          `json:"role"`
	SizeBytes   int64           `json:"size_bytes"`
	Empty       bool            `json:"empty,omitempty"`
	Features    map[string]bool `json:"features,omitempty"`
	CloneHTTP   string          `json:"clone_http"`
	HasAgentsMD bool            `json:"has_agents_md"`
}

func repoGet() *Tool {
	return &Tool{
		Name: "repo_get", Group: GroupRepos, Title: "Get a Repository",
		Description: "Repository details: default branch, visibility, flags (archived, mirror, fork), feature switches, the caller's role, size, clone URL, whether AGENTS.md exists.",
		RESTOp:      "GET /repos/{owner}/{name}", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: RepoArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a RepoArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			v, r, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			out := repoGetView{Owner: r.Owner, Name: r.Name, Description: r.Description, Visibility: r.Visibility, Default: r.DefaultBranch,
				Archived: r.IsArchived, Mirror: r.IsMirror, Fork: r.ForkedFromID != "", Migrating: r.MigrationState,
				SizeBytes: r.SizeBytes, Empty: r.Empty, CloneHTTP: strings.TrimRight(c.Env.ServerURL, "/") + "/" + r.Owner + "/" + r.Name + ".git"}
			out.Role = roleName(c.Env.Repos.Access.RoleOf(ctx, c.P.User, r))
			if f, err := c.Env.Repos.Features(ctx, r); err == nil {
				out.Features = map[string]bool{"issues": f.Issues, "pulls": f.Pulls, "pipelines": f.Pipelines, "releases": f.Releases}
			}
			if !r.Empty {
				if sha, _, err := v.R.ResolveRev(""); err == nil {
					if ents, err := v.R.Tree(sha, ""); err == nil {
						for _, e := range ents {
							if e.Name == "AGENTS.md" {
								out.HasAgentsMD = true
							}
						}
					}
				}
			}
			return out, nil
		},
	}
}

type treeArgs struct {
	RepoArgs
	Path      string `json:"path,omitempty" jsonschema:"directory, default the root"`
	Ref       string `json:"ref,omitempty" jsonschema:"branch, tag or commit; default the default branch"`
	Recursive bool   `json:"recursive,omitempty"`
	Depth     int    `json:"depth,omitempty" jsonschema:"levels when recursive, 1-3, default 3"`
	Cursor    string `json:"cursor,omitempty"`
}

type treeItem struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Size int64  `json:"size,omitempty"`
}

func treeList() *Tool {
	return &Tool{
		Name: "tree_list", Group: GroupRepos, Title: "List a directory",
		Description: "List entries of a directory at a ref (max 200 per call; `recursive` walks up to `depth` levels). Returns paths, types and sizes.",
		RESTOp:      "GET /repos/{owner}/{name}/tree/*rest", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: treeArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a treeArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			v, r, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			res, err := v.Resolve(restRest(r, a.Ref, strings.Trim(a.Path, "/")))
			if err != nil {
				return nil, err
			}
			depth := 1
			if a.Recursive {
				depth = a.Depth
				if depth < 1 || depth > 3 {
					depth = 3
				}
			}
			off, err := DecodeCursor(a.Cursor)
			if err != nil {
				return nil, err
			}
			var all []treeItem
			var walk func(dir string, d int) error
			walk = func(dir string, d int) error {
				ents, err := v.R.Tree(res.SHA, dir)
				if err != nil {
					return domain.Err(domain.ErrNotFound, "repo.path_not_found", "path not found")
				}
				sort.SliceStable(ents, func(i, j int) bool {
					if (ents[i].Type == "tree") != (ents[j].Type == "tree") {
						return ents[i].Type == "tree"
					}
					return ents[i].Name < ents[j].Name
				})
				for _, e := range ents {
					p := path.Join(dir, e.Name)
					all = append(all, treeItem{Path: p, Type: e.Type, Size: e.Size})
					if e.Type == "tree" && d < depth && len(all) < off+maxTreeItems+1 {
						if err := walk(p, d+1); err != nil {
							return err
						}
					}
				}
				return nil
			}
			if err := walk(res.Path, 1); err != nil {
				return nil, err
			}
			l := page(all, off, maxTreeItems)
			l.Total = nil // cheap only when not recursive
			return struct {
				*List
				Ref string `json:"ref"`
				SHA string `json:"sha"`
			}{l, res.Ref, res.SHA}, nil
		},
	}
}

type fileArgs struct {
	RepoArgs
	Path      string `json:"path" jsonschema:"file path"`
	Ref       string `json:"ref,omitempty"`
	StartLine int    `json:"start_line,omitempty" jsonschema:"1-based, default 1"`
	EndLine   int    `json:"end_line,omitempty" jsonschema:"inclusive; at most 400 lines or 32 KiB per call"`
	Numbered  bool   `json:"numbered,omitempty" jsonschema:"prefix each line with its number"`
}

type fileView struct {
	Path          string   `json:"path"`
	Ref           string   `json:"ref"`
	Commit        string   `json:"commit"`
	SHA           string   `json:"sha"`
	Binary        bool     `json:"binary,omitempty"`
	Size          int64    `json:"size"`
	TotalLines    int      `json:"total_lines,omitempty"`
	StartLine     int      `json:"start_line,omitempty"`
	Lines         []string `json:"lines,omitempty"`
	NextStartLine int      `json:"next_start_line,omitempty"`
	Truncated     bool     `json:"truncated,omitempty"`
	Hint          string   `json:"hint,omitempty"`
}

func fileRead() *Tool {
	return &Tool{
		Name: "file_read", Group: GroupRepos, Title: "Read a file",
		Description: "Read a file by line range (max 400 lines / 32 KiB per call). Returns blob sha, total_lines and next_start_line for the follow-up call. Binary files return only size.",
		RESTOp:      "GET /repos/{owner}/{name}/blob/*rest", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: fileArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a fileArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.Path == "" || a.StartLine < 0 || a.EndLine < 0 || (a.EndLine != 0 && a.EndLine < max(a.StartLine, 1)) {
				return nil, invalidArg("path is required; start_line and end_line must be positive with end_line >= start_line")
			}
			v, r, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			res, err := v.Resolve(restRest(r, a.Ref, strings.Trim(a.Path, "/")))
			if err != nil {
				return nil, err
			}
			if res.Path == "" {
				return nil, domain.Err(domain.ErrInvalid, "repo.not_a_file", "that path is a directory")
			}
			b, err := v.R.Blob(res.SHA, res.Path, maxBlobBytes)
			if err != nil {
				return nil, domain.Err(domain.ErrNotFound, "repo.path_not_found", "path not found")
			}
			out := fileView{Path: res.Path, Ref: res.Ref, Commit: res.SHA, SHA: b.SHA, Size: b.Size}
			if b.Binary {
				out.Binary = true
				return out, nil
			}
			return readWindow(out, string(b.Content), a, b.Truncated), nil
		},
	}
}

// readWindow cuts content into the requested line range under the caps.
func readWindow(out fileView, content string, a fileArgs, srcTruncated bool) fileView {
	content = strings.TrimSuffix(content, "\n")
	var lines []string
	if content != "" {
		lines = strings.Split(content, "\n")
	}
	out.TotalLines = len(lines)
	start := max(a.StartLine, 1)
	end := len(lines)
	if a.EndLine > 0 {
		end = min(end, a.EndLine)
	}
	out.StartLine = start
	size, n := 0, start-1
	for n < end && n-(start-1) < maxReadLines {
		l := strings.TrimSuffix(lines[n], "\r")
		if utf8.RuneCountInString(l) > maxLineChars {
			l = string([]rune(l)[:maxLineChars]) + "…"
		}
		if a.Numbered {
			l = strconv.Itoa(n+1) + ": " + l
		}
		if size+len(l)+1 > maxReadBytes && n > start-1 {
			break
		}
		size += len(l) + 1
		out.Lines = append(out.Lines, l)
		n++
	}
	if n < len(lines) {
		out.NextStartLine = n + 1
	}
	if srcTruncated {
		out.Truncated = true
		out.Hint = "file is larger than 4 MiB; only the first 4 MiB are readable"
	}
	return out
}

func roleName(r access.Role) string {
	switch r {
	case access.RoleAdmin:
		return domain.RoleAdmin
	case access.RoleWrite:
		return domain.RoleWrite
	case access.RoleRead:
		return domain.RoleRead
	}
	return "none"
}
