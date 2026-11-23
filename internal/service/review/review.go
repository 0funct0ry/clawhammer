// Package review is the code review service: pending and submitted reviews, inline comment
// threads with outdated detection, suggestions applied as commits, review requests and
// CODEOWNERS (SPEC §9.3).
package review

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
	"github.com/0funct0ry/clawhammer/internal/render"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/review/codeowners"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const maxBody = 64 << 10

// Service manages reviews.
type Service struct {
	Store  *store.Store
	Access *access.Service
	Engine *gitengine.Engine
	Repos  *repo.Service
	Now    func() time.Time
	Log    *slog.Logger
	// Protect refuses direct writes to protected branches (suggestion apply bypasses receive-pack); optional.
	Protect interface {
		CheckDirectWrite(ctx context.Context, r *domain.Repo, actorID, branch string) error
	}
}

// New returns a review service.
func New(st *store.Store, e *gitengine.Engine, repos *repo.Service, log *slog.Logger) *Service {
	return &Service{Store: st, Access: access.New(st), Engine: e, Repos: repos, Now: time.Now, Log: log}
}

func denied(rule, msg string) error   { return domain.Err(domain.ErrDenied, rule, msg) }
func invalid(rule, msg string) error  { return domain.Err(domain.ErrInvalid, rule, msg) }
func conflict(rule, msg string) error { return domain.Err(domain.ErrConflict, rule, msg) }
func notFound(rule, msg string) error { return domain.Err(domain.ErrNotFound, rule, msg) }

func (s *Service) logErr(msg string, args ...any) {
	if s.Log != nil {
		s.Log.Error(msg, args...)
	}
}

func personOf(u *store.UserRow) domain.Person {
	return domain.Person{ID: u.ID, Slug: u.Username, Kind: "user"}
}

func (s *Service) html(r *domain.Repo, md string) string {
	h, err := render.Markdown([]byte(md), render.MarkdownContext{Owner: r.Owner, Repo: r.Name, Ref: r.DefaultBranch})
	if err != nil {
		return ""
	}
	return h
}

// load returns the Pull Request, checking that the actor can read the Repository.
func (s *Service) load(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*domain.Issue, error) {
	if !s.Access.Can(ctx, actor, r, access.Read) {
		return nil, notFound("repo.not_found", "repository not found")
	}
	i, err := s.Store.Q().IssueByNumber(ctx, r.ID, number)
	if err != nil || i.Kind != "pr" || i.Pull == nil {
		return nil, notFound("pull.not_found", "pull request not found")
	}
	i.Owner, i.Repo = r.Owner, r.Name
	return i, nil
}

// loadWritable additionally requires a signed-in actor and an open Pull Request in a live Repository.
func (s *Service) loadWritable(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*domain.Issue, error) {
	if actor == nil {
		return nil, denied("auth.required", "sign in to do that")
	}
	i, err := s.load(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	if r.IsArchived {
		return nil, denied("repo.archived", "this Repository is archived")
	}
	if i.Pull.MergedAt != nil {
		return nil, conflict("pull.merged", "this Pull Request is already merged")
	}
	if i.State != domain.IssueOpen {
		return nil, conflict("pull.closed", "this Pull Request is closed")
	}
	return i, nil
}

func (s *Service) timeline(ctx context.Context, q *store.Q, i *domain.Issue, actor domain.Person, ev map[string]any) error {
	b, _ := json.Marshal(ev)
	return q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: i.ID, Author: actor, Kind: "event", Event: string(b)}, s.Now())
}

func (s *Service) emit(ctx context.Context, q *store.Q, r *domain.Repo, actorID, typ string, i *domain.Issue, extra map[string]any) error {
	p := map[string]any{"number": i.Number, "title": i.Title}
	for k, v := range extra {
		p[k] = v
	}
	return q.InsertEvent(ctx, typ, r.OwnerID, r.ID, actorID, p, s.Now())
}

// ---- overview ----

// Verdict is one reviewer's current review state.
type Verdict struct {
	Reviewer domain.Person `json:"reviewer"`
	State    string        `json:"state"`
}

// Overview is everything the UI needs about the review of a Pull Request.
type Overview struct {
	Reviews  []*domain.Review        `json:"reviews"`
	Comments []*domain.ReviewComment `json:"comments"`
	Requests []domain.ReviewRequest  `json:"requests"`
	Verdicts []Verdict               `json:"verdicts"`
	Decision string                  `json:"decision"`
	Owners   []OwnedFile             `json:"owners"`
}

