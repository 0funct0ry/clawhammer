---
title: Issues and search
description: Track work with Issues, labels, Milestones and reactions, and find anything with the search syntax. Available in the web UI, the REST API and the CLI.
---

Issues share one number sequence per Repository with Pull Requests, so `#12` is unambiguous. Anyone who can read a Repository can open an Issue and comment; labels, assignees, Milestones and closing other people's Issues need **write** access.

## Create and triage

- **Web:** Repository › Issues › **New Issue** (or press `c`) opens the full page `/{owner}/{repo}/issues/new`: pick a template (Blank issue or one from `.clawhammer/ISSUE_TEMPLATE/`), write a title and Markdown with `@name` and `#N` completion and a server-rendered Preview, and choose assignees, labels and a Milestone from the sidebar before creating. `?title=` and `?body=` pre-fill the form (this is how *Reference in new issue* works).
- **CLI:** `clawhammer issue create -R owner/repo -t "Retry is flaky" -l bug`.
- **Templates:** put Markdown files in `.clawhammer/ISSUE_TEMPLATE/` on the default branch (the older `.clawhammer/issue_templates/` is still read). Optional front matter sets `name`, `about`, `labels` and `assignees`.

New Repositories start with a default label set (`bug`, `enhancement`, `documentation`, `question`, `good first issue`, `help wanted`, `duplicate`, `wontfix`).

## The list: filters and bulk changes

The toolbar has the Open/Closed group with counts, a query box that keeps the [search syntax](#search-syntax), **Labels**, **Milestones** and **New Issue**. A filter bar below it has dropdowns for Label, Milestone, Author, Assignee and Sort; each rewrites the query. Tick rows (or press `x`, or use *Select all*) and the filter bar becomes the bulk bar: **Close**, **Reopen**, **Label**, **Assign** and **Milestone** apply to every selected item through `PATCH /repos/{o}/{r}/issues`. Each item is permission-checked on its own, so a mixed selection updates what you may change and reports the rest. Pages are numbered (30 per page).

## Labels and Milestones

`/{owner}/{repo}/labels` lists labels with their open counts, and creates, edits and deletes them (colour swatches or a hex value; deleting asks you to type the name). `/{owner}/{repo}/milestones` shows Open/Closed Milestones with progress bars and due dates, with create, edit, close/reopen and delete.

## The Issue page

The sidebar follows Gitea's order: **Assignees**, **Labels**, **Milestone** and **Development**, each with a gear that opens a searchable picker, then **Notifications** (Subscribe / Unsubscribe) and the participants. Under it, for people with the right: **Lock conversation** (optionally with a reason: off-topic, too heated, resolved, spam; only people with write access can then comment), **Pin issue** (at most three per Repository), **Transfer issue** (to another Repository you can write to; it gets a new number there and loses its Milestone, labels with the same name are kept) and **Delete issue** (admin access; type the Issue name to confirm). Comments show a role badge (Author, Owner, Agent) and a ⋯ menu with Edit, Copy link, Quote reply, Reference in new issue and Delete. The comment box has **Close Issue** beside **Comment**.

## Closing

Close with a reason: `completed`, `not_planned` or `duplicate`. A commit that reaches the **default branch** with `Fixes #N`, `Closes #N` or `Resolves #N` in its message closes the Issue as completed and records the commit on its timeline. Pushes to other branches never close anything.

## Search syntax

| Term | Meaning |
|---|---|
| `retry timeout` | words that must all appear in the title, body or a comment |
| `"retry logic"` | an exact phrase |
| `is:open`, `is:closed` | state |
| `is:issue`, `is:pr` | kind |
| `label:bug` (repeatable) | label, case-insensitive |
| `assignee:@me`, `assignee:scout` | assignee |
| `author:daniel` | author |
| `milestone:"v1.2"` | Milestone |
| `sort:updated`, `sort:created`, `sort:comments` | ordering (also `-asc`) |
| `lease:held`, `plan:proposed` | accepted now, match nothing until Leases and Plans exist |

Search uses SQLite FTS5 or PostgreSQL `tsvector`, so it needs no extra service.

## Keyboard

`g i` Issues, `/` search, `c` new Issue, `j`/`k` move, `o` open, `x` select, `e` edit title, `r` reply, `⌘Enter` submit.

## CLI

```bash
clawhammer issue list -R owner/repo -s open -l bug -S retry
clawhammer issue view 12 -R owner/repo
clawhammer issue comment 12 -R owner/repo -b "On it"
clawhammer issue close 12 -R owner/repo -r not_planned -C "Out of scope"
clawhammer issue lock 12 -R owner/repo -r resolved   # --unlock to undo
clawhammer issue pin 12 -R owner/repo                 # --unpin to undo
clawhammer issue transfer 12 -R owner/repo --to owner/other --yes
clawhammer issue delete 12 -R owner/repo --yes
```

All list and view commands accept `--json` and `--jq`.

## REST

| Route | |
|---|---|
| `PATCH /repos/{o}/{r}/issues` | bulk update: `numbers` (1–100) plus `state`, `state_reason`, `add_labels`, `remove_labels`, `assignees` (added) and `milestone`. Returns `results[]` with `number`, `ok` and, when refused, `rule` and `message`. |
| `PUT` / `DELETE /repos/{o}/{r}/issues/{n}/lock` | lock (optional `reason`) / unlock. Needs write access. |
| `PUT` / `DELETE /repos/{o}/{r}/issues/{n}/pin` | pin / unpin (`issue.pin_limit` after three). |
| `POST /repos/{o}/{r}/issues/{n}/transfer` | `{"to": "owner/name"}`; write access on both Repositories. |
| `DELETE /repos/{o}/{r}/issues/{n}` | delete (admin access; Issues only). |
| `GET` / `PUT` / `DELETE /repos/{o}/{r}/issues/{n}/subscription` | `subscribed` and `participants`; PUT subscribes, DELETE mutes. By default the author, commenters and assignees follow the thread. |

`GET /repos/{o}/{r}/labels` includes `open_issues` per label. Rule codes: `bulk.size`, `issue.lock_reason`, `issue.pin_kind`, `issue.pin_limit`, `issue.transfer_same`, `issue.transfer_denied`, `issue.transfer_kind`, `issue.delete_kind`, `issue.delete_denied`.
