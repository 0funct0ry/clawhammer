package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

const nightlyYAML = "version: 1\nname: nightly\non:\n  schedule:\n    - cron: '0 2 * * *'\n      timezone: UTC\njobs:\n  a:\n    steps:\n      - run: echo hi\n"
const nightlyTOML = "version = 1\nname = 'nightly'\n[[on.schedule]]\ncron = '0 2 * * *'\ntimezone = 'UTC'\n[jobs.a]\n[[jobs.a.steps]]\nrun = 'echo hi'\n"

// updateFile overwrites an existing file (the contents API needs its current blob sha).
func updateFile(t *testing.T, e *env, base, path, content, ck, csrf string) {
	t.Helper()
	sha := e.do("GET", base+"/contents/"+path, nil, ck, "").json()["sha"].(string)
	putFile(t, e, base, path, content, sha, "", ck, csrf)
}

func schedEnv(t *testing.T, file, content string) (*env, string, string, string, *store.Q, string) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, file, content, "", "", ck, csrf)
	q := e.dep.Store.Q()
	repo, err := q.RepoByPath(context.Background(), "sarah", "site")
	if err != nil {
		t.Fatal(err)
	}
	return e, base, ck, csrf, q, repo.ID
}

func TestScheduleRegistrationFiringCoalescingAndIdempotency(t *testing.T) {
	for name, c := range map[string][2]string{"yaml": {".clawhammer/pipelines/nightly.yaml", nightlyYAML}, "toml": {".clawhammer/pipelines/nightly.toml", nightlyTOML}} {
		t.Run(name, func(t *testing.T) {
			e, base, ck, _, q, repoID := schedEnv(t, c[0], c[1])
			ctx := context.Background()
			rows, _ := q.SchedulesOfRepo(ctx, repoID)
			if len(rows) != 1 || rows[0].Stem != "nightly" || rows[0].Cron != "0 2 * * *" || rows[0].NextAt == nil || !rows[0].NextAt.After(time.Now()) {
				t.Fatalf("registered rows: %+v", rows)
			}
			due := *rows[0].NextAt
			// the Triggers tab data: entry with next fire time
			l := e.do("GET", base+"/pipelines/nightly/schedules", nil, ck, "").json()["schedules"].([]any)
			if len(l) != 1 || l[0].(map[string]any)["cron"] != "0 2 * * *" || l[0].(map[string]any)["branch"] != "main" {
				t.Fatalf("%v", l)
			}

			// three days late: ONE Run (missed ticks are coalesced), then next_at moves to the future
			clock := due.Add(72 * time.Hour)
			e.dep.Scheduler.Now = func() time.Time { return clock }
			fired, err := e.dep.Scheduler.Tick(ctx)
			if err != nil || fired != 1 {
				t.Fatalf("fired=%d err=%v", fired, err)
			}
			runs, _ := q.ListRuns(ctx, store.RunFilter{RepoID: repoID})
			if len(runs) != 1 || runs[0].Trigger != "schedule" || runs[0].Title != "Scheduled run" || runs[0].TriggerActorID != "" || runs[0].Ref != "refs/heads/main" {
				t.Fatalf("%+v", runs)
			}
			if !strings.Contains(runs[0].SpecSnapshot, `"ActorKind":"system"`) || !strings.Contains(runs[0].SpecSnapshot, `"Actor":"schedule"`) {
				t.Fatalf("git.actor and git.actor_kind: %s", runs[0].SpecSnapshot)
			}
			after, _ := q.ScheduleByEntry(ctx, repoID, "nightly", 0)
			if !after.NextAt.After(clock) || after.LastRunID != runs[0].ID {
				t.Fatalf("next_at must advance past now: %+v", after)
			}
			if fired, _ := e.dep.Scheduler.Tick(ctx); fired != 0 {
				t.Fatal("not due again")
			}

			// a restart between firing and advancing must not fire twice: put the same due time back
			if err := q.AdvanceSchedule(ctx, after.ID, due, nil, ""); err != nil {
				t.Fatal(err)
			}
			if fired, _ := e.dep.Scheduler.Tick(ctx); fired != 0 {
				t.Fatal("the idempotency key sched:<id>:<due> must prevent a second Run")
			}
			if runs, _ := q.ListRuns(ctx, store.RunFilter{RepoID: repoID}); len(runs) != 1 {
				t.Fatalf("%d runs", len(runs))
			}
		})
	}
}

