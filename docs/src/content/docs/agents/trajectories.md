---
title: "Trajectories"
---

A **Trajectory** is an Agent's record of how it worked: what it read, edited, ran and tested. It is attached to a Pull
Request or a Run so a reviewer can step through it before merging. Trajectories exist only while
[agent features](/agents/) are on.

## Format

A header line, then one JSON object per line (`application/x-ndjson`):

```jsonl
{"schema":"clawhammer.trajectory/v1","agent":"scout","client":"claude-code","model":"claude-opus-5-5","started_at":"2026-11-21T09:12:03Z"}
{"t":0,"kind":"note","title":"Read issue #42 and AGENTS.md"}
{"t":9030,"kind":"edit","title":"modify backoff.go","data":{"path":"internal/retry/backoff.go","added":3,"removed":2}}
{"t":15200,"kind":"command","title":"go test ./internal/retry/...","data":{"exit":1,"duration_ms":2310}}
{"t":21400,"kind":"test","title":"3 passed, 1 failed","data":{"failed":["TestRetryBackoff/zero"]}}
```

`t` is milliseconds from the start and must not decrease. Kinds: `note`, `thought`, `tool_call`, `tool_result`, `command`,
`edit`, `test`, `decision`. Unknown keys and kinds are rejected with the offending line number (`trajectory.invalid`).
`data.run` on a `command` step links it to that Run; `data.path` on an `edit` step links it to the file in the diff.

## Limits and redaction

- An upload larger than `agents.trajectory_max_bytes` (default 8 MiB) is refused with `trajectory.too_large`.
- Before storage the server redacts private key blocks, AWS, GitHub, Slack and `sk-` tokens, JWTs, `Authorization: Bearer`
  values, `password=`/`token=`/`api_key=` assignments, and any configured Secret value the server can supply.
- `trajectories.show_thoughts = false` drops `thought` steps when a Trajectory is read; by default they are shown, collapsed.
- A new upload on the same Pull Request or Run replaces the old one.

## Summary and viewer

The summary is computed on upload and shown in the Pull Request header: "34 steps, 6 commands, 2 test iterations, 4 m 12 s".
The **Trajectory** tab has a timeline with durations, a filter by kind, "Expand all", and jumps from an edit to its diff and
from a command to its Run. Its Plan card is the Pull Request's [Plan](/agents/plans/).

## Uploading

```bash
clawhammer trajectory upload --repo o/r --pr 57 --file trajectory.jsonl
clawhammer trajectory upload --repo o/r --run 12 < trajectory.jsonl
```

MCP: tool `trajectory_upload`. REST: `PUT /repos/{owner}/{name}/pulls/{n}/trajectory` or `…/runs/{n}/trajectory`, body is the
JSON Lines; `GET` returns it.
