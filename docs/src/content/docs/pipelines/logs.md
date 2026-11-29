---
title: "Logs"
---

Every Job has one log per attempt. Lines are stored as `{n, step, ts, stream, text}`: `n` is the line number (restarting at 1 for each attempt), `step` is the Step index (`-1` is the **Set up job** section: pulling the image, the checkout, notices), and `stream` is `stdout` or `stderr`.

## What is stored

- Lines are split on newlines. A carriage return that is not followed by a newline **overwrites** the line, so progress bars collapse to their last state instead of flooding the log.
- Lines longer than 16 KiB are split.
- ANSI colour codes are kept in storage and rendered in the UI (16, 256 and true colour, bold, dim, italic, underline). Other escape sequences are dropped. `clawhammer run logs` strips them unless its output is a terminal.
- A log is capped at `pipelines.max_log_bytes` (64 MiB). Past it one line `[log truncated at 64 MiB]` is written and the rest is dropped; the Steps keep running.
- Segments are compressed (zstd) and kept for `pipelines.log_retention` (30 days). After that the Job page says **Logs expired**.

## Reading logs

| Where | How |
| --- | --- |
| Job page and Checks tab | Follow mode (`f`; it pauses when you scroll up, with a *Jump to latest* button), search (`/`, `Enter`, `Shift+Enter`), line links (`#L42`, `#L10-L20`; click a number, shift-click for a range), `n` / `p` to jump between failed Steps. Successful Steps are collapsed once the Job is complete. |
| `GET /api/v1/jobs/{id}/logs?after=&limit=&attempt=` | JSON pages `{lines, next, complete}`. |
| `GET /api/v1/jobs/{id}/logs?follow=1` | Server-Sent Events: `line` (with `id: <n>`), `step`, `attempt` and `end`; a `: hb` comment every 15 seconds. |
| `GET /api/v1/jobs/{id}/logs.txt` | Plain text with `##[group]` lines between Steps; `?ansi=1` keeps colours. |
| `clawhammer run logs 318 -J test [-f]` | Prints the logs of a Run, or tails one Job. |

Reading logs needs read access to the Repository; for a private Repository everyone else gets a 404.

## Resuming a stream

A client that loses the connection reconnects with the `Last-Event-ID` header (browsers do this by themselves). The server replays every line after that number from the stored segments and the in-memory tail, then continues live, with no gaps and no duplicates. An `attempt` event means the Job was retried: line numbers restart at 1. The server allows `http.max_sse` (200) concurrent streams.

## Secrets

Log lines pass through a masking hook before they are stored or sent. It does nothing until Secrets arrive; `secrets.*` currently render as empty strings and the Job log says so.
