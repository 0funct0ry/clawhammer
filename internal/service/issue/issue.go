// Package issue is the Issue tracker service: Issues, comments, labels, Milestones,
// reactions, the timeline and search (SPEC §9.1–§9.2).
package issue

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/render"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Service manages Issues.
type Service struct {
	Store  *store.Store
	Access *access.Service
	Engine *gitengine.Engine
	Now    func() time.Time
}

// New returns an Issue service.
func New(st *store.Store, e *gitengine.Engine) *Service {
	return &Service{Store: st, Access: access.New(st), Engine: e, Now: time.Now}
}

// Detail is an Issue with its comments and timeline.
type Detail struct {
	*domain.Issue
	Comments []*domain.Comment `json:"comments"`
}

// CreateInput are the inputs of Create.
type CreateInput struct {
	Title     string
	Body      string
	Labels    []string
	Assignees []string
	Milestone string
}

// Patch holds the optional changes of Update; nil fields stay as they are.
type Patch struct {
	Title       *string
	Body        *string
	State       *string
	StateReason *string
	Milestone   *string // "" clears
	Labels      *[]string
	Assignees   *[]string
	Locked      *bool
}

// Page is one page of a list or search result.
type Page struct {
	Issues []*domain.Issue `json:"issues"`
	Open   int             `json:"open_count"`
	Closed int             `json:"closed_count"`
	Next   string          `json:"next_cursor"`
}

func denied(rule, msg string) error { return domain.Err(domain.ErrDenied, rule, msg) }

// canWrite reports whether the actor may triage (labels, assignees, close others' Issues).
func (s *Service) canWrite(ctx context.Context, actor *store.UserRow, r *domain.Repo) bool {
	return actor != nil && s.Access.Can(ctx, actor, r, access.Write)
}

// participate checks the read-level right to open Issues and comment.
func (s *Service) participate(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if actor == nil {
		return denied("auth.required", "sign in to do that")
	}
	if r.IsArchived {
		return denied("repo.archived", "this Repository is archived")
	}
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	return nil
}

func (s *Service) render(r *domain.Repo, md string) string {
	h, err := render.Markdown([]byte(md), render.MarkdownContext{Owner: r.Owner, Repo: r.Name, Ref: r.DefaultBranch})
	if err != nil {
		return ""
	}
	return h
}

func (s *Service) emit(ctx context.Context, q *store.Q, r *domain.Repo, actorID, typ string, i *domain.Issue, extra map[string]any) error {
	p := map[string]any{"number": i.Number, "title": i.Title, "state": i.State}
	for k, v := range extra {
		p[k] = v
	}
	return q.InsertEvent(ctx, typ, r.OwnerID, r.ID, actorID, p, s.Now())
}

func (s *Service) timeline(ctx context.Context, q *store.Q, i *domain.Issue, actor domain.Person, ev map[string]any) error {
	b, _ := json.Marshal(ev)
	return q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: i.ID, Author: actor, Kind: "event", Event: string(b)}, s.Now())
}

func (s *Service) resolveLabels(ctx context.Context, q *store.Q, repoID string, names []string) ([]string, error) {
	var ids []string
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		l, err := q.LabelByName(ctx, repoID, n)
		if err != nil {
			l, err = s.inheritOrgLabel(ctx, q, repoID, n)
		}
		if err != nil {
			return nil, domain.Err(domain.ErrInvalid, "label.unknown", "unknown label: "+n)
		}
		if !seen[l.ID] {
			seen[l.ID] = true
			ids = append(ids, l.ID)
		}
	}
	return ids, nil
}

