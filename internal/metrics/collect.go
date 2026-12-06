package metrics

import (
	"context"
	"runtime"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

// Deps are the live sources the scrape-time collectors read.
type Deps struct {
	Store     *store.Store
	SSEActive func() int64 // may be nil
	Agents    bool         // Lease series exist only when Agent features are on
	Now       func() time.Time
}

// RegisterCollectors adds the database, queue, Runner, webhook, policy, Lease, DB pool and Go runtime series
// of SPEC §20.2 to r. A collector that fails to query skips its series for that scrape.
func RegisterCollectors(r *Registry, d Deps) {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	r.Collect(func(s *Scrape) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		q := d.Store.Q()
		group := func(name, help, label string, rows []store.StatusCount, err error) {
			if err != nil {
				return
			}
			for _, c := range rows {
				s.Gauge(name, help, float64(c.N), label, c.Label)
			}
		}
		runs, err := q.RunStatusCounts(ctx)
		group("clawhammer_runs", "Runs by status.", "status", runs, err)
		jobs, err := q.JobStatusCounts(ctx)
		group("clawhammer_jobs", "Jobs by status.", "status", jobs, err)
		queued := int64(0)
		for _, c := range jobs {
			if c.Label == "queued" {
				queued = c.N
			}
		}
		if err == nil {
			s.Gauge("clawhammer_queue_depth", "Jobs waiting for a Runner.", float64(queued))
			wait := 0.0
			if t, e := q.OldestQueuedJob(ctx); e == nil && !t.IsZero() {
				wait = now().Sub(t).Seconds()
			}
			s.Gauge("clawhammer_job_wait_seconds", "Age of the longest-waiting queued Job.", wait)
		}
		if n, err := q.RunnersSeenSince(ctx, now().Add(-90*time.Second)); err == nil {
			s.Gauge("clawhammer_runners_online", "Runners with a heartbeat in the last 90 seconds.", float64(n))
		}
		wh, err := q.WebhookDeliveryCounts(ctx)
		group("clawhammer_webhook_deliveries", "Webhook deliveries by outcome.", "outcome", wh, err)
		pd, err := q.PolicyDenialCounts(ctx)
		group("clawhammer_policy_denials", "Denied actions by rule.", "rule", pd, err)
		if d.Agents {
			if n, err := q.ActiveLeaseCount(ctx, now()); err == nil {
				s.Gauge("clawhammer_leases_active", "Leases currently held.", float64(n))
			}
		}
		if n, err := q.TaskQueueDepth(ctx); err == nil {
			s.Gauge("clawhammer_tasks_pending", "Maintenance tasks queued or running.", float64(n))
		}
		if d.SSEActive != nil {
			s.Gauge("clawhammer_sse_connections", "Open server-sent-event connections.", float64(d.SSEActive()))
		}
		st := d.Store.DB.Stats()
		s.Gauge("clawhammer_db_open_connections", "Open database connections.", float64(st.OpenConnections))
		s.Gauge("clawhammer_db_in_use_connections", "Database connections in use.", float64(st.InUse))
		s.Gauge("clawhammer_db_idle_connections", "Idle database connections.", float64(st.Idle))
		s.Counter("clawhammer_db_wait_count_total", "Connections waited for.", float64(st.WaitCount))
		s.Counter("clawhammer_db_wait_seconds_total", "Time blocked waiting for a connection.", st.WaitDuration.Seconds())

		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		s.Gauge("go_goroutines", "Number of goroutines.", float64(runtime.NumGoroutine()))
		s.Gauge("go_memstats_heap_alloc_bytes", "Heap bytes in use.", float64(m.HeapAlloc))
		s.Gauge("go_memstats_sys_bytes", "Bytes obtained from the OS.", float64(m.Sys))
		s.Counter("go_gc_cycles_total", "Completed GC cycles.", float64(m.NumGC))
	})
}
