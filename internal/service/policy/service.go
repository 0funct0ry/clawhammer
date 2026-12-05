package policy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// HelpBase is the documentation page the refusal messages point at.
const HelpBase = "https://docs.clawhammer.dev/agents/autonomy-policies"

// quotaWindowBucket is the granularity of the sliding quota windows.
const quotaBucket = time.Minute

// quotaRetry is the Retry-After sent with a quota denial: the next bucket boundary frees capacity.
const quotaRetry = 60

// Service loads, edits and enforces Autonomy Policies.
type Service struct {
	Store       *store.Store
	Access      *access.Service
	DefaultTier string // agents.default_tier: the instance default policy
	Now         func() time.Time
}

// New returns a policy Service.
func New(st *store.Store, ac *access.Service, defaultTier string) *Service {
	return &Service{Store: st, Access: ac, DefaultTier: defaultTier, Now: time.Now}
}

// Effective returns the policy that applies to an Agent in a Repository: instance default, Owner defaults,
// Repository overrides, then per-Agent overrides, merged key by key.
func (s *Service) Effective(ctx context.Context, ownerID, repoID, slug string) (domain.Policy, error) {
	q := s.Store.Q()
	var docs [][]byte
	if ownerID != "" {
		if sp, err := q.PolicyAt(ctx, domain.PolicyScopeOwner, ownerID); err != nil {
			return domain.Policy{}, err
		} else if sp != nil {
			docs = append(docs, sp.Document)
		}
	}
	if repoID != "" {
		if sp, err := q.PolicyAt(ctx, domain.PolicyScopeRepo, repoID); err != nil {
			return domain.Policy{}, err
		} else if sp != nil {
			docs = append(docs, sp.Document)
		}
	}
	return domain.MergePolicy(domain.DefaultPolicy(s.DefaultTier), slug, docs...)
}

// AgentOf returns the Agent behind actorID; ok is false for Users, deploy actors and unknown ids.
func (s *Service) AgentOf(ctx context.Context, actorID string) (*domain.Agent, bool) {
	if actorID == "" || strings.HasPrefix(actorID, "deploy:") {
		return nil, false
	}
	a, err := s.Store.Q().AgentByID(ctx, actorID)
	if err != nil {
		return nil, false
	}
	return a, true
}

func help(rule string) string {
	switch {
	case strings.HasPrefix(rule, "policy.path"):
		return HelpBase + "#protected-paths"
	case strings.HasPrefix(rule, "quota."):
		return "https://docs.clawhammer.dev/agents/quotas-runaway-guard"
	}
	return HelpBase
}

// Denied records a denial (audit row and policy.denied Event) for an Agent. Failures to record never mask the denial.
func (s *Service) Denied(ctx context.Context, r *domain.Repo, ag *domain.Agent, action, rule, subject, detail string) {
	q := s.Store.Q()
	now := s.Now()
	ref := ""
	if r != nil {
		ref = r.Owner + "/" + r.Name
	}
	org := ""
	if ag.OwnerKind == domain.OwnerOrg {
		org = ag.OwnerID
	}
	sub := ref
	if subject != "" {
		sub += "#" + subject
	}
	_ = q.WriteAudit(ctx, store.AuditEntry{ActorID: ag.ID, OnBehalfOf: ag.SponsorID, Action: "policy.denied", Subject: sub, Rule: rule, Deny: true, OrgID: org}, now)
	if r != nil {
		_ = q.InsertEvent(ctx, "policy.denied", r.OwnerID, r.ID, ag.ID,
			map[string]any{"agent": ag.Slug, "action": action, "rule": rule, "subject": subject, "detail": detail}, now)
	}
}

func (s *Service) denyErr(ctx context.Context, r *domain.Repo, ag *domain.Agent, req Request, d Decision) error {
	s.Denied(ctx, r, ag, req.Action, d.Rule, d.Subject, d.Detail)
	if d.Rule == RulePaused {
		return domain.Err(domain.ErrLocked, d.Rule, d.Detail)
	}
	return domain.Err(domain.ErrDenied, d.Rule, d.Detail)
}

// Enforce checks a request by actorID against the Autonomy Policy. Users and deploy actors always pass.
// A denial is recorded and returned as a domain error carrying the rule code (identical over REST, MCP and Git).
func (s *Service) Enforce(ctx context.Context, r *domain.Repo, actorID string, req Request) error {
	if s == nil {
		return nil
	}
	ag, ok := s.AgentOf(ctx, actorID)
	if !ok {
		return nil
	}
	p, err := s.Effective(ctx, r.OwnerID, r.ID, ag.Slug)
	if err != nil {
		return err
	}
	if d, bad := Evaluate(p, ag, req).First(); bad {
		return s.denyErr(ctx, r, ag, req, d)
	}
	return nil
}