func TestRunNowFiresAScheduleOnlyPipelineWithoutTouchingNextAt(t *testing.T) {
	e, base, ck, csrf, q, repoID := schedEnv(t, ".clawhammer/pipelines/nightly.yaml", nightlyYAML)
	ctx := context.Background()
	before, _ := q.ScheduleByEntry(ctx, repoID, "nightly", 0)
	// the Pipeline has no `manual` trigger, so the regular dispatch refuses it...
	if w := e.do("POST", base+"/pipelines/nightly/runs", map[string]any{}, ck, csrf); w.Code != 422 || !strings.Contains(w.Body.String(), "pipeline.not_manual") {
		t.Fatalf("dispatch: %d %s", w.Code, w.Body.String())
	}
	// ...but Run now starts the schedule entry
	w := e.do("POST", base+"/pipelines/nightly/schedules/0/run", nil, ck, csrf)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	run := w.json()
	if run["trigger"] != "schedule" || run["title"] != "Scheduled run (manual)" || run["actor_id"] == "" {
		t.Fatalf("%v", run)
	}
	after, _ := q.ScheduleByEntry(ctx, repoID, "nightly", 0)
	if !after.NextAt.Equal(*before.NextAt) || after.LastRunID == "" {
		t.Fatalf("Run now must not touch next_at: %+v vs %+v", before, after)
	}
	l := e.do("GET", base+"/pipelines/nightly/schedules", nil, ck, "").json()["schedules"].([]any)
	if l[0].(map[string]any)["last_run_number"] != float64(1) {
		t.Fatalf("%v", l)
	}
	// a second click is a second Run (manual firings are not idempotent)
	if w := e.do("POST", base+"/pipelines/nightly/schedules/0/run", nil, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", base+"/pipelines/nightly/schedules/7/run", nil, ck, csrf); w.Code != 404 {
		t.Fatalf("unknown entry: %d", w.Code)
	}
	if w := e.do("POST", base+"/pipelines/nightly/schedules/0/run", nil, "", ""); w.Code == 201 {
		t.Fatal("anonymous callers cannot Run now")
	}
}

func TestSchedulesSkippedForInvalidArchivedAndRemoved(t *testing.T) {
	e, base, ck, csrf, q, repoID := schedEnv(t, ".clawhammer/pipelines/nightly.yaml", nightlyYAML)
	ctx := context.Background()
	row, _ := q.ScheduleByEntry(ctx, repoID, "nightly", 0)
	e.dep.Scheduler.Now = func() time.Time { return row.NextAt.Add(time.Hour) }

	// the entry is removed from the file: its row goes away
	updateFile(t, e, base, ".clawhammer/pipelines/nightly.yaml", "version: 1\nname: nightly\njobs:\n  a:\n    steps:\n      - run: echo hi\n", ck, csrf)
	if rows, _ := q.SchedulesOfRepo(ctx, repoID); len(rows) != 0 {
		t.Fatalf("removed entries lose their row: %+v", rows)
	}
	// restore it, then break the file: the row is kept but nothing fires (next_at advances)
	updateFile(t, e, base, ".clawhammer/pipelines/nightly.yaml", nightlyYAML, ck, csrf)
	row, _ = q.ScheduleByEntry(ctx, repoID, "nightly", 0)
	e.dep.Scheduler.Now = func() time.Time { return row.NextAt.Add(time.Hour) }
	putFile(t, e, base, ".clawhammer/pipelines/other.yaml", "version: 1\njobs: [", "", "", ck, csrf) // an unrelated broken file leaves the row alone
	if rows, _ := q.SchedulesOfRepo(ctx, repoID); len(rows) != 1 {
		t.Fatal("rows of valid Pipelines survive a broken sibling")
	}
	// archive the repository: due entries fire nothing but still advance
	if w := e.do("POST", base+"/archive", map[string]any{}, ck, csrf); w.Code >= 300 {
		repo, _ := q.RepoByPath(ctx, "sarah", "site")
		repo.IsArchived = true
		if _, err := e.dep.Store.DB.ExecContext(ctx, `UPDATE repos SET is_archived = 1 WHERE id = ?`, repo.ID); err != nil {
			t.Fatal(err)
		}
	}
	fired, err := e.dep.Scheduler.Tick(ctx)
	if err != nil || fired != 0 {
		t.Fatalf("archived: fired=%d err=%v", fired, err)
	}
	if runs, _ := q.ListRuns(ctx, store.RunFilter{RepoID: repoID}); len(runs) != 0 {
		t.Fatal("an archived Repository fires nothing")
	}
	after, _ := q.ScheduleByEntry(ctx, repoID, "nightly", 0)
	if !after.NextAt.After(row.NextAt.Add(time.Hour)) {
		t.Fatalf("next_at must advance even when nothing fires: %v", after.NextAt)
	}
}
