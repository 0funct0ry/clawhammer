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
