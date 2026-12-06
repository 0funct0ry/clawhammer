// Package protect manages protection rules (SPEC §10.1) and enforces them in the
// receive-pack pipeline and at merge time. Several matching rules combine strictest-wins.
package protect

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/lease"
	"github.com/0funct0ry/clawhammer/internal/service/plan"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/signature"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const zeroSHA = "0000000000000000000000000000000000000000"

// Requirement is one unmet-or-met condition shown in the merge box.
type Requirement struct {
	Code string `json:"code"`
	Met  bool   `json:"met"`
	Text string `json:"text"`
	// Link points at the Job (or Run) the row is about, when there is one.
	Link string `json:"link,omitempty"`
}

// Service evaluates and stores protection rules.
type Service struct {
	Store  *store.Store
	Access *access.Service
	Engine *gitengine.Engine
	Sigs   *signature.Service
	// Codeowners reports changed paths lacking an owner approval; nil disables the check.
	// Dismiss dismisses all approvals of a Pull Request; nil disables dismiss_stale_approvals.
	Dismiss    func(ctx context.Context, i *domain.Issue, reason string)
	Codeowners func(ctx context.Context, r *domain.Repo, i *domain.Issue) []string
	Now        func() time.Time
	// RequireGeneratedBy refuses an Agent's push unless every new commit carries a matching
	// Generated-by trailer (SPEC §10.3). Zero value off; the app sets it from agents.* config.
	RequireGeneratedBy bool
	// Policy enforces Autonomy Policies on Agents (tier, branch, path and quota rules, SPEC §14.4); nil disables.
	Policy *policy.Service
	// Leases enforces Leases on pushes (SPEC §14.5); nil disables.
	Leases *lease.Service
	// Plans enforces the Plan gate on Agent pushes (SPEC §14.6); nil disables.
	Plans *plan.Service
}

// New returns a protection Service.
func New(st *store.Store, ac *access.Service, e *gitengine.Engine, sig *signature.Service) *Service {
	return &Service{Store: st, Access: ac, Engine: e, Sigs: sig, Now: time.Now}
}

func (s *Service) admin(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if actor == nil {
		return domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	if !s.Access.Can(ctx, actor, r, access.Admin) {
		return domain.Err(domain.ErrDenied, "protection.admin_required", "you need admin access to manage protection rules")
	}
	return nil
}

// List returns a Repository's rules (admins only).
func (s *Service) List(ctx context.Context, actor *store.UserRow, r *domain.Repo) ([]*domain.ProtectionRule, error) {
	if err := s.admin(ctx, actor, r); err != nil {
		return nil, err
	}
	return s.Store.Q().ListProtectionRules(ctx, r.ID)
}

// Create adds a rule.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, r *domain.Repo, p *domain.ProtectionRule) error {
	if err := s.admin(ctx, actor, r); err != nil {
		return err
	}
	p.ID, p.RepoID = domain.NewID(), r.ID
	if err := p.Validate(); err != nil {
		return err
	}
	if err := s.checkBypass(ctx, p.Rules.Bypass); err != nil {
		return err
	}
	return s.Store.Q().CreateProtectionRule(ctx, p, s.Now())
}

// Update replaces a rule's pattern, rules and priority.
func (s *Service) Update(ctx context.Context, actor *store.UserRow, r *domain.Repo, p *domain.ProtectionRule) error {
	if err := s.admin(ctx, actor, r); err != nil {
		return err
	}
	cur, err := s.Store.Q().ProtectionRuleByID(ctx, r.ID, p.ID)
	if err != nil {
		return err
	}
	p.RepoID, p.Kind = r.ID, cur.Kind
	if err := p.Validate(); err != nil {
		return err
	}
	if err := s.checkBypass(ctx, p.Rules.Bypass); err != nil {
		return err
	}
	return s.Store.Q().UpdateProtectionRule(ctx, p)
}

// Delete removes a rule.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo, id string) error {
	if err := s.admin(ctx, actor, r); err != nil {
		return err
	}
	return s.Store.Q().DeleteProtectionRule(ctx, r.ID, id)
}

// Preview lists the existing branches or tags a pattern would match.
func (s *Service) Preview(ctx context.Context, actor *store.UserRow, r *domain.Repo, kind, pattern string) ([]string, error) {
	if err := s.admin(ctx, actor, r); err != nil {
		return nil, err
	}
	brs, tags, err := s.Engine.Reader(r.OwnerID, r.ID).Refs()
	if err != nil {
		return nil, err
	}
	refs := brs
	if kind == "tag" {
		refs = tags
	}
	out := []string{}
	for _, x := range refs {
		if domain.GlobMatch(pattern, x.Name) {
			out = append(out, x.Name)
		}
	}
	return out, nil
}

