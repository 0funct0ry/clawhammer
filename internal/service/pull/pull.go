// Package pull is the Pull Request service: creation from a branch, drafts, merging with
// every strategy on the built-in merge engine, and background mergeability (SPEC §9.3–9.5).
package pull

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/issue"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const templatePath = ".clawhammer/pull_request_template.md"

// ReviewHooks is implemented by the review service: code owners are requested when a Pull
// Request opens, and inline comments follow the head branch when it moves.
type ReviewHooks interface {
	OnOpened(ctx context.Context, r *domain.Repo, i *domain.Issue)
	OnHeadMoved(ctx context.Context, r *domain.Repo, i *domain.Issue, oldHead, newHead string)
}

// Protector is implemented by the protection service (M10).
type Protector interface {
	MergeRequirements(ctx context.Context, actorID string, r *domain.Repo, i *domain.Issue, headSHA string) ([]protect.Requirement, error)
	LinearOnly(ctx context.Context, r *domain.Repo, base string) bool
	OnHeadMoved(ctx context.Context, r *domain.Repo, i *domain.Issue)
}

// Service manages Pull Requests.
type Service struct {
	Reviews ReviewHooks     // optional
	Protect Protector       // optional
	Policy  *policy.Service // optional: Autonomy Policy enforcement for Agents (M21)
	Leases  *lease.Service  // optional: Lease enforcement for Agents (M22)

	Store  *store.Store
	Access *access.Service
	Engine *gitengine.Engine
	Issues *issue.Service
	Repos  *repo.Service
	Browse *browse.Service
	Now    func() time.Time
	Log    *slog.Logger

	once  sync.Once
	queue chan string
	wg    sync.WaitGroup
}

// New returns a Pull Request service. It registers itself as the Repository service's
// ref hook so Pull Requests follow pushes and merges.
func New(st *store.Store, e *gitengine.Engine, issues *issue.Service, repos *repo.Service, br *browse.Service, log *slog.Logger) *Service {
	s := &Service{Store: st, Access: access.New(st), Engine: e, Issues: issues, Repos: repos, Browse: br, Now: time.Now, Log: log}
	repos.Pulls = s
	return s
}

func denied(rule, msg string) error   { return domain.Err(domain.ErrDenied, rule, msg) }
func invalid(rule, msg string) error  { return domain.Err(domain.ErrInvalid, rule, msg) }
func conflict(rule, msg string) error { return domain.Err(domain.ErrConflict, rule, msg) }
func notFound(rule, msg string) error { return domain.Err(domain.ErrNotFound, rule, msg) }
func repoNotFound() error             { return notFound("repo.not_found", "repository not found") }
func (s *Service) logErr(msg string, args ...any) {
	if s.Log != nil {
		s.Log.Error(msg, args...)
	}
}

func personOf(u *store.UserRow) domain.Person {
	return domain.Person{ID: u.ID, Slug: u.Username, Kind: "user"}
}

// CreateInput are the inputs of Create.
type CreateInput struct {
	Title string
	Body  string
	Head  string // head branch
	// HeadRepo is the fork (owner/name) holding the head branch; empty means the base Repository.
	HeadRepo string
	Base     string // base branch; the default branch when empty
	Draft    bool
}

func (s *Service) readable(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return repoNotFound()
	}
	return nil
}

func (s *Service) tip(r *domain.Repo, branch string) (string, error) {
	sha, kind, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev("refs/heads/" + branch)
	if err != nil || kind != "branch" {
		return "", invalid("pull.branch_not_found", "branch not found: "+branch)
	}
	return sha, nil
}

