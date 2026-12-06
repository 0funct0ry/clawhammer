// Package lease implements Leases (SPEC §14.5): time-bounded, renewable locks held by a
// Principal on an Issue, a branch or a path glob. Agents respect them in the push pipeline
// and on merge; Users are warned unless leases.enforce_on_users is set.
package lease

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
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
	RuleConflict      = "lease.conflict"
	RuleRequired      = "lease.required"
	RuleNotFound      = "lease.not_found"
	RuleNotHolder     = "lease.not_holder"
	RuleExpired       = "lease.expired"
	RuleTTL           = "lease.ttl_invalid"
	RuleTarget        = "lease.target_invalid"
	RuleBreakDenied   = "lease.break_denied"
	RuleCapability    = "agent.capability"
	HelpURL           = "https://docs.clawhammer.dev/agents/leases"
	reasonReleased    = "released"
	reasonExpired     = "expired"
	reasonBroken      = "broken"
	ReasonIssueClosed = "issue_closed"
	ReasonPRMerged    = "pr_merged"
	ReasonPRClosed    = "pr_closed"
	ReasonHolderPause = "holder_paused"
)

// Settings are the configurable limits.
type Settings struct {
	DefaultTTL     time.Duration
	MaxTTL         time.Duration
	EnforceOnUsers bool
}

// RequireLookup tells whether require.issue_lease applies to an Agent in a Repository.
type RequireLookup func(ctx context.Context, r *domain.Repo, ag *domain.Agent) bool

// Service claims, renews, releases and enforces Leases.
type Service struct {
	Store    *store.Store
	Access   *access.Service
	Settings Settings
	// RequireIssueLease is the Autonomy Policy hook for require.issue_lease; nil means never required.
	RequireIssueLease RequireLookup
	Now               func() time.Time
	mu                sync.Mutex // serializes claims: one process, one writer (SPEC §3)
}

// New returns a Lease service.
func New(st *store.Store, ac *access.Service, set Settings) *Service {
	if set.DefaultTTL <= 0 {
		set.DefaultTTL = 30 * time.Minute
	}
	if set.MaxTTL <= 0 {
		set.MaxTTL = 4 * time.Hour
	}
	return &Service{Store: st, Access: ac, Settings: set, Now: time.Now}
}

// ClaimInput names a target and how long to hold it.
type ClaimInput struct {
	Kind, Target, Purpose string
	TTL                   time.Duration // 0 = default
}

func person(u *store.UserRow) domain.Person {
	k := domain.KindUser
	if u.IsAgent() {
		k = domain.KindAgent
	}
	return domain.Person{ID: u.ID, Slug: u.Username, Kind: k}
}

// NormalizeTarget validates and canonicalizes a target (`#42` → `42`, `refs/heads/x` → `x`).
func NormalizeTarget(kind, target string) (string, error) {
	target = strings.TrimSpace(target)
	switch kind {
	case domain.LeaseIssue:
		n, err := strconv.Atoi(strings.TrimPrefix(target, "#"))
		if err != nil || n < 1 {
			return "", domain.Err(domain.ErrInvalid, RuleTarget, "an Issue target is a number such as 42 or #42")
		}
		return strconv.Itoa(n), nil
	case domain.LeaseBranch:
		target = strings.TrimPrefix(target, "refs/heads/")
		if target == "" {
			return "", domain.Err(domain.ErrInvalid, RuleTarget, "name a branch")
		}
		return target, nil
	case domain.LeasePath:
		target = strings.TrimPrefix(target, "/")
		if target == "" {
			return "", domain.Err(domain.ErrInvalid, RuleTarget, "give a path glob such as internal/retry/**")
		}
		if err := glob.Valid(target); err != nil {
			return "", domain.Err(domain.ErrInvalid, RuleTarget, "invalid path glob: "+err.Error())
		}
		return target, nil
	}
	return "", domain.Err(domain.ErrInvalid, RuleTarget, "target kind must be issue, branch or path")
}

// Overlaps reports whether two targets of the same kind collide: equality for Issues and branches,
// the conservative glob test for paths.
func Overlaps(kind, a, b string) bool {
	if kind == domain.LeasePath {
		return glob.Overlap(a, b)
	}
	return a == b
}

func conflictErr(l *domain.Lease, now time.Time) error {
	left := l.ExpiresAt.Sub(now).Round(time.Second)
	return domain.Err(domain.ErrConflict, RuleConflict, fmt.Sprintf("%s %s is leased by @%s until %s (%s left)",
		l.TargetKind, display(l), l.Holder, l.ExpiresAt.UTC().Format(time.RFC3339), left))
}

func display(l *domain.Lease) string {
	if l.TargetKind == domain.LeaseIssue {
		return "#" + l.Target
	}
	return l.Target
}

