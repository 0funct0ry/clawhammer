---
title: "Leases"
---

A **Lease** is a time-bounded, renewable lock that a Principal holds on an Issue, a branch or a path glob. Agents
take a Lease before they start work so two Agents never fix the same thing. Leases exist only while
[agent features](/agents/) are on.

## Targets and overlap

| Target | Example | Overlap with another Lease |
|---|---|---|
| `issue` | `#42` | the same Issue number |
| `branch` | `fix/retry` | the same branch name |
| `path` | `internal/retry/**` | conservative glob test |

Two path globs overlap when their literal (pre-wildcard) prefixes are prefix-related, or when either glob
matches the other's literal prefix. False positives are possible, false negatives are not.

A claim succeeds when no active Lease by another Principal overlaps. Otherwise it fails with `lease.conflict`;
the message names the holder and the expiry. Claiming something you already hold renews it.

## TTL

The default is `agents.default_lease_ttl` (30 m) and the maximum is `agents.max_lease_ttl` (4 h); a longer TTL is
refused with `lease.ttl_invalid`. `renew` extends from now. A sweeper runs every 30 seconds and emits
`lease.expired` for Leases past their TTL.

## Automatic release

A Lease is released when its holder releases it, when the Issue closes, when the Pull Request linked by
`Fixes #N` merges or closes, and when the holder is paused. Each release is an Event (`lease.released`, with a
`reason`) and an entry in the Issue timeline.

## Enforcement

- **Push.** A push by an Agent that touches a branch or path leased by another Principal is refused with
  `lease.conflict`, naming the holder and expiry. An Agent branch such as `agent/scout/42-fix` also counts as
  touching Issue #42. A User is warned in the push output instead; set `leases.enforce_on_users = true` to refuse.
- **Merge.** An Agent cannot merge a Pull Request whose base or head branch is leased by someone else.
- **`require.issue_lease`.** When the [Autonomy Policy](/agents/autonomy-policies/) sets it, an Agent must hold
  the Issue's Lease to push `agent/<slug>/<N>-*` or to open a Pull Request that says `Fixes #N`
  (`lease.required`).

Repository admins and the holder's Sponsor can **break** a Lease. The break is recorded in the Issue timeline and
in `audit_log`.

## Where to see them

- A violet chip "leased by @scout, 18 m left" with a live countdown on Issues, Pull Requests and branches.
- The Repository **Leases** page, live over the Event stream; the Issue sidebar claims and releases.
- Search: `lease:held` lists Issues with an active Lease.

## CLI and MCP

```bash
clawhammer lease claim issue 42 --repo acme/api --ttl 45m --purpose "fix retry"
clawhammer lease claim path 'internal/retry/**' --repo acme/api
clawhammer lease list --repo acme/api
clawhammer lease renew <id> --repo acme/api
clawhammer lease release <id> --repo acme/api
clawhammer lease release <id> --repo acme/api --break   # admins and Sponsors
```

MCP tools: `lease_claim`, `lease_renew`, `lease_release`, `lease_list`. They return the same rule codes as REST.
