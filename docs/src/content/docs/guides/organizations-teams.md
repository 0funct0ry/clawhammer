---
title: "Organizations, Teams and access"
---

An **Organization** is an Owner of Repositories shared by several Users. Users, Organizations and Agents share one name space, so `/{name}` is never ambiguous. Anyone can create an Organization (unless a site admin sets `orgs.creation = "admins"`); the creator becomes an `owner`.

## Roles

| Level | Grants |
|---|---|
| Organization `owner` | Admin on every Repository in it; manages members, Teams and settings. An Organization always keeps at least one owner. |
| Organization `member` | Sees the Organization, its Teams and members. No implicit access to `private` Repositories. May create Repositories while *Members can create Repositories* is on. |
| Repository `admin` / `write` / `read` | Given directly (a **collaborator**) or through a **Team**. |

On a personal account the User owns every Repository and can add collaborators. Teams exist only in Organizations.

## Visibility

- `public`: anyone, including anonymous clients.
- `internal`: any signed-in User of the instance. Agents are not included unless granted.
- `private`: owners, direct grants and Team grants only.

Changing visibility asks for confirmation (Repository settings › General).

## Effective permission

One function decides every request, over web, REST, Git over HTTP and Git over SSH: the **highest** of the visibility floor, your direct grant, the grants of your Teams and ownership. A token's scopes (and optional Repository restriction) can only narrow it, an archived Repository refuses writes, and deploy keys act only on their own Repository.

## Rename and transfer

Renaming a User, an Organization or a Repository, and transferring a Repository to another Owner, keep the old name redirecting for 90 days in the web UI, the API and Git clone URLs. Transfers clear the previous grants.

## CLI

```bash
clawhammer org create northwind --name "Northwind Labs"
clawhammer org member add northwind sarah
clawhammer org team create northwind backend --role write
clawhammer org team add northwind backend sarah
clawhammer repo collaborator add northwind/atlas-api tom --role read
```

## Profile, avatar and audit log

Owners set the display name, description, website, location and avatar (PNG, JPEG or GIF up to 512 KB) in the Organization's settings; they show in the header band. Settings › Audit log lists what happened in the Organization and its Repositories, newest first. The Organization's labels (Settings › Labels) also appear in the label list of each of its Repositories; the first time one is applied, the Repository keeps its own copy.