// OwnedFile is a changed file and its CODEOWNERS owners.
type OwnedFile struct {
	Path   string   `json:"path"`
	Owners []string `json:"owners"`
}

// Get returns the review overview of a Pull Request. Pending reviews are visible only to their author.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*Overview, error) {
	i, err := s.load(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	viewer := ""
	if actor != nil {
		viewer = actor.ID
	}
	q := s.Store.Q()
	o := &Overview{}
	if o.Reviews, err = q.ListReviews(ctx, i.ID, viewer); err != nil {
		return nil, err
	}
	for _, v := range o.Reviews {
		v.BodyHTML = s.html(r, v.Body)
	}
	if o.Comments, err = q.ListReviewComments(ctx, i.ID, viewer); err != nil {
		return nil, err
	}
	for _, c := range o.Comments {
		c.BodyHTML = s.html(r, c.Body)
	}
	if o.Requests, err = q.ListReviewRequests(ctx, i.ID); err != nil {
		return nil, err
	}
	states, err := q.ReviewStates(ctx, i.ID)
	if err != nil {
		return nil, err
	}
	o.Verdicts = []Verdict{}
	for _, st := range states {
		o.Verdicts = append(o.Verdicts, Verdict{Reviewer: st.Reviewer, State: st.State})
	}
	o.Decision = i.Pull.ReviewDecision
	o.Owners = s.ownedFiles(r, i)
	return o, nil
}

// ---- comments ----

// CommentInput creates an inline comment or a reply.
type CommentInput struct {
	Path      string
	Side      string // left | right (default right)
	Line      int
	StartLine int
	Body      string
	ReplyTo   string // id of a thread's root comment
	Single    bool   // submit as a one-comment review immediately instead of buffering
}

func (s *Service) fileLines(r *domain.Repo, sha, path string) (int, error) {
	b, err := s.Engine.Reader(r.OwnerID, r.ID).Blob(sha, path, 4<<20)
	if err != nil {
		return 0, invalid("review.no_such_file", "no such file in the diff: "+path)
	}
	if b.Binary {
		return 0, invalid("review.binary_file", "cannot comment on a binary file")
	}
	n := strings.Count(string(b.Content), "\n")
	if len(b.Content) > 0 && !strings.HasSuffix(string(b.Content), "\n") {
		n++
	}
	return n, nil
}

// AddComment adds an inline comment to the actor's pending review (creating it), or a reply to a thread.
func (s *Service) AddComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, in CommentInput) (*domain.ReviewComment, error) {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	in.Body = strings.TrimSpace(in.Body)
	if in.Body == "" || len(in.Body) > maxBody {
		return nil, invalid("review.invalid_body", "a comment of 1 to 65536 characters is required")
	}
	q := s.Store.Q()
	c := &domain.ReviewComment{ID: domain.NewID(), IssueID: i.ID, Author: personOf(actor), Body: in.Body, CommitSHA: i.Pull.HeadSHA}
	if in.ReplyTo != "" {
		root, err := q.ReviewCommentByID(ctx, in.ReplyTo)
		if err != nil || root.IssueID != i.ID {
			return nil, notFound("review.comment_not_found", "review comment not found")
		}
		if root.ParentID != "" {
			return nil, invalid("review.reply_to_reply", "reply to the first comment of the thread")
		}
		if root.Pending && root.Author.ID != actor.ID {
			return nil, notFound("review.comment_not_found", "review comment not found")
		}
		c.ParentID, c.Path, c.Side, c.Line, c.StartLine, c.CommitSHA = root.ID, root.Path, root.Side, root.Line, root.StartLine, root.CommitSHA
	} else {
		if in.Side == "" {
			in.Side = "right"
		}
		if in.Side != "left" && in.Side != "right" {
			return nil, invalid("review.invalid_side", "side must be left or right")
		}
		if in.Path == "" || in.Line < 1 || in.StartLine < 0 || (in.StartLine > 0 && in.StartLine > in.Line) {
			return nil, invalid("review.invalid_position", "a path and a valid line (range) are required")
		}
		sha := i.Pull.HeadSHA
		if in.Side == "left" {
			sha = i.Pull.BaseSHA
			if i.Pull.MergeBase != "" {
				sha = i.Pull.MergeBase
			}
		}
		n, err := s.fileLines(r, sha, in.Path)
		if err != nil {
			return nil, err
		}
		if in.Line > n {
			return nil, invalid("review.invalid_position", fmt.Sprintf("%s has only %d lines", in.Path, n))
		}
		c.Path, c.Side, c.Line, c.StartLine = in.Path, in.Side, in.Line, in.StartLine
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		v, err := q.PendingReview(ctx, i.ID, actor.ID)
		if err != nil {
			return err
		}
		if v == nil {
			v = &domain.Review{ID: domain.NewID(), IssueID: i.ID, Author: personOf(actor), State: domain.ReviewPending, CommitSHA: i.Pull.HeadSHA}
			if err := q.CreateReview(ctx, v, s.Now()); err != nil {
				return err
			}
		}
		c.ReviewID, c.Pending = v.ID, true
		if err := q.AddReviewComment(ctx, c, s.Now()); err != nil {
			return err
		}
		if in.Single {
			if err := s.submit(ctx, q, r, i, actor, v, domain.ReviewCommented, ""); err != nil {
				return err
			}
			c.Pending = false
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	c.BodyHTML = s.html(r, c.Body)
	return c, nil
}

func (s *Service) ownComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, id string) (*domain.Issue, *domain.ReviewComment, error) {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return nil, nil, err
	}
	c, err := s.Store.Q().ReviewCommentByID(ctx, id)
	if err != nil || c.IssueID != i.ID || (c.Pending && c.Author.ID != actor.ID) {
		return nil, nil, notFound("review.comment_not_found", "review comment not found")
	}
	return i, c, nil
}