// CheckPush is the receive-pack hook for the Autonomy Policy (SPEC §7.4 step 5, §14.4): tier, branch,
// path deny/protected/allow, then the pushes quota.
func (s *Service) CheckPush(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command, v *gitengine.PushView) error {
	if s == nil {
		return nil
	}
	ag, ok := s.AgentOf(ctx, actorID)
	if !ok {
		return nil
	}
	p, err := s.Effective(ctx, r.OwnerID, r.ID, ag.Slug)
	if err != nil {
		return err
	}
	for _, c := range cmds {
		req := Request{Action: ActPush, Ref: c.Ref, Delete: c.IsDelete()}
		if !c.IsDelete() {
			if req.Paths, err = v.ChangedPaths(c.New, 5000); err != nil {
				return err
			}
		}
		if d, bad := Evaluate(p, ag, req).First(); bad {
			s.Denied(ctx, r, ag, req.Action, d.Rule, firstNonEmpty(d.Subject, c.Ref), d.Detail)
			subject := d.Subject
			if subject == "" {
				subject = c.Ref
			}
			return &gitengine.Denial{Rule: d.Rule, Path: subject, Detail: d.Detail, Help: help(d.Rule)}
		}
	}
	if err := s.UseQuota(ctx, r, ag, p, RuleQuotaPushes, 1); err != nil {
		return &gitengine.Denial{Rule: RuleQuotaPushes, Detail: err.Error(), Help: help(RuleQuotaPushes)}
	}
	return nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Explanation answers "what can this Agent do?" for one action.
type Explanation struct {
	Agent   string     `json:"agent"`
	Tier    string     `json:"tier"`
	Action  string     `json:"action"`
	Ref     string     `json:"ref,omitempty"`
	Allow   bool       `json:"allow"`
	Results []Decision `json:"results"`
	Quota   []QuotaRow `json:"quota"`
	Paused  bool       `json:"paused"`
}

// Explain evaluates a hypothetical request without recording anything. It is available to Repository admins
// and to the Agent itself.
func (s *Service) Explain(ctx context.Context, actor *store.UserRow, r *domain.Repo, agentSlug string, req Request) (*Explanation, error) {
	if actor == nil {
		return nil, domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	if agentSlug == "" && actor.IsAgent() {
		agentSlug = actor.Username
	}
	if agentSlug == "" {
		return nil, domain.Err(domain.ErrInvalid, "policy.agent_required", "name the Agent to explain")
	}
	self := actor.IsAgent() && actor.Username == agentSlug
	if !self && !s.Access.Can(ctx, actor, r, access.Admin) {
		return nil, domain.Err(domain.ErrDenied, "policy.admin_required", "you need admin access to explain an Agent's policy")
	}
	ag, err := s.Store.Q().AgentBySlug(ctx, agentSlug)
	if err != nil {
		return nil, err
	}
	switch req.Action {
	case ActPush, ActPROpen, ActPRReady, ActMerge, ActRunTrigger:
	default:
		return nil, domain.Err(domain.ErrInvalid, "policy.action_invalid", fmt.Sprintf("action must be one of push, pr.open, pr.ready, merge, run.trigger; got %q", req.Action))
	}
	p, err := s.Effective(ctx, r.OwnerID, r.ID, ag.Slug)
	if err != nil {
		return nil, err
	}
	res := Evaluate(p, ag, req)
	ex := &Explanation{Agent: ag.Slug, Tier: p.Tier, Action: req.Action, Ref: req.Ref, Allow: res.Allow, Results: res.Decisions, Paused: ag.Paused}
	ex.Quota, _ = s.Gauges(ctx, ag, p)
	return ex, nil
}

// Document is a stored policy plus the effective policy it yields for the instance.
type Document struct {
	Scope     string        `json:"scope"`
	Version   int           `json:"version"`
	Document  string        `json:"document"`
	Effective domain.Policy `json:"effective"`
	UpdatedBy string        `json:"updated_by,omitempty"`
	UpdatedAt *time.Time    `json:"updated_at,omitempty"`
	Defaults  domain.Policy `json:"defaults"`
}

// Get returns the Repository's policy document (version 0 and "{}" when none is set) and the effective policy.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, r *domain.Repo) (*Document, error) {
	if actor == nil || !s.Access.Can(ctx, actor, r, access.Admin) {
		return nil, domain.Err(domain.ErrDenied, "policy.admin_required", "you need admin access to manage Autonomy Policies")
	}
	out := &Document{Scope: domain.PolicyScopeRepo, Document: "{}", Defaults: domain.DefaultPolicy(s.DefaultTier)}
	sp, err := s.Store.Q().PolicyAt(ctx, domain.PolicyScopeRepo, r.ID)
	if err != nil {
		return nil, err
	}
	if sp != nil {
		out.Version, out.Document, out.UpdatedBy = sp.Version, string(sp.Document), sp.UpdatedBy
		t := sp.UpdatedAt
		out.UpdatedAt = &t
	}
	out.Effective, err = s.Effective(ctx, r.OwnerID, r.ID, "")
	return out, err
}

// Set replaces the Repository's policy document. ifMatch is the version the caller read (0 when none existed).
func (s *Service) Set(ctx context.Context, actor *store.UserRow, r *domain.Repo, document []byte, ifMatch int) (*Document, error) {
	if actor == nil || actor.IsAgent() || !s.Access.Can(ctx, actor, r, access.Admin) {
		return nil, domain.Err(domain.ErrDenied, "policy.admin_required", "you need admin access to manage Autonomy Policies")
	}
	if len(strings.TrimSpace(string(document))) == 0 {
		document = []byte("{}")
	}
	if err := domain.ValidateDocument(document); err != nil {
		return nil, err
	}
	q := s.Store.Q()
	if _, err := q.PutPolicy(ctx, domain.PolicyScopeRepo, r.ID, document, ifMatch, actor.ID, s.Now()); err != nil {
		return nil, err
	}
	_ = q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "policy.updated", Subject: r.Owner + "/" + r.Name}, s.Now())
	return s.Get(ctx, actor, r)
}