// inheritOrgLabel finds an Organization label for an Organization-owned Repository and
// materializes a Repository label with the same name, colour and description, so that
// issue_labels keeps referencing labels(id). From then on the Repository's own copy wins.
func (s *Service) inheritOrgLabel(ctx context.Context, q *store.Q, repoID, name string) (*domain.Label, error) {
	orgID, err := q.RepoOrgID(ctx, repoID)
	if err != nil || orgID == "" {
		return nil, domain.Err(domain.ErrNotFound, "label.not_found", "no such label: "+name)
	}
	ol, err := q.OrgLabelByName(ctx, orgID, name)
	if err != nil {
		return nil, err
	}
	l := &domain.Label{ID: domain.NewID(), Name: ol.Name, Color: ol.Color, Description: ol.Description}
	if err := q.CreateLabel(ctx, repoID, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Service) resolveAssignees(ctx context.Context, q *store.Q, names []string) ([]domain.Person, error) {
	var out []domain.Person
	seen := map[string]bool{}
	for _, n := range names {
		p, err := q.PrincipalBySlug(ctx, strings.TrimPrefix(strings.TrimSpace(n), "@"))
		if err != nil {
			return nil, domain.Err(domain.ErrInvalid, "assignee.unknown", "unknown user: "+n)
		}
		if !seen[p.ID] {
			seen[p.ID] = true
			out = append(out, p)
		}
	}
	return out, nil
}

func validTitle(t string) (string, error) {
	t = strings.TrimSpace(t)
	if t == "" || len(t) > 256 {
		return "", domain.Err(domain.ErrInvalid, "issue.title", "a title of 1 to 256 characters is required")
	}
	return t, nil
}

// Create opens an Issue. Labels, assignees and a Milestone need write access.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, r *domain.Repo, in CreateInput) (*domain.Issue, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	title, err := validTitle(in.Title)
	if err != nil {
		return nil, err
	}
	triage := len(in.Labels)+len(in.Assignees) > 0 || in.Milestone != ""
	if triage && !s.canWrite(ctx, actor, r) {
		return nil, denied("issue.triage_required", "you need write access to set labels, assignees or a milestone")
	}
	var out *domain.Issue
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		labels, err := s.resolveLabels(ctx, q, r.ID, in.Labels)
		if err != nil {
			return err
		}
		assignees, err := s.resolveAssignees(ctx, q, in.Assignees)
		if err != nil {
			return err
		}
		i := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Title: title, Body: in.Body, Author: domain.Person{ID: actor.ID, Slug: actor.Username, Kind: "user"}}
		if in.Milestone != "" {
			m, err := q.MilestoneByTitle(ctx, r.ID, in.Milestone)
			if err != nil {
				return domain.Err(domain.ErrInvalid, "milestone.unknown", "unknown milestone: "+in.Milestone)
			}
			i.Milestone = m
		}
		if err := q.CreateIssue(ctx, i, s.Now()); err != nil {
			return err
		}
		if err := q.SetIssueLabels(ctx, i.ID, labels); err != nil {
			return err
		}
		ids := make([]string, len(assignees))
		for k, a := range assignees {
			ids[k] = a.ID
		}
		if err := q.SetIssueAssignees(ctx, i.ID, ids); err != nil {
			return err
		}
		if err := q.ReindexIssue(ctx, i.ID); err != nil {
			return err
		}
		if err := s.emit(ctx, q, r, actor.ID, "issue.opened", i, nil); err != nil {
			return err
		}
		out, err = q.IssueByID(ctx, i.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.fill(out, r)
	return out, nil
}

func (s *Service) fill(i *domain.Issue, r *domain.Repo) {
	i.Owner, i.Repo = r.Owner, r.Name
}

// Get returns an Issue with its comments, timeline and reactions.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*Detail, error) {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	q := s.Store.Q()
	i, err := q.IssueByNumber(ctx, r.ID, number)
	if err != nil {
		return nil, err
	}
	s.fill(i, r)
	i.BodyHTML = s.render(r, i.Body)
	cs, err := q.ListComments(ctx, i.ID)
	if err != nil {
		return nil, err
	}
	viewer := ""
	if actor != nil {
		viewer = actor.ID
	}
	ids := make([]string, 0, len(cs))
	for _, c := range cs {
		if c.Kind == "comment" {
			c.BodyHTML = s.render(r, c.Body)
			ids = append(ids, c.ID)
		}
	}
	rx, err := q.ReactionsFor(ctx, "comment", ids, viewer)
	if err != nil {
		return nil, err
	}
	for _, c := range cs {
		c.Reactions = rx[c.ID]
	}
	ir, err := q.ReactionsFor(ctx, "issue", []string{i.ID}, viewer)
	if err != nil {
		return nil, err
	}
	i.Reactions = ir[i.ID]
	return &Detail{Issue: i, Comments: cs}, nil
}