// EditComment changes the body of the actor's own inline comment.
func (s *Service) EditComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, id, body string) (*domain.ReviewComment, error) {
	_, c, err := s.ownComment(ctx, actor, r, number, id)
	if err != nil {
		return nil, err
	}
	if c.Author.ID != actor.ID {
		return nil, denied("review.edit_denied", "only the author can edit a comment")
	}
	body = strings.TrimSpace(body)
	if body == "" || len(body) > maxBody {
		return nil, invalid("review.invalid_body", "a comment of 1 to 65536 characters is required")
	}
	if err := s.Store.Q().EditReviewComment(ctx, id, body, s.Now()); err != nil {
		return nil, err
	}
	c, err = s.Store.Q().ReviewCommentByID(ctx, id)
	if err == nil {
		c.BodyHTML = s.html(r, c.Body)
	}
	return c, err
}

// DeleteComment removes an inline comment (and its replies); the author or a writer may.
func (s *Service) DeleteComment(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, id string) error {
	_, c, err := s.ownComment(ctx, actor, r, number, id)
	if err != nil {
		return err
	}
	if c.Author.ID != actor.ID && !s.Access.Can(ctx, actor, r, access.Write) {
		return denied("review.delete_denied", "only the author or someone with write access can delete a comment")
	}
	return s.Store.Q().DeleteReviewComment(ctx, id)
}

// Resolve resolves or reopens the thread containing comment id.
func (s *Service) Resolve(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, id string, resolved bool) error {
	i, c, err := s.ownComment(ctx, actor, r, number, id)
	if err != nil {
		return err
	}
	if c.Pending {
		return conflict("review.pending", "submit your review before resolving its threads")
	}
	if actor.ID != c.Author.ID && actor.ID != i.Author.ID && !s.Access.Can(ctx, actor, r, access.Write) {
		return denied("review.resolve_denied", "only the thread author, the PR author or someone with write access can resolve")
	}
	root := c.ID
	if c.ParentID != "" {
		root = c.ParentID
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SetThreadResolved(ctx, root, actor.ID, resolved); err != nil {
			return err
		}
		return s.emit(ctx, q, r, actor.ID, "review_thread.resolved", i, map[string]any{"comment_id": root, "resolved": resolved})
	})
}

// ---- submit / dismiss ----

// SubmitInput submits the actor's pending review.
type SubmitInput struct {
	State string // commented | approved | changes_requested
	Body  string
}

