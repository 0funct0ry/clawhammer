package policy

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Runaway guard thresholds (SPEC §14.4): three quota hits within an hour pause the Agent.
const (
	quotaHitsToPause = 3
	quotaHitsWindow  = time.Hour
)

// QuotaRow is one gauge on the Agent profile.
type QuotaRow struct {
	Name   string `json:"name"`
	Used   int    `json:"used"`
	Limit  int    `json:"limit"` // 0 = unlimited
	Window string `json:"window"`
}

// UseQuota consumes n units of the quota behind rule (quota.pushes or quota.api_calls) or returns a 429
// domain error. r may be nil (API calls are not tied to one Repository). Hitting a quota counts toward the
// runaway guard.
func (s *Service) UseQuota(ctx context.Context, r *domain.Repo, ag *domain.Agent, p domain.Policy, rule string, n int) error {
	now := s.Now()
	q := s.Store.Q()
	var limit int
	var used func(store.Usage) int
	var unit string
	var add store.Usage
	switch rule {
	case RuleQuotaPushes:
		limit, used, unit, add = p.Quota.PushesPerHour, func(u store.Usage) int { return u.Pushes }, "pushes per hour", store.Usage{Pushes: n}
	case RuleQuotaAPI:
		limit, used, unit, add = p.Quota.APICallsPerHour, func(u store.Usage) int { return u.APICalls }, "API calls per hour", store.Usage{APICalls: n}
	default:
		return nil
	}
	if limit > 0 {
		u, err := q.QuotaSince(ctx, ag.ID, now.Add(-time.Hour))
		if err != nil {
			return err
		}
		if used(u)+n > limit {
			s.hit(ctx, r, ag, rule, now)
			e := domain.Err(domain.ErrQuota, rule, fmt.Sprintf("Agent %q used its quota of %d %s.", ag.Slug, limit, unit))
			e.RetryAfter = quotaRetry
			if r != nil {
				s.Denied(ctx, r, ag, rule, rule, "", e.Msg)
			}
			return e
		}
	}
	return q.AddQuotaUsage(ctx, ag.ID, now.Truncate(quotaBucket), add)
}

// CheckOpenPRs enforces quota.open_prs when an Agent opens a Pull Request.
func (s *Service) CheckOpenPRs(ctx context.Context, r *domain.Repo, actorID string) error {
	return s.checkLive(ctx, r, actorID, RuleQuotaOpenPRs, func(p domain.Policy) int { return p.Quota.OpenPRs },
		func(ag *domain.Agent) (int, error) { return s.Store.Q().OpenPRsAuthoredBy(ctx, ag.ID) }, "open Pull Requests")
}

// CheckRunTrigger enforces pipeline.trigger, concurrent_runs and runner_minutes_per_day for an Agent's Run.
func (s *Service) CheckRunTrigger(ctx context.Context, r *domain.Repo, actorID, ref string) error {
	if err := s.Enforce(ctx, r, actorID, Request{Action: ActRunTrigger, Ref: ref}); err != nil {
		return err
	}
	if err := s.checkLive(ctx, r, actorID, RuleQuotaRuns, func(p domain.Policy) int { return p.Quota.ConcurrentRuns },
		func(ag *domain.Agent) (int, error) { return s.Store.Q().ActiveRunsTriggeredBy(ctx, ag.ID) }, "concurrent Runs"); err != nil {
		return err
	}
	return s.checkLive(ctx, r, actorID, RuleQuotaRunner, func(p domain.Policy) int { return p.Quota.RunnerMinutesPerDay },
		func(ag *domain.Agent) (int, error) {
			u, err := s.Store.Q().QuotaSince(ctx, ag.ID, s.Now().Add(-24*time.Hour))
			return u.RunnerSeconds / 60, err
		}, "Runner minutes per day")
}

// checkLive compares a live count with a limit; reaching the limit denies (the new item would exceed it).
func (s *Service) checkLive(ctx context.Context, r *domain.Repo, actorID, rule string, limit func(domain.Policy) int,
	count func(*domain.Agent) (int, error), unit string) error {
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
	lim := limit(p)
	if lim <= 0 {
		return nil
	}
	n, err := count(ag)
	if err != nil {
		return err
	}
	if n >= lim {
		s.hit(ctx, r, ag, rule, s.Now())
		e := domain.Err(domain.ErrQuota, rule, fmt.Sprintf("Agent %q is at its limit of %d %s.", ag.Slug, lim, unit))
		e.RetryAfter = quotaRetry
		s.Denied(ctx, r, ag, rule, rule, "", e.Msg)
		return e
	}
	return nil
}