func (s *Service) checkActor(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if actor == nil {
		return domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	if !s.Access.Can(ctx, actor, r, access.Write) {
		return domain.Err(domain.ErrDenied, "repo.write_required", "you need write access to claim a Lease")
	}
	if actor.IsAgent() {
		ag, err := s.Store.Q().AgentByID(ctx, actor.ID)
		if err != nil {
			return err
		}
		if !ag.Has(domain.CapLeases) {
			return domain.Err(domain.ErrDenied, RuleCapability, "this Agent has not declared the leases capability")
		}
	}
	return nil
}

// Claim takes a Lease, or renews the caller's own Lease on the same target. It fails with lease.conflict
// (naming the holder and expiry) when another Principal holds an overlapping active Lease.
func (s *Service) Claim(ctx context.Context, actor *store.UserRow, r *domain.Repo, in ClaimInput) (*domain.Lease, error) {
	if err := s.checkActor(ctx, actor, r); err != nil {
		return nil, err
	}
	target, err := NormalizeTarget(in.Kind, in.Target)
	if err != nil {
		return nil, err
	}
	ttl := in.TTL
	if ttl == 0 {
		ttl = s.Settings.DefaultTTL
	}
	if ttl < 0 || ttl > s.Settings.MaxTTL {
		return nil, domain.Err(domain.ErrInvalid, RuleTTL, fmt.Sprintf("the TTL must be positive and at most %s", s.Settings.MaxTTL))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now().UTC()
	var out *domain.Lease
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if in.Kind == domain.LeaseIssue {
			n, _ := strconv.Atoi(target)
			if _, err := q.IssueByNumber(ctx, r.ID, n); err != nil {
				return domain.Err(domain.ErrNotFound, "issue.not_found", "issue not found")
			}
		}
		active, err := q.ActiveLeases(ctx, r.ID, now)
		if err != nil {
			return err
		}
		for _, l := range active {
			if l.TargetKind != in.Kind || !Overlaps(in.Kind, l.Target, target) {
				continue
			}
			if l.HolderID != actor.ID {
				return conflictErr(l, now)
			}
			if l.Target == target { // already ours: extend
				if err := q.RenewLease(ctx, l.ID, now.Add(ttl)); err != nil {
					return err
				}
				out, err = q.GetLease(ctx, r.ID, l.ID)
				if err != nil {
					return err
				}
				return s.emit(ctx, q, r, actor.ID, "lease.renewed", out, "")
			}
		}
		l := &domain.Lease{ID: domain.NewID(), RepoID: r.ID, HolderID: actor.ID, Holder: actor.Username, TargetKind: in.Kind, Target: target,
			Purpose: in.Purpose, AcquiredAt: now, ExpiresAt: now.Add(ttl)}
		if err := q.InsertLease(ctx, l); err != nil {
			return err
		}
		out = l
		if err := s.timeline(ctx, q, r, l, person(actor), "lease_claimed", ""); err != nil {
			return err
		}
		return s.emit(ctx, q, r, actor.ID, "lease.claimed", l, "")
	})
	return out, err
}

func (s *Service) load(ctx context.Context, q *store.Q, r *domain.Repo, id string) (*domain.Lease, error) {
	l, err := q.GetLease(ctx, r.ID, id)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, domain.Err(domain.ErrNotFound, RuleNotFound, "lease not found")
	}
	return l, nil
}

// Renew extends the caller's Lease to now+ttl (0 = default).
func (s *Service) Renew(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string, ttl time.Duration) (*domain.Lease, error) {
	if err := s.checkActor(ctx, actor, r); err != nil {
		return nil, err
	}
	if ttl == 0 {
		ttl = s.Settings.DefaultTTL
	}
	if ttl < 0 || ttl > s.Settings.MaxTTL {
		return nil, domain.Err(domain.ErrInvalid, RuleTTL, fmt.Sprintf("the TTL must be positive and at most %s", s.Settings.MaxTTL))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now().UTC()
	var out *domain.Lease
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		l, err := s.load(ctx, q, r, id)
		if err != nil {
			return err
		}
		if l.HolderID != actor.ID {
			return domain.Err(domain.ErrDenied, RuleNotHolder, "only the holder (@"+l.Holder+") can renew this Lease")
		}
		if !l.Active(now) {
			return domain.Err(domain.ErrConflict, RuleExpired, "this Lease is no longer held; claim it again")
		}
		if err := q.RenewLease(ctx, l.ID, now.Add(ttl)); err != nil {
			return err
		}
		out, err = q.GetLease(ctx, r.ID, l.ID)
		if err != nil {
			return err
		}
		return s.emit(ctx, q, r, actor.ID, "lease.renewed", out, "")
	})
	return out, err
}

