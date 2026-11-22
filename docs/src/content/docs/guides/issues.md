---
title: Issues and search
description: Track work with Issues, labels, Milestones and reactions, and find anything with the search syntax. Available in the web UI, the REST API and the CLI.
---

Issues share one number sequence per Repository with Pull Requests, so `#12` is unambiguous. Anyone who can read a Repository can open an Issue and comment; labels, assignees, Milestones and closing other people's Issues need **write** access.

## Create and triage

- **Web:** Repository › Issues › **New Issue** (or press `c`). Pick a template, add labels, write Markdown with `@name` and `#N` completion and a server-rendered Preview.
- **CLI:** `clawhammer issue create -R owner/repo -t "Retry is flaky" -l bug`.
- **Templates:** put Markdown files in `.clawhammer/issue_templates/` on the default branch. Optional front matter sets `name`, `about`, `labels` and `assignees`.

New Repositories start with a default label set (`bug`, `enhancement`, `documentation`, `question`, `good first issue`, `help wanted`, `duplicate`, `wontfix`).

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
```

All list and view commands accept `--json` and `--jq`.
