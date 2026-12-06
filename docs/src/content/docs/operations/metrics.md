---
title: "Metrics"
---

clawhammer serves Prometheus metrics at `/metrics`, in the text exposition format. The exporter is part of the binary (no client library) and costs nothing when nobody scrapes it.

```toml
[metrics]
enabled = true     # default
token = ""         # set a bearer token to require "Authorization: Bearer <token>"
```

```yaml
# prometheus.yml
scrape_configs:
  - job_name: clawhammer
    authorization: { credentials: "<metrics.token>" }
    static_configs: [{ targets: ["git.example.com"] }]
```

Without a token the endpoint is open, so on a public address either set `metrics.token` or block `/metrics` at your reverse proxy.

## Health

- `/healthz` answers 200 while the process is up.
- `/readyz` answers 200 only when the database is reachable, migrations are current, the blob store is writable and the Repository directory is writable. Use it for load balancer checks.

## Series

| Series | Type | Labels |
|---|---|---|
| `clawhammer_http_requests_total` | counter | `group` (`api`, `git`, `mcp`, `web`, `ops`), `method`, `code` (`2xx`…) |
| `clawhammer_http_request_duration_seconds` | histogram | `group` |
| `clawhammer_git_operations_total` | counter | `kind` (`info-refs`, `upload-pack`, `receive-pack`) |
| `clawhammer_git_push_bytes_total` | counter | |
| `clawhammer_sse_connections` | gauge | |
| `clawhammer_runs`, `clawhammer_jobs` | gauge | `status` |
| `clawhammer_queue_depth` | gauge | Jobs waiting for a Runner |
| `clawhammer_job_wait_seconds` | gauge | age of the longest-waiting queued Job |
| `clawhammer_runners_online` | gauge | Runners with a heartbeat in the last 90 s |
| `clawhammer_webhook_deliveries` | gauge | `outcome` |
| `clawhammer_policy_denials` | gauge | `rule` |
| `clawhammer_leases_active` | gauge | present when agent features are on |
| `clawhammer_tasks_pending` | gauge | maintenance tasks queued or running |
| `clawhammer_db_*` | gauge / counter | connection pool: open, in use, idle, wait count and time |
| `go_goroutines`, `go_memstats_heap_alloc_bytes`, `go_memstats_sys_bytes`, `go_gc_cycles_total` | | Go runtime |

Gauges that count rows (`clawhammer_runs`, `clawhammer_jobs`, `clawhammer_webhook_deliveries`, `clawhammer_policy_denials`) are read from the database at each scrape. A series that has no rows yet is absent rather than zero.

## Footprint budget

CI measures the budget below nightly (`make bench`) and fails the build when a number goes over. The same command works on your own machine; set `BENCH_PUSH_MB=1024` for the full push test.

| Measure | Budget |
|---|---|
| Binary size (linux/amd64, stripped, with the UI) | ≤ 60 MB |
| Idle RSS, empty instance | ≤ 60 MB |
| RSS with 200 Repositories, 25 Users, 40 SSE clients | ≤ 350 MB |
| Cold start to ready (SQLite) | ≤ 1 s |
| Repository home page p95 (server time) | ≤ 80 ms |
| RSS growth while receiving a 1 GiB push | ≤ 200 MB above idle |
