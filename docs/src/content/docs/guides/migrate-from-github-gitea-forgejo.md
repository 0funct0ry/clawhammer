---
title: "Migrate from GitHub/Gitea/Forgejo"
---

Migration imports a Repository, and optionally its labels, milestones, Issues, Pull Requests, comments and reviews, from **GitHub** (including Enterprise), **Gitea**, **Forgejo** or any **plain Git URL**. It reads the remote with a token you provide and never writes to it.

## Walk-through

1. **New Migration** in the **+** menu (`/new/migrate`) or `clawhammer repo migrate`.
2. Pick the source, paste the URL and an access token (optional for public Repositories). **Check source** shows what the token can see and how many labels, milestones, Issues, Pull Requests and Releases would be imported, plus any warnings. Nothing is created yet.
3. Choose the owner and name, visibility, what to import and how to map authors, then **Start migration**.

```bash
clawhammer repo migrate https://github.com/acme/app --from github --token "$GITHUB_TOKEN" --preview
clawhammer repo migrate https://github.com/acme/app --from github --token "$GITHUB_TOKEN" \
  --owner acme --name app --private --items labels,milestones,issues,pulls,comments \
  --map octocat=daniel --yes --wait
clawhammer repo migrate status acme/app
clawhammer repo migrate cancel <migration-id> --delete-repo
```

Plain Git URLs import the history only. While a migration runs the new Repository is **private to you and site administrators** (other people get a 404) and shows an "being imported" banner.

## What gets imported

| Item | Notes |
|---|---|
| Git history | Branches and tags, with size limit `mirrors.max_fetch_size`. |
| Labels, milestones | Created first so Issues can refer to them. |
| Issues and Pull Requests | Original numbers, timestamps and states are kept; the Repository counter continues after the highest number. Pull Requests from forks keep their recorded head SHA and cannot be merged here. |
| Comments, reviews | Inline comments whose lines no longer exist are kept as ordinary comments, flagged outdated. Imported reviews never count towards branch protection. |
| Releases and assets | Notes, original timestamps and pre-release flags are kept, with the author (mapped, or ghost with provenance). Assets are downloaded into the blob store. A Release whose tag is not in the imported history becomes a **draft**; import never creates tags. A failed asset is a warning. |

Imported content is **silent**: it triggers no Events, notifications, Webhooks or Pipeline Runs. No `release.published` Event is emitted and no archives are built. Only `repo.created` and `migration.completed|failed` are emitted, and you get one `migration` notification when it ends.

## Authors

A remote author is credited to a local user only through an explicit **mapping** (`--map remote=local`, or the table in the wizard); clawhammer never matches by name. Everyone else becomes the reserved **ghost** user, and the original login is kept and shown as provenance on each Issue, comment and review. You can only map to users who are members of the target Organization (or yourself, for a personal Repository).

## Keep it as a mirror

**Keep it as a pull Mirror** (`--mirror`, with `--interval`) turns the finished Repository into a read-only pull Mirror of the source; see [Mirrors](/guides/mirrors/). Without it the Repository is an ordinary writable one.

## Resume, retry, cancel

The import is idempotent: each imported item is recorded, so **Retry** after a failure (rate limit, network error, restart) continues where it stopped without duplicates. **Cancel** stops it and drops the credential; with `--delete-repo` the half-imported Repository is removed too. Server restarts re-queue a running migration. A migration is abandoned after `migrations.max_duration`.

## The token

The token is stored as an encrypted Repository Secret that Pipelines cannot read, used only for this migration, and **deleted when it completes or is cancelled** (a failed one keeps it for seven days so Retry works, then a sweeper deletes it). It is never put in logs, Events, API responses or error text. Remote URLs go through the same private-address guard as Mirrors.

## Limits

`migrations.max_concurrent` (default 1) migrations run at once, each User may have `migrations.max_per_user` (3) active, and provider rate limits are respected with automatic back-off. Set `migrations.enabled = false` to turn the feature off.