func cursorOffset(c string) int {
	n, _ := strconv.Atoi(c)
	if n < 0 {
		return 0
	}
	return n
}

// List searches one Repository's Issues.
func (s *Service) List(ctx context.Context, actor *store.UserRow, r *domain.Repo, query, cursor string, limit int) (*Page, error) {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	me := ""
	if actor != nil {
		me = actor.Username
	}
	f := ParseQuery(query, me)
	f.RepoID = r.ID
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	f.Limit, f.Offset = limit+1, cursorOffset(cursor)
	q := s.Store.Q()
	list, err := q.ListIssues(ctx, f)
	if err != nil {
		return nil, err
	}
	open, closed, err := q.IssueCounts(ctx, f)
	if err != nil {
		return nil, err
	}
	p := &Page{Issues: list, Open: open, Closed: closed}
	if len(list) > limit {
		p.Issues, p.Next = list[:limit], strconv.Itoa(f.Offset+limit)
	}
	for _, i := range p.Issues {
		s.fill(i, r)
	}
	if p.Issues == nil {
		p.Issues = []*domain.Issue{}
	}
	return p, nil
}

// Counts are the open totals shown in the Repository header.
type Counts struct {
	OpenIssues int `json:"open_issues"`
	OpenPulls  int `json:"open_pulls"`
	Releases   int `json:"releases"` // published Releases, plus drafts for writers (set by the HTTP layer)
}

// RepoCounts returns the open Issue and Pull Request totals of a Repository
// the caller has already been allowed to read.
func (s *Service) RepoCounts(ctx context.Context, r *domain.Repo) (*Counts, error) {
	q := s.Store.Q()
	oi, _, err := q.IssueCounts(ctx, store.IssueFilter{RepoID: r.ID, Kind: "issue"})
	if err != nil {
		return nil, err
	}
	op, _, err := q.IssueCounts(ctx, store.IssueFilter{RepoID: r.ID, Kind: "pr"})
	if err != nil {
		return nil, err
	}
	return &Counts{OpenIssues: oi, OpenPulls: op}, nil
}

// Search runs a query across every Repository the actor may read.
func (s *Service) Search(ctx context.Context, actor *store.UserRow, query, cursor string, limit int) (*Page, error) {
	me := ""
	if actor != nil {
		me = actor.Username
	}
	f := ParseQuery(query, me)
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	skip := cursorOffset(cursor)
	q := s.Store.Q()
	repos := map[string]*domain.Repo{}
	visible := func(id string) *domain.Repo {
		if r, ok := repos[id]; ok {
			return r
		}
		r, err := q.RepoByID(ctx, id)
		if err != nil || !s.Access.Can(ctx, actor, r, access.Read) {
			r = nil
		}
		repos[id] = r
		return r
	}
	p := &Page{Issues: []*domain.Issue{}}
	seen := 0
	const batch, maxScan = 100, 2000
	for off := 0; off < maxScan; off += batch {
		f.Limit, f.Offset = batch, off
		list, err := q.ListIssues(ctx, f)
		if err != nil {
			return nil, err
		}
		for _, i := range list {
			r := visible(i.RepoID)
			if r == nil {
				continue
			}
			seen++
			if seen <= skip {
				continue
			}
			if len(p.Issues) == limit {
				p.Next = strconv.Itoa(skip + limit)
				break
			}
			s.fill(i, r)
			p.Issues = append(p.Issues, i)
			if i.State == domain.IssueOpen {
				p.Open++
			} else {
				p.Closed++
			}
		}
		if p.Next != "" || len(list) < batch {
			break
		}
	}
	return p, nil
}