// Submit publishes the actor's pending review with a verdict.
func (s *Service) Submit(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, in SubmitInput) (*domain.Review, error) {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	switch in.State {
	case domain.ReviewCommented, domain.ReviewApproved, domain.ReviewChangesRequested:
	default:
		return nil, invalid("review.invalid_state", "state must be commented, approved or changes_requested")
	}
	in.Body = strings.TrimSpace(in.Body)
	if len(in.Body) > maxBody {
		return nil, invalid("review.invalid_body", "the review summary is too long")
	}
	if in.State != domain.ReviewCommented && actor.ID == i.Author.ID {
		return nil, denied("review.own_pull", "you cannot approve or request changes on your own Pull Request")
	}
	if i.Pull.IsDraft && in.State != domain.ReviewCommented {
		return nil, conflict("pull.draft", "a draft cannot be approved; it is not ready for review")
	}
	var out *domain.Review
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		v, err := q.PendingReview(ctx, i.ID, actor.ID)
		if err != nil {
			return err
		}
		if v == nil {
			v = &domain.Review{ID: domain.NewID(), IssueID: i.ID, Author: personOf(actor), State: domain.ReviewPending, CommitSHA: i.Pull.HeadSHA}
			if err := q.CreateReview(ctx, v, s.Now()); err != nil {
				return err
			}
		}
		if in.State == domain.ReviewCommented && in.Body == "" {
			cs, err := q.ListReviewComments(ctx, i.ID, actor.ID)
			if err != nil {
				return err
			}
			has := false
			for _, c := range cs {
				has = has || c.ReviewID == v.ID
			}
			if !has {
				return invalid("review.empty", "add a comment or a summary before submitting")
			}
		}
		if err := s.submit(ctx, q, r, i, actor, v, in.State, in.Body); err != nil {
			return err
		}
		out, err = q.ReviewByID(ctx, v.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	out.BodyHTML = s.html(r, out.Body)
	return out, nil
}

func (s *Service) submit(ctx context.Context, q *store.Q, r *domain.Repo, i *domain.Issue, actor *store.UserRow, v *domain.Review, state, body string) error {
	if err := q.SubmitReview(ctx, v.ID, state, body, i.Pull.HeadSHA, s.Now()); err != nil {
		return err
	}
	if err := q.RemoveReviewRequest(ctx, i.ID, actor.ID); err != nil {
		return err
	}
	if err := s.timeline(ctx, q, i, personOf(actor), map[string]any{"type": "reviewed", "state": state, "review_id": v.ID}); err != nil {
		return err
	}
	return s.emit(ctx, q, r, actor.ID, "review.submitted", i, map[string]any{"review_id": v.ID, "state": state})
}

// Dismiss dismisses an approval or change request; it needs write access.
func (s *Service) Dismiss(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, reviewID, reason string) (*domain.Review, error) {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	if !s.Access.Can(ctx, actor, r, access.Write) {
		return nil, denied("review.dismiss_denied", "you need write access to dismiss a review")
	}
	q := s.Store.Q()
	v, err := q.ReviewByID(ctx, reviewID)
	if err != nil || v.IssueID != i.ID {
		return nil, notFound("review.not_found", "review not found")
	}
	if v.State != domain.ReviewApproved && v.State != domain.ReviewChangesRequested {
		return nil, conflict("review.not_dismissable", "only approvals and change requests can be dismissed")
	}
	reason = strings.TrimSpace(reason)
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DismissReview(ctx, v.ID, actor.ID, reason, s.Now()); err != nil {
			return err
		}
		if err := s.timeline(ctx, q, i, personOf(actor), map[string]any{"type": "review_dismissed", "review_id": v.ID, "reviewer": v.Author.Slug, "reason": reason}); err != nil {
			return err
		}
		return s.emit(ctx, q, r, actor.ID, "review.dismissed", i, map[string]any{"review_id": v.ID})
	})
	if err != nil {
		return nil, err
	}
	return q.ReviewByID(ctx, v.ID)
}

// ---- review requests ----

