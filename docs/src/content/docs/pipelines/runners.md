---
title: "Runners"
---

A **Runner** claims Jobs from the scheduler and executes them. clawhammer ships an **embedded Runner**, which runs inside the server process, and **standalone Runners**: the same binary on another machine or in a container, registered with a token and speaking HTTP. Both talk to Docker or Podman over their API socket; an opt-in [shell executor](/pipelines/sandboxes/) runs Jobs directly on a host.

## Embedded Runner

It is on by default and never stops the server from starting: when no container runtime can be reached the Runner is `unavailable`, Jobs stay queued, and the Runs pages show *No container runtime reachable at …* with every path that was tried.

```toml
[runner.embedded]
enabled = true
concurrency = 1                  # Jobs at a time
executor = "docker"              # Docker or Podman
docker_host = ""                 # empty: auto-detect
labels = ["linux", "embedded"]   # plus the daemon's architecture (amd64, arm64)
cpus = 1                         # default per Job
memory = "768MiB"                # default per Job
max_cpus = 0                     # optional ceiling for what a Job may request
max_memory = ""
```

### Finding the container runtime

The host is the first that exists of: `runner.embedded.docker_host`, `$DOCKER_HOST`, `/var/run/docker.sock`, `$XDG_RUNTIME_DIR/podman/podman.sock`, `/run/podman/podman.sock`, `~/.docker/run/docker.sock` (Docker Desktop), `~/.colima/default/docker.sock`. Unix sockets and plain `tcp://host:port` work. **TLS endpoints are refused** with a clear error. The daemon must speak API 1.41 or newer (Docker 20.10, Podman 4) and run Linux containers. Images are pulled anonymously; private registries are not supported yet.

On Linux, give clawhammer access to the socket (for rootless Podman: `systemctl --user enable --now podman.socket`). When clawhammer itself runs in a container, mount the socket in; the source is uploaded through the Docker API, so no bind mounts of host paths are needed.

### Labels

A Job's `runner` list must be a subset of the Runner's labels. Labels only decide which Runner takes a Job; the **image is always per Job**. A Job nobody can take stays queued; after 30 seconds the Run page says why (`No Runner with labels [gpu]`).

### Troubleshooting

| Symptom | Check |
| --- | --- |
| *No container runtime reachable* | Is the daemon running? Does the user clawhammer runs as have access to the socket? Set `runner.embedded.docker_host`. |
| Job fails with *image not found* | The tag does not exist, or the registry needs credentials. |
| Job fails with *private registries are not supported yet* | Mirror the image to a public registry or pre-pull it on the host; images present locally are used (except `latest`). |
| Job fails with *Job images must contain /bin/sh* | Use an image with a POSIX shell. |
| Step exits 127 with `shell: bash` | The image has no `bash`; use `sh` or another image. |
| *infrastructure failure, retrying* | The runtime errored or the checkout failed; the Job is retried (`retry`, default 1). |

`GET /api/v1/runners` (site administrators) returns each Runner's status and detail. Leftover containers, networks and volumes labelled `dev.clawhammer.*` for this instance are removed at start and every ten minutes.

## Standalone Runners

A standalone Runner is `clawhammer runner start` on any machine that can reach the server over HTTP(S) and has Docker or Podman.

### Scopes

A Runner is registered at one scope and serves only the Jobs of that scope. There is no priority between scopes: whichever Runner claims first wins.

| Scope | Created by | Serves |
|---|---|---|
| site | a site administrator (Admin › Runners) | every Repository |
| owner | an Organization owner, or you for your account | the Repositories of that Owner |
| repository | a Repository admin | that Repository |

Fork pull request Runs run on the *base* Repository's eligible Runners.

### Before you register

A remote Runner clones the Repository from **`server.url`**. Set it to an address the Runner can reach (not `localhost` unless the Runner is on the same machine), for example `server.url = "https://git.example.com"`. Over plain HTTP the Secrets of each Job also travel to the Runner on that address.

A Runner states its own executor, `allow_shell`, concurrency, OS, architecture, labels and version with every poll, so edits to `runner.toml` take effect when you restart it.

### Registering

In the web UI choose **New Runner** (Repository, Organization or personal Runners settings, or Admin › Runners). It generates a **registration token**, shown once with a ready-to-paste command. A token works **once**, expires after 24 hours (`runner.registration_ttl`) and can be revoked in the token table.

```bash
clawhammer runner register --url https://git.example.com --token cwrt_… --name build-1 --labels gpu
clawhammer runner start
```

`register` exchanges the token for a Runner token and writes `runner.toml` (mode 0600) in `$XDG_CONFIG_HOME/clawhammer/` (or the path given with `--config`). It refuses to overwrite an existing file and never starts anything. It warns when `--url` is plain HTTP, because Secrets travel to the Runner in claim responses.

```toml title="runner.toml"
url          = "https://git.example.com"
runner_token = "cwr_…"        # keep this file private
id           = "…"
name         = "build-1"
labels       = ["gpu"]
# executor    = "docker"     # or "shell" (needs allow_shell = true)
# docker_host = ""
# allow_shell = false        # only ever set here: there is deliberately no flag
# concurrency = 1
# work_dir    = ""
```

### Labels, status and Jobs

Labels are **declared by the Runner**, not edited in the UI: the detected OS and architecture (`linux`, `amd64`), the labels in `runner.toml` and any `--labels` given to `start`. A Job's `runner` list must be a subset. The Runners list shows each Runner's status (**online**, **offline** after 60 seconds without polling, **unavailable** with the reason when Docker cannot be reached, **disabled**), labels, version, OS/arch, concurrency, current Jobs and last seen. Repository settings also list the inherited owner and site Runners, read-only.

The server enforces `concurrency`: a Runner never holds more claimed and running Jobs than that.

### Starting and stopping

`runner start` reconnects with a 1 s to 60 s backoff (with jitter) when the server is unreachable. The first SIGINT or SIGTERM stops claiming and cancels running Jobs; the server requeues them as infrastructure failures. A second signal exits at once. If the server rejects the Runner's token (it was removed), the Runner exits with an explanation.

**Disable** keeps a Runner and its token but it claims nothing. **Remove** deletes it: its token stops working immediately and its running Jobs go back to the queue. The embedded Runner can be disabled but not removed.

Run it as a service, for example with systemd:

```ini title="/etc/systemd/system/clawhammer-runner.service"
[Unit]
Description=clawhammer Runner
After=network-online.target docker.service

[Service]
User=runner
ExecStart=/usr/local/bin/clawhammer runner start --config /etc/clawhammer/runner.toml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

or launchd (`~/Library/LaunchAgents/dev.clawhammer.runner.plist`) with `ProgramArguments` = `clawhammer runner start`, `KeepAlive` and `RunAtLoad` set to `true`.

### Artifacts, caches and logs

A standalone Runner needs no storage credentials: logs, Artifacts and caches stream **through the server**, which checks that a Job only touches its own Artifact keys and its Repository's caches. Windows is supported for the Docker executor; the shell executor there needs `sh` or `bash` on `PATH` and is best-effort.

| Symptom | Check |
|---|---|
| `runner register` says the token is invalid | It was used, expired (24 h) or revoked; create a new one. |
| Runner shows *offline* | It has not polled for a minute: is `runner start` running and the server reachable? |
| Jobs stay queued | After 30 s the Run page names the cause: no online Runner, no Runner for this Repository's scope, missing labels or executor. |
| Runner exits: *the server rejected this Runner's token* | It was removed; register again. |
