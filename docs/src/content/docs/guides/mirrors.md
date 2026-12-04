---
title: "Mirrors"
---

A **Mirror** keeps a Repository in step with another Git remote. A **pull Mirror** follows a remote (the Repository is read-only here); a **push Mirror** copies this Repository to another remote. Everything runs inside the clawhammer binary: there is no `git` or `ssh` program involved.

## Pull Mirrors

Add one in **Settings › Mirrors**, or from the CLI:

```bash
clawhammer repo mirror add https://github.com/acme/app.git --repo me/app --token "$GITHUB_TOKEN" --interval 8h
```

- The Repository must be **empty** (no commits, Issues or Pull Requests).
- Branches and tags are fetched with force and pruned: a branch deleted on the remote disappears here. `refs/pull/*` is never mirrored.
- The first sync takes the remote `HEAD` as the default branch and later changes of the remote default branch are followed.
- While it is a pull Mirror the Repository is **read-only**: pushes, web edits, branch and Release changes and new Pull Requests answer `repo.mirror_readonly`.
- Every moved ref becomes a normal `push` Event (from the system, not a User), so the activity feed, Webhooks and the code index see it.
- **Convert** (Settings › Mirrors, or `clawhammer repo mirror convert <id> --repo me/app --yes`) stops following the remote, makes the Repository writable and keeps all data. Removing a pull Mirror does the same.

**Metadata sync.** A pull Mirror of a GitHub, Gitea or Forgejo Repository can set `sync_metadata`: after each fetch, labels, Milestones, Issues, Pull Requests, comments and reviews are refreshed from the provider's API, reading only what changed since the last pass. The rows are the same read-only imported rows a migration creates (silent: no Events, notifications or Runs). Pull request heads are not fetched, so imported Pull Requests keep the commit ids recorded by the provider. A plain Git remote or a push Mirror answers `mirror.metadata_unavailable`.

**Pipelines on Mirror pushes.** A pull Mirror with `trigger_pipelines` starts Pipelines for the refs it moves, with the system as actor. Without the option no Run starts. Runs triggered by a Mirror never receive Secrets (they get a notice instead).

## Push Mirrors

```bash
clawhammer repo mirror add https://git.example.com/me/app.git --repo me/app --direction push --token "$TOKEN" --prune --yes
```

A push Mirror writes to the remote, so creating one needs an explicit confirmation (`--yes`, or the checkbox in the dialog). You can add up to five per Repository. Every branch and tag is pushed with force. With **prune** the remote branches and tags this Repository does not have are deleted; it is off by default. A push Mirror cannot target the source of the Repository's own pull Mirror (`mirror.push_to_source`).

By default a push Mirror syncs about 30 seconds after the last push to the Repository (so a burst of pushes is one sync) and on its interval.

### Over SSH

Give an `ssh://` URL and clawhammer generates an **Ed25519 key** for the Mirror. The private key is stored as an encrypted Repository Secret that Pipelines cannot read; the public key is shown once. Add it to the remote as a **deploy key with write access**.

The remote's SSH host key is **pinned on first use**. If it later changes, syncs fail with a host-key error rather than connecting; after checking why, press **Trust new key** (`clawhammer repo mirror retrust <id> --repo me/app --yes`) to pin the next key.

## Schedule, failures and "Sync now"

- The interval is at least `mirrors.min_interval` (10 minutes by default); `0` means manual (and push-driven for push Mirrors).
- After a failure the next attempt waits `min(interval or 24 h, 5 min × 2^failures)`. The **third** consecutive failure sends a `mirror_failed` notification to the Repository's administrators; the first failure emits a `mirror.failed` Event and recovery a `mirror.synced` Event. An unchanged sync emits nothing.
- **Sync now** (`clawhammer repo mirror sync <id> --repo me/app`) ignores any backoff.
- At most `mirrors.max_concurrent` syncs run at once, and one per remote host. A sync that was running when the server stopped is abandoned and rescheduled.
- A pull sync that would grow the Repository past `mirrors.max_fetch_size` fails with a clear message.

## Network safety

Remote URLs are checked against the private-address guard when you save them and again on every connection (the guard pins the resolved address, so DNS cannot be switched afterwards). Loopback, private and link-local addresses are refused with `remote.url.private` unless `migrations.allow_private` is set in the config file (it logs a warning at start-up). URLs must not contain credentials: use the token field. Tokens and keys never appear in logs, Events, API responses or error messages.

## Permissions and API

Managing Mirrors needs **admin** access to the Repository (and the `repo:admin` token scope). See the REST API reference for `/repos/{owner}/{name}/mirrors` and, for site administrators, `GET /admin/mirrors` (Admin › Mirrors lists every Mirror, failing ones first).