// Template returns the Repository's pull request template ("" when there is none).
func (s *Service) Template(ctx context.Context, actor *store.UserRow, r *domain.Repo) (string, error) {
	if err := s.readable(ctx, actor, r); err != nil {
		return "", err
	}
	if set, err := s.Store.Q().PullSettingsFor(ctx, r.ID); err == nil && set.Template != "" {
		return set.Template, nil
	}
	if r.Empty {
		return "", nil
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	sha, _, err := rd.ResolveRev(r.DefaultBranch)
	if err != nil {
		return "", nil
	}
	b, err := rd.Blob(sha, templatePath, 64<<10)
	if err != nil || b.Binary {
		return "", nil
	}
	return string(b.Content), nil
}

// Create opens a Pull Request from head into base.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, r *domain.Repo, in CreateInput) (*domain.Issue, error) {
	if actor == nil {
		return nil, denied("auth.required", "sign in to do that")
	}
	if r.IsArchived {
		return nil, denied("repo.archived", "this Repository is archived")
	}
	if err := r.ReadOnlyErr(); err != nil {
		return nil, err
	}
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	if err := s.Policy.Enforce(ctx, r, actor.ID, policy.Request{Action: policy.ActPROpen, Draft: in.Draft}); err != nil {
		return nil, err
	}
	if err := s.Policy.CheckOpenPRs(ctx, r, actor.ID); err != nil {
		return nil, err
	}
	if err := s.Leases.CheckPROpen(ctx, r, actor.ID, in.Title+"\n"+in.Body); err != nil {
		return nil, err
	}
	if in.Base == "" {
		in.Base = r.DefaultBranch
	}
	if in.Head == "" {
		return nil, invalid("pull.same_branch", "choose a head branch")
	}
	hr := r
	if in.HeadRepo != "" && !strings.EqualFold(in.HeadRepo, r.Owner+"/"+r.Name) {
		var err error
		if hr, err = s.headRepo(ctx, actor, r, in.HeadRepo); err != nil {
			return nil, err
		}
	}
	cross := hr.ID != r.ID
	if !cross && (in.Head == "" || in.Head == in.Base) {
		return nil, invalid("pull.same_branch", "choose two different branches")
	}
	head, err := s.tip(hr, in.Head)
	if err != nil {
		return nil, err
	}
	if cross {
		// The head commits must exist in the base repository to compare and merge them.
		if err := s.Engine.CopyObjects(hr.OwnerID, hr.ID, r.OwnerID, r.ID); err != nil {
			return nil, err
		}
	}
	base, err := s.tip(r, in.Base)
	if err != nil {
		return nil, err
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	ahead, _, err := rd.AheadBehind(base, head)
	if err != nil {
		return nil, err
	}
	if ahead == 0 {
		return nil, invalid("pull.no_changes", fmt.Sprintf("%s has no commits that %s lacks", in.Head, in.Base))
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		if cs, err := rd.RangeLog(base, head, 50); err == nil && len(cs) > 0 {
			title = strings.TrimSpace(strings.SplitN(cs[len(cs)-1].Message, "\n", 2)[0])
		}
	}
	if title == "" || len(title) > 256 {
		return nil, invalid("issue.invalid_title", "a title of 1 to 256 characters is required")
	}
	if in.Body == "" {
		in.Body, _ = s.Template(ctx, actor, r)
	}
	var out *domain.Issue
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if n, dup, err := q.OpenPullFor(ctx, r.ID, hr.ID, in.Head, in.Base); err != nil {
			return err
		} else if dup {
			return conflict("pull.exists", fmt.Sprintf("an open Pull Request (#%d) already exists for these branches", n))
		}
		mb := ""
		if bases, err := s.mergeBase(r, base, head); err == nil {
			mb = bases
		}
		i := &domain.Issue{ID: domain.NewID(), RepoID: r.ID, Title: title, Body: in.Body, Author: personOf(actor),
			Pull: &domain.PullRequest{HeadRepoID: hr.ID, HeadRef: in.Head, HeadSHA: head, BaseRef: in.Base, BaseSHA: base, MergeBase: mb, IsDraft: in.Draft}}
		if err := q.CreatePull(ctx, i, s.Now()); err != nil {
			return err
		}
		if err := q.ReindexIssue(ctx, i.ID); err != nil {
			return err
		}
		if err := s.emit(ctx, q, r, actor.ID, "pull.opened", i, map[string]any{"head": in.Head, "base": in.Base, "draft": in.Draft, "head_sha": head}); err != nil {
			return err
		}
		out, err = q.IssueByID(ctx, i.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	out.Owner, out.Repo = r.Owner, r.Name
	if cross {
		if err := s.Engine.ForceRef(r.OwnerID, r.ID, fmt.Sprintf("refs/pull/%d/head", out.Number), head); err != nil {
			s.logErr("setting pull head ref failed", "pull", out.ID, "err", err)
		}
	}
	if s.Reviews != nil {
		s.Reviews.OnOpened(ctx, r, out)
	}
	s.Enqueue(out.ID)
	return out, nil
}

func (s *Service) mergeBase(r *domain.Repo, base, head string) (string, error) {
	return s.Engine.Reader(r.OwnerID, r.ID).MergeBase(base, head)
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

// load fetches a Pull Request by number.
func (s *Service) load(ctx context.Context, q *store.Q, r *domain.Repo, number int) (*domain.Issue, error) {
	i, err := q.IssueByNumber(ctx, r.ID, number)
	if err != nil || i.Kind != "pr" || i.Pull == nil {
		return nil, notFound("pull.not_found", "pull request not found")
	}
	i.Owner, i.Repo = r.Owner, r.Name
	return i, nil
}

// Get returns a Pull Request with its comments and timeline.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*issue.Detail, error) {
	d, err := s.Issues.Get(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	if d.Kind != "pr" || d.Pull == nil {
		return nil, notFound("pull.not_found", "pull request not found")
	}
	if d.State == domain.IssueOpen && d.Pull.Mergeable == domain.MergeUnknown {
		s.Enqueue(d.ID)
	}
	s.withChecks(ctx, []*domain.Issue{d.Issue})
	return d, nil
}

// withChecks fills Pull.CheckState for a page of Pull Requests with one rollup query per Repository.
func (s *Service) withChecks(ctx context.Context, list []*domain.Issue) {
	byRepo := map[string][]string{}
	for _, i := range list {
		if i.Pull != nil {
			byRepo[i.RepoID] = append(byRepo[i.RepoID], i.Pull.HeadSHA)
		}
	}
	roll := map[string]map[string]string{}
	for repoID, shas := range byRepo {
		if m, err := s.Store.Q().StatusRollups(ctx, repoID, shas); err == nil {
			roll[repoID] = m
		}
	}
	for _, i := range list {
		if i.Pull != nil {
			i.Pull.CheckState = roll[i.RepoID][i.Pull.HeadSHA]
		}
	}
}

// List lists Pull Requests; query uses the Issue search syntax ("is:pr" is implied).
func (s *Service) List(ctx context.Context, actor *store.UserRow, r *domain.Repo, query, cursor string, limit int) (*issue.Page, error) {
	p, err := s.Issues.List(ctx, actor, r, "is:pr "+query, cursor, limit)
	if err == nil {
		s.withChecks(ctx, p.Issues)
	}
	return p, err
}

// Search lists Pull Requests across every Repository the actor may read;
// query uses the Issue search syntax ("is:pr" is implied).
func (s *Service) Search(ctx context.Context, actor *store.UserRow, query, cursor string, limit int) (*issue.Page, error) {
	p, err := s.Issues.Search(ctx, actor, "is:pr "+query, cursor, limit)
	if err == nil {
		s.withChecks(ctx, p.Issues)
	}
	return p, err
}

// Patch holds optional changes; nil fields stay as they are.
type Patch struct {
	Title *string
	Body  *string
	Base  *string
}

func (s *Service) mayEdit(ctx context.Context, actor *store.UserRow, r *domain.Repo, i *domain.Issue) error {
	if actor == nil {
		return denied("auth.required", "sign in to do that")
	}
	if r.IsArchived {
		return denied("repo.archived", "this Repository is archived")
	}
	if actor.ID != i.Author.ID && !s.Access.Can(ctx, actor, r, access.Write) {
		return denied("pull.edit_denied", "only the author or someone with write access can change this Pull Request")
	}
	return nil
}

// Update edits the title, body or base branch.
func (s *Service) Update(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, p Patch) (*domain.Issue, error) {
	i, err := s.load(ctx, s.Store.Q(), r, number)
	if err != nil {
		return nil, err
	}
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	if err := s.mayEdit(ctx, actor, r, i); err != nil {
		return nil, err
	}
	if i.Pull.MergedAt != nil {
		return nil, conflict("pull.merged", "this Pull Request is already merged")
	}
	if p.Title != nil || p.Body != nil {
		if _, err := s.Issues.Update(ctx, actor, r, number, issue.Patch{Title: p.Title, Body: p.Body}); err != nil {
			return nil, err
		}
	}
	if p.Base != nil && *p.Base != i.Pull.BaseRef {
		if *p.Base == i.Pull.HeadRef {
			return nil, invalid("pull.same_branch", "choose two different branches")
		}
		sha, err := s.tip(r, *p.Base)
		if err != nil {
			return nil, err
		}
		err = s.Store.Tx(ctx, func(q *store.Q) error {
			if err := q.SetPullBase(ctx, i.ID, *p.Base, sha); err != nil {
				return err
			}
			return s.timeline(ctx, q, i, personOf(actor), map[string]any{"type": "base_changed", "from": i.Pull.BaseRef, "to": *p.Base})
		})
		if err != nil {
			return nil, err
		}
		s.Enqueue(i.ID)
	}
	return s.load(ctx, s.Store.Q(), r, number)
}

// SetDraft marks a Pull Request ready for review (draft=false) or back to draft.
func (s *Service) SetDraft(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, draft bool) (*domain.Issue, error) {
	i, err := s.load(ctx, s.Store.Q(), r, number)
	if err != nil {
		return nil, err
	}
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	if err := s.mayEdit(ctx, actor, r, i); err != nil {
		return nil, err
	}
	if i.State != domain.IssueOpen {
		return nil, conflict("pull.closed", "this Pull Request is not open")
	}
	if i.Pull.IsDraft == draft {
		return i, nil
	}
	if !draft {
		if err := s.Policy.Enforce(ctx, r, actor.ID, policy.Request{Action: policy.ActPRReady}); err != nil {
			return nil, err
		}
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SetPullDraft(ctx, i.ID, draft); err != nil {
			return err
		}
		ev, typ := "ready_for_review", "pull.ready"
		if draft {
			ev, typ = "converted_to_draft", "pull.draft"
		}
		if err := s.timeline(ctx, q, i, personOf(actor), map[string]any{"type": ev}); err != nil {
			return err
		}
		return s.emit(ctx, q, r, actor.ID, typ, i, map[string]any{"head_sha": i.Pull.HeadSHA})
	})
	if err != nil {
		return nil, err
	}
	return s.load(ctx, s.Store.Q(), r, number)
}

// Close closes an open Pull Request without merging.
func (s *Service) Close(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*domain.Issue, error) {
	return s.setState(ctx, actor, r, number, domain.IssueClosed)
}

// Reopen reopens a closed, unmerged Pull Request whose head branch still exists.
func (s *Service) Reopen(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*domain.Issue, error) {
	return s.setState(ctx, actor, r, number, domain.IssueOpen)
}

func (s *Service) setState(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, state string) (*domain.Issue, error) {
	i, err := s.load(ctx, s.Store.Q(), r, number)
	if err != nil {
		return nil, err
	}
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	if err := s.mayEdit(ctx, actor, r, i); err != nil {
		return nil, err
	}
	if i.Pull.MergedAt != nil {
		return nil, conflict("pull.merged", "this Pull Request is already merged")
	}
	if i.State == state {
		return i, nil
	}
	st := state
	var reason *string
	if state == domain.IssueClosed {
		v := domain.ReasonCompleted
		reason = &v
	} else {
		v := ""
		reason = &v
		sha, err := s.tip(r, i.Pull.HeadRef)
		if err != nil {
			return nil, conflict("pull.head_missing", "the head branch no longer exists")
		}
		if n, dup, _ := s.Store.Q().OpenPullFor(ctx, r.ID, i.Pull.HeadRepoID, i.Pull.HeadRef, i.Pull.BaseRef); dup && n != number {
			return nil, conflict("pull.exists", fmt.Sprintf("an open Pull Request (#%d) already exists for these branches", n))
		}
		_ = s.Store.Tx(ctx, func(q *store.Q) error {
			return q.UpdatePullBranches(ctx, i.ID, sha, i.Pull.BaseSHA)
		})
	}
	if _, err := s.Issues.Update(ctx, actor, r, number, issue.Patch{State: &st, StateReason: reason}); err != nil {
		return nil, err
	}
	if state == domain.IssueOpen {
		s.Enqueue(i.ID)
	}
	return s.load(ctx, s.Store.Q(), r, number)
}

// Compare returns the commits and file diffs of a Pull Request (three-dot, from the merge base).
func (s *Service) Compare(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, opt browse.DiffOptions) (*browse.CompareDoc, error) {
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	i, err := s.load(ctx, s.Store.Q(), r, number)
	if err != nil {
		return nil, err
	}
	base, head := i.Pull.BaseSHA, i.Pull.HeadSHA
	if i.Pull.MergedAt != nil && i.Pull.MergeBase != "" {
		base = i.Pull.MergeBase
	}
	doc, err := s.Browse.Open(r).Compare(base, head, opt)
	if err != nil || doc == nil || len(doc.Commits) == 0 {
		return doc, err
	}
	shas := make([]string, len(doc.Commits))
	for k, c := range doc.Commits {
		shas[k] = c.SHA
	}
	if roll, err := s.Store.Q().StatusRollups(ctx, r.ID, shas); err == nil {
		for k := range doc.Commits {
			doc.Commits[k].Status = roll[doc.Commits[k].SHA]
		}
	}
	return doc, nil
}

// headRepo resolves and authorises the fork named owner/name as the head of a Pull Request into base:
// the actor must read it, and it must belong to base's fork network.
func (s *Service) headRepo(ctx context.Context, actor *store.UserRow, base *domain.Repo, slug string) (*domain.Repo, error) {
	owner, name, ok := strings.Cut(slug, "/")
	if !ok {
		return nil, invalid("pull.head_repo", "the head Repository must be owner/name")
	}
	h, err := s.Repos.Resolve(ctx, owner, name)
	if err != nil || !s.Access.Can(ctx, actor, h, access.Read) {
		return nil, notFound("pull.head_repo", "head Repository not found")
	}
	related := h.ForkedFromID == base.ID || (base.ForkedFromID != "" && (base.ForkedFromID == h.ID || base.ForkedFromID == h.ForkedFromID))
	if !related {
		return nil, invalid("pull.head_repo", "the head Repository must be a fork of the base Repository or share its parent")
	}
	return h, nil
}
