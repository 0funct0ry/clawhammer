---
title: "Sandboxes"
---

A Job runs in a **Sandbox**: one container, one network and one volume created for that Job and removed when it ends, even after a cancel or a timeout.

## What is enforced

- A fresh bridge network per Job: Jobs cannot reach each other's containers.
- Not privileged, `no-new-privileges`, an init process, no Docker socket and no host mounts, no host network or PID namespace. The only mount is the Job's own volume at `/workspace`.
- At most 1024 processes, memory with no swap, and a CPU limit. Defaults are 1 CPU and 768 MiB; a Job's `resources` override them up to `runner.embedded.max_cpus` and `max_memory`, with a notice in the log when clamped.
- The source is checked out by clawhammer itself (no `git` is needed in the image) with a read-only token that is valid for one Repository, expires after an hour and is revoked when the Job ends. The remote URL stored in `.git/config` has no credentials.
- A Job timeout and a log size cap; Step timeouts stop the container.
- Fork pull requests do not run until a maintainer approves them.

## What is not enforced yet

- **Disk usage** of the volume and the image layers is not limited.
- Default Linux capabilities are kept so tools such as `apk add` work; dropping them is a later hardening step.
- Outgoing network access is open; there is no egress filtering.
- Private registries, services, caches and artifacts are not available. Keys in a Pipeline that use them are accepted and ignored, with a line at the top of the Job log.
- Containers share the host kernel: Docker is a hardening layer, not a security boundary against a determined attacker. Do not run untrusted Pipelines on a host with sensitive data.

## The shell executor

The shell executor is **not a Sandbox**. It runs a Job's Steps as `sh -c` directly on the Runner's host, as the OS user that started the Runner, with that user's filesystem and network. Use it only on machines you would trust with the Repository's code and its Secrets (for example a macOS build box).

It is **off by default** and enabled per Runner in configuration, never in a Pipeline:

```toml
[runner.embedded]       # or runner.toml for a standalone Runner
executor    = "docker"  # container Jobs, plus shell Jobs when allow_shell is true
allow_shell = true
```

`executor = "shell"` makes a shell-only Runner (it takes no container Jobs) and requires `allow_shell = true`; otherwise startup fails with `executor "shell" requires allow_shell = true`. A Job opts in with `executor: shell`.

What it does for safety:

- **Clean environment.** Steps see only `PATH`, `LANG`, `TMPDIR`, a per-Job `HOME`, the Pipeline, Job and Step `env` and the `CLAWHAMMER_*` variables (`CLAWHAMMER_WORKSPACE` is the real path). The Runner's own environment, which may hold tokens, is never inherited.
- **Never for fork pull requests**, even approved ones: the Job fails with *shell executor is not allowed for fork pull requests*.
- Each Step runs in its own **process group**; cancel and timeout send SIGTERM, then SIGKILL after 5 seconds.
- The Job's work directory is created per Job and **deleted afterwards**; cache and Artifact paths must be inside it. `image` and `resources` are ignored, and `services` are not available.
- The first line of every shell Job's log is a red warning naming the OS user.

Because the shell executor offers no isolation, a malicious Pipeline can read anything its OS user can read. Do not enable it on shared machines.
