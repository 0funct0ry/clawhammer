---
title: "Site administration"
---

Site administrators see **Site administration** in the avatar menu (`/admin`). Everything here is also available through the REST API under `/api/v1/admin` and is recorded in the audit log.

| Section | What it does |
|---|---|
| **Dashboard** | Counts of Users, Organizations, Repositories, Issues and Pull Requests; memory, queue depth, goroutines, database and uptime; buttons for the maintenance operations. |
| **Tasks and queues** | Recent background tasks with status and result. **Cancel** a queued or running task, **Retry** a failed or cancelled one. |
| **Users, Invites, Organizations, Repositories** | Create, disable and promote Users; invite links; browse and delete (or restore) Repositories. |
| **Runners, Mirrors** | Every Runner and every Mirror on the instance. |
| **Storage** | Repository disk use, orphaned directories, Artifact usage with **Purge expired**, and the ten largest Repositories. |
| **Site settings** | Registration (open, invite only, closed), who may create Organizations (every User or administrators only) and the agents switch. Registration and Organization creation apply immediately; the agents switch is saved and applies at the next start. |
| **Configuration** | The effective configuration, read-only, with secrets hidden. |
| **Audit log** | Filter by actor, action, decision and rule. **Export NDJSON** and **Export CSV** download the whole filtered log. |

## Maintenance operations

Each operation runs as a background task, on demand from the Dashboard and, for `repo.gc`, on a schedule:

| Task | Does |
|---|---|
| `repo.gc` | Consolidates packs when a Repository has many loose objects or packs, removes unreachable objects older than `git.prune_grace`, packs refs and removes stale quarantine directories. Runs every `git.gc_interval`. Packs and objects younger than the grace period are never deleted, so a push in flight is safe. |
| `commit_index.backfill` | Fills the commit index for Repositories created before it existed or imported by migration. |
| `storage.sweep` | Removes repository directories no Repository row points at. |
| `artifacts.purge` | Deletes expired Artifacts and stale cache entries now instead of at the daily sweep. |
| `auth.sweep` | Removes expired sessions. |
| `ssh.resync` | Checks that every SSH key has a fingerprint. |

## Command line

| Command | Does |
|---|---|
| `clawhammer admin repo check <owner>/<repo>` | Verifies object hashes, ref targets and connectivity (an in-tree `fsck`); exits non-zero on any problem. |
| `clawhammer admin rotate-master-key` | Re-encrypts all Secrets under a new `master.key` (stop the server first). |
| `clawhammer dump` / `clawhammer restore` | See [Backup & restore](/operations/backup-restore/). |
