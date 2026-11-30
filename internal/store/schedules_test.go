package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestScheduleSyncPreservesNextAtAndPrunes(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		q, now := s.Q(), time.Now().UTC().Truncate(time.Second)
		uid := domain.NewID()
		_ = q.CreateUser(ctx, uid, "daniel", "Daniel", "d@x.io", "h", true, now)
		r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
		_ = q.CreateRepo(ctx, r, now)
		n1, n2 := now.Add(time.Hour), now.Add(2*time.Hour)
		want := []*ScheduleRow{
			{Stem: "nightly", EntryIndex: 0, Cron: "0 2 * * *", Timezone: "UTC", NextAt: &n1},
			{Stem: "nightly", EntryIndex: 1, Cron: "0 3 * * *", Timezone: "UTC", NextAt: &n2},
		}
		if err := q.SyncSchedules(ctx, r.ID, []string{"nightly"}, want); err != nil {
			t.Fatal(err)
		}
		a, _ := q.ScheduleByEntry(ctx, r.ID, "nightly", 0)
		if a.NextAt == nil || !a.NextAt.Equal(n1) {
			t.Fatalf("%+v", a)
		}
		// resync with the same entry 0 and a new computed next_at: the old next_at is preserved; entry 1 is gone
		later := now.Add(48 * time.Hour)
		again := []*ScheduleRow{{Stem: "nightly", EntryIndex: 0, Cron: "0 2 * * *", Timezone: "UTC", NextAt: &later}}
		if err := q.SyncSchedules(ctx, r.ID, []string{"nightly"}, again); err != nil {
			t.Fatal(err)
		}
		b, _ := q.ScheduleByEntry(ctx, r.ID, "nightly", 0)
		if b.ID != a.ID || !b.NextAt.Equal(n1) {
			t.Fatalf("unchanged entry must keep id and next_at: %+v", b)
		}
		if _, err := q.ScheduleByEntry(ctx, r.ID, "nightly", 1); err == nil {
			t.Fatal("removed entry must be deleted")
		}
		// changing the cron recomputes next_at
		changed := []*ScheduleRow{{Stem: "nightly", EntryIndex: 0, Cron: "0 4 * * *", Timezone: "UTC", NextAt: &later}}
		_ = q.SyncSchedules(ctx, r.ID, []string{"nightly"}, changed)
		c, _ := q.ScheduleByEntry(ctx, r.ID, "nightly", 0)
		if c.Cron != "0 4 * * *" || !c.NextAt.Equal(later) {
			t.Fatalf("%+v", c)
		}
		// other stems are untouched by a sync of "nightly"; DeleteSchedulesExcept prunes vanished Pipelines
		_ = q.SyncSchedules(ctx, r.ID, []string{"weekly"}, []*ScheduleRow{{Stem: "weekly", EntryIndex: 0, Cron: "0 0 * * 0", Timezone: "UTC", NextAt: &n1}})
		_ = q.SyncSchedules(ctx, r.ID, []string{"nightly"}, nil)
		if l, _ := q.SchedulesOfRepo(ctx, r.ID); len(l) != 1 || l[0].Stem != "weekly" {
			t.Fatalf("%+v", l)
		}
		_ = q.DeleteSchedulesExcept(ctx, r.ID, []string{"other"})
		if l, _ := q.SchedulesOfRepo(ctx, r.ID); len(l) != 0 {
			t.Fatal("vanished Pipelines lose their rows")
		}
		// due / advance
		_ = q.SyncSchedules(ctx, r.ID, []string{"p"}, []*ScheduleRow{{Stem: "p", EntryIndex: 0, Cron: "* * * * *", Timezone: "UTC", NextAt: &now}})
		due, _ := q.DueSchedules(ctx, now.Add(time.Second), 10)
		if len(due) != 1 {
			t.Fatal("due")
		}
		_ = q.AdvanceSchedule(ctx, due[0].ID, now.Add(time.Hour), &now, "run1")
		if d, _ := q.DueSchedules(ctx, now.Add(time.Second), 10); len(d) != 0 {
			t.Fatal("advanced entries are not due")
		}
		e, _ := q.ScheduleByEntry(ctx, r.ID, "p", 0)
		if e.LastRunID != "run1" || e.LastFiredAt == nil {
			t.Fatalf("%+v", e)
		}
		_ = q.SetScheduleRun(ctx, e.ID, now, "run2")
		e2, _ := q.ScheduleByEntry(ctx, r.ID, "p", 0)
		if e2.LastRunID != "run2" || !e2.NextAt.Equal(now.Add(time.Hour)) {
			t.Fatal("Run now must not touch next_at")
		}
	})
}