// checkBypass refuses bypass entries that are not Users or Teams (Agents never bypass).
func (s *Service) checkBypass(ctx context.Context, list []string) error {
	q := s.Store.Q()
	for _, b := range list {
		if org, team, ok := strings.Cut(b, "/"); ok {
			o, err := q.OrgBySlug(ctx, org)
			if err == nil {
				if _, err = q.TeamBySlug(ctx, o.ID, team); err == nil {
					continue
				}
			}
			return domain.Err(domain.ErrInvalid, "protection.bad_bypass", "no such Team: "+b)
		}
		p, err := q.PrincipalBySlug(ctx, b)
		if err != nil || p.Kind != "user" {
			return domain.Err(domain.ErrInvalid, "protection.bad_bypass", "bypass lists name Users or Teams, not "+b)
		}
	}
	return nil
}

// Effective merges the rules matching a branch or tag name; ok is false when none match.
func (s *Service) Effective(ctx context.Context, repoID, kind, name string) (domain.ProtectionRules, bool, error) {
	all, err := s.Store.Q().ListProtectionRules(ctx, repoID)
	if err != nil {
		return domain.ProtectionRules{}, false, err
	}
	var hit []domain.ProtectionRules
	for _, p := range all {
		if p.Kind == kind && domain.GlobMatch(p.Pattern, name) {
			hit = append(hit, p.Rules)
		}
	}
	if len(hit) == 0 {
		return domain.ProtectionRules{}, false, nil
	}
	return domain.MergeRules(hit), true, nil
}

// bypasses reports whether the actor is on the bypass list. Agents and deploy keys never are.
func (s *Service) bypasses(ctx context.Context, rules domain.ProtectionRules, actorID string) bool {
	if len(rules.Bypass) == 0 || strings.HasPrefix(actorID, "deploy:") {
		return false
	}
	q := s.Store.Q()
	me, err := q.PrincipalByID(ctx, actorID)
	if err != nil || me.Kind != "user" {
		return false
	}
	for _, b := range rules.Bypass {
		if org, team, ok := strings.Cut(b, "/"); ok {
			o, err := q.OrgBySlug(ctx, org)
			if err != nil {
				continue
			}
			t, err := q.TeamBySlug(ctx, o.ID, team)
			if err != nil {
				continue
			}
			ms, _ := q.ListTeamMembers(ctx, t.ID)
			for _, m := range ms {
				if m.UserID == actorID {
					return true
				}
			}
		} else if b == me.Slug {
			return true
		}
	}
	return false
}

func refKind(ref string) (kind, name string) {
	switch {
	case strings.HasPrefix(ref, "refs/heads/"):
		return "branch", strings.TrimPrefix(ref, "refs/heads/")
	case strings.HasPrefix(ref, "refs/tags/"):
		return "tag", strings.TrimPrefix(ref, "refs/tags/")
	}
	return "", ""
}

func deny(rule, path, detail string) *gitengine.Denial {
	return &gitengine.Denial{Rule: rule, Path: path, Detail: detail, Help: "https://docs.clawhammer.dev/guides/protection-rules"}
}

