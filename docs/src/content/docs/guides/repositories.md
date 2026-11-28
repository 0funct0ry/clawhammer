---
title: "Repositories"
---

A Repository belongs to an Owner. Until Organizations arrive, that is your personal account (`/<username>`).

## Create one

In the web UI choose **New Repository** in the top bar, or use the CLI:

```bash
clawhammer auth login --host localhost:7420          # paste a Personal Access Token
clawhammer repo create atlas-api --readme --private  # or --public
clawhammer repo list
clawhammer repo view boss/atlas-api
```

A Repository can start empty, or with a README, a `.gitignore` template (`go`, `java`, `node`, `python`, `rust`), a license (`mit`, `unlicense`) and an `AGENTS.md` stub. `internal` visibility needs an Organization and is refused for now.

## Clone and push over HTTP

clawhammer serves Git itself; there is no `git` binary on the server. Use a [Personal Access Token](/guides/personal-access-tokens/) as the password:

```bash
git clone http://localhost:7420/boss/atlas-api.git
# username: anything   password: cwh_pat_...
```

Or clone without Git installed:

```bash
clawhammer repo clone boss/atlas-api
```

- Public Repositories can be cloned anonymously. Private ones answer `401` with a credentials challenge, so they look the same as missing ones to anonymous callers.
- Pushing needs the `repo:write` scope; cloning needs `repo:read`. A token may be restricted to specific Repositories.
- Smart HTTP only (no dumb HTTP). Fetch also speaks protocol v2, which `git clone --depth` relies on.

## How a push is checked

Every push goes through one in-process pipeline: the pack is streamed into a quarantine directory inside the Repository while the `git.max_push_size`, `git.max_objects` and `git.max_object_size` limits are enforced, every new ref tip is checked for missing objects, and only then do the objects move into the Repository and the refs update. A refused push leaves nothing behind. There are no Git hooks.

Refusals look like this on the client:

```
remote: ✗ push refused by clawhammer
remote:   rule:    pack.missing_object
remote:   detail:  missing object: 9fceb02…
```

## Turning features off

Settings › Repository has switches for Issues, Pull Requests, Releases and Pipelines. A switched-off feature disappears from the header tabs and its REST routes answer `404` (`feature.disabled`). The data is kept: switch the feature back on and it returns.