// OpenPRCheck and the other Check* methods are used through narrow interfaces by the services.
// Gauges returns the Agent's quota consumption for the profile page and the explainer.
func (s *Service) Gauges(ctx context.Context, ag *domain.Agent, p domain.Policy) ([]QuotaRow, error) {
	q := s.Store.Q()
	now := s.Now()
	hour, err := q.QuotaSince(ctx, ag.ID, now.Add(-time.Hour))
	if err != nil {
		return nil, err
	}
	day, err := q.QuotaSince(ctx, ag.ID, now.Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	prs, _ := q.OpenPRsAuthoredBy(ctx, ag.ID)
	runs, _ := q.ActiveRunsTriggeredBy(ctx, ag.ID)
	return []QuotaRow{
		{"api_calls_per_hour", hour.APICalls, p.Quota.APICallsPerHour, "1h"},
		{"pushes_per_hour", hour.Pushes, p.Quota.PushesPerHour, "1h"},
		{"runner_minutes_per_day", day.RunnerSeconds / 60, p.Quota.RunnerMinutesPerDay, "24h"},
		{"concurrent_runs", runs, p.Quota.ConcurrentRuns, "now"},
		{"open_prs", prs, p.Quota.OpenPRs, "now"},
	}, nil
}

// hit records a quota hit and pauses the Agent after repeated ones.
func (s *Service) hit(ctx context.Context, r *domain.Repo, ag *domain.Agent, rule string, now time.Time) {
	n, err := s.Store.Q().RecordQuotaHit(ctx, ag.ID, rule, now, now.Add(-quotaHitsWindow))
	if err == nil && n >= quotaHitsToPause {
		repoID := ""
		if r != nil {
			repoID = r.ID
		}
		_ = s.Pause(ctx, ag, repoID, fmt.Sprintf("runaway guard: %d quota hits within an hour (last: %s)", n, rule))
	}
}

// Pause pauses an Agent for the runaway guard: the Agent is locked (423 agent.paused), an agent.paused Event is
// emitted, the audit log records it and the Sponsor is notified. Pausing an already paused Agent does nothing.
func (s *Service) Pause(ctx context.Context, ag *domain.Agent, repoID, reason string) error {
	q := s.Store.Q()
	cur, err := q.AgentByID(ctx, ag.ID)
	if err != nil || cur.PausedAt != nil {
		return err
	}
	now := s.Now()
	if err := q.SetAgentPaused(ctx, ag.ID, &now, reason); err != nil {
		return err
	}
	org := ""
	if ag.OwnerKind == domain.OwnerOrg {
		org = ag.OwnerID
	}
	_ = q.WriteAudit(ctx, store.AuditEntry{ActorID: ag.ID, OnBehalfOf: ag.SponsorID, Action: "agent.paused", Subject: ag.Slug, Rule: "runaway.guard", OrgID: org}, now)
	_ = q.InsertEvent(ctx, "agent.paused", ag.OwnerID, repoID, ag.ID, map[string]any{"agent": ag.Slug, "reason": reason, "by": "runaway-guard"}, now)
	_, err = q.UpsertNotification(ctx, &store.Notification{ID: domain.NewID(), PrincipalID: ag.SponsorID, RepoID: repoID, SubjectKind: "repo",
		SubjectID: ag.ID, SubjectRef: ag.Slug, Reason: "agent_paused", Title: fmt.Sprintf("Agent %s was paused: %s", ag.Slug, reason),
		URL: "/agents/" + ag.Slug, EventID: "agent-paused:" + ag.ID + ":" + now.Format(time.RFC3339), CreatedAt: now})
	return err
}

// Resume clears the runaway state after the Sponsor resumed the Agent.
func (s *Service) Resume(ctx context.Context, agentID string) error {
	return s.Store.Q().ResetRunaway(ctx, agentID)
}

// Fingerprint summarises why a Run failed: a stable hash of its findings' fingerprints ("" when there are none,
// in which case the conclusion alone identifies the failure).
func Fingerprint(conclusion string, failures []*store.FailureRow) string {
	fps := make([]string, 0, len(failures))
	for _, f := range failures {
		fps = append(fps, f.Fingerprint)
	}
	sort.Strings(fps)
	h := fnv.New64a()
	_, _ = h.Write([]byte(conclusion + "\x00" + strings.Join(fps, ",")))
	return fmt.Sprintf("%s:%x", conclusion, h.Sum64())
}

// Start consumes the Event bus until ctx ends, feeding Run completions to the runaway guard.
func (s *Service) Start(ctx context.Context, b *bus.Bus) {
	sub := b.Subscribe()
	go func() {
		defer func() { sub.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-sub.C:
				if !ok {
					if sub.Dropped() {
						sub = b.Subscribe()
						continue
					}
					return
				}
				if e.Type == "run.completed" {
					_ = s.OnRunCompleted(ctx, e)
				}
			}
		}
	}()
}

