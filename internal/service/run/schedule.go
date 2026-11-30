package run

import (
	"context"
	"fmt"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/pipeline/cron"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Scheduler fires the registered `on.schedule` entries (M14 §8).
type Scheduler struct {
	Starter *Starter
	Store   *store.Store
	Now     func() time.Time
	// Every is the tick interval (default 30 s).
	Every time.Duration
	Log   interface{ Error(msg string, args ...any) }
}

func (sc *Scheduler) now() time.Time {
	if sc.Now != nil {
		return sc.Now()
	}
	return time.Now()
}

// Start ticks until ctx ends.
func (sc *Scheduler) Start(ctx context.Context) {
	every := sc.Every
	if every <= 0 {
		every = 30 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if _, err := sc.Tick(ctx); err != nil && sc.Log != nil {
			sc.Log.Error("schedule tick failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func skipAudit(ctx context.Context, q *store.Q, repo *domain.Repo, row *store.ScheduleRow, reason string, now time.Time) {
	_ = q.WriteAudit(ctx, store.AuditEntry{Action: "schedule.skipped", Subject: fmt.Sprintf("%s/%s %s[%d]: %s", repo.Owner, repo.Name, row.Stem, row.EntryIndex, reason)}, now)
}

// Tick fires every due entry once. Missed ticks are coalesced: an entry that is hours overdue fires
// one Run and then waits for its next regular time (never backfilled). The idempotency key
// `sched:<id>:<due unix>` keeps a restart between firing and advancing from firing twice.
func (sc *Scheduler) Tick(ctx context.Context) (fired int, err error) {
	now := sc.now()
	q := sc.Store.Q()
	due, err := q.DueSchedules(ctx, now, 100)
	if err != nil {
		return 0, err
	}
	for _, row := range due {
		spec, perr := cron.Parse(row.Cron)
		loc, lerr := cron.Location(row.Timezone)
		var next time.Time
		if perr == nil && lerr == nil {
			next = spec.Next(now.In(loc)).UTC()
		}
		repo, rerr := q.RepoByID(ctx, row.RepoID)
		var runID string
		var firedAt *time.Time
		switch {
		case rerr != nil || repo.IsArchived:
			// archived or deleted: nothing fires, next_at advances
		default:
			if f, ferr := q.RepoFeaturesFor(ctx, repo.ID); ferr != nil || !f.Pipelines {
				break
			}
			branch := row.Branch
			if branch == "" {
				branch = repo.DefaultBranch
			}
			key := fmt.Sprintf("sched:%s:%d", row.ID, row.NextAt.Unix())
			run, serr := sc.Starter.Start(ctx, StartRequest{Repo: repo, Stem: row.Stem, Ref: branch, Kind: plan.KindSchedule, Trigger: "schedule", EventID: key,
				Actor: "schedule", ActorKind: "system", Title: "Scheduled run", ScheduleIndex: row.EntryIndex})
			switch {
			case serr == nil:
				fired++
				runID, firedAt = run.ID, &now
			case serr == ErrDuplicate:
				// already fired before a restart: just advance
			default:
				skipAudit(ctx, q, repo, row, serr.Error(), now)
			}
		}
		if err := q.AdvanceSchedule(ctx, row.ID, next, firedAt, runID); err != nil {
			return fired, err
		}
	}
	return fired, nil
}

// RunNow fires one entry immediately for actor (the User who clicked "Run now"). It does not touch
// next_at and bypasses `pipeline.not_manual`: the entry itself is the trigger.
func (sc *Scheduler) RunNow(ctx context.Context, repo *domain.Repo, stem string, idx int, actor *store.UserRow) (*store.Run, error) {
	q := sc.Store.Q()
	row, err := q.ScheduleByEntry(ctx, repo.ID, stem, idx)
	if err != nil {
		return nil, err
	}
	branch := row.Branch
	if branch == "" {
		branch = repo.DefaultBranch
	}
	now := sc.now()
	run, err := sc.Starter.Start(ctx, StartRequest{Repo: repo, Stem: stem, Ref: branch, Kind: plan.KindSchedule, Trigger: "schedule",
		EventID: fmt.Sprintf("sched-now:%s:%d", row.ID, now.UnixNano()), ActorID: actor.ID, Actor: actor.Username, ActorKind: "user",
		Title: "Scheduled run (manual)", ScheduleIndex: idx})
	if err != nil {
		return nil, err
	}
	_ = q.SetScheduleRun(ctx, row.ID, now, run.ID)
	return run, nil
}