// Denial is one entry of the denial feed.
type DenialRow struct {
	At      time.Time `json:"at"`
	Agent   string    `json:"agent"`
	Rule    string    `json:"rule"`
	Subject string    `json:"subject"`
}

// Denials lists the recent denials of a Repository's Agents (admins only), newest first.
func (s *Service) Denials(ctx context.Context, actor *store.UserRow, r *domain.Repo, limit int) ([]DenialRow, error) {
	if actor == nil || !s.Access.Can(ctx, actor, r, access.Admin) {
		return nil, domain.Err(domain.ErrDenied, "policy.admin_required", "you need admin access to see policy denials")
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.Store.Q().ListAudit(ctx, store.AuditFilter{Action: "policy.denied", SubjectPrefix: r.Owner + "/" + r.Name}, limit, 0)
	if err != nil {
		return nil, err
	}
	out := make([]DenialRow, 0, len(rows))
	for _, a := range rows {
		sub := strings.TrimPrefix(a.Subject, r.Owner+"/"+r.Name)
		if sub != "" && !strings.HasPrefix(sub, "#") { // another Repository with the same name prefix
			continue
		}
		out = append(out, DenialRow{At: a.At, Agent: a.Actor, Rule: a.Rule, Subject: strings.TrimPrefix(sub, "#")})
	}
	return out, nil
}

// ownerAdmin reports whether actor may manage the Owner-level defaults: the account's User, an Organization's
// owners and site admins. Agents never do.
func (s *Service) ownerAdmin(ctx context.Context, actor *store.UserRow, kind, ownerID string) bool {
	if actor == nil || actor.IsAgent() || actor.DisabledAt != nil {
		return false
	}
	if actor.IsSiteAdmin {
		return true
	}
	if kind == domain.OwnerUser {
		return actor.ID == ownerID
	}
	role, err := s.Store.Q().OrgRole(ctx, ownerID, actor.ID)
	return err == nil && role == domain.OrgOwner
}

// GetOwner returns the Owner-level default policy document (SPEC §14.3) and its effective result.
func (s *Service) GetOwner(ctx context.Context, actor *store.UserRow, kind, ownerID string) (*Document, error) {
	if !s.ownerAdmin(ctx, actor, kind, ownerID) {
		return nil, domain.Err(domain.ErrDenied, "policy.admin_required", "you need to own this account to manage its Autonomy Policy defaults")
	}
	out := &Document{Scope: domain.PolicyScopeOwner, Document: "{}", Defaults: domain.DefaultPolicy(s.DefaultTier)}
	sp, err := s.Store.Q().PolicyAt(ctx, domain.PolicyScopeOwner, ownerID)
	if err != nil {
		return nil, err
	}
	if sp != nil {
		out.Version, out.Document, out.UpdatedBy = sp.Version, string(sp.Document), sp.UpdatedBy
		t := sp.UpdatedAt
		out.UpdatedAt = &t
	}
	out.Effective, err = s.Effective(ctx, ownerID, "", "")
	return out, err
}

// SetOwner replaces the Owner-level default policy document.
func (s *Service) SetOwner(ctx context.Context, actor *store.UserRow, kind, ownerID string, document []byte, ifMatch int) (*Document, error) {
	if !s.ownerAdmin(ctx, actor, kind, ownerID) {
		return nil, domain.Err(domain.ErrDenied, "policy.admin_required", "you need to own this account to manage its Autonomy Policy defaults")
	}
	if len(strings.TrimSpace(string(document))) == 0 {
		document = []byte("{}")
	}
	if err := domain.ValidateDocument(document); err != nil {
		return nil, err
	}
	q := s.Store.Q()
	if _, err := q.PutPolicy(ctx, domain.PolicyScopeOwner, ownerID, document, ifMatch, actor.ID, s.Now()); err != nil {
		return nil, err
	}
	_ = q.WriteAudit(ctx, store.AuditEntry{ActorID: actor.ID, Action: "policy.updated", Subject: "owner:" + ownerID}, s.Now())
	return s.GetOwner(ctx, actor, kind, ownerID)
}
