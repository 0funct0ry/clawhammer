// Package plan implements Plans (SPEC §14.6): an Agent proposes what it will change on an Issue or
// Pull Request, a human with write access decides, and the push gate enforces the approved scope.
package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/glob"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Rule codes.
const (
	RuleRequired   = "plan.required"
	RuleScope      = "plan.scope"
	RuleNotFound   = "plan.not_found"
	RuleNotLatest  = "plan.not_latest"
	RuleNotPending = "plan.not_pending"
	RuleNote       = "plan.note_required"
	RuleCapability = "agent.capability"
	HelpURL        = "https://docs.clawhammer.dev/agents/plans"
)

// Decisions.
const (
	DecApprove        = "approve"
	DecRequestChanges = "request_changes"
	DecReject         = "reject"
)

// PolicyLookup returns the effective Autonomy Policy for an Agent slug in a Repository.
type PolicyLookup func(ctx context.Context, r *domain.Repo, agentSlug string) (domain.Policy, error)

// Service proposes, decides and enforces Plans.
type Service struct {
	Store  *store.Store
	Access *access.Service
	// Policy supplies require.plan_before_code, require.plan_auto_approve_lines, paths.allow and paths.plan_slack.
	Policy PolicyLookup
	Now    func() time.Time
	mu     sync.Mutex // serializes revisions: one process, one writer
}

// New returns a Plan service.
func New(st *store.Store, ac *access.Service) *Service {
	return &Service{Store: st, Access: ac, Now: time.Now}
}

func person(u *store.UserRow) domain.Person {
	k := domain.KindUser
	if u.IsAgent() {
		k = domain.KindAgent
	}
	return domain.Person{ID: u.ID, Slug: u.Username, Kind: k}
}

func (s *Service) checkWrite(ctx context.Context, actor *store.UserRow, r *domain.Repo, what string) error {
	if actor == nil {
		return domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	if !s.Access.Can(ctx, actor, r, access.Write) {
		return domain.Err(domain.ErrDenied, "repo.write_required", "you need write access to "+what)
	}
	return nil
}

// Propose stores a new Plan revision on an Issue or PR number, superseding the previous one. It may be
// auto-approved by policy when the Agent's Autonomy Policy allows it.
func (s *Service) Propose(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, doc domain.PlanDoc) (*domain.Plan, error) {
	if err := s.checkWrite(ctx, actor, r, "propose a Plan"); err != nil {
		return nil, err
	}
	var ag *domain.Agent
	if actor.IsAgent() {
		a, err := s.Store.Q().AgentByID(ctx, actor.ID)
		if err != nil {
			return nil, err
		}
		if !a.Has(domain.CapPlansPropose) {
			return nil, domain.Err(domain.ErrDenied, RuleCapability, "this Agent has not declared the plans.propose capability")
		}
		ag = a
	}
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now().UTC()
	var out *domain.Plan
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		iss, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil || iss == nil {
			return domain.Err(domain.ErrNotFound, "issue.not_found", "issue or pull request not found")
		}
		prev, err := q.LatestPlan(ctx, r.ID, number)
		if err != nil {
			return err
		}
		rev := 1
		if prev != nil {
			rev = prev.Revision + 1
			if prev.Status == domain.PlanProposed || prev.Status == domain.PlanChangesRequested || prev.Status == domain.PlanApproved {
				if _, err := q.SetPlanStatus(ctx, prev.ID, prev.Status, domain.PlanSuperseded, prev.DecidedBy, prev.DecisionNote, prev.AutoApproved, now); err != nil {
					return err
				}
			}
		}
		pl := &domain.Plan{ID: domain.NewID(), RepoID: r.ID, Number: number, Revision: rev, Status: domain.PlanProposed,
			AuthorID: actor.ID, Author: actor.Username, Doc: doc, CreatedAt: now}
		if ag != nil && s.autoApprove(ctx, r, ag, doc) {
			t := now
			pl.Status, pl.AutoApproved, pl.DecidedBy, pl.DecidedAt = domain.PlanApproved, true, "policy", &t
		}
		if err := q.InsertPlan(ctx, pl); err != nil {
			return err
		}
		if err := s.record(ctx, q, r, iss.ID, person(actor), "plan.proposed", pl, ""); err != nil {
			return err
		}
		if pl.AutoApproved {
			if err := s.record(ctx, q, r, iss.ID, person(actor), "plan.decided", pl, ""); err != nil {
				return err
			}
		}
		out = pl
		return nil
	})
	return out, err
}

