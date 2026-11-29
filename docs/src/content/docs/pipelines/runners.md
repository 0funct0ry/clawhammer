---
title: "Runners"
---

A **Runner** claims Jobs from the scheduler and executes them. This release ships the **embedded Runner**: it runs inside the clawhammer process and talks to Docker or Podman over their API socket. A standalone Runner process, registration tokens and the shell executor arrive in a later release.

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
