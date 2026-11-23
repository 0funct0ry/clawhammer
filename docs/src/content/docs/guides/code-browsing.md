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


## Repository header, stars and watching

Every Repository page starts with the header band: owner/name, visibility, topics, website and the time of the last push. **Watch** chooses how much you hear about (*Participating*, *All activity*, *Ignore* or *Custom*; choosing the current mode again stops watching), **Star** bookmarks the Repository (your starred Repositories are listed by `GET /api/v1/user/starred`), and **Fork** is disabled until forking ships.

```bash
clawhammer repo star acme/demo
clawhammer repo watch acme/demo --mode all
clawhammer repo watch acme/demo --mode none
```

The **About** card on the Code page has a gear that opens *Edit repository details* (description, website, topics; admin only). The **Languages** bar is computed from file extensions of the default branch and cached per commit.

## Downloads

The **Code ▾** button offers the clone URLs plus **Download ZIP** and **Download TAR.GZ** of the current branch, tag or commit. They are produced by the built-in archive writer, `GET /api/v1/repos/{owner}/{repo}/archive/{ref}.zip` or `.tar.gz`; every entry sits under `<repo>-<ref>/`.

## Commit history search

The commit list takes a branch or tag, a search box (message, author or SHA), an Author filter and pages with *Newer* / *Older*. The API accepts `q`, `author`, `since` and `until` (YYYY-MM-DD) on `GET /api/v1/repos/{owner}/{repo}/commits`.

## Branches

The Branches page lists the default branch, then Overview / Active / Stale branches with how far each is behind and ahead of it. Branches can be created, renamed and deleted from the page or the CLI; protection rules apply (a branch matched by a rule with *block deletion* cannot be deleted, and the default branch can be neither deleted nor renamed). A deleted branch can be restored for 30 days. Open Pull Requests follow a renamed branch.

```bash
clawhammer branch create acme/demo feature/login --from main
clawhammer branch rename acme/demo feature/login --to feature/sign-in
clawhammer branch delete acme/demo feature/sign-in
clawhammer branch restore acme/demo feature/sign-in
```

## Activity

*Activity* shows the Pulse of the default branch for a day, week, month or year: Pull Requests merged and opened, Issues opened and closed, a summary sentence, commits per day, Contributors and Code frequency (`GET /api/v1/repos/{owner}/{repo}/activity?period=`).
