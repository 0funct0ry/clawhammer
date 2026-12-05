package mcp

import (
	"context"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
)

type commitItem struct {
	SHA     string    `json:"sha"`
	Short   string    `json:"short"`
	Subject string    `json:"subject"`
	Author  string    `json:"author"`
	When    time.Time `json:"when"`
	Body    string    `json:"body,omitempty"`
}

func toCommitItem(d browse.CommitDoc, withBody bool) commitItem {
	it := commitItem{SHA: d.SHA, Short: shortSHA(d.SHA), Subject: d.Subject, Author: d.Author.Name, When: d.Author.When}
	if withBody {
		it.Body, _ = CutText(d.Body)
	}
	return it
}

func shortSHA(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

func hasField(fs []string, f string) bool {
	for _, x := range fs {
		if x == f {
			return true
		}
	}
	return false
}

type commitLogArgs struct {
	RepoArgs
	Ref    string   `json:"ref,omitempty"`
	Path   string   `json:"path,omitempty" jsonschema:"only commits touching this path"`
	Author string   `json:"author,omitempty"`
	Since  string   `json:"since,omitempty" jsonschema:"RFC 3339"`
	Until  string   `json:"until,omitempty" jsonschema:"RFC 3339"`
	Limit  int      `json:"limit,omitempty" jsonschema:"default 20, max 50"`
	Cursor string   `json:"cursor,omitempty"`
	Fields []string `json:"fields,omitempty"`
}

func commitLog() *Tool {
	return &Tool{
		Name: "commit_log", Group: GroupRepos, Title: "Commit history",
		Description: "Commit history of a ref, optionally for a path, author or time range. Subject, short and full sha, author, time; bodies only if `fields` includes body.",
		RESTOp:      "GET /repos/{owner}/{name}/commits", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: commitLogArgs{}, View: commitItem{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a commitLogArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			v, r, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			f := gitengine.LogFilter{Author: a.Author}
			for _, p := range []struct {
				s string
				t *time.Time
			}{{a.Since, &f.Since}, {a.Until, &f.Until}} {
				if p.s == "" {
					continue
				}
				t, err := time.Parse(time.RFC3339, p.s)
				if err != nil {
					return nil, invalidArg("since/until must be RFC 3339 timestamps")
				}
				*p.t = t
			}
			limit := a.Limit
			if limit <= 0 {
				limit = DefaultLimit
			}
			limit = min(limit, 50)
			doc, err := v.CommitsFiltered(restRest(r, a.Ref, ""), a.Path, a.Cursor, limit, f)
			if err != nil {
				return nil, err
			}
			l := &List{Items: []any{}, NextCursor: doc.NextCursor}
			body := hasField(c.Fields, "body")
			for _, d := range doc.Items {
				l.Items = append(l.Items, toCommitItem(d, body))
			}
			return l, nil
		},
	}
}

type commitGetArgs struct {
	RepoArgs
	Ref  string `json:"ref" jsonschema:"commit sha, branch or tag"`
	Path string `json:"path,omitempty" jsonschema:"return this one file's patch instead of the file list"`
}

type commitGetView struct {
	SHA       string     `json:"sha"`
	Message   string     `json:"message"`
	Truncated bool       `json:"truncated,omitempty"`
	Parents   []string   `json:"parents"`
	Author    string     `json:"author"`
	Committer string     `json:"committer,omitempty"`
	When      time.Time  `json:"when"`
	Added     int        `json:"added"`
	Deleted   int        `json:"deleted"`
	Files     []fileStat `json:"files,omitempty"`
	FileCount int        `json:"file_count"`
}

func commitGet() *Tool {
	return &Tool{
		Name: "commit_get", Group: GroupRepos, Title: "Get a commit",
		Description: "One commit: message, parents, author, stats and changed files. With `path`, returns only that file's patch (max 64 KiB).",
		RESTOp:      "GET /repos/{owner}/{name}/commits/{sha}", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: commitGetArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a commitGetArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.Ref == "" {
				return nil, invalidArg("ref is required")
			}
			v, _, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			doc, err := v.Commit(a.Ref, browse.DiffOptions{Path: a.Path})
			if err != nil {
				return nil, err
			}
			if a.Path != "" {
				f, ok := pickFile(doc.Files, a.Path)
				if !ok {
					return nil, domain.Err(domain.ErrNotFound, "repo.path_not_found", "that commit does not change that path")
				}
				return renderPatch(f, MaxPatchBytes), nil
			}
			msg := doc.Subject
			if doc.Body != "" {
				msg += "\n\n" + doc.Body
			}
			msg, cut := CutText(msg)
			out := commitGetView{SHA: doc.SHA, Message: msg, Truncated: cut, Parents: doc.Parents, Author: doc.Author.Name, When: doc.Author.When, FileCount: len(doc.Files)}
			if doc.Committer.Name != doc.Author.Name {
				out.Committer = doc.Committer.Name
			}
			for _, f := range doc.Files {
				out.Added += f.Added
				out.Deleted += f.Deleted
			}
			out.Files = capFiles(doc.Files)
			return out, nil
		},
	}
}

const maxFileRows = 200

func capFiles(fs []browse.FileDoc) []fileStat {
	out := make([]fileStat, 0, min(len(fs), maxFileRows))
	for i, f := range fs {
		if i == maxFileRows {
			break
		}
		out = append(out, statOf(f))
	}
	return out
}

type compareArgs struct {
	RepoArgs
	Base string `json:"base" jsonschema:"base ref"`
	Head string `json:"head" jsonschema:"head ref"`
	Path string `json:"path,omitempty" jsonschema:"return this one file's patch"`
}

type compareView struct {
	Base      string       `json:"base"`
	Head      string       `json:"head"`
	Ahead     int          `json:"ahead"`
	Behind    int          `json:"behind"`
	Commits   []commitItem `json:"commits"`
	Files     []fileStat   `json:"files"`
	FileCount int          `json:"file_count"`
	Mergeable string       `json:"mergeable,omitempty"`
}

func compare() *Tool {
	return &Tool{
		Name: "compare", Group: GroupRepos, Title: "Compare refs",
		Description: "Compare head with base: ahead/behind, up to 20 commits and the changed-file list with stats. With `path`, returns that file's patch (max 64 KiB).",
		RESTOp:      "GET /repos/{owner}/{name}/compare/*range", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: compareArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a compareArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.Base == "" || a.Head == "" {
				return nil, invalidArg("base and head are required")
			}
			v, _, err := c.Env.viewFor(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			doc, err := v.Compare(a.Base, a.Head, browse.DiffOptions{Path: a.Path})
			if err != nil {
				return nil, err
			}
			if a.Path != "" {
				f, ok := pickFile(doc.Files, a.Path)
				if !ok {
					return nil, domain.Err(domain.ErrNotFound, "repo.path_not_found", "that comparison does not change that path")
				}
				return renderPatch(f, MaxPatchBytes), nil
			}
			out := compareView{Base: doc.Base, Head: doc.Head, Ahead: doc.Ahead, Behind: doc.Behind, Mergeable: doc.Mergeable, FileCount: len(doc.Files), Commits: []commitItem{}}
			for i, cm := range doc.Commits {
				if i == 20 {
					break
				}
				out.Commits = append(out.Commits, toCommitItem(cm, false))
			}
			out.Files = capFiles(doc.Files)
			return out, nil
		},
	}
}