// CheckPush is the receive-pack evaluate hook for protection rules (SPEC §7.4 step 5).
func (s *Service) CheckPush(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command, v *gitengine.PushView) error {
	if err := s.checkGeneratedBy(ctx, actorID, cmds, v); err != nil {
		return err
	}
	for _, c := range cmds {
		kind, name := refKind(c.Ref)
		if kind == "" {
			continue
		}
		rules, ok, err := s.Effective(ctx, r.ID, kind, name)
		if err != nil {
			return err
		}
		if !ok || s.bypasses(ctx, rules, actorID) {
			continue
		}
		switch {
		case c.IsDelete():
			if rules.BlockDeletion {
				return deny("protection.deletion", c.Ref, fmt.Sprintf("%s %q is protected and cannot be deleted.", kind, name))
			}
			continue
		case rules.RequirePR && kind == "branch":
			return deny("protection.require_pr", c.Ref, fmt.Sprintf("Direct pushes to %q are blocked. Push to another branch and open a Pull Request.", name))
		case c.Old != zeroSHA && rules.BlockForcePush && !v.IsAncestor(c.Old, c.New, 200000):
			return deny("protection.force_push", c.Ref, fmt.Sprintf("Force pushes to %s %q are blocked.", kind, name))
		}
		if rules.RequireSignedCommits {
			news, err := v.NewCommits([]string{c.New}, 5000)
			if err != nil {
				return err
			}
			for _, sha := range news {
				pc, err := v.Commit(sha)
				if err != nil {
					return err
				}
				if s.Sigs.Verify(ctx, pc.Signature, pc.Payload, pc.CommitterEmail).State != signature.Verified {
					return deny("protection.signed_commits", sha, fmt.Sprintf("Commit %s is not signed with a verified key; %q requires verified signatures.", sha[:7], name))
				}
			}
		}
	}
	// The Autonomy Policy comes after protection rules and before Plan, Lease and quota gates (§7.4 step 5).
	if err := s.Policy.CheckPush(ctx, r, actorID, cmds, v); err != nil {
		return err
	}
	if err := s.Plans.CheckPush(ctx, r, actorID, cmds, v); err != nil {
		return err
	}
	return s.Leases.CheckPush(ctx, r, actorID, cmds, v)
}

// PushWarn returns the receive-pack Warn hook: notices for a User whose push touches a Lease held by someone else.
func (s *Service) PushWarn(r *domain.Repo, actorID string) func(context.Context, []gitengine.Command, *gitengine.PushView) []string {
	if s == nil || s.Leases == nil {
		return nil
	}
	return func(ctx context.Context, cmds []gitengine.Command, v *gitengine.PushView) []string {
		return s.Leases.PushWarnings(ctx, r, actorID, cmds, v)
	}
}

// checkGeneratedBy enforces the Generated-by trailer on Agent pushes (§10.3, rule agent.generated_by_required).
func (s *Service) checkGeneratedBy(ctx context.Context, actorID string, cmds []gitengine.Command, v *gitengine.PushView) error {
	if !s.RequireGeneratedBy || strings.HasPrefix(actorID, "deploy:") {
		return nil
	}
	p, err := s.Store.Q().PrincipalByID(ctx, actorID)
	if err != nil || p.Kind != domain.KindAgent {
		return nil
	}
	for _, c := range cmds {
		if c.IsDelete() {
			continue
		}
		news, err := v.NewCommits([]string{c.New}, 5000)
		if err != nil {
			return err
		}
		for _, sha := range news {
			pc, err := v.Commit(sha)
			if err != nil {
				return err
			}
			if val, ok := domain.GeneratedBy(pc.Message); !ok || !domain.GeneratedByMatches(val, p.Slug) {
				return deny("agent.generated_by_required", sha, fmt.Sprintf("Commit %s needs a trailer `Generated-by: %s (<provider>/<model>)`; pushes by Agents must carry one.", sha[:7], p.Slug))
			}
		}
	}
	return nil
}

// PushCheck returns the receive-pack Check hook for one push by actorID. A nil Service
// yields a nil hook (no protection).
func (s *Service) PushCheck(r *domain.Repo, actorID string) func(context.Context, []gitengine.Command, *gitengine.PushView) error {
	if s == nil {
		return nil
	}
	return func(ctx context.Context, cmds []gitengine.Command, v *gitengine.PushView) error {
		return s.CheckPush(ctx, r, actorID, cmds, v)
	}
}

// CheckDirectWrite refuses service-made commits (suggestion apply, web edits) on a branch
// whose rules require a Pull Request.
func (s *Service) CheckDirectWrite(ctx context.Context, r *domain.Repo, actorID, branch string) error {
	rules, ok, err := s.Effective(ctx, r.ID, "branch", branch)
	if err != nil || !ok || s.bypasses(ctx, rules, actorID) {
		return err
	}
	if rules.RequirePR {
		return domain.Err(domain.ErrDenied, "protection.require_pr", fmt.Sprintf("Direct changes to %q are blocked; use a Pull Request.", branch))
	}
	if rules.RequireSignedCommits {
		return domain.Err(domain.ErrDenied, "protection.signed_commits", fmt.Sprintf("%q requires verified signatures; commits made in the web editor are not signed.", branch))
	}
	return nil
}

// CommitState returns the cached or freshly computed signature verdict of a commit.
func (s *Service) CommitState(ctx context.Context, r *domain.Repo, sha string) string {
	cs, err := s.Engine.Reader(r.OwnerID, r.ID).CommitSignature(sha)
	if err != nil {
		return signature.None
	}
	return s.Sigs.Verify(ctx, cs.Signature, cs.Payload, cs.CommitterEmail).State
}

