---
title: "Forks, templates, archive and transfer"
---

## Fork

`POST /api/v1/repos/{owner}/{repo}/fork` (or `clawhammer repo fork -R owner/repo [-t owner] [-n name]`) copies a Repository into your account or an Organization you can create Repositories in. You need read access to the parent. The fork has the parent's visibility, shares no objects with it, and copies branches and tags only (no Issues, Pull Requests, grants, protection rules or webhooks). There is one fork per owner per parent. `GET .../forks` lists the forks you can see.

A Pull Request can come from a fork: pass `head_repo` (`owner/name`) with `head` when you create it. The head must be a fork of the base Repository or share its parent. The base keeps its own copy of the commits under `refs/pull/<n>/head` and merges from there. If the fork is deleted the Pull Request stays open but cannot be merged.

## Templates

A Repository admin switches **Template Repository** on (`PUT .../template {"template": true}`). Creating a Repository with `template: "owner/name"` copies the template's default-branch files (including `.clawhammer/pipelines/*`) into one initial commit and copies its labels. Issues, Pull Requests, other branches, tags, Secrets, Runs and webhooks are not copied.

## Archive

`PUT .../archived {"archived": true}` or `clawhammer repo archive|unarchive -R owner/repo` makes a Repository read-only everywhere: pushes over HTTP and SSH, web edits, Issues, Pull Requests and merges are refused with `access.archived`.

## Delete and restore

Deleting is a soft delete: the Repository disappears but its name stays reserved. A site administrator can restore it within 7 days (`POST /api/v1/admin/repos/{id}/restore`; deleted ones are listed at `GET /api/v1/admin/repos-deleted`). After that an hourly task purges it and detaches its forks.

## Rename and transfer

Renaming keeps the old name redirecting for 90 days. Transferring files a request (`POST .../transfer {"owner": "...", "name": "..."}`) that the target accepts (`.../transfer/accept`), rejects (`.../transfer/reject`) or the requester cancels (`DELETE .../transfer`); requests expire after 7 days, and a site administrator can pass `force` to move at once. Git over HTTP follows redirects from an old path (301 for the advertisement, 308 for pushes and fetches); SSH keeps working and prints a warning with the new path while the redirect is live.

## Web editing

`GET|PUT|DELETE /api/v1/repos/{owner}/{repo}/contents/{path}` read, create, update, rename (`from_path`) and delete one file; `POST .../contents` uploads many files as multipart (`files`, `paths`, `message`, `branch`, `new_branch`, `overwrite`). Commit to a branch directly, or give `new_branch` to start one and open a Pull Request. Protection rules apply: a branch that requires Pull Requests or signed commits refuses direct web commits, and the `GET` response includes a `preview` with `direct_allowed` and the rule. A stale `sha` is a 409. Paths containing `..` or `.git`, and files over the size limits, are refused.

## In the web UI

- **Fork** opens `/{owner}/{repo}/fork` (owner picker, name, "Copy the default branch only"). A fork shows "forked from …" in its header. On the Compare page, **Open a Pull Request from a fork** picks a fork and branch and sets `head_repo`.
- **Use this template** (on template Repositories) opens `/new/repo?template=owner/name`; the template field replaces the README option.
- **Archive**, **Transfer** (a request the target accepts at `/-/transfers`, with a "Transfer to X pending" banner for admins) and **Delete** are in Settings › Repository › Danger zone; deleted Repositories are restored from Site administration › Repositories.
- **Add file ▾** (New file, Upload files) is on the code view; the pencil and trash icons are on a file. The commit dialog offers a direct commit (disabled with the rule when the branch is protected) or a new branch with a Pull Request. Editing `CODEOWNERS` flags unknown owners as you type (`POST …/codeowners/check`).
- Limits are configurable: `repo.retention_days`, `web.max_edit_bytes`, `web.max_upload_bytes` and `web.max_upload_total_bytes`.
