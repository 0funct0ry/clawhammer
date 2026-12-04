---
title: "Syntax reference"
---

<!-- generated from the Go model by internal/pipeline/schemagen; do not edit -->

Every key of a Pipeline file. The file is YAML or TOML (the same keys in both); unknown keys are errors. Values of type `Duration` look like `90s`, `20m`, `1h30m` or `7d`; `Size` values look like `512MiB`. Strings marked Expr may contain `${ expression }` (see [Expressions](/pipelines/expressions/)).

## Pipeline (top level)

Pipeline is one Pipeline file: `.clawhammer/pipeline.*` or `.clawhammer/pipelines/*.*`.

| Key | Type | Required | Description |
|---|---|---|---|
| `concurrency` | [Concurrency](#concurrency) |  | Concurrency limits simultaneous Runs of this Pipeline. |
| `defaults` | [Defaults](#defaults) |  | Defaults holds values inherited by every Job. |
| `env` | map of string |  | Env is the environment for every Job. |
| `jobs` | map of [Job](#job) | yes | Jobs are the units of work, keyed by Job key. At least one is required. |
| `name` | string |  | Name is the display name. Default: the file stem. |
| `on` | [Triggers](#triggers) |  | On lists the triggers. Absent means the Pipeline can only be started manually. |
| `release` | [Release](#release) |  | Release attaches artifacts to a Release when a tag Run succeeds. |
| `version` | `1` | yes | Version is the schema version. It must be 1. |

## AgentTrigger

AgentTrigger configures the agent trigger.

| Key | Type | Required | Description |
|---|---|---|---|
| `allowed` | boolean |  | Allowed enables Agent-requested Runs. Default: true when Agents are enabled. |

## Artifact

Artifact is a set of files uploaded after the Job.

| Key | Type | Required | Description |
|---|---|---|---|
| `expire` | string |  | Expire is the retention time. |
| `name` | string | yes | Name is the artifact name. |
| `paths` | list of string | yes | Paths are globs of files to upload. |
| `when` | `always` \| `success` \| `failure` |  | When selects the Job outcomes that upload. Default: success. |

## Cache

Cache is a cached directory set.

| Key | Type | Required | Description |
|---|---|---|---|
| `key` | string | yes | Key is the cache key expression. |
| `paths` | list of string | yes | Paths are globs of cached files. |
| `restore_keys` | list of string |  | RestoreKeys are key prefixes tried when Key misses. |

## Checkout

Checkout configures the repository checkout.

| Key | Type | Required | Description |
|---|---|---|---|
| `depth` | integer |  | Depth is the clone depth. Default 1; 0 means full history. |

## Concurrency

Concurrency limits simultaneous Runs.

| Key | Type | Required | Description |
|---|---|---|---|
| `cancel_previous` | boolean |  | CancelPrevious cancels a running Run in the same group when a new one starts. |
| `group` | string |  | Group is an expression; Runs with the same value are serialised. Empty means no group. |

## Defaults

Defaults holds values inherited by Jobs.

| Key | Type | Required | Description |
|---|---|---|---|
| `image` | string |  | Image is the default container image. |
| `runner` | list of string |  | Runner is the default list of required Runner labels. |
| `shell` | `sh` \| `bash` |  | Shell is the Step shell. |
| `timeout` | string |  | Timeout is the default Job timeout. |
| `workdir` | string |  | Workdir is the default working directory. |

## Healthcheck

Healthcheck describes how to wait for a service.

| Key | Type | Required | Description |
|---|---|---|---|
| `command` | list of string | yes | Command is the readiness command. |
| `interval` | string |  | Interval is the time between attempts. |
| `retries` | integer |  | Retries is the number of attempts. |

## Input

Input is one manual-dispatch input.

| Key | Type | Required | Description |
|---|---|---|---|
| `default` | string \| number \| boolean |  | Default is used when the input is not supplied; it must match Type. |
| `description` | string |  | Description is shown next to the input. |
| `options` | list of string |  | Options are the allowed values of a choice input. |
| `required` | boolean |  | Required makes the input mandatory when it has no default. |
| `type` | `string` \| `bool` \| `choice` \| `number` | yes | Type is the input type. |

## Job

Job is a unit of work executed in one Sandbox.

| Key | Type | Required | Description |
|---|---|---|---|
| `artifacts` | list of [Artifact](#artifact) |  | Artifacts lists files uploaded after the Job. |
| `cache` | list of [Cache](#cache) |  | Cache lists caches restored before and saved after the Job. |
| `checkout` | [Checkout](#checkout) |  | Checkout configures the repository checkout performed by the Runner. |
| `env` | map of string |  | Env is the Job environment. |
| `executor` | `container` \| `shell` |  | Executor is `container` (default) or `shell`; shell only runs on Runners that allow it. |
| `image` | string |  | Image is the container image. Default: defaults.image, then the server default. |
| `matrix` | object |  | Matrix expands the Job into a cartesian product of axes (at most 64 combinations). |
| `name` | string |  | Name is the display name; it may use `${ matrix.* }`. |
| `needs` | list of string |  | Needs lists Job keys that must succeed first. Cycles are errors. |
| `reports` | list of [Report](#report) |  | Reports are parsed into structured failures. |
| `resources` | [Resources](#resources) |  | Resources limits the Sandbox. |
| `retry` | integer |  | Retry is the number of automatic retries on infrastructure failure (0–3). |
| `runner` | list of string |  | Runner lists required Runner labels. |
| `services` | map of [Service](#service) |  | Services are sidecar containers reachable by name. |
| `steps` | list of [Step](#step) | yes | Steps run in order. At least one is required. |
| `timeout` | string |  | Timeout is the Job timeout. Default: defaults.timeout, then the server default. |
| `when` | string |  | When is a condition; the Job is skipped when it is false. |

## ManualTrigger

ManualTrigger declares manual dispatch and its inputs.

| Key | Type | Required | Description |
|---|---|---|---|
| `inputs` | map of [Input](#input) |  | Inputs are the values a user supplies when dispatching. |

## PullRequestTrigger

PullRequestTrigger filters Pull Request events.

| Key | Type | Required | Description |
|---|---|---|---|
| `branches` | list of string |  | Branches are globs matched against the base branch. |
| `paths` | list of string |  | Paths are globs matched against files changed by the Pull Request. |
| `types` | list of `opened` \| `synchronized` \| `reopened` \| `ready` |  | Types are the Pull Request events that fire. Default: opened, synchronized, reopened. |

## PushTrigger

PushTrigger filters push events.

| Key | Type | Required | Description |
|---|---|---|---|
| `branches` | list of string |  | Branches are branch-name globs; `!` negates, last match wins. |
| `paths` | list of string |  | Paths are changed-path globs; the push is selected when at least one changed path matches. |
| `paths_ignore` | list of string |  | PathsIgnore are changed-path globs that never select a push. |
| `tags` | list of string |  | Tags are tag-name globs; `!` negates, last match wins. |

## Release

Release attaches artifacts to a Release.

| Key | Type | Required | Description |
|---|---|---|---|
| `assets` | list of string |  | Assets are globs "<artifact>/<path>" of files attached to the Release: the first segment matches Artifact names of the Run, the rest matches file paths inside the Artifact. |
| `draft` | boolean |  | Draft creates the Release as a draft. |

## Report

Report is a test or lint result file.

| Key | Type | Required | Description |
|---|---|---|---|
| `format` | `go-test-json` \| `junit` \| `sarif` \| `tap` \| `checkstyle` \| `eslint-json` \| `cargo-test-json` | yes | Format is the report format. |
| `path` | string | yes | Path is the report file path. |

## Resources

Resources limits the Sandbox.

| Key | Type | Required | Description |
|---|---|---|---|
| `cpus` | number |  | CPUs is the CPU limit (greater than 0, at most 64). |
| `memory` | string |  | Memory is the memory limit, at least 16MiB. |

## Schedule

Schedule is one cron entry.

| Key | Type | Required | Description |
|---|---|---|---|
| `branch` | string |  | Branch is the branch to run on. Default: the default branch. |
| `cron` | string | yes | Cron is a standard 5-field cron expression; the minimum interval is 5 minutes. |
| `timezone` | string |  | Timezone is an IANA time zone name. Default: UTC. |

## Service

Service is a sidecar container.

| Key | Type | Required | Description |
|---|---|---|---|
| `command` | list of string |  | Command overrides the image command. |
| `env` | map of string |  | Env is the service environment. |
| `healthcheck` | [Healthcheck](#healthcheck) |  | Healthcheck is a command that reports readiness. |
| `image` | string | yes | Image is the container image. |
| `ports` | list of integer |  | Ports lists container ports to expose to the Job. |

## Step

Step is one script run inside the Job's Sandbox.

| Key | Type | Required | Description |
|---|---|---|---|
| `continue_on_error` | boolean |  | ContinueOnError makes a failure of this Step not fail the Job. |
| `env` | map of string |  | Env overrides the Job environment for this Step. |
| `name` | string |  | Name is the display name. Default: the first line of run. |
| `run` | string | yes | Run is the shell script. |
| `timeout` | string |  | Timeout is the Step timeout. |
| `when` | string |  | When is a condition; the Step is skipped when it is false. |
| `workdir` | string |  | Workdir is the working directory for this Step. |

## Triggers

Triggers lists what starts a Run.

| Key | Type | Required | Description |
|---|---|---|---|
| `agent` | [AgentTrigger](#agenttrigger) |  | Agent allows an Agent to request a Run through the API or MCP. |
| `manual` | [ManualTrigger](#manualtrigger) |  | Manual allows starting a Run from the UI, API, CLI or MCP. |
| `pull_request` | [PullRequestTrigger](#pullrequesttrigger) |  | PullRequest fires on Pull Request events; Runs use the PR head SHA. |
| `push` | [PushTrigger](#pushtrigger) |  | Push fires on an accepted push, per ref. An empty table matches every branch and tag. |
| `schedule` | list of [Schedule](#schedule) |  | Schedule fires on cron schedules. |
| `webhook` | [WebhookTrigger](#webhooktrigger) |  | Webhook fires on a signed HTTP POST. |

## WebhookTrigger

WebhookTrigger configures the webhook trigger.

| Key | Type | Required | Description |
|---|---|---|---|
| `secret` | string |  | Secret is the name of the Secret used to verify the HMAC-SHA256 signature. |