// Release gives a Lease up. Only the holder may; admins and Sponsors use Break.
func (s *Service) Release(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) (*domain.Lease, error) {
	if actor == nil {
		return nil, domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	var out *domain.Lease
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		l, err := s.load(ctx, q, r, id)
		if err != nil {
			return err
		}
		if l.HolderID != actor.ID {
			return domain.Err(domain.ErrDenied, RuleNotHolder, "only the holder (@"+l.Holder+") can release this Lease; admins can break it")
		}
		out = l
		if l.ReleasedAt != nil {
			return nil
		}
		return s.releaseTx(ctx, q, r, l, reasonReleased, actor.ID, person(actor))
	})
	return out, err
}

// Break releases someone else's Lease. Repository admins and the holder's Sponsor may; it is recorded in
// the Issue timeline and audit_log.
func (s *Service) Break(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) (*domain.Lease, error) {
	if actor == nil {
		return nil, domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	var out *domain.Lease
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		l, err := s.load(ctx, q, r, id)
		if err != nil {
			return err
		}
		ok := !actor.IsAgent() && s.Access.Can(ctx, actor, r, access.Admin)
		if !ok {
			if ag, err := q.AgentByID(ctx, l.HolderID); err == nil && ag.SponsorID == actor.ID {
				ok = true
			}
		}
		if !ok {
			return domain.Err(domain.ErrDenied, RuleBreakDenied, "only Repository admins and the holder's Sponsor can break a Lease")
		}
		out = l
		if l.ReleasedAt != nil {
			return domain.Err(domain.ErrConflict, RuleNotFound, "this Lease is already released")
		}
		if err := s.releaseTx(ctx, q, r, l, reasonBroken, actor.ID, person(actor)); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "lease.broken", Subject: r.Owner + "/" + r.Name + "#" + display(l), Rule: RuleConflict}, s.Now())
	})
	return out, err
}

// List returns the Repository's active Leases first, then recent released or expired ones.
func (s *Service) List(ctx context.Context, r *domain.Repo, includeHistory bool) ([]*domain.Lease, error) {
	q := s.Store.Q()
	if includeHistory {
		return q.RecentLeases(ctx, r.ID, 200)
	}
	return q.ActiveLeases(ctx, r.ID, s.Now().UTC())
}

// ActiveOnIssue returns the active Lease on an Issue number, or nil.
func (s *Service) ActiveOnIssue(ctx context.Context, r *domain.Repo, number int) (*domain.Lease, error) {
	ls, err := s.Store.Q().UnreleasedLeasesOn(ctx, r.ID, domain.LeaseIssue, strconv.Itoa(number))
	if err != nil {
		return nil, err
	}
	now := s.Now().UTC()
	for _, l := range ls {
		if l.Active(now) {
			return l, nil
		}
	}
	return nil, nil
}

func (s *Service) emit(ctx context.Context, q *store.Q, r *domain.Repo, actorID, typ string, l *domain.Lease, reason string) error {
	p := map[string]any{"lease": l.ID, "target_kind": l.TargetKind, "target": l.Target, "holder": l.Holder, "expires_at": l.ExpiresAt, "purpose": l.Purpose}
	if reason != "" {
		p["reason"] = reason
	}
	return q.InsertEvent(ctx, typ, r.OwnerID, r.ID, actorID, p, s.Now())
}

func (s *Service) timeline(ctx context.Context, q *store.Q, r *domain.Repo, l *domain.Lease, by domain.Person, typ, reason string) error {
	if l.TargetKind != domain.LeaseIssue {
		return nil
	}
	n, _ := strconv.Atoi(l.Target)
	i, err := q.IssueByNumber(ctx, r.ID, n)
	if err != nil {
		return nil
	}
	ev := map[string]any{"type": typ, "holder": l.Holder, "expires_at": l.ExpiresAt}
	if reason != "" {
		ev["reason"] = reason
	}
	b, _ := json.Marshal(ev)
	return q.AddComment(ctx, &domain.Comment{ID: domain.NewID(), IssueID: i.ID, Author: by, Kind: "event", Event: string(b)}, s.Now())
}

// releaseTx marks l released inside a transaction, with its Event and Issue timeline entry.
func (s *Service) releaseTx(ctx context.Context, q *store.Q, r *domain.Repo, l *domain.Lease, reason, actorID string, by domain.Person) error {
	ok, err := q.ReleaseLease(ctx, l.ID, reason, s.Now().UTC())
	if err != nil || !ok {
		return err
	}
	typ, tl := "lease.released", "lease_released"
	switch reason {
	case reasonExpired:
		typ, tl = "lease.expired", "lease_expired"
	case reasonBroken:
		typ, tl = "lease.broken", "lease_broken"
	}
	if err := s.timeline(ctx, q, r, l, by, tl, reason); err != nil {
		return err
	}
	return s.emit(ctx, q, r, actorID, typ, l, reason)
}

