---
title: "CLI"
---

Every flag has a short and a long form; see [CLI flags](/reference/cli-flags/) for the full table. This page describes the Pipeline, Run, Runner, events, notification and Webhook commands; the other command groups are documented as their milestones land.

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
| `run failures [N] [-J job] [-F json\|sarif\|text]` | Prints the structured failures of a Run (default: the Repository's most recent Run). `text` is one line per finding and the default on a terminal; `json` is the default when piped. Exit `0` when printed (even with failures), `4` when the Run is not found. |
| `run artifacts list N` | Lists a Run's Artifacts. |
| `run artifacts download N [-n NAME] [-O DIR]` | Downloads and extracts Artifacts into `DIR/<name>/` (default `.`); extraction refuses paths that would leave the directory. |

## `clawhammer secret` and `clawhammer var`

Scope is `-R owner/name` (a Repository) or `-o owner` (an Organization, or your own account). Both need a login.

| Command | Description |
| --- | --- |
| `secret set NAME [-F file]` | Creates or overwrites a Secret. The value comes from `--file` or from **stdin** when it is piped; there is deliberately no value flag, so it never reaches shell history or the process list, and an interactive terminal is refused (the value would be echoed). |
| `secret list` | Lists names; values are never shown. |
| `secret delete NAME` | Deletes a Secret. |
| `var set NAME -x VALUE` | Creates or overwrites a Variable. |
| `var get NAME`, `var list`, `var delete NAME` | Reads, lists and deletes Variables. |

## `clawhammer runner`

| Command | Description |
| --- | --- |
| `runner register -u URL -T TOKEN [-n NAME] [-l LABEL]…` | Registers this machine with a registration token and writes `runner.toml` (mode 0600). Refuses to overwrite one. Starts nothing. |
| `runner start [-N n] [-l LABEL]… [-c runner.toml]` | Claims and runs Jobs. `--config` here is the path of `runner.toml`. SIGINT/SIGTERM stop claiming and cancel running Jobs; a second signal exits at once. `allow_shell` is read only from the file. |
| `runner list [-o owner \| -R owner/name]` | Lists Runners (site-wide for site administrators when no scope is given). |
| `runner remove ID` | Removes a Runner. |

See [Runners](/pipelines/runners/).

## `--json` and `--jq`

Every `list`, `view` and `get` command (and most commands that print data) accepts `--json/-j` and `--jq/-q`. `--jq` runs a small built-in subset of jq: **paths** (`.a.b`, `.[0]`, `.[-1]`, `.[]`, `.items[].name`), **`select(...)`** with `==`, `!=`, `>`, `<`, `>=`, `<=`, `and`, `or`, the pipe **`|`**, **`length`**, **`keys`**, **`map(f)`** and string, number, `true`, `false` and `null` literals. Anything else is a usage error (exit code 2). Strings are printed without quotes.

```bash
clawhammer run list -R acme/atlas -j -q '.runs[] | select(.conclusion == "failure") | .number'
clawhammer webhook list -R acme/atlas -q '.items | length'
```

## `clawhammer release`

All Release commands need `-R owner/name`. Exit codes: 0 ok, 1 error, 2 usage, 4 not found, 5 forbidden. See [Releases](/guides/releases/).

| Command | What it does |
|---|---|
| `release list`, `release view [TAG]` | Lists Releases or shows one; without a tag, the Latest (`--json`, `--jq`). |
| `release create TAG [FILE...] [-T REF] [-t TITLE] [-n TEXT \| -F FILE \| -g] [-D] [-p] [-l]` | Creates a Release. With files and no `--draft` it creates a draft, uploads, then publishes. `--latest` pins it. |
| `release edit TAG [flags]` | Changes a Release; `--draft=false` publishes it. |
| `release upload TAG FILE... [-r]` | Streams files from disk, one request each, with a progress bar on stderr; `--replace` swaps an existing asset. |
| `release download TAG [-P GLOB] [-O DIR] [-a zip\|tar.gz] [-r]` | Downloads matching assets (default all) or the source archive. `latest` is accepted as the tag. Verifies sha256 and never overwrites without `--replace`. |
| `release delete TAG -y [-x]` | Deletes a Release; `--cleanup-tag` also deletes its tag. |

## `clawhammer events`

| Command | What it does |
|---|---|
| `events [-R owner/name] [-t types] [-j]` | Tails the Event stream (needs a token with the `events:read` scope). Types are comma-separated; a trailing `*` matches a prefix (`-t 'run.*,pull.*'`). Prints one text line per Event, or one envelope per line with `--json`. Reconnects and resumes with `Last-Event-ID`. |

## `clawhammer notification`

| Command | What it does |
|---|---|
| `notification list [-s state] [-r reason] [-R repo] [-L n] [-j] [-q jq]` | Lists notifications (state `unread` by default; `read`, `done` or `all`). |
| `notification count [-j]` | Prints the unread count. |
| `notification read <id> \| --all [-R repo]` | Marks one notification, or every matching one, as read. |
| `notification done <id> \| --all [-R repo]` | Marks one notification, or every matching one, as done. |

## `clawhammer webhook`

All Webhook commands take `-R owner/name` (a Repository) or `--org NAME` (an Organization) and need a login with the `webhooks:write` scope. See [Events & Webhooks](/reference/events-webhooks/).

| Command | What it does |
|---|---|
| `webhook list`, `webhook view ID` | Lists or shows Webhooks (`--json`, `--jq`). The secret is never shown; `secret_set` says whether one exists. |
| `webhook create --url URL [--name N] [--hook-format json\|slack\|discord\|mattermost] [--content-type json\|form] [--events a,b*] [--branch-filter main,release-*] [--secret-file F \| --secret-stdin]` | Creates a Webhook. The secret is read from a file or a pipe, never from the command line. |
| `webhook edit ID [flags] [--enable \| --disable]` | Changes a Webhook. `--enable` also clears an automatic disable. |
| `webhook delete ID` | Deletes a Webhook and its delivery log. |
| `webhook ping ID` (alias `test`) | Sends a `webhook.ping` now and shows the result; exits non-zero when it fails. |
| `webhook deliveries ID [-L n]` | Lists recent deliveries. |
| `webhook redeliver ID DELIVERY` | Re-sends a delivery once with a fresh signature (no automatic retries). |

## `clawhammer dump`, `restore` and `admin`

| Command | What it does |
|---|---|
| `dump [-O file\|dir] [-i] [-k]` | Writes `clawhammer-dump-<timestamp>.tar.zst` with the database, Repositories, release assets and the config file. `-i/--include-artifacts` adds Artifacts and Job logs; `-k/--include-master-key` adds `master.key` (and prints a warning). |
| `restore ARCHIVE [-f]` | Rebuilds an empty instance from a dump, on SQLite or Postgres (`-D` picks the database). `--config` is where the archived config file is written; an existing file is never overwritten. `-f/--force` replaces existing data. |
| `admin repo check OWNER/REPO` | Verifies object hashes, ref targets and connectivity; exits non-zero on any problem. |
| `admin rotate-master-key` | Re-encrypts every Secret under a new `master.key` in one transaction; stop the server first. |

See [Backup & restore](/operations/backup-restore/) and [Site administration](/operations/administration/).