func (s *Service) autoApprove(ctx context.Context, r *domain.Repo, ag *domain.Agent, doc domain.PlanDoc) bool {
	if s.Policy == nil {
		return false
	}
	p, err := s.Policy(ctx, r, ag.Slug)
	if err != nil || p.Require.PlanAutoApproveLines <= 0 || doc.EstimatedChangedLines <= 0 || doc.EstimatedChangedLines > p.Require.PlanAutoApproveLines {
		return false
	}
	for _, f := range doc.Files {
		if !glob.MatchList(p.Paths.Allow, f.Path) {
			return false
		}
	}
	return true
}

// Decide records Approve, Request changes (note required) or Reject on the latest revision.
func (s *Service) Decide(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, revision int, decision, note string) (*domain.Plan, error) {
	if err := s.checkWrite(ctx, actor, r, "decide a Plan"); err != nil {
		return nil, err
	}
	if actor.IsAgent() {
		return nil, domain.Err(domain.ErrDenied, "plan.agent_decide", "only Users decide Plans")
	}
	status := map[string]string{DecApprove: domain.PlanApproved, DecRequestChanges: domain.PlanChangesRequested, DecReject: domain.PlanRejected}[decision]
	if status == "" {
		return nil, domain.Err(domain.ErrInvalid, "plan.invalid", "decision must be approve, request_changes or reject")
	}
	note = strings.TrimSpace(note)
	if decision == DecRequestChanges && note == "" {
		return nil, domain.Err(domain.ErrInvalid, RuleNote, "say what should change")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now().UTC()
	var out *domain.Plan
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		pl, err := q.LatestPlan(ctx, r.ID, number)
		if err != nil {
			return err
		}
		if pl == nil {
			return domain.Err(domain.ErrNotFound, RuleNotFound, "no Plan on this Issue")
		}
		if revision != 0 && revision != pl.Revision {
			return domain.Err(domain.ErrConflict, RuleNotLatest, fmt.Sprintf("revision %d is not the latest (r%d)", revision, pl.Revision))
		}
		ok, err := q.SetPlanStatus(ctx, pl.ID, domain.PlanProposed, status, actor.Username, note, false, now)
		if err != nil {
			return err
		}
		if !ok {
			return domain.Err(domain.ErrConflict, RuleNotPending, "this revision has already been decided")
		}
		pl.Status, pl.DecidedBy, pl.DecisionNote, pl.DecidedAt = status, actor.Username, note, &now
		iss, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		if err := s.record(ctx, q, r, iss.ID, person(actor), "plan.decided", pl, note); err != nil {
			return err
		}
		out = pl
		return nil
	})
	return out, err
}

// record emits the Event and the Issue timeline entry for a Plan transition.
func (s *Service) record(ctx context.Context, q *store.Q, r *domain.Repo, issueID string, by domain.Person, typ string, pl *domain.Plan, note string) error {
	p := map[string]any{"plan": pl.ID, "number": pl.Number, "revision": pl.Revision, "author": pl.Author, "summary": pl.Doc.Summary, "status": pl.Status}
	if pl.AutoApproved {
		p["auto_approved"] = true
	}
	if note != "" {
		p["note"] = note
	}
	if err := q.InsertEvent(ctx, typ, r.OwnerID, r.ID, by.ID, p, s.Now()); err != nil {
		return err
	}
	tl := "plan_proposed"
	if typ == "plan.decided" {
		tl = "plan_" + pl.Status
	}
	ev := map[string]any{"type": tl, "revision": pl.Revision, "author": pl.Author}
	if pl.AutoApproved {
		ev["auto_approved"] = true
	}
	if note != "" {
		ev["note"] = note
	}
	b, _ := json.Marshal(ev)
	return q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: issueID, Author: by, Kind: "event", Event: string(b)}, s.Now())
}

// Latest returns the newest revision on a number, or nil.
func (s *Service) Latest(ctx context.Context, r *domain.Repo, number int) (*domain.Plan, error) {
	return s.Store.Q().LatestPlan(ctx, r.ID, number)
}

// Revisions lists all revisions on a number, oldest first.
func (s *Service) Revisions(ctx context.Context, r *domain.Repo, number int) ([]*domain.Plan, error) {
	return s.Store.Q().PlanRevisions(ctx, r.ID, number)
}

// Awaiting lists proposed Plans in the given Repositories (the Home "Plans awaiting your decision" card).
func (s *Service) Awaiting(ctx context.Context, repos []*domain.Repo) ([]*domain.Plan, error) {
	ids := make([]string, 0, len(repos))
	for _, r := range repos {
		ids = append(ids, r.ID)
	}
	return s.Store.Q().PlansAwaitingDecision(ctx, ids)
}
