---
title: "Configuration"
---

Precedence: **flags > environment > config file > defaults**. Environment variables use the `CLAWHAMMER_` prefix and `__` for nesting, for example `CLAWHAMMER_DATABASE__URL`. The config file is the first of `--config`, `./clawhammer.toml`, `$XDG_CONFIG_HOME/clawhammer/clawhammer.toml` (`~/.config/clawhammer/clawhammer.toml` when `XDG_CONFIG_HOME` is unset or relative) and `/etc/clawhammer/clawhammer.toml` that exists; files are never merged, and the data directory is never searched, so `data_dir` can be set in the file. The default `data_dir` is `$XDG_DATA_HOME/clawhammer` when `XDG_DATA_HOME` is an absolute path, otherwise `~/.local/share/clawhammer`. **Unknown keys are an error.**

```toml
[server]
url        = "http://localhost:7420"      # public base URL used in links
listen     = "127.0.0.1:7420"
data_dir   = "~/.local/share/clawhammer"  # or $XDG_DATA_HOME/clawhammer when XDG_DATA_HOME is set
trusted_proxies = []                      # proxies whose X-Forwarded-For is trusted
banner     = "compact"                    # startup banner on stderr: compact | full | off (--banner-style, --no-banner; skipped when log.format = json)

[database]
url        = ""                           # default sqlite://<data>/clawhammer.db, or postgres://user:pass@host/db
max_open   = 8

[auth]
registration = "invite"                   # "open" | "invite" | "closed"
session_ttl  = "720h"
password_min = 10

[repo]
retention_days = 7                        # how long a deleted Repository can be restored before it is purged

[web]
max_edit_bytes         = "1MiB"           # largest file the web editor opens or saves
max_upload_bytes       = "50MiB"          # per file in an upload (never above git.max_object_size)
max_upload_total_bytes = "100MiB"         # per upload request

[http]
max_sse = 200                             # concurrent Server-Sent Events streams (live logs and /events)

[releases]
max_asset_size         = "2GiB"           # largest single Release asset; larger uploads answer 413
max_assets_per_release = 100

[archives]
max_size        = "1GiB"                  # largest source archive that is built; larger ones answer 413
max_concurrent  = 2                       # archive builds at once (others wait, then answer 503 Retry-After: 5)
cache_retention = "30d"                   # unused cached archives are deleted after this long (Release tags stay pinned)

[events]
retention         = "7d"                  # how long Events stay replayable (Last-Event-ID); older replays answer 410
max_per_principal = 10                    # concurrent /events streams per User

[webhooks]
allow_private      = false                # let Webhooks target loopback/private addresses (config file only; logs a warning)
max_concurrency    = 4                    # deliveries in flight at once (one per Webhook)
delivery_retention = "30d"                # delivery log retention

[migrations]
enabled        = true                     # allow migrations from GitHub, Gitea, Forgejo and plain Git
max_concurrent = 1                        # migrations running at once
max_per_user   = 3                        # queued or running migrations per User
max_duration   = "24h"                    # a migration running longer is abandoned
allow_private  = false                    # let migrations AND Mirrors reach loopback/private addresses (config file only; logs a warning)

[mirrors]
max_concurrent = 2                        # Mirror syncs at once (one per remote host)
max_fetch_size = "2GiB"                   # a pull sync or migration larger than this fails
min_interval   = "600s"                   # shortest allowed sync interval

[notifications]
done_retention = "90d"                    # delete notifications marked done after this long

[runner.embedded]
enabled     = true
concurrency = 1                           # Jobs at a time
executor    = "docker"                    # "docker" (Docker or Podman) or "shell" (needs allow_shell)
allow_shell = false                       # let Jobs with `executor: shell` run on this host, without a Sandbox
docker_host = ""                          # empty: $DOCKER_HOST, then the well-known sockets
labels      = ["linux", "embedded"]       # plus the architecture reported by the daemon
cpus        = 1                           # default limits per Job
memory      = "768MiB"
max_cpus    = 0                           # optional ceilings for Job `resources`
max_memory  = ""
service_memory = "512MiB"                 # limit per service container

[runner]
registration_ttl = "24h"                  # lifetime of a standalone Runner registration token

[pipelines]
default_image     = "alpine:3.20"
job_timeout       = "60m"
log_retention     = "30d"
max_log_bytes     = "64MiB"
max_file_bytes    = "256KiB"
max_queued_runs   = 100                   # unfinished Runs per Repository; more are created cancelled
max_refs_per_push = 3                     # refs of one push that start Runs
artifact_retention = "14d"
max_artifact_bytes = "1GiB"               # one Artifact (compressed)
artifact_quota     = "2GiB"               # per Repository, unexpired Artifacts
max_cache_bytes    = "1GiB"
cache_quota        = "2GiB"               # per Repository, least recently used evicted
cache_retention    = "7d"                 # unused cache entries
service_wait       = "120s"               # readiness wait per service
max_hook_body      = "1MiB"               # webhook trigger body

[storage]
kind = "fs"                               # "fs" (<data>/blobs) or "s3"; see Operations › Storage
[storage.s3]                              # endpoint, bucket, region, access_key, secret_key, path_style, prefix, redirect_downloads

[log]
level  = "info"                           # debug | info | warn | error
format = "text"                           # text | json
```

```toml
[git]
gc_interval = "24h"   # how often the repo.gc maintenance task runs on every Repository; "0" turns the schedule off
prune_grace = "336h"  # unreachable objects and superseded packs younger than this are never deleted

[metrics]
enabled = true        # serve /metrics (see Operations > Metrics)
token   = ""          # bearer token required to read /metrics when set
```

Registration, Organization creation and the agents switch can also be changed at runtime from **Site administration > Site settings**; a value saved there overrides the file for `auth.registration` and `agents.enabled`.

The remaining sections of the reference (`[agents]`) are accepted and validated now; each takes effect in the milestone that introduces its feature.

Binding to a non-loopback address with `auth.registration = "open"`, or without an `https://` `server.url`, prints a warning at start.

## `[mcp]`

The embedded MCP server ([guide](/guides/mcp/)).

| Key | Default | Meaning |
|---|---|---|
| `mcp.enabled` | `true` | Serve MCP at `mcp.path`; when off the path answers 404 |
| `mcp.path` | `/mcp` | Endpoint path |
| `mcp.read_only` | `false` | Hide every tool that changes anything |
| `mcp.toolsets` | all | Tool groups to expose: `identity`, `repos`, `issues`, `pulls`, `cicd`, `releases` |
| `mcp.max_sessions` | `200` | Concurrent sessions (20 per principal) |
| `mcp.session_idle_timeout` | `30m` | Idle sessions end |
| `mcp.call_timeout` | `60s` | Per-call timeout |
| `mcp.max_output_bytes` | `65536` | Hard cap of one tool result |
| `mcp.rate_limit_per_minute` | `300` | Per token |
| `mcp.allowed_origins` | `[]` | Extra browser origins allowed besides `server.url` |