// LinearOnly reports whether merge commits are forbidden into the base branch.
func (s *Service) LinearOnly(ctx context.Context, r *domain.Repo, base string) bool {
	rules, ok, err := s.Effective(ctx, r.ID, "branch", base)
	return err == nil && ok && rules.RequireLinearHistory
}

// MergeRequirements returns the protection conditions a Pull Request must meet to merge.
// An empty list means the base branch is unprotected (or the actor bypasses).
func (s *Service) MergeRequirements(ctx context.Context, actorID string, r *domain.Repo, i *domain.Issue, headSHA string) ([]Requirement, error) {
	p := i.Pull
	rules, ok, err := s.Effective(ctx, r.ID, "branch", p.BaseRef)
	if err != nil || !ok || s.bypasses(ctx, rules, actorID) {
		return nil, err
	}
	q := s.Store.Q()
	var out []Requirement
	if rules.RequiredApprovals > 0 || rules.RequireHumanApproval {
		states, err := q.ReviewStates(ctx, i.ID)
		if err != nil {
			return nil, err
		}
		approvals, humans, blocked := 0, 0, 0
		for _, st := range states {
			if st.Reviewer.ID == i.Author.ID || st.Imported { // imported verdicts are history, not approvals here
				continue
			}
			switch st.State {
			case domain.ReviewApproved:
				approvals++
				if st.Reviewer.Kind == "user" {
					humans++
				}
			case domain.ReviewChangesRequested:
				blocked++
			}
		}
		if rules.RequiredApprovals > 0 {
			out = append(out, Requirement{Code: "protection.approvals", Met: approvals >= rules.RequiredApprovals && blocked == 0,
				Text: fmt.Sprintf("%d of %d required approvals (no changes requested)", approvals, rules.RequiredApprovals)})
		}
		if rules.RequireHumanApproval {
			out = append(out, Requirement{Code: "protection.human_approval", Met: humans > 0, Text: "At least one approval from a User"})
		}
	}
	if rules.RequireCodeownerReview && s.Codeowners != nil {
		gap := s.Codeowners(ctx, r, i)
		text := "Approved by a code owner of every changed path"
		if len(gap) > 0 {
			text = "Waiting for code owner review of " + strings.Join(gap, ", ")
		}
		out = append(out, Requirement{Code: "protection.codeowners", Met: len(gap) == 0, Text: text})
	}
	if len(rules.RequiredChecks) > 0 {
		out = append(out, s.CheckRequirements(ctx, r, headSHA, rules.RequiredChecks)...)
	}
	if rules.RequireSignedCommits {
		bad := ""
		cs, err := s.Engine.Reader(r.OwnerID, r.ID).RangeLog(p.BaseSHA, headSHA, 500)
		if err != nil {
			return nil, err
		}
		for _, c := range cs {
			if s.CommitState(ctx, r, c.SHA) != signature.Verified {
				bad = c.SHA[:7]
				break
			}
		}
		text := "All commits have verified signatures"
		if bad != "" {
			text = "Commit " + bad + " is not signed with a verified key"
		}
		out = append(out, Requirement{Code: "protection.signed_commits", Met: bad == "", Text: text})
	}
	return out, nil
}

// OnHeadMoved dismisses approvals when dismiss_stale_approvals applies to the base branch.
func (s *Service) OnHeadMoved(ctx context.Context, r *domain.Repo, i *domain.Issue) {
	rules, ok, err := s.Effective(ctx, r.ID, "branch", i.Pull.BaseRef)
	if err == nil && ok && rules.DismissStaleApprovals && s.Dismiss != nil {
		s.Dismiss(ctx, i, "new commits were pushed")
	}
}

// CheckBranchOp evaluates a branch create or delete made through the web, API or CLI
// (rather than a push) against the effective protection rules. op is "create" or "delete".
func (s *Service) CheckBranchOp(ctx context.Context, r *domain.Repo, actorID, name, op string) error {
	if err := s.Policy.Enforce(ctx, r, actorID, policy.Request{Action: policy.ActPush, Ref: "refs/heads/" + name, Delete: op == "delete"}); err != nil {
		return err
	}
	rules, ok, err := s.Effective(ctx, r.ID, "branch", name)
	if err != nil {
		return err
	}
	if !ok || s.bypasses(ctx, rules, actorID) {
		return nil
	}
	switch {
	case op == "delete" && rules.BlockDeletion:
		return domain.Err(domain.ErrDenied, "protection.deletion", fmt.Sprintf("branch %q is protected and cannot be deleted.", name))
	case op == "create" && rules.RequirePR:
		return domain.Err(domain.ErrDenied, "protection.require_pr", fmt.Sprintf("branch %q is protected; create it through a Pull Request.", name))
	}
	return nil
}