// Update applies a Patch. Authors may edit their own title and body and close or reopen;
// everything else needs write access.
func (s *Service) Update(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, p Patch) (*domain.Issue, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	write := s.canWrite(ctx, actor, r)
	var out *domain.Issue
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		self := domain.Person{ID: actor.ID, Slug: actor.Username, Kind: "user"}
		own := i.Author.ID == actor.ID
		if (p.Title != nil || p.Body != nil || p.State != nil) && !own && !write {
			return denied("issue.edit_denied", "only the author or someone with write access can edit this Issue")
		}
		if (p.Labels != nil || p.Assignees != nil || p.Milestone != nil || p.Locked != nil) && !write {
			return denied("issue.triage_required", "you need write access for that change")
		}
		if i.Locked && !write && p.Locked == nil {
			return denied("issue.locked", "this Issue is locked")
		}
		textChanged := false
		if p.Title != nil {
			t, err := validTitle(*p.Title)
			if err != nil {
				return err
			}
			if t != i.Title {
				i.Title, textChanged = t, true
				if err := s.timeline(ctx, q, i, self, map[string]any{"type": "renamed", "title": t}); err != nil {
					return err
				}
			}
		}
		if p.Body != nil && *p.Body != i.Body {
			i.Body, textChanged = *p.Body, true
		}
		if p.Locked != nil {
			i.Locked = *p.Locked
		}
		if p.Milestone != nil {
			if *p.Milestone == "" {
				i.Milestone = nil
			} else {
				m, err := q.MilestoneByTitle(ctx, r.ID, *p.Milestone)
				if err != nil {
					return domain.Err(domain.ErrInvalid, "milestone.unknown", "unknown milestone: "+*p.Milestone)
				}
				i.Milestone = m
			}
		}
		evType := ""
		var evExtra map[string]any
		if p.State != nil && *p.State != i.State {
			now := s.Now()
			switch *p.State {
			case domain.IssueClosed:
				reason := domain.ReasonCompleted
				if p.StateReason != nil && *p.StateReason != "" {
					reason = *p.StateReason
				}
				if reason != domain.ReasonCompleted && reason != domain.ReasonNotPlanned && reason != domain.ReasonDuplicate {
					return domain.Err(domain.ErrInvalid, "issue.reason", "reason must be completed, not_planned or duplicate")
				}
				i.State, i.StateReason, i.ClosedAt = domain.IssueClosed, reason, &now
				evType, evExtra = "issue.closed", map[string]any{"reason": reason}
				if err := s.timeline(ctx, q, i, self, map[string]any{"type": "closed", "reason": reason}); err != nil {
					return err
				}
			case domain.IssueOpen:
				i.State, i.StateReason, i.ClosedAt = domain.IssueOpen, "", nil
				evType = "issue.reopened"
				if err := s.timeline(ctx, q, i, self, map[string]any{"type": "reopened"}); err != nil {
					return err
				}
			default:
				return domain.Err(domain.ErrInvalid, "issue.state", "state must be open or closed")
			}
		}
		if err := q.UpdateIssue(ctx, i, s.Now()); err != nil {
			return err
		}
		if p.Labels != nil {
			ids, err := s.resolveLabels(ctx, q, r.ID, *p.Labels)
			if err != nil {
				return err
			}
			if err := s.diffLabels(ctx, q, r, i, ids, self); err != nil {
				return err
			}
			if err := q.SetIssueLabels(ctx, i.ID, ids); err != nil {
				return err
			}
		}
		if p.Assignees != nil {
			as, err := s.resolveAssignees(ctx, q, *p.Assignees)
			if err != nil {
				return err
			}
			if err := s.diffAssignees(ctx, q, r, i, as, self); err != nil {
				return err
			}
			ids := make([]string, len(as))
			for k, a := range as {
				ids[k] = a.ID
			}
			if err := q.SetIssueAssignees(ctx, i.ID, ids); err != nil {
				return err
			}
		}
		if textChanged {
			if err := q.ReindexIssue(ctx, i.ID); err != nil {
				return err
			}
			if err := s.emit(ctx, q, r, actor.ID, "issue.edited", i, nil); err != nil {
				return err
			}
		}
		if evType != "" {
			if i.Pull != nil { // a Pull Request also announces itself as pull.closed|reopened (M16 D1)
				pt := "pull.closed"
				if evType == "issue.reopened" {
					pt = "pull.reopened"
				}
				if err := s.emit(ctx, q, r, actor.ID, pt, i, evExtra); err != nil {
					return err
				}
			}
			if err := s.emit(ctx, q, r, actor.ID, evType, i, evExtra); err != nil {
				return err
			}
		}
		out, err = q.IssueByID(ctx, i.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.fill(out, r)
	return out, nil
}

func (s *Service) diffLabels(ctx context.Context, q *store.Q, r *domain.Repo, i *domain.Issue, newIDs []string, actor domain.Person) error {
	old := map[string]string{}
	for _, l := range i.Labels {
		old[l.ID] = l.Name
	}
	all, err := q.ListLabels(ctx, r.ID)
	if err != nil {
		return err
	}
	name := map[string]string{}
	for _, l := range all {
		name[l.ID] = l.Name
	}
	now := map[string]bool{}
	for _, id := range newIDs {
		now[id] = true
		if _, ok := old[id]; !ok {
			if err := s.timeline(ctx, q, i, actor, map[string]any{"type": "labeled", "label": name[id]}); err != nil {
				return err
			}
			if err := s.emit(ctx, q, r, actor.ID, "issue.labeled", i, map[string]any{"label": name[id]}); err != nil {
				return err
			}
		}
	}
	for id, n := range old {
		if !now[id] {
			if err := s.timeline(ctx, q, i, actor, map[string]any{"type": "unlabeled", "label": n}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) diffAssignees(ctx context.Context, q *store.Q, r *domain.Repo, i *domain.Issue, as []domain.Person, actor domain.Person) error {
	old := map[string]bool{}
	for _, a := range i.Assignees {
		old[a.ID] = true
	}
	now := map[string]bool{}
	for _, a := range as {
		now[a.ID] = true
		if !old[a.ID] {
			if err := s.timeline(ctx, q, i, actor, map[string]any{"type": "assigned", "assignee": a.Slug}); err != nil {
				return err
			}
			if err := s.emit(ctx, q, r, actor.ID, "issue.assigned", i, map[string]any{"assignee": a.Slug}); err != nil {
				return err
			}
		}
	}
	for _, a := range i.Assignees {
		if !now[a.ID] {
			if err := s.timeline(ctx, q, i, actor, map[string]any{"type": "unassigned", "assignee": a.Slug}); err != nil {
				return err
			}
		}
	}
	return nil
}

// AddComment posts a comment.
func (s *Service) AddComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, body string) (*domain.Comment, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, domain.Err(domain.ErrInvalid, "comment.empty", "a comment cannot be empty")
	}
	var c *domain.Comment
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		if i.Locked && !s.canWrite(ctx, actor, r) {
			return denied("issue.locked", "this Issue is locked")
		}
		c = &domain.Comment{ID: domain.NewID(), IssueID: i.ID, Author: domain.Person{ID: actor.ID, Slug: actor.Username, Kind: "user"}, Body: body, Kind: "comment"}
		if err := q.AddComment(ctx, c, s.Now()); err != nil {
			return err
		}
		if err := q.ReindexIssue(ctx, i.ID); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "comment.created", r.OwnerID, r.ID, actor.ID, map[string]any{"number": i.Number, "comment_id": c.ID}, s.Now())
	})
	if err != nil {
		return nil, err
	}
	c.BodyHTML = s.render(r, c.Body)
	return c, nil
}