// OnRunCompleted accounts the Run's Runner time against its Agent and updates the failure streak; reaching
// runaway.same_failure_streak identical failures pauses the Agent.
func (s *Service) OnRunCompleted(ctx context.Context, e store.Event) error {
	ag, ok := s.AgentOf(ctx, e.ActorID)
	if !ok {
		return nil
	}
	var pl struct {
		Run        string `json:"run"`
		Conclusion string `json:"conclusion"`
	}
	_ = json.Unmarshal([]byte(e.Payload), &pl)
	q := s.Store.Q()
	run, err := q.RunByID(ctx, pl.Run)
	if err != nil {
		return nil
	}
	now := s.Now()
	secs := 0
	if jobs, err := q.JobsOfRun(ctx, run.ID); err == nil {
		for _, j := range jobs {
			if j.StartedAt != nil && j.CompletedAt != nil {
				secs += int(j.CompletedAt.Sub(*j.StartedAt).Seconds())
			}
		}
	}
	if secs > 0 {
		_ = q.AddQuotaUsage(ctx, ag.ID, now.Truncate(quotaBucket), store.Usage{RunnerSeconds: secs})
	}
	fp := ""
	if run.Conclusion == store.ConclFailure || run.Conclusion == store.ConclTimedOut {
		fails, _ := q.FailuresOfRun(ctx, run.ID)
		fp = Fingerprint(run.Conclusion, fails)
	}
	streak, err := q.RunawayStreak(ctx, ag.ID, fp, now)
	if err != nil {
		return err
	}
	repo, err := q.RepoByID(ctx, run.RepoID)
	if err != nil {
		return nil
	}
	p, err := s.Effective(ctx, repo.OwnerID, repo.ID, ag.Slug)
	if err != nil {
		return err
	}
	if fp != "" && p.Runaway.SameFailureStreak > 0 && streak >= p.Runaway.SameFailureStreak {
		return s.Pause(ctx, ag, repo.ID, fmt.Sprintf("runaway guard: the same failure happened %d Runs in a row", streak))
	}
	return nil
}

// APICall is the API and MCP middleware check for an Agent's call: a paused Agent is locked (423 agent.paused)
// and api_calls_per_hour is enforced (429 with Retry-After). Users pass. The policy applied is the Owner's:
// a call is not tied to one Repository.
func (s *Service) APICall(ctx context.Context, actorID string) error {
	if s == nil {
		return nil
	}
	ag, ok := s.AgentOf(ctx, actorID)
	if !ok {
		return nil
	}
	if ag.Paused {
		return domain.Err(domain.ErrLocked, RulePaused, fmt.Sprintf("Agent %q is paused; its Sponsor must resume it.", ag.Slug))
	}
	p, err := s.Effective(ctx, ag.OwnerID, "", ag.Slug)
	if err != nil {
		return err
	}
	return s.UseQuota(ctx, nil, ag, p, RuleQuotaAPI, 1)
}

// AgentQuota returns the gauges of an Agent under its Owner's policy.
func (s *Service) AgentQuota(ctx context.Context, ag *domain.Agent) ([]QuotaRow, string, error) {
	p, err := s.Effective(ctx, ag.OwnerID, "", ag.Slug)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.Gauges(ctx, ag, p)
	return rows, p.Tier, err
}

// Locked returns the 423 agent.paused error when actorID is a paused Agent (Git transports use it; they do not
// count against api_calls_per_hour).
func (s *Service) Locked(ctx context.Context, actorID string) error {
	if s == nil {
		return nil
	}
	if ag, ok := s.AgentOf(ctx, actorID); ok && ag.Paused {
		return domain.Err(domain.ErrLocked, RulePaused, fmt.Sprintf("Agent %q is paused; its Sponsor must resume it.", ag.Slug))
	}
	return nil
}