// CheckTagOp checks a tag operation ("create" or "delete") made outside a push, for example by a Release.
func (s *Service) CheckTagOp(ctx context.Context, r *domain.Repo, actorID, name, op string) error {
	rules, ok, err := s.Effective(ctx, r.ID, "tag", name)
	if err != nil {
		return err
	}
	if !ok || s.bypasses(ctx, rules, actorID) {
		return nil
	}
	if op == "delete" && rules.BlockDeletion {
		return domain.Err(domain.ErrDenied, "protection.deletion", fmt.Sprintf("tag %q is protected and cannot be deleted.", name))
	}
	return nil
}

// IsProtected reports whether any protection rule covers the branch or tag.
func (s *Service) IsProtected(ctx context.Context, r *domain.Repo, kind, name string) bool {
	_, ok, err := s.Effective(ctx, r.ID, kind, name)
	return err == nil && ok
}

// Check states of a required check.
const (
	CheckPending = "pending"
	CheckSuccess = "success"
	CheckFailed  = "failed"
)

// CheckResult is the evaluated state of one required check (`<pipeline stem>/<job key>`).
type CheckResult struct {
	Check string `json:"check"`
	State string `json:"state"`
	Text  string `json:"text"`
	Link  string `json:"link,omitempty"`
}

// EvalCheck evaluates one required check on a commit: the latest Run of the Pipeline on that sha
// decides. A missing, queued, running or unapproved Run is pending; every matrix instance of the
// Job key must be success or skipped; a Job key the Run does not have is failed.
func (s *Service) EvalCheck(ctx context.Context, r *domain.Repo, sha, check string) CheckResult {
	stem, key, _ := strings.Cut(check, "/")
	res := CheckResult{Check: check, State: CheckPending, Text: "Waiting for " + check}
	q := s.Store.Q()
	run, err := q.LatestRunFor(ctx, r.ID, stem, sha)
	if err != nil {
		return res
	}
	runLink := fmt.Sprintf("/%s/%s/runs/%d", r.Owner, r.Name, run.Number)
	res.Link = runLink
	if run.Status != store.RunCompleted {
		if run.Approval == store.ApprovalRequired {
			res.Text = "Waiting for approval to run " + check
		}
		return res
	}
	jobs, err := q.JobsOfRun(ctx, run.ID)
	if err != nil {
		return res
	}
	found, bad, firstJob := false, false, ""
	for _, j := range jobs {
		if j.Key != key {
			continue
		}
		found = true
		if firstJob == "" {
			firstJob = j.ID
		}
		if j.Conclusion != store.ConclSuccess && j.Conclusion != store.ConclSkipped {
			bad = true
			firstJob = j.ID
		}
	}
	switch {
	case !found:
		res.State, res.Text = CheckFailed, fmt.Sprintf("No Job %s in Pipeline %s", key, stem)
	case bad:
		res.State, res.Text = CheckFailed, check+" failed"
		res.Link = fmt.Sprintf("%s/jobs/%s", runLink, firstJob)
	default:
		res.State, res.Text = CheckSuccess, check+" passed"
		res.Link = fmt.Sprintf("%s/jobs/%s", runLink, firstJob)
	}
	return res
}

// EvalChecks evaluates every required check, sorted by name.
func (s *Service) EvalChecks(ctx context.Context, r *domain.Repo, sha string, checks []string) []CheckResult {
	cs := append([]string(nil), checks...)
	sort.Strings(cs)
	out := make([]CheckResult, len(cs))
	for i, c := range cs {
		out[i] = s.EvalCheck(ctx, r, sha, c)
	}
	return out
}

// CheckRequirements turns the required checks into one merge-box row each; only success is met.
func (s *Service) CheckRequirements(ctx context.Context, r *domain.Repo, sha string, checks []string) []Requirement {
	var out []Requirement
	for _, c := range s.EvalChecks(ctx, r, sha, checks) {
		out = append(out, Requirement{Code: "protection.checks", Met: c.State == CheckSuccess, Text: c.Text, Link: c.Link})
	}
	return out
}