func (s *Service) ownComment(ctx context.Context, q *store.Q, actor *store.UserRow, r *domain.Repo, number int, id string) (*domain.Issue, *domain.Comment, error) {
	i, err := q.IssueByNumber(ctx, r.ID, number)
	if err != nil {
		return nil, nil, err
	}
	c, err := q.CommentByID(ctx, id)
	if err != nil || c.IssueID != i.ID || c.Kind != "comment" {
		return nil, nil, domain.Err(domain.ErrNotFound, "comment.not_found", "comment not found")
	}
	if c.Author.ID != actor.ID && !s.canWrite(ctx, actor, r) {
		return nil, nil, denied("comment.edit_denied", "only the author or someone with write access can change this comment")
	}
	return i, c, nil
}

// EditComment replaces a comment's body.
func (s *Service) EditComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, id, body string) (*domain.Comment, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, domain.Err(domain.ErrInvalid, "comment.empty", "a comment cannot be empty")
	}
	var out *domain.Comment
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, c, err := s.ownComment(ctx, q, actor, r, number, id)
		if err != nil {
			return err
		}
		if err := q.EditComment(ctx, c.ID, body, s.Now()); err != nil {
			return err
		}
		if err := q.ReindexIssue(ctx, i.ID); err != nil {
			return err
		}
		if err := q.InsertEvent(ctx, "comment.edited", r.OwnerID, r.ID, actor.ID, map[string]any{"number": i.Number, "comment_id": c.ID}, s.Now()); err != nil {
			return err
		}
		out, err = q.CommentByID(ctx, c.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	out.BodyHTML = s.render(r, out.Body)
	return out, nil
}

