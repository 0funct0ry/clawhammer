// Package repo is the Repository service: creation, lookup, access and the
// bookkeeping after an accepted push (SPEC §6, §7).
package repo

import (
	"context"
	"github.com/0funct0ry/clawhammer/internal/event"
	"log/slog"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Actions checked by Can (see package access).
const (
	Read  = access.Read
	Write = access.Write
	Admin = access.Admin
)

// redirectTTL is how long old names keep redirecting after a rename or transfer (SPEC §6.1).
const redirectTTL = 90 * 24 * time.Hour

// RefsHook is told after every accepted ref movement (pushes and merges), so Pull
// Requests can follow their head and base branches.
type RefsHook interface {
	RefsMoved(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command)
}

// PipelineHook validates Pipeline files and refreshes the `pipelines` index after refs move.
// Implemented by service/pipeline; work is queued, so callers never wait on it.
type PipelineHook interface {
	RefsMoved(ctx context.Context, r *domain.Repo, cmds []gitengine.Command)
	Reindex(ctx context.Context, r *domain.Repo)
}

// IssueCloser closes Issues referenced by `Fixes #N` keywords in commits that reach the
// default branch. shas and messages are parallel slices. (Implemented by service/issue.)
type IssueCloser interface {
	CloseFromCommits(ctx context.Context, r *domain.Repo, actorID string, shas, messages []string) error
}

// Service manages Repositories.
type Service struct {
	Closer IssueCloser // optional
	Pulls  RefsHook    // optional
	// Pipelines is told about every ref movement; optional.
	Pipelines PipelineHook
	Store     *store.Store
	Access    *access.Service
	Engine    *gitengine.Engine
	Now       func() time.Time
	Log       *slog.Logger
	// Agents is the site switch; with it on, collaborators may be Agent Principals.
	Agents bool
}

// New returns a Repository service.
func New(st *store.Store, e *gitengine.Engine, log *slog.Logger) *Service {
	return &Service{Store: st, Access: access.New(st), Engine: e, Now: time.Now, Log: log}
}

// CreateParams are the inputs of Create.
type CreateParams struct {
	Owner         string // slug; empty means the actor's personal account
	Name          string
	Description   string
	Visibility    string // public | private
	DefaultBranch string
	Readme        bool
	Gitignore     string
	License       string
	AgentsMD      bool
	// Template is owner/name of a template Repository to copy into a single initial commit.
	Template string
}

// Can reports whether the user (nil = anonymous) may perform action on r (SPEC §6.5).
func (s *Service) Can(ctx context.Context, actor *store.UserRow, r *domain.Repo, action string) bool {
	return s.Access.Can(ctx, actor, r, action)
}

// Create makes a Repository in the actor's personal account and initialises its bare repository,
// optionally with a first commit holding README, .gitignore, license and AGENTS.md.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, p CreateParams) (*domain.Repo, error) {
	owner := strings.ToLower(strings.TrimSpace(p.Owner))
	if owner == "" {
		owner = actor.Username
	}
	ownerKind, ownerID := domain.OwnerUser, actor.ID
	if owner != actor.Username {
		org, err := s.Store.Q().OrgBySlug(ctx, owner)
		if err != nil || !s.Access.CanCreate(ctx, actor, org) {
			return nil, domain.Err(domain.ErrDenied, "repo.owner_denied", "you cannot create Repositories in that account")
		}
		ownerKind, ownerID = domain.OwnerOrg, org.ID
	}
	if err := domain.ValidateRepoName(p.Name); err != nil {
		return nil, err
	}
	switch p.Visibility {
	case "":
		p.Visibility = domain.VisPrivate
	case domain.VisPublic, domain.VisPrivate, domain.VisInternal:
	default:
		return nil, domain.Err(domain.ErrInvalid, "repo.visibility", "visibility must be public, internal or private")
	}
	branch := p.DefaultBranch
	if branch == "" {
		branch = "main"
	}
	if !validBranch(branch) {
		return nil, domain.Err(domain.ErrInvalid, "repo.branch", "invalid default branch name")
	}
	files := map[string]string{}
	if p.Readme {
		files["README.md"] = readmeText(p.Name, p.Description)
	}
	if p.Gitignore != "" {
		g, ok := gitignoreTemplates[strings.ToLower(p.Gitignore)]
		if !ok {
			return nil, domain.Err(domain.ErrInvalid, "repo.gitignore", "unknown .gitignore template")
		}
		files[".gitignore"] = g
	}
	now := s.Now()
	if p.License != "" {
		holder := actor.DisplayName
		if holder == "" {
			holder = actor.Username
		}
		t, ok := licenseText(p.License, holder, now.Year())
		if !ok {
			return nil, domain.Err(domain.ErrInvalid, "repo.license", "unknown license template")
		}
		files["LICENSE"] = t
	}
	if p.AgentsMD {
		files["AGENTS.md"] = agentsMDStub
	}
	var tmpl *domain.Repo
	var tmplLabels []domain.Label
	commitMsg := "Initial commit"
	if p.Template != "" {
		t, tfiles, labels, err := s.templateContent(ctx, actor, p.Template)
		if err != nil {
			return nil, err
		}
		// A template's tree replaces README, .gitignore and license choices.
		tmpl, tmplLabels, files = t, labels, tfiles
		commitMsg = "Initial commit from template " + t.Owner + "/" + t.Name
	}

	r := &domain.Repo{ID: domain.NewID(), OwnerKind: ownerKind, OwnerID: ownerID, Name: p.Name,
		Description: strings.TrimSpace(p.Description), Visibility: p.Visibility, DefaultBranch: branch}
	if tmpl != nil {
		r.TemplateFromID = tmpl.ID
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.CreateRepo(ctx, r, now); err != nil {
			return err
		}
		// A new Repository supersedes a redirect left at its name.
		if err := q.DeleteRepoRedirect(ctx, owner, r.Name); err != nil {
			return err
		}
		labels := domain.DefaultLabels
		if tmpl != nil {
			labels = tmplLabels
		}
		for _, l := range labels {
			l.ID = domain.NewID()
			if err := q.CreateLabel(ctx, r.ID, &l); err != nil {
				return err
			}
		}
		return q.InsertEvent(ctx, "repo.created", r.OwnerID, r.ID, actor.ID, map[string]any{}, now)
	}); err != nil {
		return nil, err
	}
	fail := func(err error) (*domain.Repo, error) {
		_ = s.Engine.Remove(r.OwnerID, r.ID)
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteRepoHard(ctx, r.ID) })
		return nil, err
	}
	if err := s.Engine.Init(r.OwnerID, r.ID, branch); err != nil {
		return fail(err)
	}
	if len(files) > 0 {
		email := actor.Email
		sha, err := s.Engine.Seed(r.OwnerID, r.ID, branch, files, displayOr(actor), email, commitMsg, now)
		if err != nil {
			return fail(err)
		}
		if err := s.index(ctx, r, []string{sha}); err != nil {
			return fail(err)
		}
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.MarkPushed(ctx, r.ID, s.Engine.DiskSize(r.OwnerID, r.ID), now) }); err != nil {
			return fail(err)
		}
		s.PipelineRefsMoved(ctx, r, []gitengine.Command{{Ref: "refs/heads/" + branch, Old: strings.Repeat("0", 40), New: sha}})
	}
	return s.Store.Q().RepoByID(ctx, r.ID)
}

