---
title: "REST API"
---

This page lists endpoints added so far; the full reference is written in a later milestone. All paths are under `/api/v1`.

## Search

| Endpoint | Description |
| --- | --- |
| `GET /search/issues?q=&cursor=&limit=` | Issues across every Repository you can read. Query syntax as in Repository search (`is:open`, `label:`, `author:@me`, `assignee:@me`, quoted phrases). |
| `GET /search/pulls?q=&cursor=&limit=` | Pull Requests across every Repository you can read. Same syntax; `is:pr` is implied. Returns `issues`, `open_count`, `closed_count` and `next_cursor`. |

| `GET /search/milestones?q=&state=&sort=&cursor=&limit=` | Milestones across every Repository you can read. `state` is `open` or `closed`; `sort` is `closest`, `furthest`, `most` or `least`. Returns `milestones`, `open_count`, `closed_count` and `next_cursor`. |

Anonymous requests see only public Repositories; `@me` matches nothing when signed out.

## Explore and feed

| Endpoint | Description |
| --- | --- |
| `GET /explore/repos?q=&sort=&cursor=&limit=` | Repositories you can read. `sort` is `updated`, `newest` or `alpha`. |
| `GET /explore/users?q=&sort=&cursor=&limit=` | Users. `sort` is `name` or `newest`. |
| `GET /explore/orgs?q=&sort=&cursor=&limit=` | Organizations with public `repo_count` and `member_count`. |
| `GET /feed?context=&cursor=&limit=` | Signed in only. Recent activity (pushes, Issues and Pull Requests opened, closed or merged, reviews, new Repositories) in Repositories you can read. `context` is `me` (default) or an Organization slug. |

## Organizations

| Endpoint | Description |
| --- | --- |
| `PATCH /orgs/{org}` | Owners. `display_name`, `description`, `website` (`http://` or `https://`, up to 200 characters), `location` (up to 100) and `member_create`. |
| `PUT /orgs/{org}/avatar` | Owners. The request body is the image itself (PNG, JPEG or GIF, up to 512 KB). `DELETE` removes it. `GET /avatars/{org}` serves it; `has_avatar` on the Organization says whether one exists. |
| `GET /orgs/{org}/audit-log?page=&per=` | Owners. Audit entries of the Organization and its Repositories (settings, rename, members, Teams, avatar, Repository deletion), newest first. |
| `GET /repos/{owner}/{name}/labels` | For an Organization Repository this also lists the Organization's labels, marked `inherited`. Applying one to an Issue creates the Repository's own copy. |

## Repository

`GET /repos/{owner}/{name}/features` and `PUT` (admins) switch Issues, Pull Requests, Releases and Pipelines. While a switch is off, every `/issues` and `/pulls` route of the Repository answers `404` with rule `feature.disabled` (the Pull Request template and settings routes stay reachable). `GET /users/{user}/contributions` counts commits too: a commit counts for a User whose primary or verified email matches the commit author.

`GET /repos/{owner}/{name}` returns `repo`, `clone` and `counts`:

```json
{ "counts": { "open_issues": 3, "open_pulls": 1, "releases": 0 } }
```

`releases` is always `0` until Releases arrive (M17). Diff line `kind` values are the strings `" "`, `"+"` and `"-"`.

## Pipelines

| Endpoint | Description |
| --- | --- |
| `GET /schema/pipeline.json` | The Pipeline JSON Schema. Anonymous; `ETag`, cached for an hour. |
| `POST /pipelines/validate` | Body `{files:[{path, content}]}` (at most 16 files, 256 KiB each, 1 MiB total). Signed-in only and rate limited. Returns `{files:[{path, ok, errors[], warnings[]}]}`; each finding has `severity`, `code`, `pointer`, `line`, `col`, `message` and `hint`. A pure function: nothing is stored. |
| `GET /repos/{o}/{r}/pipelines?ref=` | The Repository's Pipelines: from the index for the default branch, validated on the fly for another ref. 404 `feature.disabled` when the Pipelines feature is off. |
| `GET /repos/{o}/{r}/pipelines/{stem}?ref=` | One Pipeline: `source`, `model`, `graph` (Job nodes with `depth` and edges), `errors`, `warnings`, `triggers`. |
| `POST /repos/{o}/{r}/pipelines/{stem}/plan` | Simulates an event: body `{event, ref, inputs, changed_paths, pr}`; returns the planned Job instances with state, skip reasons, check names and deferred fields. Signed-in only; `?ref=` picks the branch to read the Pipeline from. `input.*` problems are 422. |
| `GET /repos/{o}/{r}/commits/{sha}/statuses` | The latest status per context and a rolled-up `state`. Pipeline validation writes `clawhammer/pipelines` (failure) when a pushed commit has invalid Pipelines. |

Commit list and commit detail documents carry the rolled-up `status` (`success`, `pending` or `failure`; absent when there is none).

## Runs

| Endpoint | Description |
| --- | --- |
| `GET /repos/{o}/{r}/runs` | Runs of a Repository, newest first. Filters `pipeline`, `status` (`queued`, `running`), `conclusion`, `trigger`, `actor`, `pr`, `ref`; `limit` (default 30, at most 300) and `before` (a Run number). Also returns `runner_notice` (set while no container runtime is reachable) and `can_write`. 404 `feature.disabled` when Pipelines are off. |
| `GET /runs` | The same across every Repository you can read; signed-in only; `before` is a Run id. |
| `GET /repos/{o}/{r}/runs/{n}` | One Run with its Jobs and Steps, the frozen Pipeline `source`, `queued_reason` and, for Jobs queued over 30 seconds with no suitable Runner, a `hint`. |
| `POST /repos/{o}/{r}/pipelines/{stem}/runs` | Starts a Pipeline manually: `{ref, inputs}`; needs write. 422 `pipeline.not_manual`, `pipeline.invalid`, `ref.not_found`, `input.required`, `input.unknown`, `trigger.input.invalid`; 409 `repo.archived`. |
| `POST /repos/{o}/{r}/runs/{n}/cancel`, `…/rerun` (`{failed_only}`), `…/approve` | Needs write. Cancelling or re-running at the wrong time is a 409. |
| `GET /jobs/{id}` | A Job with its Steps, attempt, log counters and `logs_expired`. |
| `GET /jobs/{id}/logs` | JSON page (`after`, `limit`, `attempt`) or, with `follow=1`, a Server-Sent Events stream (`Last-Event-ID` resumes). |
| `GET /jobs/{id}/logs.txt` | Plain text; `ansi=1` keeps colours. |
| `GET /repos/{o}/{r}/pulls/{n}/checks` | The newest Run of each Pipeline on the head commit plus the state of every required check. |
| `GET /runners` | Site administrators: the registered Runners and their status. |

Pull request documents carry `pull.check_state` (the rolled-up status of the head commit), commit documents in a pull request and branch rows carry `status`, and merge box requirements may carry a `link` to the Job.
