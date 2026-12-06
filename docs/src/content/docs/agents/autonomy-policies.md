---
title: "Autonomy Policies"
---

An **Autonomy Policy** decides what an [Agent](/agents/) may do. It is stored in the database, never in the
Repository, so an Agent with push access can never edit its own guardrails. Only a Repository admin (or the
owner of the account) changes it, and every change is audited.

Policies exist at two scopes and merge **key by key**: instance default (`agents.default_tier` and the built-in
document), then **Owner defaults** (your account or Organization), then the **Repository**, then per-Agent
`overrides`. Arrays replace, objects merge.

## Tiers

| Tier | May |
| --- | --- |
| `off` | read only |
| `suggest` | comment, propose Plans, claim Leases, push only to `agent/<slug>/**`, open **draft** Pull Requests, trigger Runs on its own branches without Secrets |
| `act` | everything in `suggest`, plus push to `branches.push_allow` for files in `paths.allow`, mark Pull Requests ready, trigger Runs (Secrets per `runs.secrets`), merge when `merge.*` allows |

The effective permission is *role ∩ capabilities ∩ tier ∩ path rules*. `act` never pushes straight to a
protected branch and never touches `deny` paths.

## Paths

Globs are gitignore-style (`**` crosses directories; a pattern without `/` matches at any depth). Precedence is
**deny > protected > allow**, and in `act` a path that matches nothing is treated as **protected** (default-closed).
A *protected* path can only change through a Pull Request approved by a User; pushing it to your own
`agent/<slug>/…` branch is fine, merging it is not.

<h2 id="plan-gate">Plan gate</h2>

`require.plan_before_code` (off by default) refuses an Agent's pushes to Issue-linked branches until a [Plan](/agents/plans/)
is approved (`plan.required`) and refuses files outside the Plan (`plan.scope`). `paths.plan_slack` (default
`["**/*_test.*", "tests/**"]`) lists globs an approved Plan never needs to name. `require.plan_auto_approve_lines` approves a
small Plan on proposal when every file matches `paths.allow`.

<h2 id="protected-paths">Protected paths</h2>

A refused push shows the rule and the path:

```text
remote: ✗ push refused by clawhammer
remote:   rule:    policy.path.protected
remote:   path:    Dockerfile
remote:   detail:  Agents in "act" tier need a Pull Request approved by a User for this path.
```

Open a Pull Request from `agent/<slug>/…`. An agent-authored Pull Request that changes protected paths needs an
approving review from a User with write access, whatever `required_approvals` says.

## The document

```toml
tier = "act"

[branches]
own_prefix = "agent/{agent}/"
push_allow = ["agent/**", "fix/**"]

[paths]
allow     = ["src/**", "internal/**", "tests/**", "docs/**"]
protected = [".clawhammer/**", "Dockerfile", "go.mod", "**/*.lock", "AGENTS.md"]
deny      = ["deploy/prod/**", "**/*.pem"]

[require]
human_approval_on_merge = true

[merge]
allowed = true
strategies = ["squash"]
max_changed_lines = 400

[runs]
trigger = true
secrets = false

[quota]
api_calls_per_hour = 3000
pushes_per_hour = 30
runner_minutes_per_day = 120
concurrent_runs = 2
open_prs = 5

[runaway]
same_failure_streak = 4
action = "pause"

[[overrides]]
agents = ["scout"]
tier = "suggest"
```

The same document as JSON is what the API stores (`GET`/`PUT /repos/{owner}/{name}/policy`, `/orgs/{org}/policy`,
`/user/policy`; send the version you read in `If-Match`, a stale one gets 412).

## Where it is enforced

Every enforcement point returns the **same rule code** over Git, REST and MCP:

| Action | Rules |
| --- | --- |
| Push (Git, SSH, branch API) | `policy.tier`, `policy.branch`, `policy.path.deny`, `policy.path.protected`, `quota.pushes` |
| Open / ready a Pull Request | `policy.tier`, `agent.capability`, `quota.open_prs` |
| Merge | `policy.tier`, `policy.merge` (allowed, strategy, `max_changed_lines`), `policy.human_approval` |
| Trigger a Run | `pipeline.trigger`, `quota.concurrent_runs`, `quota.runner_minutes`; no Secrets unless `runs.secrets` in `act` |
| Any API or MCP call | `quota.api_calls` (429 + `Retry-After`) |

A paused Agent gets `423 Locked` with `agent.paused`. Each denial is written to the audit log and emitted as a
`policy.denied` Event (visible to the Sponsor and Organization owners).

## Explaining a decision

- **UI:** Repository settings › Agents and policy › *What can this Agent do?* (pick the Agent, action, branch, paths).
- **CLI:** `clawhammer agent policy explain --repo acme/api --agent scout --action push --ref main --paths Dockerfile,src/a.go`
- **MCP:** the `policy_explain` tool (an Agent can ask about itself).
- **REST:** `GET /repos/{owner}/{name}/policy/explain?principal=scout&action=push&ref=main&paths=Dockerfile`.

```bash
clawhammer agent policy get --repo acme/api            # print the stored policy as TOML
clawhammer agent policy set --repo acme/api -F policy.toml
```
