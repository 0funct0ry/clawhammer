---
title: "Pipeline validation codes"
---

<!-- generated from internal/pipeline/validate/catalogue.go; do not edit -->

Errors fail validation and turn the commit status red; warnings and notes do not.

## File and syntax

| Code | Severity | Meaning |
|---|---|---|
| `parse.syntax` | error | The file is not valid YAML or TOML. |
| `parse.encoding` | error | The file is not UTF-8 or contains a NUL byte. |
| `parse.too_large` | error | The file is larger than the size limit (256 KiB). |
| `parse.duplicate_key` | error | A key or table is defined twice. |
| `parse.alias_bomb` | error | YAML aliases expand to too many nodes. |
| `parse.limit` | error | A nesting, count or length limit was exceeded. |
| `yaml.merge_key` | error | YAML merge keys (`<<`) are not allowed. |
| `yaml.multi_document` | error | A YAML file must contain exactly one document. |
| `yaml.tag` | error | Explicit YAML tags are not allowed. |

## Binding

| Code | Severity | Meaning |
|---|---|---|
| `parse.unknown_key` | error | A key is not part of the Pipeline language. |
| `parse.type` | error | A value has the wrong type (no scalar coercion: quote strings). |
| `parse.required` | error | A required key is missing. |
| `parse.value` | error | A value is outside the allowed enum or range. |

## Schema

| Code | Severity | Meaning |
|---|---|---|
| `schema.version_missing` | error | `version` is missing. |
| `schema.version_unsupported` | error | `version` is not 1. |

## Pipeline set

| Code | Severity | Meaning |
|---|---|---|
| `pipeline.duplicate` | error | Two files have the same stem. |
| `pipeline.name_duplicate` | error | Two Pipelines have the same display name. |
| `pipeline.stem_invalid` | error | The file stem cannot be used as an identity. |
| `pipeline.too_many` | error | More than 64 Pipeline files in one tree. |
| `pipeline.no_jobs` | error | The Pipeline has no Jobs. |

## Jobs

| Code | Severity | Meaning |
|---|---|---|
| `job.key.invalid` | error | A Job key does not match `^[a-z][a-z0-9_-]{0,63}$`. |
| `job.needs.unknown` | error | `needs` names a Job that does not exist. |
| `job.needs.self` | error | A Job needs itself. |
| `job.needs.cycle` | error | `needs` forms a cycle. |
| `job.steps.empty` | error | A Job has no Steps. |
| `job.executor.invalid` | error | `executor` is not `container` or `shell`. |

## Triggers

| Code | Severity | Meaning |
|---|---|---|
| `trigger.schedule.limit` | warning | More than 50 schedule entries in the Repository; the extra entries are not registered. |

## Jobs

| Code | Severity | Meaning |
|---|---|---|
| `job.services.shell_executor` | error | A Job with `services` uses `executor: shell`; services need the container executor. |
| `job.runner.invalid` | error | A Runner label is not valid. |
| `plan.too_many_jobs` | error | The Pipeline expands to more than 256 Job instances. |
| `service.name.invalid` | error | A service name is not valid. |
| `retry.range` | error | `retry` is outside 0–3. |
| `resources.invalid` | error | `cpus` or `memory` is out of range. |
| `checkout.depth.invalid` | error | `checkout.depth` is negative. |

## Matrix

| Code | Severity | Meaning |
|---|---|---|
| `matrix.empty_axis` | error | A matrix axis has no values. |
| `matrix.too_large` | error | A matrix expands to more than 64 combinations (1024 raw). |
| `matrix.duplicate_value` | error | An axis lists the same value twice. |
| `matrix.reserved_axis` | error | An axis name is not valid or is reserved. |
| `matrix.include.invalid` | error | An `include` or `exclude` entry is malformed. |
| `matrix.exclude_no_match` | warning | An `exclude` entry removes nothing. |

## Triggers

| Code | Severity | Meaning |
|---|---|---|
| `trigger.glob.invalid` | error | A trigger glob pattern is malformed. |
| `trigger.cron.invalid` | error | A cron expression is invalid. |
| `trigger.cron.too_frequent` | error | A schedule runs more often than every 5 minutes. |
| `trigger.timezone.unknown` | error | A schedule time zone is not an IANA name. |
| `trigger.input.invalid` | error | A manual input is malformed. |
| `trigger.types.unknown` | error | A Pull Request type is unknown. |
| `trigger.webhook.secret_name` | error | The webhook Secret name is not valid. |

## Values

| Code | Severity | Meaning |
|---|---|---|
| `duration.invalid` | error | A duration is malformed or outside 1s–30d. |
| `size.invalid` | error | A size is malformed. |
| `env.name.invalid` | error | An environment variable name is not valid. |
| `env.name_reserved` | error | An environment variable uses the reserved `CLAWHAMMER_` prefix. |

## Artifacts etc.

| Code | Severity | Meaning |
|---|---|---|
| `cache.key.required` | error | A cache has an empty key. |
| `cache.paths.empty` | error | A cache has no paths. |
| `artifact.name.duplicate` | error | Two artifacts share a name. |
| `artifact.when.invalid` | error | `artifacts.when` is not always, success or failure. |
| `report.format.unknown` | error | A report format is unknown (use go-test-json, junit, sarif, tap, checkstyle, eslint-json or cargo-test-json). |
| `release.assets.invalid` | error | A release asset glob is empty, malformed, or not of the form `<artifact>/<path>`. |
| `release.assets.unknown_artifact` | warning | A release asset glob names an Artifact no Job uploads. |
| `release.no_tag_trigger` | warning | `release` is set but nothing triggers on tags. |
| `glob.invalid` | error | A cache or artifact glob is malformed. |

## Expressions

| Code | Severity | Meaning |
|---|---|---|
| `expr.syntax` | error | An expression does not parse. |
| `expr.unknown_context` | error | An expression uses an unknown context. |
| `expr.unknown_field` | error | An expression reads a field the context does not have. |
| `expr.unknown_function` | error | An expression calls an unknown function. |
| `expr.arity` | error | A function gets the wrong number of arguments. |
| `expr.type` | error | An operator or function gets the wrong type. |
| `expr.secret_context` | error | `secrets.*` is used outside `run` and `env` values. |
| `expr.context_unavailable` | error | `matrix` or `jobs` is used where it is not available. |
| `expr.job_not_needed` | error | `jobs.<key>` refers to a Job that is not needed. |
| `expr.status_function_context` | error | success(), failure() or always() is used outside `when`. |
| `expr.limit` | error | An expression exceeds a size, depth or budget limit. |
| `expr.missing_space` | warning | `${NAME.x}` looks like an interpolation but needs `${ NAME.x }`. |

## Hygiene

| Code | Severity | Meaning |
|---|---|---|
| `job.unreachable_when` | warning | A `when` is constant false. |
| `step.empty_run` | warning | A Step's `run` is empty. |
| `pipeline.no_triggers` | info | The Pipeline can only be started manually. |
