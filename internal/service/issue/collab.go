package issue

import (
	"context"
	"errors"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// BulkPatch is a change applied to many Issues or Pull Requests at once. Labels are added
// and removed (not replaced); Assignees are added; Milestone "" clears and nil keeps.
type BulkPatch struct {
	State        *string
	StateReason  *string
	AddLabels    []string
	RemoveLabels []string
	Assignees    []string
	Milestone    *string
}

// BulkResult is the outcome for one item of a bulk update.
type BulkResult struct {
	Number  int    `json:"number"`
	OK      bool   `json:"ok"`
	Rule    string `json:"rule,omitempty"`
	Message string `json:"message,omitempty"`
}

const maxBulk = 100

// Bulk applies one change to each number. Every item is permission-checked on its own through
// Update, so a mixed selection yields partial success rather than aborting.
func (s *Service) Bulk(ctx context.Context, actor *store.UserRow, r *domain.Repo, numbers []int, bp BulkPatch) ([]BulkResult, error) {
	if len(numbers) == 0 || len(numbers) > maxBulk {
		return nil, domain.Err(domain.ErrInvalid, "bulk.size", "select between 1 and 100 items")
	}
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	out := make([]BulkResult, 0, len(numbers))
	for _, n := range numbers {
		res := BulkResult{Number: n}
		p := Patch{State: bp.State, StateReason: bp.StateReason, Milestone: bp.Milestone}
		if len(bp.AddLabels)+len(bp.RemoveLabels)+len(bp.Assignees) > 0 {
			cur, err := s.Store.Q().IssueByNumber(ctx, r.ID, n)
			if err == nil {
				if len(bp.AddLabels)+len(bp.RemoveLabels) > 0 {
					l := mergeNames(labelNames(cur.Labels), bp.AddLabels, bp.RemoveLabels)
					p.Labels = &l
				}
				if len(bp.Assignees) > 0 {
					var names []string
					for _, a := range cur.Assignees {
						names = append(names, a.Slug)
					}
					a := mergeNames(names, bp.Assignees, nil)
					p.Assignees = &a
				}
			} else {
				res.Rule, res.Message = errRule(err)
				out = append(out, res)
				continue
			}
		}
		if _, err := s.Update(ctx, actor, r, n, p); err != nil {
			res.Rule, res.Message = errRule(err)
		} else {
			res.OK = true
		}
		out = append(out, res)
	}
	return out, nil
}

func labelNames(ls []domain.Label) []string {
	out := make([]string, len(ls))
	for k, l := range ls {
		out[k] = l.Name
	}
	return out
}

func mergeNames(cur, add, remove []string) []string {
	drop := map[string]bool{}
	for _, n := range remove {
		drop[n] = true
	}
	seen := map[string]bool{}
	out := []string{}
	for _, n := range append(append([]string{}, cur...), add...) {
		if !drop[n] && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func errRule(err error) (rule, msg string) {
	var de *domain.Error
	if errors.As(err, &de) {
		return de.Rule, de.Msg
	}
	return "error", err.Error()
}

// SetLocked locks or unlocks the conversation, recording a timeline event. Needs write access.
func (s *Service) SetLocked(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, locked bool, reason string) (*domain.Issue, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	if !s.canWrite(ctx, actor, r) {
		return nil, denied("issue.triage_required", "you need write access to lock a conversation")
	}
	switch reason {
	case "", "off-topic", "too heated", "resolved", "spam":
	default:
		return nil, domain.Err(domain.ErrInvalid, "issue.lock_reason", "reason must be off-topic, too heated, resolved or spam")
	}
	var out *domain.Issue
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		if i.Locked == locked {
			out = i
			return nil
		}
		i.Locked, i.LockReason = locked, ""
		ev := map[string]any{"type": "unlocked"}
		if locked {
			i.LockReason = reason
			ev = map[string]any{"type": "locked", "reason": reason}
		}
		self := domain.Person{ID: actor.ID, Slug: actor.Username, Kind: "user"}
		if err := s.timeline(ctx, q, i, self, ev); err != nil {
			return err
		}
		if err := q.UpdateIssue(ctx, i, s.Now()); err != nil {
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

// SetPinned pins or unpins an Issue (at most store.MaxPinnedIssues per Repository). Needs write access.
func (s *Service) SetPinned(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, pinned bool) (*domain.Issue, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	if !s.canWrite(ctx, actor, r) {
		return nil, denied("issue.triage_required", "you need write access to pin Issues")
	}
	var out *domain.Issue
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		if i.Kind != "issue" {
			return domain.Err(domain.ErrInvalid, "issue.pin_kind", "only Issues can be pinned")
		}
		n, err := q.SetIssuePinned(ctx, r.ID, i.ID, pinned, s.Now())
		if err != nil {
			return err
		}
		if pinned && n > store.MaxPinnedIssues {
			return domain.Err(domain.ErrConflict, "issue.pin_limit", "a Repository can pin at most 3 Issues")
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

// Transfer moves an Issue to another Repository. It needs write access on both sides.
func (s *Service) Transfer(ctx context.Context, actor *store.UserRow, from, to *domain.Repo, number int) (*domain.Issue, error) {
	if err := s.participate(ctx, actor, from); err != nil {
		return nil, err
	}
	if err := s.participate(ctx, actor, to); err != nil {
		return nil, err
	}
	if from.ID == to.ID {
		return nil, domain.Err(domain.ErrInvalid, "issue.transfer_same", "choose a different Repository")
	}
	if !s.canWrite(ctx, actor, from) || !s.canWrite(ctx, actor, to) {
		return nil, denied("issue.transfer_denied", "you need write access to both Repositories")
	}
	var out *domain.Issue
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, from.ID, number)
		if err != nil {
			return err
		}
		if i.Kind != "issue" {
			return domain.Err(domain.ErrInvalid, "issue.transfer_kind", "only Issues can be transferred")
		}
		if _, err := q.TransferIssue(ctx, i.ID, from.ID, to.ID, s.Now()); err != nil {
			return err
		}
		self := domain.Person{ID: actor.ID, Slug: actor.Username, Kind: "user"}
		if err := s.timeline(ctx, q, i, self, map[string]any{"type": "transferred", "from": from.Owner + "/" + from.Name}); err != nil {
			return err
		}
		out, err = q.IssueByID(ctx, i.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.fill(out, to)
	return out, nil
}

// Delete removes an Issue permanently. It needs admin access to the Repository, or being the author.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) error {
	if err := s.participate(ctx, actor, r); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		i, err := q.IssueByNumber(ctx, r.ID, number)
		if err != nil {
			return err
		}
		if i.Kind != "issue" {
			return domain.Err(domain.ErrInvalid, "issue.delete_kind", "close a Pull Request instead of deleting it")
		}
		if !s.Access.Can(ctx, actor, r, access.Admin) {
			return denied("issue.delete_denied", "you need admin access to delete an Issue")
		}
		if err := q.DeleteIssue(ctx, i.ID); err != nil {
			return err
		}
		return s.emit(ctx, q, r, actor.ID, "issue.deleted", i, nil)
	})
}

// Subscription is the viewer's relation to a thread.
type Subscription struct {
	Subscribed   bool            `json:"subscribed"`
	Participants []domain.Person `json:"participants"`
}

// Subscription reports whether the actor follows the thread, plus its participants.
func (s *Service) Subscription(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*Subscription, error) {
	q := s.Store.Q()
	i, err := q.IssueByNumber(ctx, r.ID, number)
	if err != nil {
		return nil, err
	}
	out := &Subscription{}
	if out.Participants, err = q.IssueParticipants(ctx, i.ID); err != nil {
		return nil, err
	}
	if actor != nil {
		if out.Subscribed, err = q.IssueSubscribed(ctx, i.ID, actor.ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Subscribe follows or mutes a thread for the actor.
func (s *Service) Subscribe(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, on bool) (*Subscription, error) {
	if err := s.participate(ctx, actor, r); err != nil {
		return nil, err
	}
	q := s.Store.Q()
	i, err := q.IssueByNumber(ctx, r.ID, number)
	if err != nil {
		return nil, err
	}
	if err := q.SetIssueSubscription(ctx, i.ID, actor.ID, on, s.Now()); err != nil {
		return nil, err
	}
	return s.Subscription(ctx, actor, r, number)
}