func displayOr(u *store.UserRow) string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

func validBranch(b string) bool {
	if b == "" || len(b) > 100 || strings.HasPrefix(b, "-") || strings.HasPrefix(b, "/") || strings.HasSuffix(b, "/") ||
		strings.HasSuffix(b, ".") || strings.HasSuffix(b, ".lock") || strings.Contains(b, "..") || strings.Contains(b, "//") ||
		strings.Contains(b, "@{") {
		return false
	}
	for _, c := range b {
		if c < 0x21 || c == 0x7f || strings.ContainsRune("~^:?*[\\", c) {
			return false
		}
	}
	return true
}

// Get returns the Repository if the actor (nil for anonymous) may read it. Repositories
// the actor cannot read are reported as not found so existence is not leaked.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, owner, name string) (*domain.Repo, error) {
	r, err := s.Resolve(ctx, owner, name)
	if err != nil || !s.Can(ctx, actor, r, Read) {
		return nil, domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	return r, nil
}

// Resolve loads a Repository without checking access (the caller decides how to answer).
// Old owner slugs and repository names keep resolving for 90 days after a rename or transfer.
func (s *Service) Resolve(ctx context.Context, owner, name string) (*domain.Repo, error) {
	r, _, err := s.ResolveMoved(ctx, owner, name)
	return r, err
}

