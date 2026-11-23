package issue

import (
	"context"
	"encoding/json"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

var closeRe = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?):?\s+#([1-9][0-9]{0,8})\b`)

// ClosingNumbers returns the Issue numbers a message closes ("Fixes #12", "closes #3", …).
func ClosingNumbers(msg string) []int {
	var out []int
	seen := map[int]bool{}
	for _, m := range closeRe.FindAllStringSubmatch(msg, -1) {
		n, _ := strconv.Atoi(m[1])
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// CloseFromCommits closes the open Issues referenced by `Fixes #N` style keywords in commits
// that landed on the default branch. shas and messages are parallel slices.
func (s *Service) CloseFromCommits(ctx context.Context, r *domain.Repo, actorID string, shas, messages []string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		for k, msg := range messages {
			for _, n := range ClosingNumbers(msg) {
				i, err := q.IssueByNumber(ctx, r.ID, n)
				if err != nil || i.Kind != "issue" || i.State != domain.IssueOpen {
					continue
				}
				now := s.Now()
				i.State, i.StateReason, i.ClosedAt = domain.IssueClosed, domain.ReasonCompleted, &now
				if err := q.UpdateIssue(ctx, i, now); err != nil {
					return err
				}
				ev, _ := json.Marshal(map[string]any{"type": "closed", "reason": domain.ReasonCompleted, "commit": shas[k]})
				if err := q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: i.ID, Author: domain.Person{ID: actorID}, Kind: "event", Event: string(ev)}, now); err != nil {
					return err
				}
				if err := s.emit(ctx, q, r, actorID, "issue.closed", i, map[string]any{"reason": domain.ReasonCompleted, "commit": shas[k]}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Template is an Issue template from .clawhammer/ISSUE_TEMPLATE/*.md (or the older .clawhammer/issue_templates/).
type Template struct {
	File      string   `json:"file"`
	Name      string   `json:"name"`
	About     string   `json:"about"`
	Labels    []string `json:"labels"`
	Assignees []string `json:"assignees"`
	Body      string   `json:"body"`
}

// templateDirs are searched in order; the first holds a template of a given file name.
var templateDirs = []string{".clawhammer/ISSUE_TEMPLATE", ".clawhammer/issue_templates"}

// Templates reads the Repository's Issue templates from the default branch.
func (s *Service) Templates(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]Template, error) {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	out := []Template{}
	if r.Empty {
		return out, nil
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	sha, _, err := rd.ResolveRev(r.DefaultBranch)
	if err != nil {
		return out, nil
	}
	seen := map[string]bool{}
	for _, dir := range templateDirs {
		ents, err := rd.Tree(sha, dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.Type != "blob" || !strings.HasSuffix(e.Name, ".md") || seen[e.Name] {
				continue
			}
			b, err := rd.Blob(sha, path.Join(dir, e.Name), 64<<10)
			if err != nil || b.Binary {
				continue
			}
			seen[e.Name] = true
			t := parseTemplate(string(b.Content))
			t.File = e.Name
			if t.Name == "" {
				t.Name = strings.TrimSuffix(e.Name, ".md")
			}
			out = append(out, t)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

// parseTemplate splits optional `---` front matter (name, about, labels, assignees) from the body.
func parseTemplate(src string) Template {
	var t Template
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		t.Body = src
		return t
	}
	rest := src[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		t.Body = src
		return t
	}
	for _, line := range strings.Split(rest[:end], "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "name":
			t.Name = strings.Trim(v, `"'`)
		case "about":
			t.About = strings.Trim(v, `"'`)
		case "labels":
			t.Labels = listValue(v)
		case "assignees":
			t.Assignees = listValue(v)
		}
	}
	t.Body = strings.TrimPrefix(rest[end+4:], "\n")
	return t
}

func listValue(v string) []string {
	v = strings.Trim(v, "[]")
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.Trim(strings.TrimSpace(p), `"'`); p != "" {
			out = append(out, p)
		}
	}
	return out
}
