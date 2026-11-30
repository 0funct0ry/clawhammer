---
title: "Structured failures"
---

When a Job declares `reports` or fails, clawhammer turns what it produced into **findings**: machine-readable failures with a file, line, rule or test name, a severity and a stable fingerprint. Humans see them on the Run page and in the pull request diff; Agents and scripts get the same data as JSON or SARIF.

Findings are **informational**: parsing a report never changes a Job's conclusion. A Job that exits `0` with a failing JUnit file stays `success`; its findings are shown with severity `error`.

## Declaring reports

```yaml
jobs:
  test:
    steps:
      - run: go test -json ./... > test.json
      - run: eslint -f json -o eslint.json .
    reports:
      - { format: go-test-json, path: test.json }
      - { format: eslint-json, path: eslint.json }
```

```toml
[[jobs.test.steps]]
run = "go test -json ./... > test.json"

[[jobs.test.steps]]
run = "eslint -f json -o eslint.json ."

[[jobs.test.reports]]
format = "go-test-json"
path = "test.json"

[[jobs.test.reports]]
format = "eslint-json"
path = "eslint.json"
```

`path` is relative to `/workspace` and may contain `*` and `**`. Reports are collected after the last Step even when it failed. Limits: 20 files per Job, 20 MiB per file, 50 MiB per Job; extra files are skipped with a note in the **Collect reports** log section.

| Format | Source of findings |
| --- | --- |
| `junit` | `<testcase>` with `<failure>` or `<error>` (JUnit4, Jest, pytest, Maven surefire, nested suites). |
| `go-test-json` | `go test -json` failed tests, subtests and build failures. |
| `sarif` | SARIF 2.1.0 `results` (suppressed results are skipped). |
| `tap` | `not ok` lines of TAP 13/14 with YAML diagnostics (`# TODO`, `# SKIP` ignored). |
| `checkstyle` | `<error>` elements per `<file>`. |
| `eslint-json` | ESLint JSON formatter output. |
| `cargo-test-json` | libtest `--format json` failures and `cargo --message-format json` compiler messages. |

A malformed report yields no findings and one `report.malformed` warning. A declared report that is missing on a green Job yields a `report.missing` warning. XML with a DTD or entity declaration is refused.

## Heuristic extractor

When a Job fails (or times out) and its reports gave no `error` finding, the last 400 log lines of the failing Step are scanned for `file:line[:col]: message` patterns, Python tracebacks and Go panics (at most 50). A final finding `step "<name>" exited with code <n>` is always added, so every failed Job has at least one row. Cancelled Jobs produce none.

## Fingerprints and "seen before"

Each finding has a fingerprint that survives line shifts, timestamps and ids: tests use the package or class plus test name (`go-test:TestRetryBackoff/max_attempts`); lint-style findings use rule, path and the message with numbers, ids and quoted literals normalised. Duplicates inside a Job collapse into one row with `occurrences`. A finding is **new** when no earlier Run of the same Pipeline in the same Repository (within 90 days, same head repository) has it; otherwise it shows **seen before #n**. Fingerprint changes are versioned; see ADR 0011.

## Caps

500 findings per Job (the rest are counted in `summary.truncated`), 4 KiB per message, 2 KiB per excerpt, 2 MiB per bundle. Secret values are masked in messages and excerpts.

## Bundle

Each Job with findings stores `failures.json` as an Artifact of kind `failure_bundle` (not counted against the Artifact quota). Schema `clawhammer.failures/v1`:

```json
{
  "schema": "clawhammer.failures/v1",
  "run": { "id": "01JD…", "number": 318, "sha": "9f3c2e1", "ref": "refs/heads/fix-retry" },
  "job": { "key": "test", "matrix": { "go": "1.23" }, "conclusion": "failure", "exit_code": 1 },
  "step": { "index": 0, "name": "unit tests" },
  "summary": { "failed": 1, "errors": 1, "warnings": 0, "notes": 0, "truncated": 0 },
  "failures": [{ "tool": "go-test", "severity": "error", "kind": "test", "test": "TestRetryBackoff/max_attempts",
    "path": "internal/retry/backoff_test.go", "line": 88, "message": "expected 5 attempts, got 4",
    "fingerprint": "go-test:TestRetryBackoff/max_attempts", "first_seen_run": 312,
    "log_ref": { "job_id": "01JD…", "lines": [1204, 1219] } }],
  "log_ref": { "job_id": "01JD…", "lines": [1204, 1219] }
}
```

## Getting at them

- **Run page → Failures tab** (shown only when there are findings): grouped by file, with **View in log** and **Open file**. In the log, `n` / `p` step through finding ranges.
- **Pull request → Files**: annotations on changed lines; findings on other lines sit in a collapsed per-file banner.
- **API**: `GET /repos/{o}/{r}/runs/{n}/failures` (filters `job`, `severity`, `path`, `new`, `limit`; `format=sarif`), `…/jobs/{id}/failures`, `…/pulls/{n}/failures`.
- **CLI**: `clawhammer run failures [N] -R owner/name [-J job] [-F json|sarif|text]`.