// RequestReviewers asks Users to review (also used to re-request after they reviewed).
func (s *Service) RequestReviewers(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, slugs []string) ([]domain.ReviewRequest, error) {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return nil, err
	}
	if actor.ID != i.Author.ID && !s.Access.Can(ctx, actor, r, access.Write) {
		return nil, denied("review.request_denied", "only the author or someone with write access can request reviews")
	}
	var people []domain.Person
	for _, sl := range slugs {
		p, err := s.Store.Q().PrincipalBySlug(ctx, strings.TrimPrefix(sl, "@"))
		if err != nil {
			return nil, err
		}
		if p.Kind != "user" && p.Kind != "agent" {
			return nil, invalid("review.invalid_reviewer", p.Slug+" cannot review")
		}
		if p.ID == i.Author.ID {
			return nil, invalid("review.invalid_reviewer", "the author cannot review their own Pull Request")
		}
		people = append(people, p)
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		for _, p := range people {
			if _, err := q.RequestReview(ctx, i.ID, p.ID, "manual", actor.ID, s.Now()); err != nil {
				return err
			}
			if err := s.timeline(ctx, q, i, personOf(actor), map[string]any{"type": "review_requested", "reviewer": p.Slug}); err != nil {
				return err
			}
			if err := s.emit(ctx, q, r, actor.ID, "pull.review_requested", i, map[string]any{"reviewer": p.Slug}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().ListReviewRequests(ctx, i.ID)
}

// RemoveReviewer withdraws a review request.
func (s *Service) RemoveReviewer(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, slug string) error {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return err
	}
	if actor.ID != i.Author.ID && !s.Access.Can(ctx, actor, r, access.Write) {
		return denied("review.request_denied", "only the author or someone with write access can change review requests")
	}
	p, err := s.Store.Q().PrincipalBySlug(ctx, strings.TrimPrefix(slug, "@"))
	if err != nil {
		return err
	}
	return s.Store.Q().RemoveReviewRequest(ctx, i.ID, p.ID)
}

// ---- CODEOWNERS ----

// codeownersFile reads CODEOWNERS from the base branch tip (a Pull Request cannot change its own owners).
func (s *Service) codeownersFile(r *domain.Repo, i *domain.Issue) *codeowners.File {
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	for _, loc := range codeowners.Locations {
		if b, err := rd.Blob(i.Pull.BaseSHA, loc, 256<<10); err == nil && !b.Binary {
			return codeowners.Parse(string(b.Content))
		}
	}
	return nil
}

func (s *Service) changedPaths(r *domain.Repo, i *domain.Issue) []string {
	base := i.Pull.BaseSHA
	if i.Pull.MergeBase != "" {
		base = i.Pull.MergeBase
	}
	fds, err := s.Engine.Reader(r.OwnerID, r.ID).Diff(base, i.Pull.HeadSHA, storage.DiffOptions{MaxLines: 1, MaxFiles: 1})
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(fds))
	for _, f := range fds {
		out = append(out, f.Path)
	}
	return out
}

func (s *Service) ownedFiles(r *domain.Repo, i *domain.Issue) []OwnedFile {
	out := []OwnedFile{}
	f := s.codeownersFile(r, i)
	if f == nil {
		return out
	}
	for _, p := range s.changedPaths(r, i) {
		if o := f.OwnersFor(p); len(o) > 0 {
			out = append(out, OwnedFile{Path: p, Owners: o})
		}
	}
	return out
}

// resolveOwner expands a CODEOWNERS owner (user, agent or org/team) into Principals.
func (s *Service) resolveOwner(ctx context.Context, q *store.Q, r *domain.Repo, owner string) []domain.Person {
	if org, team, ok := strings.Cut(owner, "/"); ok {
		o, err := q.OrgBySlug(ctx, org)
		if err != nil {
			return nil
		}
		t, err := q.TeamBySlug(ctx, o.ID, team)
		if err != nil {
			return nil
		}
		ms, err := q.ListTeamMembers(ctx, t.ID)
		if err != nil {
			return nil
		}
		var out []domain.Person
		for _, m := range ms {
			out = append(out, domain.Person{ID: m.UserID, Slug: m.Username, Kind: "user"})
		}
		return out
	}
	p, err := q.PrincipalBySlug(ctx, owner)
	if err != nil || (p.Kind != "user" && p.Kind != "agent") {
		return nil
	}
	return []domain.Person{p}
}

// requestOwners requests the CODEOWNERS owners of the changed files as reviewers.
func (s *Service) requestOwners(ctx context.Context, r *domain.Repo, i *domain.Issue) {
	f := s.codeownersFile(r, i)
	if f == nil {
		return
	}
	_, order := f.ForPaths(s.changedPaths(r, i))
	q := s.Store.Q()
	for _, o := range order {
		for _, p := range s.resolveOwner(ctx, q, r, o) {
			if p.ID == i.Author.ID {
				continue
			}
			if p.Kind == "user" {
				if u, err := q.UserByID(ctx, p.ID); err != nil || !s.Access.Can(ctx, u, r, access.Read) {
					continue
				}
			}
			err := s.Store.Tx(ctx, func(q *store.Q) error {
				added, err := q.RequestReview(ctx, i.ID, p.ID, "codeowners", "", s.Now())
				if err != nil || !added {
					return err
				}
				if err := s.timeline(ctx, q, i, i.Author, map[string]any{"type": "review_requested", "reviewer": p.Slug, "codeowner": true}); err != nil {
					return err
				}
				return s.emit(ctx, q, r, i.Author.ID, "pull.review_requested", i, map[string]any{"reviewer": p.Slug, "codeowner": true})
			})
			if err != nil {
				s.logErr("requesting code owner failed", "pull", i.ID, "owner", o, "err", err)
			}
		}
	}
}

