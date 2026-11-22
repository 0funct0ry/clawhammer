---
title: Browsing code
description: Tree, file, blame, history, commit, compare, branches and tags, entirely from the built-in Git engine.
---

Every Repository page is rendered from the built-in Git engine: no `git` binary runs on the server.

| Page | URL |
|---|---|
| Directory and README | `/{owner}/{repo}` and `/{owner}/{repo}/tree/{ref}/{path}` |
| File | `/{owner}/{repo}/blob/{ref}/{path}#L10-L20` |
| Blame | `/{owner}/{repo}/blame/{ref}/{path}` |
| History | `/{owner}/{repo}/commits/{ref}` |
| Commit | `/{owner}/{repo}/commit/{sha}` |
| Compare | `/{owner}/{repo}/compare/{base}...{head}` |
| Branches, tags | `/{owner}/{repo}/branches`, `/{owner}/{repo}/tags` |
| Raw bytes | `/{owner}/{repo}/raw/{ref}/{path}` |

`{ref}` is a branch, tag or full commit SHA; refs may contain slashes.

## Keyboard

`t` finds a file, `w` switches branch or tag, `j`/`k`/`o` move through lists, `[` and `]` move between files in a diff, `g c` goes to code.

## Rendering

Files up to 1 MiB and 20,000 lines are highlighted on the server; larger files are shown as plain text. Markdown is sanitised, relative links and images resolve against the current ref, and `@name` and full commit SHAs become links. An `AGENTS.md` at the root (or nearest directory) shows as the Agent context card whether or not agent features are on.

Diffs over 3,000 changed lines or 300 files load one file at a time.

## Raw files

`/raw/` serves files with `X-Content-Type-Options: nosniff` and a sandboxing Content-Security-Policy. Text is served as `text/plain`, images inline, and SVG, HTML and binaries as attachments.

## CLI

```bash
clawhammer repo view alice/atlas-api          # description, default branch, last push
clawhammer repo view alice/atlas-api --web    # prints the browser URL
```

## REST

All endpoints are under `/api/v1/repos/{owner}/{name}/`: `tree/{ref}/{path}`, `blob/{ref}/{path}`, `blame/{ref}/{path}`, `files/{ref}`, `commits?ref=&path=&cursor=&limit=`, `commits/{sha}`, `compare/{base}...{head}`, `refs/branches`, `refs/tags`. Append `?path=` to a commit or compare request for one file's hunks and `ignore_ws=1` to ignore whitespace. Responses carry an `ETag`; errors are problem+json with rules such as `repo.ref_not_found` and `repo.path_not_found`.
