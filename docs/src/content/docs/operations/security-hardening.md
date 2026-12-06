---
title: "Security hardening"
---

This page records how each threat in the clawhammer threat model is handled and how that is checked, then lists what to do when you deploy. Items marked **tested** have an automated test that runs on every build.

## Threat model and results

| Threat | Mitigation | Verified |
|---|---|---|
| Untrusted Pipeline code (fork Pull Requests, Agents) | Container Sandbox, no Secrets for fork Pull Requests until approved, resource limits, no Docker socket | Runner and Pipeline test suites |
| Runaway or compromised Agent | Sponsor-capped permissions, tiers, path rules, quotas, runaway guard, pause, token revocation, audit log | Agent and policy test suites |
| Secret exfiltration through logs | Masking, write-only Secrets | Secrets and Runner test suites |
| SSRF through Webhooks, Mirrors and migration | Private-range block, explicit allow switch, redirect limit 3 | **tested**: `internal/netguard`, Mirror and Webhook API tests |
| XSS through Markdown and files | Sanitiser; CSP `default-src 'self'` with `script-src 'self'` (no inline or eval); raw files under `/raw/` with `Content-Disposition`, `X-Content-Type-Options: nosniff` and a sandbox CSP; SVG and HTML are never served inline | **tested**: `TestSecurityHeadersAndCookies`, `TestRawServesDangerousTypesSafely` |
| CSRF | `SameSite=Lax` session cookie plus a per-session CSRF token header on every write | **tested**: `TestCSRFRequiredForSessionWrites` |
| Credential stuffing | argon2id hashes; sign-in throttled per IP **and** per account name, with exponential lockout (below) | **tested**: `TestSignInLockout`, `TestLockoutBacksOffExponentiallyAndClearsOnSuccess` |
| Malicious or oversized packs | Quarantine store, streaming limits (`max_push_size`, `max_objects`, `max_object_size`, `max_delta_depth`), connectivity check, quarantine removed on failure | Git engine test suite; footprint test pushes 1 GiB |
| Path traversal in Git routes | Repositories are resolved by ID from the database, never by joining user paths | Git engine tests |
| Session theft and fixation | 32 random bytes, only the SHA-256 stored, constant-time comparison; a new token on every sign-in; `HttpOnly`, `SameSite=Lax`, `Secure` over HTTPS; `Strict-Transport-Security` when `server.url` is `https://` | **tested**: `TestSecurityHeadersAndCookies`, `TestHSTSWhenServedOverHTTPS` |

### Sign-in lockout

After 5 failed sign-ins for an account name, or from an address, further attempts are refused with `429 auth.rate_limited` and a `Retry-After` header: 30 s, then doubling per failure up to 15 min. A correct password does not bypass a lock. Unknown account names are counted too, so the response never reveals which names exist. A successful sign-in clears the counters. The counters live in memory, so a restart clears them; behind a reverse proxy, set the trusted proxy list so the client address is the real one and not the proxy's.

## Deployment checklist

- Serve clawhammer over HTTPS only (a reverse proxy or the built-in TLS) and set `server.url` to the `https://` address: cookies become `Secure` and HSTS is sent.
- Set `metrics.token`, or keep `/metrics` off the public internet.
- Keep `master.key` out of the data directory backups unless the backup store is as protected as the key; use `clawhammer dump --include-master-key` deliberately. Rotate it with `clawhammer admin rotate-master-key`.
- Leave `webhooks.allow_private` and `migrations.allow_private` off unless you need to reach private addresses; both are config-file only and logged at startup when on.
- Run the Runner with the container executor. The shell executor runs Steps on the host by design; enable it only for trusted Pipelines.
- Run `govulncheck` and `pnpm audit` regularly (CI does).