// ResolveMoved is Resolve that also reports whether the path matched an old name (a redirect)
// rather than the Repository's current one, so Git clients can be sent to the new URL.
func (s *Service) ResolveMoved(ctx context.Context, owner, name string) (*domain.Repo, bool, error) {
	owner = strings.ToLower(owner)
	q := s.Store.Q()
	r, err := q.RepoByPath(ctx, owner, name)
	if err == nil {
		return r, false, nil
	}
	now := s.Now()
	if id, ok, e := q.RepoRedirect(ctx, owner, name, now); e == nil && ok {
		r, e := q.RepoByID(ctx, id)
		return r, e == nil, e
	}
	if _, ownerID, ok, e := q.SlugRedirect(ctx, owner, now); e == nil && ok {
		var cur string
		if u, e := q.UserByID(ctx, ownerID); e == nil {
			cur = u.Username
		} else if o, e := q.OrgByID(ctx, ownerID); e == nil {
			cur = o.Slug
		}
		if cur != "" {
			r, e := q.RepoByPath(ctx, cur, name)
			return r, e == nil, e
		}
	}
	return nil, false, err
}

// ListByOwner lists the Repositories of a user or Organization slug that the actor may see.
func (s *Service) ListByOwner(ctx context.Context, actor *store.UserRow, owner string) ([]*domain.Repo, error) {
	q := s.Store.Q()
	owner = strings.ToLower(owner)
	var ownerID string
	if u, err := q.UserByUsername(ctx, owner); err == nil {
		ownerID = u.ID
	} else if o, err := q.OrgBySlug(ctx, owner); err == nil {
		ownerID = o.ID
	} else {
		return nil, domain.Err(domain.ErrNotFound, "user.not_found", "user not found")
	}
	all, err := q.ListReposByOwner(ctx, ownerID, false, 500)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, r := range all {
		if s.Can(ctx, actor, r, Read) {
			out = append(out, r)
		}
	}
	return out, nil
}

// Update changes description, default branch and visibility.
func (s *Service) Update(ctx context.Context, actor *store.UserRow, r *domain.Repo, description, branch, visibility *string) (*domain.Repo, error) {
	if !s.Can(ctx, actor, r, Admin) {
		return nil, domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	d, b, v := r.Description, r.DefaultBranch, r.Visibility
	if description != nil {
		d = strings.TrimSpace(*description)
	}
	if branch != nil {
		if !validBranch(*branch) {
			return nil, domain.Err(domain.ErrInvalid, "repo.branch", "invalid default branch name")
		}
		b = *branch
	}
	if visibility != nil {
		if *visibility != domain.VisPublic && *visibility != domain.VisPrivate && *visibility != domain.VisInternal {
			return nil, domain.Err(domain.ErrInvalid, "repo.visibility", "visibility must be public, internal or private")
		}
		v = *visibility
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateRepo(ctx, r.ID, d, b, v, s.Now()); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "repo.updated", r.OwnerID, r.ID, actor.ID, map[string]any{"repo": r.Owner + "/" + r.Name}, s.Now())
	}); err != nil {
		return nil, err
	}
	if b != r.DefaultBranch {
		if err := s.Engine.SetHead(r.OwnerID, r.ID, b); err != nil {
			return nil, err
		}
	}
	out, err := s.Store.Q().RepoByID(ctx, r.ID)
	if err == nil && b != r.DefaultBranch {
		s.PipelineReindex(ctx, out)
	}
	return out, err
}

// index records unindexed commits reachable from tips in commit_index.
func (s *Service) index(ctx context.Context, r *domain.Repo, tips []string) error {
	q := s.Store.Q()
	commits, err := s.Engine.NewCommits(r.OwnerID, r.ID, tips, func(sha string) (int, bool) {
		g, ok, err := q.CommitGeneration(ctx, r.ID, sha)
		return g, ok && err == nil
	})
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		for _, c := range commits {
			if err := q.UpsertCommit(ctx, r.ID, store.CommitRow{SHA: c.SHA, Parents: strings.Join(c.Parents, " "), Generation: c.Generation, CommittedAt: c.CommittedAt, AuthorEmail: c.AuthorEmail, AuthorAt: c.AuthorAt}); err != nil {
				return err
			}
		}
		return nil
	})
}

