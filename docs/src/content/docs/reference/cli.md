---
title: "CLI"
---

Every flag has a short and a long form; see [CLI flags](/reference/cli-flags/) for the full table. This page describes the Pipeline commands; the other command groups are documented as their milestones land.

## `clawhammer pipeline`

| Command | What it does |
|---|---|
| `pipeline validate [files…] [-j]` | Validates Pipeline files, or the `.clawhammer/` directory found by walking up from the current directory. Offline. Output is `file:line:col: code: message` plus a `hint:` line; `--json` prints the machine-readable form. Exit 0 valid (warnings allowed), 2 errors, 1 anything else. |
| `pipeline schema` | Prints the Pipeline JSON Schema. Offline. |
| `pipeline convert FILE --to yaml\|toml [-I]` | Converts a Pipeline between formats with canonical output; refuses an invalid file (exit 2). `--in-place` writes the new file next to the original. Comments and anchors are not preserved. |
| `pipeline dryrun [files…] -e EVENT -r REF [-i k=v]… [-p path]… [-j]` | Prints the planned Job tree for a simulated `push`, `pull_request`, `manual`, `schedule`, `webhook` or `agent` event. For `pull_request` the ref is the base branch. Without `--path`, path filters are assumed to match. `--exec` is refused until the Runner exists. Offline. |
| `pipeline list -R owner/name [-r ref]` | Lists a Repository's Pipelines from the server (stem, name, format, status, triggers, Jobs). Needs a login. |

## `clawhammer run`

All Run commands take `-R owner/name` and need a login.

| Command | Description |
| --- | --- |
| `run list -R owner/name [-P pipeline] [-b branch] [-s status] [-L n] [-j]` | Lists Runs, newest first. `--status` is `queued`, `running`, `success`, `failure`, `cancelled`, `timed_out` or `skipped`. |
| `run view N` | Shows a Run: status, trigger, duration and its Jobs with their ids. |
| `run logs N [-J job] [-f]` | Prints the logs of every Job of the Run, or of one Job. `--follow` tails a single Job over Server-Sent Events and reconnects with `Last-Event-ID`, so no line is lost or repeated. ANSI colours are kept only when the output is a terminal. |
| `run trigger <pipeline> [-r ref] [-i k=v]… [-W]` | Starts a Pipeline manually. `--wait` blocks until the Run completes and exits 1 unless it succeeded. |
| `run cancel N` | Cancels a Run (or rejects one that waits for approval). |
| `run rerun N [-Z]` | Re-runs a completed Run as a new Run; `--failed` re-runs only the failed Jobs. |
| `run approve N` | Approves a fork pull request Run. |
