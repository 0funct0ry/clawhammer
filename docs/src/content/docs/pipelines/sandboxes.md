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