func (s *Service) releaseSystem(ctx context.Context, l *domain.Lease, reason string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		r, err := q.RepoByID(ctx, l.RepoID)
		if err != nil {
			return nil // repository gone: the Lease went with it
		}
		by, _ := q.PrincipalByID(ctx, l.HolderID)
		return s.releaseTx(ctx, q, r, l, reason, l.HolderID, by)
	})
}

// SweepExpired releases every Lease whose TTL passed, emitting lease.expired. It returns how many.
func (s *Service) SweepExpired(ctx context.Context) (int, error) {
	ls, err := s.Store.Q().UnreleasedExpiredLeases(ctx, s.Now().UTC())
	if err != nil {
		return 0, err
	}
	n := 0
	for _, l := range ls {
		if err := s.releaseSystem(ctx, l, reasonExpired); err == nil {
			n++
		}
	}
	return n, nil
}

// ReleaseOnTarget releases the unreleased Leases on one Issue number (the Issue closed, or its PR merged).
func (s *Service) ReleaseOnIssue(ctx context.Context, repoID string, number int, reason string) error {
	ls, err := s.Store.Q().UnreleasedLeasesOn(ctx, repoID, domain.LeaseIssue, strconv.Itoa(number))
	if err != nil {
		return err
	}
	for _, l := range ls {
		if err := s.releaseSystem(ctx, l, reason); err != nil {
			return err
		}
	}
	return nil
}

// ReleaseHolder releases every Lease a Principal holds (it was paused or disabled).
func (s *Service) ReleaseHolder(ctx context.Context, holderID, reason string) error {
	ls, err := s.Store.Q().HeldLeasesByHolder(ctx, holderID)
	if err != nil {
		return err
	}
	for _, l := range ls {
		if err := s.releaseSystem(ctx, l, reason); err != nil {
			return err
		}
	}
	return nil
}

var branchIssueRe = regexp.MustCompile(`^agent/[^/]+/(\d+)(?:-|/|$)`)

// IssueFromBranch extracts the Issue number from an Agent branch name such as `agent/scout/42-fix-retry`.
func IssueFromBranch(branch string) (int, bool) {
	m := branchIssueRe.FindStringSubmatch(strings.TrimPrefix(branch, "refs/heads/"))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil && n > 0
}

// Conflicts returns the active Leases held by a Principal other than actorID that cover any of the
// branches or paths (or the Issue a branch name refers to).
func (s *Service) Conflicts(ctx context.Context, r *domain.Repo, actorID string, branches, paths []string) ([]*domain.Lease, error) {
	now := s.Now().UTC()
	active, err := s.Store.Q().ActiveLeases(ctx, r.ID, now)
	if err != nil {
		return nil, err
	}
	var out []*domain.Lease
	for _, l := range active {
		if l.HolderID == actorID {
			continue
		}
		hit := false
		switch l.TargetKind {
		case domain.LeaseBranch:
			for _, b := range branches {
				hit = hit || b == l.Target
			}
		case domain.LeaseIssue:
			for _, b := range branches {
				if n, ok := IssueFromBranch(b); ok && strconv.Itoa(n) == l.Target {
					hit = true
				}
			}
		case domain.LeasePath:
			for _, p := range paths {
				hit = hit || glob.Match(l.Target, p)
			}
		}
		if hit {
			out = append(out, l)
		}
	}
	return out, nil
}

// MissingIssueLease reports, for an Agent whose policy sets require.issue_lease, the Issue number it
// references (by branch or `Fixes #N`) without holding that Issue's Lease. ok is false when nothing is missing.
func (s *Service) MissingIssueLease(ctx context.Context, r *domain.Repo, ag *domain.Agent, numbers []int) (int, bool, error) {
	if s == nil || s.RequireIssueLease == nil || !s.RequireIssueLease(ctx, r, ag) {
		return 0, false, nil
	}
	now := s.Now().UTC()
	for _, n := range numbers {
		ls, err := s.Store.Q().UnreleasedLeasesOn(ctx, r.ID, domain.LeaseIssue, strconv.Itoa(n))
		if err != nil {
			return 0, false, err
		}
		held := false
		for _, l := range ls {
			held = held || (l.HolderID == ag.ID && l.Active(now))
		}
		if !held {
			return n, true, nil
		}
	}
	return 0, false, nil
}

// RequiredError is the refusal for a missing Issue Lease.
func RequiredError(n int) error {
	return domain.Err(domain.ErrDenied, RuleRequired, fmt.Sprintf("claim a Lease on Issue #%d first (require.issue_lease is on)", n))
}