// DeleteComment removes a comment.
func (s *Service) DeleteComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, id string) error {
	if err := s.participate(ctx, actor, r); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		i, c, err := s.ownComment(ctx, q, actor, r, number, id)
		if err != nil {
			return err
		}
		if err := q.DeleteComment(ctx, c, s.Now()); err != nil {
			return err
		}
		if err := q.ReindexIssue(ctx, i.ID); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "comment.deleted", r.OwnerID, r.ID, actor.ID, map[string]any{"number": i.Number, "comment_id": c.ID}, s.Now())
	})
}

// React toggles a reaction on an Issue (commentID == "") or one of its comments.
func (s *Service) React(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, commentID, emoji string) ([]domain.Reaction, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	if !domain.ValidReaction(emoji) {
		return nil, domain.Err(domain.ErrInvalid, "reaction.invalid", "unsupported reaction")
	}
	var out []domain.Reaction
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		kind, id := "issue", i.ID
		if commentID != "" {
			c, err := q.CommentByID(ctx, commentID)
			if err != nil || c.IssueID != i.ID || c.Kind != "comment" {
				return domain.Err(domain.ErrNotFound, "comment.not_found", "comment not found")
			}
			kind, id = "comment", c.ID
		}
		if _, err := q.ToggleReaction(ctx, kind, id, actor.ID, emoji); err != nil {
			return err
		}
		m, err := q.ReactionsFor(ctx, kind, []string{id}, actor.ID)
		out = m[id]
		return err
	})
	return out, err
}

// ---- labels and milestones ----

var colorRe = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

// Labels lists a Repository's labels.
func (s *Service) Labels(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]domain.Label, error) {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	labels, err := s.Store.Q().ListLabels(ctx, r.ID)
	if err != nil || r.OwnerKind != domain.OwnerOrg {
		return labels, err
	}
	// An Organization Repository also lists the Organization's labels (its own copy wins).
	have := map[string]bool{}
	for _, l := range labels {
		have[strings.ToLower(l.Name)] = true
	}
	inherited, err := s.Store.Q().ListOrgLabels(ctx, r.OwnerID)
	if err != nil {
		return nil, err
	}
	for _, l := range inherited {
		if !have[strings.ToLower(l.Name)] {
			l.Inherited = true
			labels = append(labels, l)
		}
	}
	sort.Slice(labels, func(i, j int) bool { return labels[i].Name < labels[j].Name })
	return labels, nil
}

func (s *Service) triage(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if !s.canWrite(ctx, actor, r) {
		return denied("issue.triage_required", "you need write access to do that")
	}
	if r.IsArchived {
		return denied("repo.archived", "this Repository is archived")
	}
	return nil
}

func cleanLabel(l *domain.Label) error {
	l.Name = strings.TrimSpace(l.Name)
	l.Color = strings.TrimPrefix(l.Color, "#")
	if l.Color == "" {
		l.Color = "888888"
	}
	if l.Name == "" || len(l.Name) > 50 || !colorRe.MatchString(l.Color) {
		return domain.Err(domain.ErrInvalid, "label.invalid", "a label needs a name (up to 50 characters) and a 6-digit hex color")
	}
	l.Color = strings.ToLower(l.Color)
	return nil
}

// CreateLabel adds a label.
func (s *Service) CreateLabel(ctx context.Context, actor *store.UserRow, r *domain.Repo, l domain.Label) (*domain.Label, error) {
	if err := s.triage(ctx, actor, r); err != nil {
		return nil, err
	}
	if err := cleanLabel(&l); err != nil {
		return nil, err
	}
	l.ID = domain.NewID()
	return &l, s.Store.Tx(ctx, func(q *store.Q) error { return q.CreateLabel(ctx, r.ID, &l) })
}