// IndexTips fills commit_index for every commit reachable from tips (used by migration and Mirrors,
// which write refs without a push).
func (s *Service) IndexTips(ctx context.Context, r *domain.Repo, tips []string) error {
	return s.index(ctx, r, tips)
}

// PushAccepted runs after refs moved (SPEC §7.4 step 7): update pushed_at and
// size, fill commit_index and emit one `push` Event per ref into the outbox.
func (s *Service) PushAccepted(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command) {
	s.RecordRefs(ctx, r, actorID, cmds)
	s.closeIssues(ctx, r, actorID, cmds)
	if s.Pulls != nil {
		s.Pulls.RefsMoved(ctx, r, actorID, cmds)
	}
	s.PipelineRefsMoved(ctx, r, cmds)
}

// RecordRefs is the bookkeeping of moved refs without any follow-up work: it fills commit_index,
// updates pushed_at and size, and emits one `push` Event per ref (plus tag.created|deleted). Mirror
// syncs use it directly (an empty actorID is the system actor); PushAccepted adds Issue closing,
// Pull Request updates and Pipelines on top.
func (s *Service) RecordRefs(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command) {
	var tips []string
	for _, c := range cmds {
		if !c.IsDelete() {
			tips = append(tips, c.New)
		}
	}
	if err := s.index(ctx, r, tips); err != nil && s.Log != nil {
		s.Log.Error("commit_index update failed", "repo", r.ID, "err", err)
	}
	now := s.Now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.MarkPushed(ctx, r.ID, s.Engine.DiskSize(r.OwnerID, r.ID), now); err != nil {
			return err
		}
		for _, c := range cmds {
			kind := "branch"
			if strings.HasPrefix(c.Ref, "refs/tags/") {
				kind = "tag"
			}
			if err := q.InsertEvent(ctx, "push", r.OwnerID, r.ID, actorID,
				event.Push{Ref: c.Ref, Kind: kind, Before: c.Old, After: c.New, Commits: []event.PushCommit{}}, now); err != nil {
				return err
			}
			if kind == "tag" && (c.IsDelete() || isZeroSHA(c.Old)) {
				typ, sha := "tag.created", c.New
				if c.IsDelete() {
					typ, sha = "tag.deleted", c.Old
				}
				if err := q.InsertEvent(ctx, typ, r.OwnerID, r.ID, actorID,
					event.TagData{Tag: strings.TrimPrefix(c.Ref, "refs/tags/"), SHA: sha}, now); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil && s.Log != nil {
		s.Log.Error("post-push bookkeeping failed", "repo", r.ID, "err", err)
	}
}

// PipelineRefsMoved tells the Pipeline service that refs moved without going through PushAccepted.
func (s *Service) PipelineRefsMoved(ctx context.Context, r *domain.Repo, cmds []gitengine.Command) {
	if s.Pipelines != nil {
		s.Pipelines.RefsMoved(ctx, r, cmds)
	}
}

// PipelineReindex asks the Pipeline service to rebuild the default-branch index.
func (s *Service) PipelineReindex(ctx context.Context, r *domain.Repo) {
	if s.Pipelines != nil {
		s.Pipelines.Reindex(ctx, r)
	}
}

// closeIssues applies `Fixes #N` from commits newly reachable from the default branch.
func (s *Service) closeIssues(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command) {
	if s.Closer == nil {
		return
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	for _, c := range cmds {
		if c.IsDelete() || c.Ref != "refs/heads/"+r.DefaultBranch {
			continue
		}
		base := c.Old
		if strings.Trim(base, "0") == "" {
			base = ""
		}
		commits, err := rd.RangeLog(base, c.New, 200)
		if err != nil {
			continue
		}
		var shas, msgs []string
		for _, cm := range commits {
			shas, msgs = append(shas, cm.SHA), append(msgs, cm.Message)
		}
		if err := s.Closer.CloseFromCommits(ctx, r, actorID, shas, msgs); err != nil && s.Log != nil {
			s.Log.Error("closing issues from commits failed", "repo", r.ID, "err", err)
		}
	}
}

func isZeroSHA(s string) bool { return strings.Trim(s, "0") == "" }
