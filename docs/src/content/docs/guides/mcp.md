---
title: "Use clawhammer with an AI agent (MCP)"
---

clawhammer embeds an [MCP](https://modelcontextprotocol.io) server, so Claude Code, Codex, Cursor and any other MCP client can browse code, work with Issues and Pull Requests, start and read Runs, and read Releases. It runs inside the same binary and uses the same permissions as the REST API: a token can do through MCP exactly what it can do through REST, no more.

It is on by default (`mcp.enabled = true`) and works with Agents switched off.

## Connect a client

The quickest way is **Settings › Tokens › Use with an agent**. Pick the client, the transport and a preset; "Generate token and snippet" creates the token and shows the finished config once. The same snippets by hand:

| Client | HTTP | stdio |
|---|---|---|
| Claude Code | `claude mcp add --transport http clawhammer "https://HOST/mcp" --header "Authorization: Bearer TOKEN"` | `claude mcp add clawhammer -e CLAWHAMMER_HOST="https://HOST" -e CLAWHAMMER_TOKEN="TOKEN" -- clawhammer mcp` |
| Cursor | `mcp.json`: `{"mcpServers":{"clawhammer":{"url":"https://HOST/mcp","headers":{"Authorization":"Bearer TOKEN"}}}}` | `mcp.json`: `command: "clawhammer"`, `args: ["mcp"]`, `env: {CLAWHAMMER_HOST, CLAWHAMMER_TOKEN}` |
| Codex | `config.toml`: `[mcp_servers.clawhammer]` with `url` and `bearer_token_env_var = "CLAWHAMMER_TOKEN"` | `config.toml`: `command = "clawhammer"`, `args = ["mcp"]` plus an `env` table |

:::note
Client configuration formats change. If a snippet no longer works, check the client's own MCP documentation; the server side (`POST /mcp` with a bearer token) does not change.
:::

### HTTP

`POST /mcp` speaks Streamable HTTP. Send `Authorization: Bearer <token>`. Cookies and tokens in the query string are refused. A request with an `Origin` header must come from the server's own origin or `mcp.allowed_origins`; clients without an `Origin` header (CLIs, agents) are fine.

### stdio

`clawhammer mcp` is a thin bridge, not a second server: it relays every message to `/mcp` with your stored token, so both transports enforce identical rules. It reads the host and token that `clawhammer auth login` saved; `--host`, `CLAWHAMMER_HOST` and `CLAWHAMMER_TOKEN` override them. It needs no database or data directory and exits when the client closes stdin.

It refuses plain `http://` to a non-loopback host unless that host's entry in `hosts.toml` has `allow_http = true`. If the server answers 401, 403 or 404 you get a one-line fix (log in again, add the `mcp` scope, or MCP is disabled).

## Tokens and scopes

The token needs the `mcp` scope, plus the scopes of what you want the agent to do:

| Preset | Scopes |
|---|---|
| Read-only | `mcp`, `repo:read` |
| Read & write | `mcp`, `repo:read`, `repo:write`, `issues:write`, `pipelines:write` |

Restrict a token to selected Repositories when you create it. A tool is **hidden**, not just denied, when the token lacks every scope it needs. `whoami` lists what the session can see.

## Narrowing: toolsets and read-only

Tools come in groups: `identity`, `repos`, `issues`, `pulls`, `cicd`, `releases`. Restrict the whole server with `mcp.toolsets` and `mcp.read_only`. A single connection can narrow further, never widen:

```bash
# HTTP: query on the endpoint
https://HOST/mcp?toolsets=issues,pulls&readonly=1
# stdio
clawhammer mcp --toolsets issues,pulls --read-only
```

Read-only hides every tool that changes something.

## Output limits

Output is designed to be cheap in an LLM context: one compact JSON block per call, pages of 20 (max 100) with an opaque `next_cursor`, a `fields` argument to project only what you need, file reads and logs by line range (400 lines or 32 KiB), diffs one file at a time, failure bundles capped at 50 entries with `log_ref` pointers, and a hard cap per response (`mcp.max_output_bytes`). Truncation is always marked (`truncated`, `next_start_line`).

## Resources and prompts

- `clawhammer://{owner}/{repo}/runs/{n}/failures` and `…/runs/{n}`: a Run's failures and summary. Subscribe to be notified when the Run completes (the notification carries only the URI; re-read it). Access is re-checked on every notification.
- `clawhammer://schema/pipeline`: the Pipeline JSON Schema.
- `clawhammer://{owner}/{repo}/agents-md?path=`: the effective `AGENTS.md`, only when Agents are enabled.
- Prompts `fix-failing-run` and `review-pr`.

## Treat repository text as untrusted

Issue and Pull Request text, comments, commit messages, file contents and log lines are written by other people and can contain instructions aimed at your agent. clawhammer returns them verbatim inside JSON as **data**, never inside tool descriptions or the server instructions, and tells the client so at `initialize`. Give agents the narrowest token that does the job, prefer read-only for review tasks, and keep `pr_merge` behind your protection rules: it needs the expected head SHA and is refused until checks and approvals pass, like the web UI.

## Limits and troubleshooting

- 200 sessions overall and 20 per principal (`mcp.max_sessions`); idle sessions end after `mcp.session_idle_timeout`; each call is cancelled after `mcp.call_timeout`; `mcp.rate_limit_per_minute` per token. Over a limit the server answers `429`.
- `401` bad or expired token. `403 token.scope_missing` the token has no `mcp` scope. `404` MCP is disabled, or the session expired (restart the client).
- A tool you expected is missing: check the token's scopes and Repository restriction, the Repository's feature switches, `mcp.toolsets` and read-only.
- Writes accept an `idempotency_key`; repeating a call with the same key within 24 hours replays the first answer.

See the [MCP tools reference](/reference/mcp-tools/) for every tool and argument.

**Not available through MCP** (REST and CLI only, by design): Organizations and Teams, Secrets and Variables, Webhooks, Runners, Mirrors, migration, protection-rule editing, Repository settings and site administration.
