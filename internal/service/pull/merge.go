package pull

import (
	"context"
	"errors"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/service/browse"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// MergeInput are the inputs of Merge.
type MergeInput struct {
	Strategy     string
	Title        string // commit subject for merge and squash
	Message      string // commit body for merge and squash
	DeleteBranch *bool  // nil: use the Repository setting
	ExpectedHead string // when set, refuse if the head moved
}

// Requirement is one condition of the merge box and whether it is met.
type Requirement struct {
	Code string `json:"code"`
	Met  bool   `json:"met"`
	Text string `json:"text"`
	Link string `json:"link,omitempty"`
}

// Status is the merge box document.
type Status struct {
	Mergeable    string                `json:"mergeable"`
	Reason       string                `json:"reason,omitempty"`
	Conflicts    []domain.PullConflict `json:"conflicts"`
	Strategies   []string              `json:"strategies"`
	CanMerge     bool                  `json:"can_merge"`
	Requirements []Requirement         `json:"requirements"`
	Settings     domain.PullSettings   `json:"settings"`
	Behind       int                   `json:"behind"`
}

// Status computes the merge box state for a Pull Request.
func (s *Service) Status(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int) (*Status, error) {
	if err := s.readable(ctx, actor, r); err != nil {
		return nil, err
	}
	q := s.Store.Q()
	i, err := s.load(ctx, q, r, number)
	if err != nil {
		return nil, err
	}
	set, err := q.PullSettingsFor(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	p := i.Pull
	st := &Status{Mergeable: p.Mergeable, Reason: p.MergeReason, Conflicts: p.Conflicts, Strategies: set.MergeStrategies, Settings: set}
	if p.Conflicts == nil {
		st.Conflicts = []domain.PullConflict{}
	}
	if _, behind, err := s.Engine.Reader(r.OwnerID, r.ID).AheadBehind(p.BaseSHA, p.HeadSHA); err == nil {
		st.Behind = behind
	}
	canWrite := actor != nil && s.Access.Can(ctx, actor, r, access.Write)
	open := i.State == domain.IssueOpen && p.MergedAt == nil
	st.Requirements = []Requirement{
		{Code: "pull.open", Met: open, Text: "Pull Request is open"},
		{Code: "pull.not_draft", Met: !p.IsDraft, Text: "Not a draft"},
		{Code: "pull.mergeable", Met: p.Mergeable == domain.MergeClean, Text: mergeText(p)},
		{Code: "pull.write_access", Met: canWrite, Text: "You have write access"},
	}
	if s.Protect != nil {
		reqs, err := s.Protect.MergeRequirements(ctx, actorID(actor), r, i, p.HeadSHA)
		if err != nil {
			return nil, err
		}
		for _, rq := range reqs {
			st.Requirements = append(st.Requirements, Requirement{rq.Code, rq.Met, rq.Text, rq.Link})
		}
		if s.Protect.LinearOnly(ctx, r, p.BaseRef) {
			st.Strategies = linearStrategies(st.Strategies)
		}
	}
	if s.Policy != nil {
		reqs, err := s.Policy.MergeRequirements(ctx, r, i, s.policyFacts(r, i))
		if err != nil {
			return nil, err
		}
		for _, rq := range reqs {
			st.Requirements = append(st.Requirements, Requirement{Code: rq.Code, Met: rq.Met, Text: rq.Text})
		}
	}
	st.CanMerge = true
	for _, rq := range st.Requirements {
		st.CanMerge = st.CanMerge && rq.Met
	}
	return st, nil
}

// policyFacts summarises a Pull Request for the Autonomy Policy: changed paths and lines and Generated-by trailers.
func (s *Service) policyFacts(r *domain.Repo, i *domain.Issue) policy.PullFacts {
	var f policy.PullFacts
	doc, err := s.Browse.Open(r).Compare(i.Pull.BaseSHA, i.Pull.HeadSHA, browse.DiffOptions{})
	if err != nil || doc == nil {
		return f
	}
	for _, fd := range doc.Files {
		f.Paths = append(f.Paths, fd.Path)
		if fd.OldPath != "" {
			f.Paths = append(f.Paths, fd.OldPath)
		}
		f.ChangedLines += fd.Added + fd.Deleted
	}
	for _, c := range doc.Commits {
		if c.GeneratedBy != "" {
			f.GeneratedBy = append(f.GeneratedBy, c.GeneratedBy)
		}
	}
	return f
}

func actorID(u *store.UserRow) string {
	if u == nil {
		return ""
	}
	return u.ID
}

// linearStrategies drops merge commits (require_linear_history).
func linearStrategies(in []string) []string {
	out := []string{}
	for _, v := range in {
		if v != domain.StrategyMerge {
			out = append(out, v)
		}
	}
	return out
}

func mergeText(p *domain.PullRequest) string {
	switch p.Mergeable {
	case domain.MergeClean:
		return "No conflicts with the base branch"
	case domain.MergeConflict:
		return fmt.Sprintf("%d conflicting file(s) must be resolved", len(p.Conflicts))
	}
	if p.MergeReason != "" {
		return "Mergeability could not be determined (" + p.MergeReason + ")"
	}
	return "Checking for conflicts…"
}

func (s *Service) identity(ctx context.Context, q *store.Q, id string) gitengine.Sig {
	u, err := q.UserByID(ctx, id)
	if err != nil {
		return gitengine.Sig{Name: "unknown", Email: "unknown@localhost", When: s.Now()}
	}
	name := u.DisplayName
	if name == "" {
		name = u.Username
	}
	return gitengine.Sig{Name: name, Email: u.Email, When: s.Now()}
}

// Merge merges an open Pull Request with the chosen strategy, entirely on objects, and
// moves the base branch with compare-and-swap.
func (s *Service) Merge(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, in MergeInput) (*domain.Issue, error) {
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
	if !s.Access.Can(ctx, actor, r, access.Write) {
		return nil, denied("pull.merge_denied", "you need write access to merge")
	}
	q := s.Store.Q()
	i, err := s.load(ctx, q, r, number)
	if err != nil {
		return nil, err
	}
	p := i.Pull
	switch {
	case p.MergedAt != nil:
		return nil, conflict("pull.merged", "this Pull Request is already merged")
	case i.State != domain.IssueOpen:
		return nil, conflict("pull.closed", "this Pull Request is closed")
	case p.IsDraft:
		return nil, conflict("pull.draft", "a draft cannot be merged; mark it ready first")
	}
	set, err := q.PullSettingsFor(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	if s.Protect != nil {
		if s.Protect.LinearOnly(ctx, r, p.BaseRef) {
			set.MergeStrategies = linearStrategies(set.MergeStrategies)
			if len(set.MergeStrategies) == 0 {
				return nil, conflict("protection.linear_history", "linear history is required but no squash, rebase or fast-forward strategy is enabled")
			}
		}
		reqs, err := s.Protect.MergeRequirements(ctx, actor.ID, r, i, p.HeadSHA)
		if err != nil {
			return nil, err
		}
		for _, rq := range reqs {
			if !rq.Met {
				return nil, denied(rq.Code, rq.Text)
			}
		}
	}
	if s.Policy != nil {
		facts := s.policyFacts(r, i)
		reqs, err := s.Policy.MergeRequirements(ctx, r, i, facts)
		if err != nil {
			return nil, err
		}
		for _, rq := range reqs {
			if !rq.Met {
				return nil, denied(rq.Code, rq.Text)
			}
		}
		strategy := in.Strategy
		if strategy == "" && len(set.MergeStrategies) > 0 {
			strategy = set.MergeStrategies[0]
		}
		if err := s.Policy.CheckMerge(ctx, r, actor.ID, strategy, facts.ChangedLines); err != nil {
			return nil, err
		}
	}
	if err := s.Leases.CheckMerge(ctx, r, actor.ID, p.BaseRef, p.HeadRef); err != nil {
		return nil, err
	}
	if in.Strategy == "" {
		in.Strategy = set.MergeStrategies[0]
	}
	if !domain.ValidStrategy(in.Strategy) {
		return nil, invalid("pull.bad_strategy", "unknown merge strategy: "+in.Strategy)
	}
	enabled := false
	for _, v := range set.MergeStrategies {
		enabled = enabled || v == in.Strategy
	}
	if !enabled {
		return nil, conflict("pull.strategy_disabled", in.Strategy+" merges are disabled for this Repository")
	}
	hr := r
	if p.HeadRepoID != r.ID {
		var herr error
		if hr, herr = s.Store.Q().RepoByID(ctx, p.HeadRepoID); herr != nil {
			return nil, conflict("pull.head_repo_unavailable", "the head repository is unavailable")
		}
	}
	head, err := s.tip(hr, p.HeadRef)
	if err != nil {
		return nil, conflict("pull.head_missing", "the head branch no longer exists")
	}
	if hr.ID != r.ID {
		// Merge from the base repository's own copy of the fork's commits.
		if err := s.Engine.CopyObjects(hr.OwnerID, hr.ID, r.OwnerID, r.ID); err != nil {
			return nil, err
		}
		if err := s.Engine.ForceRef(r.OwnerID, r.ID, fmt.Sprintf("refs/pull/%d/head", i.Number), head); err != nil {
			return nil, err
		}
	}
	if in.ExpectedHead != "" && in.ExpectedHead != head {
		return nil, conflict("pull.head_changed", "the head branch changed; review the new commits and try again")
	}
	base, err := s.tip(r, p.BaseRef)
	if err != nil {
		return nil, conflict("pull.base_missing", "the base branch no longer exists")
	}
	author := s.identity(ctx, q, i.Author.ID)
	committer := s.identity(ctx, q, actor.ID)
	title := strings.TrimSpace(in.Title)
	var newTip string
	var res gitengine.MergeResult
	o, rp := r.OwnerID, r.ID
	switch in.Strategy {
	case domain.StrategyFF:
		ok, err := s.Engine.CanFastForward(o, rp, base, head)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, conflict("merge.not_fast_forward", "the base branch has commits the head lacks; fast-forward is not possible")
		}
		newTip = head
	case domain.StrategyMerge:
		if title == "" {
			title = fmt.Sprintf("Merge pull request #%d from %s", number, p.HeadRef)
		}
		msg := title + "\n\n" + joinBody(in.Message, i.Title)
		newTip, res, err = s.Engine.MergeCommit(o, rp, base, head, committer, msg)
	case domain.StrategySquash:
		if title == "" {
			title = fmt.Sprintf("%s (#%d)", i.Title, number)
		}
		msg := title
		if b := strings.TrimSpace(in.Message); b != "" {
			msg += "\n\n" + b
		} else if b := strings.TrimSpace(i.Body); b != "" {
			msg += "\n\n" + b
		}
		newTip, res, err = s.Engine.SquashCommit(o, rp, base, head, author, committer, msg)
	case domain.StrategyRebase:
		rb, err2 := s.Engine.Rebase(o, rp, base, head, committer)
		err = err2
		if err == nil && rb.FailedCommit != "" {
			return nil, s.conflictErr(i, rb.Result)
		}
		newTip = rb.Head
	}
	if err != nil {
		return nil, err
	}
	if !res.Clean() && (in.Strategy == domain.StrategyMerge || in.Strategy == domain.StrategySquash) {
		return nil, s.conflictErr(i, res)
	}
	if newTip == "" || newTip == base {
		return nil, conflict("merge.nothing_to_merge", "the base branch already contains these changes")
	}
	if err := s.Engine.UpdateRef(o, rp, "refs/heads/"+p.BaseRef, base, newTip); err != nil {
		if errors.Is(err, gitengine.ErrRefMoved) {
			return nil, conflict("merge.base_moved", "the base branch changed while merging; try again")
		}
		return nil, err
	}
	// The ref has moved: record the merge, then run the post-push bookkeeping.
	err = s.Store.Tx(ctx, func(tq *store.Q) error {
		now := s.Now()
		if err := tq.MarkPullMerged(ctx, i.ID, actor.ID, newTip, in.Strategy, now); err != nil {
			return err
		}
		cur, err := tq.IssueByID(ctx, i.ID)
		if err != nil {
			return err
		}
		cur.State, cur.StateReason, cur.ClosedAt = domain.IssueClosed, "merged", &now
		if err := tq.UpdateIssue(ctx, cur, now); err != nil {
			return err
		}
		if err := s.timeline(ctx, tq, i, personOf(actor), map[string]any{"type": "merged", "sha": newTip, "strategy": in.Strategy, "into": p.BaseRef}); err != nil {
			return err
		}
		return s.emit(ctx, tq, r, actor.ID, "pull.merged", cur, map[string]any{"sha": newTip, "strategy": in.Strategy, "base": p.BaseRef})
	})
	if err != nil {
		s.logErr("recording merge failed after the ref moved", "repo", r.ID, "pull", number, "err", err)
		return nil, err
	}
	s.Repos.PushAccepted(ctx, r, actor.ID, []gitengine.Command{{Ref: "refs/heads/" + p.BaseRef, Old: base, New: newTip}})
	if p.BaseRef == r.DefaultBranch {
		// A squash replaces the PR's commits, so `Fixes #N` is read from the PR body and
		// from the commit messages the PR carried.
		shas, msgs := []string{newTip}, []string{i.Body}
		if cs, err := s.Engine.Reader(o, rp).RangeLog(base, head, 200); err == nil {
			for _, c := range cs {
				shas, msgs = append(shas, c.SHA), append(msgs, c.Message)
			}
		}
		if err := s.Issues.CloseFromCommits(ctx, r, actor.ID, shas, msgs); err != nil {
			s.logErr("closing issues from the PR failed", "pull", number, "err", err)
		}
	}
	del := set.DeleteBranchOnMerge
	if in.DeleteBranch != nil {
		del = *in.DeleteBranch
	}
	if del && p.HeadRepoID == r.ID && p.HeadRef != r.DefaultBranch && p.HeadRef != p.BaseRef {
		if err := s.Engine.UpdateRef(o, rp, "refs/heads/"+p.HeadRef, head, ""); err == nil {
			_ = s.Store.Tx(ctx, func(tq *store.Q) error {
				return s.timeline(ctx, tq, i, personOf(actor), map[string]any{"type": "head_deleted", "ref": p.HeadRef})
			})
		}
	}
	return s.load(ctx, s.Store.Q(), r, number)
}

func joinBody(msg, fallback string) string {
	if strings.TrimSpace(msg) != "" {
		return strings.TrimSpace(msg)
	}
	return fallback
}

func (s *Service) conflictErr(i *domain.Issue, res gitengine.MergeResult) error {
	if res.Unknown {
		return conflict("merge.unknown", "mergeability could not be determined ("+res.Reason+")")
	}
	paths := make([]string, 0, len(res.Conflicts))
	for _, c := range res.Conflicts {
		paths = append(paths, c.Path)
	}
	return conflict("merge.conflict", "merge conflicts in: "+strings.Join(paths, ", "))
}
