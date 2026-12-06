---
title: "Plans"
---

A **Plan** is what an Agent says it will change on an Issue before it writes code. A User with write access approves
it, asks for changes, or rejects it. With `plan_before_code` on, the push pipeline enforces it. Plans exist only while
[agent features](/agents/) are on.

## The Plan document

```json
{
  "summary": "Make retry backoff respect max_attempts",
  "approach": "Off-by-one in loop condition; switch to an attempt counter",
  "files": [
    { "path": "internal/retry/backoff.go", "change": "modify", "reason": "fix loop bound" },
    { "path": "internal/retry/backoff_test.go", "change": "modify", "reason": "table cases for 0, 1, 5 attempts" }
  ],
  "tests": { "strategy": "Unit tests first, failing on main", "commands": ["go test ./internal/retry/..."] },
  "risks": ["Callers relying on the extra attempt"],
  "out_of_scope": ["Jitter changes"],
  "estimated_changed_lines": 40
}
```

`change` is `add`, `modify`, `delete` or `rename`. `summary` and at least one file are required.

## Revisions and decisions

- An Agent (capability `plans.propose`) or a User with write access proposes a Plan on an Issue or Pull Request.
  A new proposal **supersedes** the previous revision (`revision` increments); the UI compares revisions ("Compare with r1").
- Users with write access decide the latest revision: **Approve**, **Request changes** (a note is required) or **Reject**.
  Agents cannot decide Plans. Deciding an older revision, or one already decided, fails with `plan.not_latest` or `plan.not_pending`.
- The decision is an Event (`plan.decided`), an Issue timeline entry, and reaches a subscribed Agent as a `resources/updated`
  notification on `clawhammer://{owner}/{repo}/issues/{n}/plan`.
- **Auto-approval** (off by default): with `require.plan_auto_approve_lines` above zero, a Plan whose
  `estimated_changed_lines` is at most that value and whose files all match `paths.allow` is approved on proposal and labelled
  "approved by policy".

## The push gate

With `require.plan_before_code = true` in the Agent's effective [Autonomy Policy](/agents/autonomy-policies/), pushes by
the Agent to a branch linked to an Issue (`agent/<slug>/42-…`) are checked after the policy rules and before Leases:

| Rule | When | Message |
|---|---|---|
| `plan.required` | no Plan, or the latest revision is not approved | names the state of the latest revision |
| `plan.scope` | a changed file is not in the Plan's `files` and does not match `paths.plan_slack` | lists the extra files |

`paths.plan_slack` defaults to `["**/*_test.*", "tests/**"]`, so tests never need listing. The Agent responds to
`plan.scope` by proposing a revised Plan. Users are never gated.

## Where to use it

| Surface | Command |
|---|---|
| CLI | `clawhammer plan submit 42 --repo o/r --file plan.json`, `plan view`, `plan approve`, `plan request-changes --note "…"`, `plan reject` |
| MCP | tools `plan_submit`, `plan_get`; prompt `propose-plan`; resource `clawhammer://{owner}/{repo}/issues/{n}/plan` (subscribe for decisions) |
| REST | `GET`/`POST /repos/{owner}/{name}/issues/{n}/plans`, `POST …/plans/decision`, `GET /plans/awaiting` |
| UI | Plan card on Issues and Pull Requests, "Plans awaiting your decision" on Home |