// OnOpened requests code owners when a Pull Request is opened (called by the pull service).
func (s *Service) OnOpened(ctx context.Context, r *domain.Repo, i *domain.Issue) {
	s.requestOwners(ctx, r, i)
}

// OnHeadMoved remaps inline comments to the new head, marks the ones whose lines changed
// as outdated, and requests code owners of newly touched files. The old head is oldHead.
// It is also the seam where M10's dismiss_stale_approvals will dismiss approvals.
func (s *Service) OnHeadMoved(ctx context.Context, r *domain.Repo, i *domain.Issue, oldHead, newHead string) {
	q := s.Store.Q()
	cs, err := q.AllReviewComments(ctx, i.ID)
	if err != nil {
		s.logErr("loading review comments failed", "pull", i.ID, "err", err)
		return
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	renames := map[string]string{}
	if fds, err := rd.Diff(oldHead, newHead, storage.DiffOptions{MaxLines: 1, MaxFiles: 1}); err == nil {
		for _, f := range fds {
			if f.OldPath != "" && f.OldPath != f.Path {
				renames[f.OldPath] = f.Path
			}
		}
	}
	for _, c := range cs {
		if c.Side != "right" || c.Outdated || c.Applied || c.ParentID != "" {
			continue
		}
		path := c.Path
		if np, ok := renames[path]; ok {
			path = np
		}
		line, start, sha, outdated := c.Line, c.StartLine, c.CommitSHA, true
		oldB, err1 := rd.Blob(c.CommitSHA, c.Path, 4<<20)
		newB, err2 := rd.Blob(newHead, path, 4<<20)
		if err1 == nil && err2 == nil && !oldB.Binary && !newB.Binary {
			if ns, ne, ok := MapRange(string(oldB.Content), string(newB.Content), c.StartLine, c.Line); ok {
				line, sha, outdated = ne, newHead, false
				if c.StartLine > 0 {
					start = ns
				}
			}
		}
		if outdated {
			path = c.Path
		}
		if err := q.MoveReviewComment(ctx, c.ID, path, line, start, sha, outdated); err != nil {
			s.logErr("moving review comment failed", "comment", c.ID, "err", err)
		}
	}
	s.requestOwners(ctx, r, i)
}

// CodeownerGap returns the changed paths none of whose CODEOWNERS owners has approved
// (SPEC §10.1 require_codeowner_review). Empty means the requirement is met.
func (s *Service) CodeownerGap(ctx context.Context, r *domain.Repo, i *domain.Issue) []string {
	q := s.Store.Q()
	states, err := q.ReviewStates(ctx, i.ID)
	if err != nil {
		return nil
	}
	approved := map[string]bool{}
	for _, st := range states {
		if st.State == domain.ReviewApproved {
			approved[st.Reviewer.ID] = true
		}
	}
	var gap []string
	for _, f := range s.ownedFiles(r, i) {
		ok := false
		for _, o := range f.Owners {
			for _, p := range s.resolveOwner(ctx, q, r, o) {
				ok = ok || approved[p.ID]
			}
		}
		if !ok {
			gap = append(gap, f.Path)
		}
	}
	return gap
}

// DismissApprovals dismisses every approval of a Pull Request (dismiss_stale_approvals).
func (s *Service) DismissApprovals(ctx context.Context, i *domain.Issue, reason string) {
	q := s.Store.Q()
	vs, err := q.ListReviews(ctx, i.ID, "")
	if err != nil {
		return
	}
	for _, v := range vs {
		if v.State == domain.ReviewApproved {
			if err := q.DismissReview(ctx, v.ID, v.Author.ID, reason, s.Now()); err != nil {
				s.logErr("dismissing stale approval failed", "review", v.ID, "err", err)
			}
		}
	}
}