// UpdateLabel edits a label by name.
func (s *Service) UpdateLabel(ctx context.Context, actor *store.UserRow, r *domain.Repo, name string, l domain.Label) (*domain.Label, error) {
	if err := s.triage(ctx, actor, r); err != nil {
		return nil, err
	}
	if err := cleanLabel(&l); err != nil {
		return nil, err
	}
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		cur, err := q.LabelByName(ctx, r.ID, name)
		if err != nil {
			return err
		}
		l.ID = cur.ID
		return q.UpdateLabel(ctx, r.ID, &l)
	})
	return &l, err
}

// DeleteLabel removes a label by name.
func (s *Service) DeleteLabel(ctx context.Context, actor *store.UserRow, r *domain.Repo, name string) error {
	if err := s.triage(ctx, actor, r); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		cur, err := q.LabelByName(ctx, r.ID, name)
		if err != nil {
			return err
		}
		return q.DeleteLabel(ctx, r.ID, cur.ID)
	})
}

// SeedLabels creates the default label set for a new Repository.
func (s *Service) SeedLabels(ctx context.Context, repoID string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		for _, l := range domain.DefaultLabels {
			l.ID = domain.NewID()
			if err := q.CreateLabel(ctx, repoID, &l); err != nil {
				return err
			}
		}
		return nil
	})
}

// Milestones lists a Repository's Milestones.
func (s *Service) Milestones(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]domain.Milestone, error) {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	return s.Store.Q().ListMilestones(ctx, r.ID)
}

// CreateMilestone adds a Milestone.
func (s *Service) CreateMilestone(ctx context.Context, actor *store.UserRow, r *domain.Repo, m domain.Milestone) (*domain.Milestone, error) {
	if err := s.triage(ctx, actor, r); err != nil {
		return nil, err
	}
	m.Title = strings.TrimSpace(m.Title)
	if m.Title == "" || len(m.Title) > 100 {
		return nil, domain.Err(domain.ErrInvalid, "milestone.title", "a title of 1 to 100 characters is required")
	}
	m.ID, m.State = domain.NewID(), domain.IssueOpen
	return &m, s.Store.Tx(ctx, func(q *store.Q) error { return q.CreateMilestone(ctx, r.ID, &m, s.Now()) })
}

// UpdateMilestone edits a Milestone by title.
func (s *Service) UpdateMilestone(ctx context.Context, actor *store.UserRow, r *domain.Repo, title string, m domain.Milestone) (*domain.Milestone, error) {
	if err := s.triage(ctx, actor, r); err != nil {
		return nil, err
	}
	if m.State != "" && m.State != domain.IssueOpen && m.State != domain.IssueClosed {
		return nil, domain.Err(domain.ErrInvalid, "milestone.state", "state must be open or closed")
	}
	var out *domain.Milestone
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		cur, err := q.MilestoneByTitle(ctx, r.ID, title)
		if err != nil {
			return err
		}
		if t := strings.TrimSpace(m.Title); t != "" {
			cur.Title = t
		}
		cur.Description = m.Description
		cur.DueOn = m.DueOn
		if m.State != "" {
			cur.State = m.State
		}
		out = cur
		return q.UpdateMilestone(ctx, r.ID, cur)
	})
	return out, err
}

// DeleteMilestone removes a Milestone by title.
func (s *Service) DeleteMilestone(ctx context.Context, actor *store.UserRow, r *domain.Repo, title string) error {
	if err := s.triage(ctx, actor, r); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		cur, err := q.MilestoneByTitle(ctx, r.ID, title)
		if err != nil {
			return err
		}
		return q.DeleteMilestone(ctx, r.ID, cur.ID)
	})
}

// Mentionable lists Principals whose slug starts with prefix, for @mention completion.
func (s *Service) Mentionable(ctx context.Context, prefix string) ([]domain.Person, error) {
	return s.Store.Q().SearchPrincipals(ctx, prefix, 8)
}
