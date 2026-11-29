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
