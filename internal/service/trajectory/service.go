package trajectory

import (
	"context"
	"fmt"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Rule codes.
const (
	RuleTooLarge   = "trajectory.too_large"
	RuleNotFound   = "trajectory.not_found"
	RuleTarget     = "trajectory.target_invalid"
	RuleCapability = "agent.capability"
	HelpURL        = "https://docs.clawhammer.dev/agents/trajectories"
)

// Service uploads and serves Trajectories.
type Service struct {
	Store    *store.Store
	Access   *access.Service
	MaxBytes int64
	// SecretValues lists the configured Secret values of a Repository to redact; nil redacts patterns only.
	SecretValues func(ctx context.Context, r *domain.Repo) []string
	// ShowThoughts reports the Repository setting trajectories.show_thoughts; nil means true.
	ShowThoughts func(ctx context.Context, r *domain.Repo) bool
	Now          func() time.Time
}

// New returns a Trajectory service with the 8 MiB default cap.
func New(st *store.Store, ac *access.Service) *Service {
	return &Service{Store: st, Access: ac, MaxBytes: 8 << 20, Now: time.Now}
}

// Target says what a Trajectory is attached to: exactly one of PR or Run.
type Target struct{ PR, Run int }

// Upload validates, redacts and stores a Trajectory, replacing an earlier one on the same target.
func (s *Service) Upload(ctx context.Context, actor *store.UserRow, r *domain.Repo, t Target, raw []byte) (*domain.Trajectory, error) {
	if actor == nil {
		return nil, domain.Err(domain.ErrDenied, "auth.required", "sign in to do that")
	}
	if !s.Access.Can(ctx, actor, r, access.Write) {
		return nil, domain.Err(domain.ErrDenied, "repo.write_required", "you need write access to upload a Trajectory")
	}
	if actor.IsAgent() {
		ag, err := s.Store.Q().AgentByID(ctx, actor.ID)
		if err != nil {
			return nil, err
		}
		if !ag.Has(domain.CapTrajectoriesUpload) {
			return nil, domain.Err(domain.ErrDenied, RuleCapability, "this Agent has not declared the trajectories.upload capability")
		}
	}
	if (t.PR > 0) == (t.Run > 0) {
		return nil, domain.Err(domain.ErrInvalid, RuleTarget, "attach a Trajectory to a Pull Request or a Run, not both or neither")
	}
	if s.MaxBytes > 0 && int64(len(raw)) > s.MaxBytes {
		return nil, domain.Err(domain.ErrInvalid, RuleTooLarge, fmt.Sprintf("trajectory is %d bytes; the limit is %d (agents.trajectory_max_bytes)", len(raw), s.MaxBytes))
	}
	p, err := Parse(raw)
	if err != nil {
		return nil, err
	}
	var secrets []string
	if s.SecretValues != nil {
		secrets = s.SecretValues(ctx, r)
	}
	rd := NewRedactor(secrets)
	rd.Steps(p.Steps)
	agent := p.Header.Agent
	if agent == "" {
		agent = actor.Username
	}
	tr := &domain.Trajectory{ID: domain.NewID(), RepoID: r.ID, PRNumber: t.PR, RunNumber: t.Run, Agent: rd.String(agent),
		Client: rd.String(p.Header.Client), Model: rd.String(p.Header.Model), StartedAt: p.StartedAt, UploadedBy: actor.ID,
		Summary: Summarize(p.Steps), Bytes: len(raw), CreatedAt: s.Now().UTC(), Steps: p.Steps}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if t.PR > 0 {
			if i, err := q.IssueByNumber(ctx, r.ID, t.PR); err != nil || i == nil || i.Kind != "pr" {
				return domain.Err(domain.ErrNotFound, "pull.not_found", "pull request not found")
			}
		} else if run, err := q.RunByNumber(ctx, r.ID, t.Run); err != nil || run == nil {
			return domain.Err(domain.ErrNotFound, "run.not_found", "run not found")
		}
		if err := q.ReplaceTrajectory(ctx, tr); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "trajectory.attached", r.OwnerID, r.ID, actor.ID,
			map[string]any{"trajectory": tr.ID, "pr": t.PR, "run": t.Run, "agent": tr.Agent, "summary": tr.Summary}, s.Now())
	})
	if err != nil {
		return nil, err
	}
	return s.view(ctx, r, tr), nil
}

// Get returns the Trajectory on a PR or Run, hiding `thought` steps when the Repository setting says so.
func (s *Service) Get(ctx context.Context, r *domain.Repo, t Target) (*domain.Trajectory, error) {
	tr, err := s.Store.Q().TrajectoryFor(ctx, r.ID, t.PR, t.Run)
	if err != nil {
		return nil, err
	}
	if tr == nil {
		return nil, domain.Err(domain.ErrNotFound, RuleNotFound, "no Trajectory is attached")
	}
	return s.view(ctx, r, tr), nil
}

func (s *Service) view(ctx context.Context, r *domain.Repo, tr *domain.Trajectory) *domain.Trajectory {
	if s.ShowThoughts != nil && !s.ShowThoughts(ctx, r) {
		kept := tr.Steps[:0:0]
		for _, st := range tr.Steps {
			if st.Kind != "thought" {
				kept = append(kept, st)
			}
		}
		tr.Steps = kept
	}
	return tr
}

// Summary returns only the summary of a PR's Trajectory (for the header chip), or nil when none is attached.
func (s *Service) Summary(ctx context.Context, r *domain.Repo, pr int) (*domain.Trajectory, error) {
	tr, err := s.Store.Q().TrajectoryFor(ctx, r.ID, pr, 0)
	if err != nil || tr == nil {
		return nil, err
	}
	tr.Steps = nil
	return tr, nil
}
